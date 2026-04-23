#!/bin/bash

INPUT="$1"

if [ -z "$INPUT" ]; then
  echo "❌ Error: input tidak boleh kosong"
  exit 1
fi

# Call backend + capture HTTP status
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST http://localhost:8080/analyze \
  -H "Content-Type: application/json" \
  -d "{\"input\": \"$INPUT\"}")

CURL_EXIT=$?

# Handle network error (backend mati)
if [ $CURL_EXIT -ne 0 ]; then
  echo "❌ Error: tidak bisa connect ke backend (server down?)"
  exit 1
fi

# Split body & status
BODY=$(echo "$RESPONSE" | sed '$d')
STATUS=$(echo "$RESPONSE" | tail -n1)

# Validate HTTP status
if [ "$STATUS" -ne 200 ]; then
  echo "❌ Error: request gagal (status $STATUS)"
  echo "$BODY"
  exit 1
fi

# Validate empty response
if [ -z "$BODY" ]; then
  echo "❌ Error: response kosong"
  exit 1
fi

echo "✅ Response:"
echo "$BODY"