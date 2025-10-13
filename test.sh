#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
EMAIL="${EMAIL:-alice@example.com}"
PASS="${PASS:-secret123}"
NAME="${NAME:-Alice}"

have_jq() { command -v jq >/dev/null 2>&1; }
pp() {
  if have_jq; then
    echo "$1" | jq -r '.' || echo "$1"
  else
    echo "$1"
  fi
}

hr() { printf '\n------------------------------------------------------------\n'; }

# http METHOD URL [JSON_BODY]
# Sets globals: LAST_CODE, LAST_BODY
http() {
  local method="$1"; shift
  local url="$1"; shift
  local data="${1-}"

  hr
  echo "$method $url"
  [[ -n "${data}" ]] && echo "Body: ${data}"

  # Use curl to output: <body>\n<code>
  local resp
  if [[ -n "${data}" ]]; then
    resp="$(curl -sS -X "$method" "$url" -H 'Content-Type: application/json' -d "$data" -w '\n%{http_code}')"
  else
    resp="$(curl -sS -X "$method" "$url" -H 'Content-Type: application/json' -w '\n%{http_code}')"
  fi

  LAST_CODE="$(printf '%s' "$resp" | tail -n1)"
  LAST_BODY="$(printf '%s' "$resp" | sed '$d')"

  echo "Status: $LAST_CODE"
  # Only try to pretty-print if it *looks* like JSON
  if [[ "${LAST_BODY}" =~ ^[[:space:]]*\{ || "${LAST_BODY}" =~ ^[[:space:]]*\[ ]]; then
    pp "${LAST_BODY}"
  else
    # Might be empty or HTML/text (e.g., 301/404 plain text)
    [[ -n "${LAST_BODY}" ]] && echo "${LAST_BODY}"
  fi
}

require_code() {
  local want="$1"
  if [[ "$LAST_CODE" != "$want" ]]; then
    echo "❌ Expected HTTP $want but got $LAST_CODE"
    exit 1
  fi
}

USER_ID=""
TOKEN=""

# 1) Create user (201)
http POST "${BASE_URL}/users" "{\"name\":\"${NAME}\",\"email\":\"${EMAIL}\",\"password\":\"${PASS}\"}"
# Accept 201 (created) or 400/409 (already exists) and continue
if [[ "$LAST_CODE" == "201" ]]; then
  if have_jq; then
    USER_ID="$(echo "$LAST_BODY" | jq -r '.id')"
  else
    USER_ID="$(echo "$LAST_BODY" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')"
  fi
elif [[ "$LAST_CODE" == "400" || "$LAST_CODE" == "409" ]]; then
  echo "User already exists, will fetch ID from list…"
  http GET "${BASE_URL}/users"
  require_code 200
  if have_jq; then
    USER_ID="$(echo "$LAST_BODY" | jq -r ".[] | select(.email==\"${EMAIL}\") | .id" | head -n1)"
  else
    # crude fallback: first id-like token
    USER_ID="$(echo "$LAST_BODY" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p' | head -n1)"
  fi
else
  echo "Unexpected status creating user."
  exit 1
fi

if [[ -z "${USER_ID}" ]]; then
  echo "❌ Could not determine USER_ID"
  exit 1
fi
echo "USER_ID: ${USER_ID}"

# 2) List users (200)
http GET "${BASE_URL}/users"
require_code 200

# 3) Get one user (200)
http GET "${BASE_URL}/users/${USER_ID}"
require_code 200

# 4) Login good creds (200)
http POST "${BASE_URL}/auth/login" "{\"email\":\"${EMAIL}\",\"password\":\"${PASS}\"}"
require_code 200
if have_jq; then
  TOKEN="$(echo "$LAST_BODY" | jq -r '.token')"
else
  TOKEN="$(echo "$LAST_BODY" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')"
fi
echo "TOKEN: ${TOKEN}"

# 5) Duplicate create (expect 400 or 409)
http POST "${BASE_URL}/users" "{\"name\":\"${NAME}\",\"email\":\"${EMAIL}\",\"password\":\"${PASS}\"}"
if [[ "$LAST_CODE" != "400" && "$LAST_CODE" != "409" ]]; then
  echo "❌ Expected 400/409 for duplicate email, got $LAST_CODE"
  exit 1
fi

# 6) Bad login (401)
http POST "${BASE_URL}/auth/login" "{\"email\":\"${EMAIL}\",\"password\":\"wrongpass\"}"
require_code 401

# 7) Delete user (204)
http DELETE "${BASE_URL}/users/${USER_ID}"
require_code 204

# 8) Get after delete (404)
http GET "${BASE_URL}/users/${USER_ID}"
require_code 404

hr
echo "✅ All tests passed."
