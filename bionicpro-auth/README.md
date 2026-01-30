## bionicpro-auth

Lightweight Go microservice responsible for authentication flows around Keycloak:
requesting access/refresh tokens and basic session validation via token introspection.

### Structure

- `cmd/bionicpro-auth` – service entrypoint (HTTP server)
- `internal/config` – environment-based configuration
- `internal/httpapi` – HTTP handlers and routing
- `internal/keycloak` – Keycloak client interface and shell implementation

### Configuration

Configuration is read from environment variables:

- `AUTH_HTTP_PORT` – HTTP listen port (default: `8081`)
- `KEYCLOAK_BASE_URL` – base URL of Keycloak (e.g. `http://keycloak:8080`)
- `KEYCLOAK_REALM` – target Keycloak realm name
- `KEYCLOAK_CLIENT_ID` – client id used for token operations
- `KEYCLOAK_CLIENT_SECRET` – client secret
- `SESSION_ENC_KEY` – 32-character key for AES-256 encryption of refresh tokens in the in-memory session store

### Endpoints (shell)

- `GET /healthz` – health check
- `POST /auth/login` – accepts JSON `{ "username": "...", "password": "..." }`
- `POST /auth/exchange-pkce` – exchanges `{ "code": "...", "code_verifier": "...", "redirect_uri": "..." }` for tokens using PKCE auth code flow
- `POST /auth/refresh` – accepts JSON `{ "refresh_token": "..." }`
- `POST /auth/introspect` – accepts JSON `{ "access_token": "..." }`

Handlers are fully wired, but the underlying Keycloak client currently has
TODO stubs – it returns empty responses and needs real integration logic.

### Local run

```bash
cd bionicpro-auth
go run ./cmd/bionicpro-auth
```

Make sure required Keycloak-related env vars are set in your shell (or a local `.env`).

