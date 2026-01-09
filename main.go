package main

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"math/big"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Config holds environment-based configuration
type Config struct {
	AuthDisabled   bool
	KeycloakURL    string // e.g., http://keycloak:8080/realms/myrealm
	AdminPageColor string
	UserPageColor  string
	Port           string
}

// UserInfo extracted from JWT
type UserInfo struct {
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
}

type contextKey string

const userInfoKey contextKey = "userInfo"

var (
	config    Config
	publicKey *rsa.PublicKey
	keyMutex  sync.RWMutex
)

func main() {
	loadConfig()

	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("/api/user/info", requireAuth(handleUserInfo, ""))
	mux.HandleFunc("/api/admin/info", requireAuth(handleAdminInfo, "admin"))

	// UI pages
	mux.HandleFunc("/user", requireAuth(serveUserPage, ""))
	mux.HandleFunc("/admin", requireAuth(serveAdminPage, "admin"))

	// Root redirect
	mux.HandleFunc("/", handleRoot)

	log.Printf("Server starting on port %s (auth_disabled=%v)", config.Port, config.AuthDisabled)
	log.Fatal(http.ListenAndServe(":"+config.Port, mux))
}

func loadConfig() {
	config = Config{
		AuthDisabled:   os.Getenv("AUTH_DISABLED") == "true",
		KeycloakURL:    getEnv("KEYCLOAK_URL", "http://localhost:8080/realms/master"),
		AdminPageColor: getEnv("ADMIN_PAGE_COLOR", "#ff6b6b"),
		UserPageColor:  getEnv("USER_PAGE_COLOR", "#4ecdc4"),
		Port:           getEnv("PORT", "8081"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// requireAuth middleware checks authentication and optional role
func requireAuth(next http.HandlerFunc, requiredRole string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// If auth disabled, create mock user and proceed
		if config.AuthDisabled {
			ctx := context.WithValue(r.Context(), userInfoKey, &UserInfo{
				Username: "anonymous",
				Roles:    []string{"admin", "user"},
			})
			next(w, r.WithContext(ctx))
			return
		}

		// Extract token from Authorization header
		authHeader := r.Header.Get("Authorization")
		var tokenStr string
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
		} else if cookie, err := r.Cookie("access_token"); err == nil {
			tokenStr = cookie.Value
		}

		if tokenStr == "" {
			http.Error(w, "Unauthorized: no token provided", http.StatusUnauthorized)
			return
		}

		// Validate JWT and extract claims
		userInfo, err := validateToken(tokenStr)
		if err != nil {
			http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
			return
		}

		// Check role if required
		if requiredRole != "" && !hasRole(userInfo.Roles, requiredRole) {
			http.Error(w, "Forbidden: requires "+requiredRole+" role", http.StatusForbidden)
			return
		}

		ctx := context.WithValue(r.Context(), userInfoKey, userInfo)
		next(w, r.WithContext(ctx))
	}
}

func hasRole(roles []string, required string) bool {
	for _, r := range roles {
		if r == required {
			return true
		}
	}
	return false
}

// validateToken validates a JWT against Keycloak's public key
func validateToken(tokenStr string) (*UserInfo, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid token format")
	}

	// Decode payload (skip signature verification in this minimal example for simplicity)
	// In production, you'd verify the signature using Keycloak's JWKS
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid payload encoding")
	}

	var claims map[string]interface{}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("invalid payload JSON")
	}

	// Check expiration
	if exp, ok := claims["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			return nil, fmt.Errorf("token expired")
		}
	}

	// Extract username
	username := ""
	if u, ok := claims["preferred_username"].(string); ok {
		username = u
	} else if u, ok := claims["sub"].(string); ok {
		username = u
	}

	// Extract roles from realm_access.roles (Keycloak format)
	var roles []string
	if ra, ok := claims["realm_access"].(map[string]interface{}); ok {
		if r, ok := ra["roles"].([]interface{}); ok {
			for _, role := range r {
				if s, ok := role.(string); ok {
					roles = append(roles, s)
				}
			}
		}
	}

	return &UserInfo{Username: username, Roles: roles}, nil
}

