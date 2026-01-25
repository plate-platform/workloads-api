#!/bin/bash

# Load credentials from .env.test
if [ -f .env.test ]; then
  source .env.test
else
  echo "Error: .env.test file not found"
  echo "Create .env.test with your Authentik credentials"
  exit 1
fi

# Get token using OAuth2 client_credentials grant
# Note: Password grant didn't work, using client_credentials instead
RESPONSE=$(curl -s -X POST "$AUTHENTIK_TOKEN_URL" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=client_credentials" \
  -d "client_id=$AUTHENTIK_CLIENT_ID" \
  -d "client_secret=$AUTHENTIK_CLIENT_SECRET" \
  -d "scope=openid profile email")

# Check for errors
if echo "$RESPONSE" | jq -e '.error' > /dev/null 2>&1; then
  echo "Error getting token:" >&2
  echo "$RESPONSE" | jq '.' >&2
  exit 1
fi

# Extract token
TOKEN=$(echo "$RESPONSE" | jq -r '.access_token')

if [ "$TOKEN" = "null" ] || [ -z "$TOKEN" ]; then
  echo "Error: Failed to get token" >&2
  echo "$RESPONSE" | jq '.' >&2
  exit 1
fi

echo "$TOKEN"