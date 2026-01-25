# OAuth2 Setup for Workloads MFE Standalone Mode

This guide explains how to set up OAuth2 Authorization Code flow with PKCE for the standalone workloads-mfe.

## Why a Separate OAuth2 Application?

The workloads-mfe needs a different OAuth2 client configuration for standalone mode:

1. **Authorization Code Flow**: Uses browser redirects (user-friendly)
2. **PKCE Support**: Security for public clients (no client secret)
3. **Longer Token Lifetime**: Better development experience (24 hours vs 5 minutes)
4. **Redirect URIs**: Configured for `http://localhost:3004/callback`

The existing test application uses **Client Credentials** grant (for backend testing only).

## Step 1: Create OAuth2 Provider for Standalone MFE

Navigate to Authentik admin: http://localhost:9000/if/admin/#/core/providers

1. **Click "Create"** → Select **OAuth2/OpenID Provider**

2. **Configure the Provider:**
   - **Name**: `workloads-mfe-standalone`
   - **Authorization flow**: `authorization-code`
   - **Client type**: `Public` (no client secret needed)
   - **Client ID**: `workloads-mfe-standalone` (auto-generated, or use custom)
   - **Redirect URIs/Origins (RegEx)**:
     ```
     http://localhost:3004/callback
     http://localhost:3004
     ```
   - **Signing Key**: Select `authentik Self-signed Certificate`

3. **Advanced protocol settings:**
   - **Scopes**: `openid`, `profile`, `email`
   - **Subject mode**: `Based on the User's hashed ID`
   - **Include claims in id_token**: ✅ Enabled
   - **Access code validity**: `minutes=5` (keeps codes short-lived)
   - **Access token validity**: `hours=24` (longer for dev convenience)
   - **Refresh token validity**: `days=30`

4. **Click "Create"**

## Step 2: Create Application

Navigate to Authentik admin: http://localhost:9000/if/admin/#/core/applications

1. **Click "Create"**

2. **Configure the Application:**
   - **Name**: `Workloads MFE (Standalone Dev)`
   - **Slug**: `workloads-mfe-standalone`
   - **Provider**: Select `workloads-mfe-standalone` (from Step 1)
   - **Launch URL**: `http://localhost:3004`
   - **UI Settings** (optional):
     - **Icon**: Upload a workloads icon or use default
     - **Description**: "Standalone development mode for Workloads MFE"

3. **Click "Create"**

## Step 3: Verify Configuration

### Check Provider Settings

```bash
# The provider should have these key settings:
# - Client Type: Public
# - Client ID: workloads-mfe-standalone
# - Redirect URI: http://localhost:3004/callback
# - Authorization Flow: authorization-code
```

### Test the Authorization URL

Open this URL in your browser:

```bash
open "http://localhost:9000/application/o/plate-local-backend/authorize/?client_id=workloads-mfe-standalone&redirect_uri=http://localhost:3004/callback&response_type=code&scope=openid%20profile%20email&state=test123&code_challenge=TEST&code_challenge_method=S256"
```

You should see:
- Authentik login page (if not logged in)
- Or an error about invalid code_challenge (expected - we used "TEST")
- Or redirect to callback with `?code=...` (success!)

## Step 4: Update Workloads MFE Config

The configuration is already updated in `public/config.js`:

```javascript
window.__WORKLOADS_CONFIG__ = {
  AUTH_AUTHORITY: 'http://localhost:9000/application/o/plate-local-backend/',
  AUTH_CLIENT_ID: 'workloads-mfe-standalone',
  AUTH_REDIRECT_URI: 'http://localhost:3004/callback',
  AUTH_SCOPE: 'openid profile email',
  WORKLOADS_API_URL: 'http://localhost:8088/api/v1',
}
```

## Step 5: Test the Flow

### Start Services

```bash
# Terminal 1: Start workloads backend
cd /Users/bramha/development/workspace/plate/workloads
go run main.go serve

# Terminal 2: Start workloads-mfe
cd /Users/bramha/development/workspace/plate-platform/plate-mfe/workloads-mfe
npm run dev
```

### Test Login

1. **Open**: http://localhost:3004
2. **Click**: "Login with Authentik" button
3. **Authenticate**: Log in with Authentik credentials (if not already)
4. **Redirect**: Should return to workloads-mfe with access token
5. **Verify**: Dashboard should load with your data

### What Happens Behind the Scenes

1. **Click "Login"**: TokenGate generates PKCE parameters:
   - `code_verifier`: Random 43-char string (stored in sessionStorage)
   - `code_challenge`: SHA-256 hash of verifier (base64url encoded)
   - `state`: Random value for CSRF protection

2. **Redirect to Authentik**: Browser navigates to:
   ```
   http://localhost:9000/application/o/plate-local-backend/authorize/
     ?client_id=workloads-mfe-standalone
     &redirect_uri=http://localhost:3004/callback
     &response_type=code
     &scope=openid profile email
     &state=abc123
     &code_challenge=xyz789
     &code_challenge_method=S256
   ```

3. **User Authenticates**: Authentik validates credentials

