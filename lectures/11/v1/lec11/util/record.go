package util

import (
  "fmt"
  "regexp"
  "sync"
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
  mut sync.Mutex
  records []Record
}

func NewRecordStore() *RecordStore {
  return &RecordStore{}
}

// note: caller is able to change the records!
func (rs *RecordStore) List() []Record {
  rs.mut.Lock()
  defer rs.mut.Unlock()
  return rs.records
}

func (rs *RecordStore) Get(n int) (Record, error) {
  rs.mut.Lock()
  defer rs.mut.Unlock()
  if n >= len(rs.records) {
    return Record{}, fmt.Errorf("index out of bounds")
  }
  return rs.records[n], nil
}

func (rs *RecordStore) Put(r Record) (int, error) {
  if !isValid(&r) {
    return -1, fmt.Errorf("invalid record")
  }
  rs.mut.Lock()
  defer rs.mut.Unlock()
  rs.records = append(rs.records, r)
  return len(rs.records) - 1, nil
}

var validID = regexp.MustCompile("^(A|a)[0-9]{8}$")

func isValid(r *Record) bool {
  return validID.MatchString(r.Id)
}
