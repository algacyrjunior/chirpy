#!/bin/bash

curl -s -X POST "http://localhost:8080/admin/reset" > /dev/null

user_id=$(curl -s --json '{"email": "teste@exemplo.com"}' \
  http://localhost:8080/api/users | jq -r '.id')

long=$(printf 'a%.0s' {1..141})

req_body=$(jq -n --arg body "$long" --arg user_id "$user_id" '{body: $body, user_id: $user_id}')

curl -s -i --json "$req_body" http://localhost:8080/api/chirps