4. **Callback**: Authentik redirects back to:
   ```
   http://localhost:3004/callback?code=AUTH_CODE&state=abc123
   ```

5. **Token Exchange**: TokenGate sends POST to token endpoint:
   ```javascript
   POST http://localhost:9000/application/o/plate-local-backend/token/
   Body:
     grant_type: authorization_code
     code: AUTH_CODE
     redirect_uri: http://localhost:3004/callback
     client_id: workloads-mfe-standalone
     code_verifier: ORIGINAL_VERIFIER
   ```

6. **Receive Token**: Authentik returns:
   ```json
   {
     "access_token": "eyJhbGciOiJSUzI1NiIs...",
     "token_type": "Bearer",
     "expires_in": 86400,
     "refresh_token": "...",
     "id_token": "..."
   }
   ```

7. **Store & Use**: TokenGate:
   - Stores `access_token` in localStorage
   - Stores `refresh_token` (optional)
   - Emits `token-set` event
   - App renders with authenticated state

## Troubleshooting

### Error: "Invalid redirect URI"

**Cause**: Redirect URI in config doesn't match provider settings

**Solution**: 
1. Check Authentik provider: http://localhost:9000/if/admin/#/core/providers
2. Ensure `http://localhost:3004/callback` is in "Redirect URIs/Origins"
3. No trailing slash in config: `AUTH_REDIRECT_URI: 'http://localhost:3004/callback'`

### Error: "invalid_client"

**Cause**: Client ID mismatch or client doesn't exist

**Solution**:
1. Verify client ID in Authentik matches config
2. Check `AUTH_CLIENT_ID: 'workloads-mfe-standalone'`
3. Ensure provider is bound to application

### Error: "invalid_grant" during token exchange

**Cause**: Code expired or code_verifier mismatch

**Solution**:
1. Code is single-use and expires in 5 minutes
2. Ensure code_verifier matches what was sent in challenge
3. Check browser console for PKCE parameter generation errors

### Error: "Token validation failed"

**Cause**: Backend workloads service doesn't accept token

**Solution**:
1. Verify workloads backend is running: `http://localhost:8088/health`
2. Check backend audience configuration matches client_id
3. Ensure JWKS URL is accessible by backend
4. Test token manually:
   ```bash
   curl -H "Authorization: Bearer YOUR_TOKEN" \
     http://localhost:8088/api/v1/dashboard/stats
   ```

### Login Redirects to "Invalid PKCE"

**Cause**: Code challenge format issue

**Solution**:
1. Check browser console for PKCE generation errors
2. Ensure crypto.subtle.digest is available (HTTPS or localhost only)
3. Verify base64url encoding (no +, /, = characters)

## Security Considerations

### Why PKCE?

- **Public Client**: Frontend has no secure storage for client secret
- **PKCE Protection**: Prevents authorization code interception attacks
- **Industry Standard**: Required by OAuth 2.1 for public clients

### Token Storage

- **Access Token**: localStorage (convenient, but XSS risk)
- **Refresh Token**: localStorage (optional, same risk)
- **Alternative**: Store in memory (more secure, but lost on refresh)

### Production Recommendations

1. **Use HTTPS**: Required for secure cookies and token transmission
2. **Short Token Lifetime**: 15 minutes access, 7 days refresh
3. **Refresh Token Rotation**: New refresh token on each use
4. **Token in httpOnly Cookie**: If backend serves frontend (SameSite=Strict)
5. **Content Security Policy**: Restrict script sources, prevent XSS

## Comparison: Test App vs Standalone MFE

| Feature | Test App (plate-local-backend) | Standalone MFE (workloads-mfe-standalone) |
|---------|-------------------------------|-------------------------------------------|
| **Grant Type** | Client Credentials | Authorization Code + PKCE |
| **Client Type** | Confidential | Public |
| **Client Secret** | Required | Not required (PKCE instead) |
| **User Context** | No (service-to-service) | Yes (browser-based) |
| **Token Lifetime** | 5 minutes | 24 hours (dev), 15 min (prod) |
| **Use Case** | Backend testing, curl, scripts | Standalone MFE development |
| **Redirect Flow** | No | Yes (browser redirect) |
| **Refresh Tokens** | No | Yes (optional) |

## Next Steps

1. ✅ Create OAuth2 provider with authorization code flow
2. ✅ Configure redirect URI and PKCE
3. ✅ Create application in Authentik
4. ✅ Update workloads-mfe config.js
5. ✅ Test login flow in standalone mode
6. 🔄 (Optional) Implement token refresh before expiry
7. 🔄 (Optional) Add logout functionality
8. 🔄 (Optional) Store tokens more securely (memory vs localStorage)

## Additional Resources

- [OAuth 2.0 for Browser-Based Apps](https://datatracker.ietf.org/doc/html/draft-ietf-oauth-browser-based-apps)
- [OAuth 2.0 Security Best Practices](https://datatracker.ietf.org/doc/html/draft-ietf-oauth-security-topics)
- [Authentik OAuth2 Provider Documentation](https://docs.goauthentik.io/docs/providers/oauth2/)
- [PKCE RFC 7636](https://datatracker.ietf.org/doc/html/rfc7636)
