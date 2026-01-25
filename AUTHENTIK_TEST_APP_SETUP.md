# Authentik Test Application Setup

This guide walks you through creating a dedicated OAuth2/OIDC application in Authentik for CLI testing and API development.

## Why a Separate Test Application?

- ✅ Enable password grant flow for CLI token retrieval
- ✅ Longer token lifetimes for development
- ✅ Separate from production `plate-local` app
- ✅ Safe for automated testing and CI/CD

---

## Step 1: Create OAuth2/OIDC Provider

1. **Login to Authentik Admin:**
   - Visit: http://localhost:9000/if/admin/
   - Login with your admin credentials (default: `akadmin`)

2. **Navigate to Applications → Providers:**
   - Click **Applications** in left sidebar
   - Click **Providers** tab at the top
   - Click **Create** button

3. **Select Provider Type:**
   - Choose: **OAuth2/OpenID Provider**
   - Click **Next**

4. **Configure Provider Settings:**

   | Field | Value |
   |-------|-------|
   | **Name** | `plate-workloads-test-provider` |
   | **Authorization flow** | `default-provider-authorization-implicit-consent` |
   | **Protocol settings** | |
   | **Client type** | `Confidential` (generates client_secret) |
   | **Client ID** | Auto-generated (or custom, e.g., `plate-test-cli`) |
   | **Client Secret** | Auto-generated (copy this!) |
   | **Redirect URIs** | `http://localhost:8088/callback` |
   | **Signing Key** | `authentik Self-signed Certificate` |
   | **Token Validity** | |
   | **Access code validity** | `minutes=1` |
   | **Access token validity** | `hours=24` (longer for testing) |
   | **Refresh token validity** | `days=7` |
   | **Scopes** | Select: `openid`, `email`, `profile` |
   | **Subject mode** | `Based on the User's hashed ID` |
   | **Include claims in id_token** | ✅ Checked |

5. **Advanced Settings (Important!):**
   - Scroll down to **Advanced protocol settings**
   - **Grant types:** Check ALL of these:
     - ✅ `authorization_code`
     - ✅ `implicit`
     - ✅ `password` ← **CRITICAL for CLI testing**
     - ✅ `client_credentials`
     - ✅ `refresh_token`
   - Click **Finish**

6. **Copy Credentials:**
   - After creation, click on the provider name
   - **Copy Client ID** (e.g., `Ab3xYz...`)
   - **Copy Client Secret** (e.g., `aBcDeFgHiJkLmNoPqRsTuVwXyZ...`)
   - **Save these securely!**

---

## Step 2: Create Application

1. **Navigate to Applications:**
   - Click **Applications** in left sidebar
   - Click **Applications** tab
   - Click **Create** button

2. **Configure Application:**

   | Field | Value |
   |-------|-------|
   | **Name** | `Plate Workloads Test` |
   | **Slug** | `plate-workloads-test` |
   | **Provider** | Select: `plate-workloads-test-provider` (from dropdown) |
   | **Policy engine mode** | `any` |
   | **UI settings** | |
   | **Launch URL** | `http://localhost:8088/docs` |
   | **Icon** | (optional) |

3. **Click Create**

---

## Step 3: Assign Users/Groups (Optional)

1. **Navigate to your application:**
   - Click on **Plate Workloads Test**
   - Go to **Policy / Group / User Bindings** tab

2. **Bind Users:**
   - Click **Bind existing policy / Group / User**
   - Select **Group** or **User**
   - Choose: `authentik Admins` (or create a `developers` group)
   - Click **Create**

3. **Allow all users (for testing):**
   - Alternatively, set **Policy engine mode** to `any` to allow all authenticated users

---

## Step 4: Test Token Retrieval

### Option A: Password Grant (CLI)

```bash
# Get token with password grant
TOKEN=$(curl -s -X POST http://localhost:9000/application/o/token/ \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=password" \
  -d "client_id=YOUR_CLIENT_ID" \
  -d "client_secret=YOUR_CLIENT_SECRET" \
  -d "username=akadmin" \
  -d "password=YOUR_PASSWORD" \
  -d "scope=openid profile email" | jq -r '.access_token')

echo "Token: $TOKEN"

# Test the token
curl -H "Authorization: Bearer $TOKEN" http://localhost:8088/api/v1/dashboard/stats
```

