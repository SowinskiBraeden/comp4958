package main

import (
  "fmt"
  "log"
  "os"
  "database/sql"
  _ "github.com/lib/pq"
)

func main() {
  // postgresql://<user>:<passwd>@localhost:5432/<db>
  connStr := os.Getenv("DB")
  db, err := sql.Open("postgres", connStr)
  if err != nil {
    log.Fatal(err)
  }
  if err := db.Ping(); err != nil {
    log.Fatal(err)
  }
  // db.Exec, db.Query, db.Prepare, stmt.Exec 
  var recnum int
  db.QueryRow("INSERT INTO students (id, firstname, lastname, score) " +
              "VALUES ($1, $2, $3, $4) RETURNING recnum", "a12345678",
              "homer", "simpson", 25).Scan(&recnum)
  fmt.Println(recnum)
}
