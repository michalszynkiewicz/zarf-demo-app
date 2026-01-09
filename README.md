# Zarf Showoff App

A minimal web application with REST API and UI, featuring Keycloak authentication and role-based access control.

## Project Structure

```
zarf-showoff-app/
├── main.go        # All code in single file (~220 lines)
├── go.mod         # Go module (no dependencies)
└── .env.example   # Environment variable reference
```

## How to Run

```bash
# With auth disabled (for testing)
AUTH_DISABLED=true go run main.go

# With Keycloak auth
KEYCLOAK_URL=http://keycloak:8080/realms/myrealm go run main.go
```

## Endpoints

| Endpoint | Auth Required | Role Required |
|----------|---------------|---------------|
| `/api/user/info` | Yes | Any authenticated |
| `/api/admin/info` | Yes | `admin` |
| `/user` | Yes | Any authenticated |
| `/admin` | Yes | `admin` |

## How Authentication Works

1. **When `AUTH_DISABLED=true`**: All endpoints are accessible, a mock user with `admin` and `user` roles is injected into every request.

2. **When auth is enabled**:
   - Middleware extracts JWT from `Authorization: Bearer <token>` header or `access_token` cookie
   - Decodes JWT payload and checks expiration
   - Extracts username from `preferred_username` or `sub` claim
   - Extracts roles from Keycloak's `realm_access.roles` claim
   - Checks if user has required role for the endpoint
   - Returns 401 (no token) or 403 (missing role) on failure

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8081` |
| `AUTH_DISABLED` | Skip auth when `true` | `false` |
| `KEYCLOAK_URL` | Keycloak realm URL | `http://localhost:8080/realms/master` |
| `ADMIN_PAGE_COLOR` | Background color for admin page | `#ff6b6b` |
| `USER_PAGE_COLOR` | Background color for user page | `#4ecdc4` |

Page colors are injected at runtime via Go templates - no hardcoded values in HTML/CSS.
