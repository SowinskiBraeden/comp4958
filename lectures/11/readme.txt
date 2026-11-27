- Using gin to implement API for records
  v1: a record store is basically a slice of records
  v2: a record store is a database table
  Both versions provide the same interface/functions used in main
- For database version, you need an environment variable DB set to a connection
  string of the form: postgresql://<user>:<password>@<host>:5432/c4958
  It assumes that there's a database named "c4958" and it accesses
  a table named "students" which can be created via:

  create table students (
    recnum     serial,
    id         char(9),
    firstname  varchar(64),
    lastname   varchar(64),
    score      integer); 