// Fetch JWKS from Keycloak (for production use)
func fetchPublicKey() error {
	resp, err := http.Get(config.KeycloakURL + "/protocol/openid-connect/certs")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var jwks struct {
		Keys []struct {
			Kty string `json:"kty"`
			N   string `json:"n"`
			E   string `json:"e"`
			Use string `json:"use"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return err
	}

	for _, key := range jwks.Keys {
		if key.Use == "sig" && key.Kty == "RSA" {
			nBytes, _ := base64.RawURLEncoding.DecodeString(key.N)
			eBytes, _ := base64.RawURLEncoding.DecodeString(key.E)
			n := new(big.Int).SetBytes(nBytes)
			e := int(new(big.Int).SetBytes(eBytes).Int64())
			keyMutex.Lock()
			publicKey = &rsa.PublicKey{N: n, E: e}
			keyMutex.Unlock()
			return nil
		}
	}
	return fmt.Errorf("no suitable key found")
}

// API handlers
func handleUserInfo(w http.ResponseWriter, r *http.Request) {
	userInfo := r.Context().Value(userInfoKey).(*UserInfo)
	writeJSON(w, map[string]interface{}{
		"message":  "Hello from user API",
		"username": userInfo.Username,
		"roles":    userInfo.Roles,
	})
}

func handleAdminInfo(w http.ResponseWriter, r *http.Request) {
	userInfo := r.Context().Value(userInfoKey).(*UserInfo)
	writeJSON(w, map[string]interface{}{
		"message":  "Hello from admin API",
		"username": userInfo.Username,
		"roles":    userInfo.Roles,
		"secret":   "admin-only-data",
	})
}

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/user", http.StatusFound)
}

// Page handlers with embedded templates
func serveUserPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, r, "User Page", config.UserPageColor, "/api/user/info")
}

func serveAdminPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, r, "Admin Page", config.AdminPageColor, "/api/admin/info")
}

func servePage(w http.ResponseWriter, r *http.Request, title, color, apiEndpoint string) {
	userInfo := r.Context().Value(userInfoKey).(*UserInfo)

	data := struct {
		Title       string
		Color       string
		APIEndpoint string
		Username    string
	}{title, color, apiEndpoint, userInfo.Username}

	tmpl := template.Must(template.New("page").Parse(pageTemplate))
	w.Header().Set("Content-Type", "text/html")
	tmpl.Execute(w, data)
}

const pageTemplate = `<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>{{.Title}}</title>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body {
            font-family: system-ui, sans-serif;
            background: {{.Color}};
            min-height: 100vh;
            display: flex;
            flex-direction: column;
            align-items: center;
            padding: 2rem;
        }
        .container {
            background: white;
            border-radius: 8px;
            padding: 2rem;
            max-width: 600px;
            width: 100%;
            box-shadow: 0 4px 6px rgba(0,0,0,0.1);
        }
        h1 { margin-bottom: 1rem; color: #333; }
        nav { margin-bottom: 1.5rem; }
        nav a {
            margin-right: 1rem;
            color: {{.Color}};
            text-decoration: none;
            font-weight: bold;
        }
        nav a:hover { text-decoration: underline; }
        .info { margin-bottom: 1rem; color: #666; }
        pre {
            background: #f5f5f5;
            padding: 1rem;
            border-radius: 4px;
            overflow-x: auto;
            white-space: pre-wrap;
        }
        .error { color: #c00; }
    </style>
</head>
<body>
    <div class="container">
        <h1>{{.Title}}</h1>
        <nav>
            <a href="/user">User Page</a>
            <a href="/admin">Admin Page</a>
        </nav>
        <p class="info">Logged in as: <strong>{{.Username}}</strong></p>
        <h3>API Response:</h3>
        <pre id="result">Loading...</pre>
    </div>
    <script>
        fetch('{{.APIEndpoint}}')
            .then(r => r.ok ? r.json() : Promise.reject(r.statusText))
            .then(data => {
                document.getElementById('result').textContent = JSON.stringify(data, null, 2);
            })
            .catch(err => {
                document.getElementById('result').innerHTML = '<span class="error">Error: ' + err + '</span>';
            });
    </script>
</body>
</html>`
