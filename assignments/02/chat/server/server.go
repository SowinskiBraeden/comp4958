package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// valid nickname/groupname characters
var (
	nickRegex  = regexp.MustCompile(`^[a-z][A-Za-z0-9_]{1,19}$`)
	groupRegex = regexp.MustCompile(`^[A-Z][A-Za-z0-9_]{1,19}$`)
)

type Client struct {
	conn         net.Conn
	mutex        sync.Mutex          // guards writes to conn
	server       *ChatServer         // easy way to get list of users
	nickname     string              // "" until registered
	groups       map[string][]string // group name -> nicknames
	defaultSet   bool                // false until /D, defaultGroup may be empty
	defaultGroup []string            // nicknames for /B
}

// WriteLine to client TCP connection
func (c *Client) WriteLine(msg string) {
	c.mutex.Lock() // other goroutines write chat messages to this conn too
	fmt.Fprintf(c.conn, "%s\n", msg)
	c.mutex.Unlock()
}

// err sends an "error: ..." line to the client
func (c *Client) err(msg string) {
	c.WriteLine("error: " + msg)
}

// parseLine from raw input, get cmd
// and args and run accordingly
func (c *Client) parseLine(line string) {
	words := strings.Fields(line)
	if len(words) == 0 || len(words[0]) < 2 {
		c.err("invalid command")
		return
	}

	// cmd = first word first 2 chars, args are every word after the first
	cmd, args := strings.ToUpper(words[0][:2]), words[1:]

	// validate command and nickname if required
	if cmd != "/L" && cmd != "/N" && c.nickname == "" &&
		(cmd == "/M" || cmd == "/G" || cmd == "/D" || cmd == "/B") {
		c.err("you must set a nickname first")
		return
	}

	switch cmd {
	case "/N":
		c.doNick(args)
	case "/L":
		c.WriteLine("users: " + strings.Join(c.server.List(), ", "))
	case "/M":
		c.doMessage(args)
	case "/G":
		c.doGroup(args)
	case "/D":
		c.doDefault(args)
	case "/B":
		c.doBroadcast(args)
	default:
		c.err("invalid command")
	}
}

// doNick validates the nickname, then asks the server to register it
func (c *Client) doNick(args []string) {
	if len(args) == 0 {
		c.err("nickname required")
		return
	}
	nickname := args[0]                   // extra words ignored
	if !nickRegex.MatchString(nickname) { // validate before locking server
		c.err("invalid nickname")
		return
	}
	if err := c.server.Register(c, nickname); err != nil {
		c.err(err.Error())
		return
	}
	c.nickname = nickname
	c.WriteLine("nickname set to " + nickname)
}

// doMessage sends words after the names to the expanded recipients
func (c *Client) doMessage(args []string) {
	if len(args) < 2 {
		c.err("recipients and message required")
		return
	}
	recipients, ok := c.expandNames(args[0])
	if !ok {
		c.err("invalid recipient name")
		return
	}
	c.send(recipients, strings.Join(args[1:], " "))
}

// doGroup sets a client-local group; expand before assigning
// so "/G Simpsons Simpsons,marge" appends marge
func (c *Client) doGroup(args []string) {
	if len(args) < 2 {
		c.err("group name and members required")
		return
	}
	group := args[0]
	if !groupRegex.MatchString(group) {
		c.err("invalid group name")
		return
	}
	members, ok := c.expandNames(args[1])
	if !ok {
		c.err("invalid group member name")
		return
	}
	c.groups[group] = members
	c.WriteLine("group " + group + " set")
}

// doDefault sets the client-local default group used by /B
func (c *Client) doDefault(args []string) {
	if len(args) == 0 {
		c.err("default group members required")
		return
	}
	members, ok := c.expandNames(args[0])
	if !ok {
		c.err("invalid default group member name")
		return
	}
	c.defaultGroup, c.defaultSet = members, true
	c.WriteLine("default group set")
}

// doBroadcast sends all words to the default group
func (c *Client) doBroadcast(args []string) {
	if len(args) == 0 {
		c.err("message required")
		return
	}
	if !c.defaultSet {
		c.err("default group is not set")
		return
	}
	c.send(c.defaultGroup, strings.Join(args, " "))
}

// send through the server and report unknown recipients back to sender
func (c *Client) send(recipients []string, msg string) {
	unknown, err := c.server.Send(c, recipients, msg)
	if err != nil {
		c.err(err.Error())
		return
	}
	for _, nickname := range unknown {
		c.WriteLine("unknown user " + nickname)
	}
}

