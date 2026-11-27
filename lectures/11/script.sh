#!/bin/bash

url="${URL:-http://localhost:8080/records}"

while read line; do
  words=($line)
  curl "$url" -H 'Content-type: application/json' -d "{\"id\": \"${words[0]}\", \"name\": {\"first\": \"${words[1]}\", \"last\": \"${words[2]}\"}, \"score\": ${words[3]}}"
done<< EOF
A1234567 homer simpson 55
A66666666 monty burns 99
A55555555 ned flander 899
EOF