### Option B: Client Credentials (No User Context)

```bash
# Get token with client credentials
TOKEN=$(curl -s -X POST http://localhost:9000/application/o/token/ \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=client_credentials" \
  -d "client_id=YOUR_CLIENT_ID" \
  -d "client_secret=YOUR_CLIENT_SECRET" \
  -d "scope=openid profile email" | jq -r '.access_token')

echo "Token: $TOKEN"
```

---

## Step 5: Update gettoken.sh Script

```bash
#!/bin/bash

# Configuration (use environment variables or edit here)
CLIENT_ID="${AUTHENTIK_CLIENT_ID:-YOUR_CLIENT_ID}"
CLIENT_SECRET="${AUTHENTIK_CLIENT_SECRET:-YOUR_CLIENT_SECRET}"
USERNAME="${AUTHENTIK_USERNAME:-akadmin}"
PASSWORD="${AUTHENTIK_PASSWORD:-YOUR_PASSWORD}"
TOKEN_URL="${AUTHENTIK_TOKEN_URL:-http://localhost:9000/application/o/token/}"

# Get token using OAuth2 password grant
TOKEN=$(curl -s -X POST "$TOKEN_URL" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=password" \
  -d "client_id=$CLIENT_ID" \
  -d "client_secret=$CLIENT_SECRET" \
  -d "username=$USERNAME" \
  -d "password=$PASSWORD" \
  -d "scope=openid profile email" | jq -r '.access_token')

if [ "$TOKEN" = "null" ] || [ -z "$TOKEN" ]; then
  echo "Error: Failed to get token"
  exit 1
fi

echo "$TOKEN"
```

### Usage:

```bash
# Set environment variables
export AUTHENTIK_CLIENT_ID="your_client_id"
export AUTHENTIK_CLIENT_SECRET="your_client_secret"
export AUTHENTIK_USERNAME="akadmin"
export AUTHENTIK_PASSWORD="password123"

# Run script
TOKEN=$(./gettoken.sh)

# Use token
curl -H "Authorization: Bearer $TOKEN" http://localhost:8088/api/v1/dashboard/stats
```

---

## Step 6: Configure Workloads Backend

Update `workloads/config.yaml` to accept tokens from the test provider:

```yaml
auth:
  enabled: true
  provider: "jwks"
  jwks_url: "http://localhost:9000/application/o/plate-workloads-test/jwks/"  # Updated!
  issuer: "http://localhost:9000/application/o/plate-workloads-test/"  # Updated!
  audience: ""  # Leave empty or set to client_id
  skip_verify: false
```

**OR** keep the existing JWKS URL (plate-local) since they share the same issuer keys.

---

## Troubleshooting

### Error: "invalid_grant"
- ✅ Verify password grant is enabled in provider settings
- ✅ Check client_secret is included in request
- ✅ Verify username/password are correct
- ✅ Check user has access to the application

### Error: "unauthorized_client"
- ✅ Provider must be type `Confidential`
- ✅ Grant types must include `password`

### Token is "null"
- ✅ Check full error: `curl ... | jq '.'` (without `-r '.access_token'`)
- ✅ Verify client credentials are correct

### 401 Unauthorized from API
- ✅ Verify backend JWKS URL matches the provider
- ✅ Check token hasn't expired (24 hours for test app)
- ✅ Confirm `Authorization: Bearer TOKEN` header is correct

---

## Security Notes

⚠️ **This setup is for LOCAL DEVELOPMENT ONLY**

- Password grant exposes credentials in CLI history
- Client secrets should be in environment variables, not scripts
- Never use password grant in production
- Never commit credentials to git
- Use `.gitignore` for config files with secrets

**Production Setup:**
- Use authorization code flow with PKCE
- Use short-lived tokens (1 hour)
- Disable password grant
- Use client credentials only for service-to-service

---

## Summary

You now have:
- ✅ Dedicated test OAuth2 provider in Authentik
- ✅ Password grant enabled for CLI token retrieval
- ✅ 24-hour tokens for development convenience
- ✅ Working `gettoken.sh` script
- ✅ Separate from production `plate-local` app

**Next Steps:**
1. Test with Swagger UI: http://localhost:8088/docs
2. Test with workloads-mfe: http://localhost:3004
3. Integrate into CI/CD pipelines