// expandNames turns comma separated names "homer,bart,lisa"
// into unique nicknames in order, expands groupnames too
func (c *Client) expandNames(list string) ([]string, bool) {
	seen := map[string]bool{}
	var out []string
	add := func(n string) {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	for _, name := range strings.Split(list, ",") {
		switch {
		case nickRegex.MatchString(name):
			add(name)
		case groupRegex.MatchString(name): // unknown group -> nothing added
			for _, n := range c.groups[name] {
				add(n)
			}
		default:
			return nil, false
		}
	}
	return out, true
}

type ChatServer struct {
	mutex        sync.Mutex // guards both maps below
	port         string     // TCP port, for the startup log
	listener     net.Listener
	clientByNick map[string]*Client // nickname -> client
	nickByClient map[*Client]string // client -> nickname
}

// Register client updates maps of nickname
// to client and client to nickname, free nicknames
// on update
func (c *ChatServer) Register(client *Client, nickname string) error {
	c.mutex.Lock() // lock mutex to prevent two clients registering with same nickname
	defer c.mutex.Unlock()

	// nickname exist?
	if owner, ok := c.clientByNick[nickname]; ok {
		if owner == client {
			return nil
		} // same client? do nothing
		return errors.New("nickname taken") // otherwise this nickname is taken
	}

	// nickname doesnt exist, but client does? rename
	if old, ok := c.nickByClient[client]; ok {
		delete(c.clientByNick, old) // free old nickname
		log.Printf("%s -> %s renamed", old, nickname)
	} else {
		log.Printf("%s registered", nickname)
	}

	c.clientByNick[nickname] = client
	c.nickByClient[client] = nickname
	return nil
}

// Remove client from server
func (c *ChatServer) Remove(client *Client) {
	c.mutex.Lock()
	if nickname, ok := c.nickByClient[client]; ok {
		delete(c.clientByNick, nickname)
		delete(c.nickByClient, client)
		log.Printf("%s removed", nickname)
	}
	c.mutex.Unlock()
}

// List client nicknames
func (c *ChatServer) List() []string {
	c.mutex.Lock() // lock while reading names
	defer c.mutex.Unlock()

	names := make([]string, 0, len(c.clientByNick))
	for nickname := range c.clientByNick {
		names = append(names, nickname)
	}
	sort.Strings(names)
	return names
}

// Send message to other client(s)
// return any unknown recipients or error
func (c *ChatServer) Send(from *Client, to []string, msg string) (unknown []string, err error) {
	c.mutex.Lock() // lock to prevent nickname changes while sending
	sender, ok := c.nickByClient[from]
	if !ok {
		c.mutex.Unlock()
		return nil, errors.New("you must set a nickname first")
	}
	var targets []*Client
	for _, nick := range to {
		if client, ok := c.clientByNick[nick]; ok {
			targets = append(targets, client)
		} else {
			unknown = append(unknown, nick)
		}
	}
	c.mutex.Unlock() // unlock before network stuff, reading names is done

	for _, client := range targets {
		client.WriteLine(sender + ": " + msg)
	}
	log.Printf("%s dispatched to %d client(s); %d unknown", sender, len(targets), len(unknown))
	return unknown, nil
}

// handleConnection for new clients,
// ensures nicknames get freed on disconnect
func (c *ChatServer) handleConnection(conn net.Conn) {
	client := &Client{conn: conn, server: c, groups: map[string][]string{}}
	log.Printf("client connected: %s", conn.RemoteAddr())
	defer func() { // runs on EOF or error; nickname will always be freed
		c.Remove(client)
		conn.Close()
		log.Printf("client disconnected: %s", conn.RemoteAddr())
	}()
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		client.parseLine(scanner.Text())
	}
}

// Start accepts connections forever, one goroutine (proxy) per client
func (c *ChatServer) Start() {
	log.Printf("chat server listening on port %s", c.port)
	for {
		conn, err := c.listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}
		go c.handleConnection(conn)
	}
}

func NewChatServer(port string) *ChatServer {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal(err)
	}
	return &ChatServer{
		port:         port,
		listener:     ln,
		clientByNick: make(map[string]*Client),
		nickByClient: make(map[*Client]string),
	}
}

func main() {
	port := "6666" // args: [port]
	if len(os.Args) > 1 {
		port = os.Args[1]
	}
	server := NewChatServer(port)
	server.Start()
}
