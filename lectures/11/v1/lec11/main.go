package main

import (
  "net/http"
  "strconv"
  
  "lec11/util"
  "github.com/gin-gonic/gin"
)

var rs = util.NewRecordStore()

func main() {
  r := gin.Default()

  r.GET("/records", listRecords)
  r.GET("/records/:recnum", getRecord)
  r.POST("/records", postRecord)

  r.Run()
}

func listRecords(c *gin.Context) {
  c.IndentedJSON(http.StatusOK, rs.List())
}

func getRecord(c *gin.Context) {
  n, err := strconv.Atoi(c.Param("recnum"))
  if err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": "not an integer"})
    return
  }
  if r, err := rs.Get(n); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
  } else {
    c.IndentedJSON(http.StatusOK, r)
  }
}

func postRecord(c *gin.Context) {
  var r util.Record
  if err := c.ShouldBindJSON(&r); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    return
  }
  if recnum, err := rs.Put(r); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
  } else {
    c.JSON(http.StatusCreated, gin.H{"record number": recnum})
  }
}


