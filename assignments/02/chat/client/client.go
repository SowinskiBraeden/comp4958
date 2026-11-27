package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
)

const (
	RED    = "\u001B[31m"
	PURPLE = "\u001B[35m"
	RESET  = "\u001B[0m"
)

func main() {
	port, host := "6666", "localhost"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}
	if len(os.Args) > 2 {
		host = os.Args[2]
	}
	conn, err := net.Dial("tcp", net.JoinHostPort(host, port))
	if err != nil {
		printError("connection error: " + err.Error())
		os.Exit(1)
	}

	go func() { // server -> screen, concurrently
		sc := bufio.NewScanner(conn)
		for sc.Scan() {
			// errors are red; other notifications and chat messages are purple
			line, colour := sc.Text(), PURPLE
			if strings.HasPrefix(line, "error:") {
				colour = RED
			}
			fmt.Println(colour + line + RESET)
		}
		if err := sc.Err(); err != nil && !errors.Is(err, net.ErrClosed) {
			printError("connection error: " + err.Error()) // not from our own Close
		}
		fmt.Println(PURPLE + "server shutdown" + RESET)
		os.Exit(0) // server closed the connection; main is stuck reading stdin
	}()

	in := bufio.NewScanner(os.Stdin)
	for in.Scan() { // only main writes to conn, so no lock needed
		fmt.Fprintln(conn, in.Text())
	} // Ctrl-D at line start -> EOF
	conn.Close() // server's defer removes the nickname
}

func printError(msg string) {
	fmt.Fprintln(os.Stderr, RED+msg+RESET)
}
