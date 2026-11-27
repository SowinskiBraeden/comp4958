package util

import (
  "fmt"
  "log"
  "os"
  "regexp"
  "database/sql"

  _ "github.com/lib/pq"
) 

type Name struct {
  First string  `json:"first" binding:"required,min=2,max=64"`
  Last string   `json:"last" binding:"required,min=2,max=64"`
}

type Record struct {
  Id string  `json:"id" binding:"required"`
  Name Name  `json:"name" binding:"required"`
  Score int  `json:"score" binding:"gte=0,lte=100"`
}

type RecordStore struct {
  db *sql.DB
}

func NewRecordStore() *RecordStore {
  connStr := os.Getenv("DB")
  db, err := sql.Open("postgres", connStr)
  if err != nil {
    log.Fatal(err)
  }
  if err := db.Ping(); err != nil {
    log.Fatal(err)
  }
  return &RecordStore{db}
}

// note: this returns []Record to provide the same interface as v1
func (rs *RecordStore) List() []Record {
  // note: need () around column names
  rows, err := rs.db.Query("SELECT (id, firstname, lastname, score) FROM students")
  if err != nil {
    return []Record{}
  }
  defer rows.Close()
  var records []Record
  for rows.Next() {
    var r Record
    if err := rows.Scan(&r.Id, &r.Name.First, &r.Name.Last, &r.Score); err != nil {
      records = append(records, r)
    }
  }
  if err := rows.Err(); err != nil {
    return []Record{}
  }
  return records
}

func (rs *RecordStore) Get(n int) (Record, error) {
  var r Record
  // note: no () around column names
  err := rs.db.QueryRow(
    "SELECT id, firstname, lastname, score FROM students WHERE recnum = $1", n).
    Scan(&r.Id, &r.Name.First, &r.Name.Last, &r.Score)
  if err != nil {
    return Record{}, err
  }
  return r, nil
}

func (rs *RecordStore) Put(r Record) (int, error) {
  if !isValid(&r) {
    return -1, fmt.Errorf("invalid record")
  }
  var recnum int
  err := rs.db.QueryRow("INSERT INTO students (id, firstname, lastname, score) " +
              "VALUES ($1, $2, $3, $4) RETURNING recnum", r.Id, r.Name.First,
              r.Name.Last, r.Score).Scan(&recnum)
  if err != nil {
    return -1, err
  }
  return recnum, nil
}

var validID = regexp.MustCompile("^(A|a)[0-9]{8}$")

func isValid(r *Record) bool {
  return validID.MatchString(r.Id)
}
