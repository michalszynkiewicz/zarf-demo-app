# Zarf Showoff App

A minimal web application with REST API and UI, featuring Keycloak authentication and role-based access control.

## Project Structure

```
zarf-showoff-app/
├── main.go           # All code in single file (~220 lines)
├── go.mod            # Go module (no dependencies)
├── Dockerfile        # Multi-stage build
├── .env.example      # Environment variable reference
└── chart/            # Helm chart
    ├── Chart.yaml
    ├── values.yaml
    └── templates/
        ├── _helpers.tpl
        ├── deployment.yaml
        ├── service.yaml
        └── ingress.yaml
```

## How to Run

```bash
# With auth disabled (for testing)
AUTH_DISABLED=true go run main.go

# With Keycloak auth
KEYCLOAK_URL=http://keycloak:8080/realms/myrealm go run main.go
```

## Docker

```bash
# Build image
docker build -t zarf-showoff-app:latest .

# Run container
docker run -p 8081:8081 -e AUTH_DISABLED=true zarf-showoff-app:latest

# Run with custom colors
docker run -p 8081:8081 \
  -e AUTH_DISABLED=true \
  -e ADMIN_PAGE_COLOR="#e74c3c" \
  -e USER_PAGE_COLOR="#3498db" \
  zarf-showoff-app:latest
```

## Helm Chart

```bash
# Install with default values
helm install myapp ./chart

# Install with auth disabled
helm install myapp ./chart --set config.authDisabled=true

# Install with custom colors
helm install myapp ./chart \
  --set config.adminPageColor="#e74c3c" \
  --set config.userPageColor="#3498db"

# Install with ingress
helm install myapp ./chart \
  --set ingress.enabled=true \
  --set ingress.host=myapp.example.com

# Upgrade
helm upgrade myapp ./chart --set config.userPageColor="#9b59b6"
```

### Helm Values

| Key | Description | Default |
|-----|-------------|---------|
| `replicaCount` | Number of replicas | `1` |
| `image.repository` | Image repository | `zarf-showoff-app` |
| `image.tag` | Image tag | `latest` |
| `service.type` | Service type | `ClusterIP` |
| `service.port` | Service port | `8081` |
| `ingress.enabled` | Enable ingress | `false` |
| `ingress.host` | Ingress hostname | `""` |
| `config.authDisabled` | Disable authentication | `"false"` |
| `config.keycloakUrl` | Keycloak realm URL | `http://keycloak:8080/realms/myrealm` |
| `config.adminPageColor` | Admin page background | `#ff6b6b` |
| `config.userPageColor` | User page background | `#4ecdc4` |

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
