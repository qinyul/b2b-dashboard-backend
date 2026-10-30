package middleware

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/response"
)

type contextKey string

const UserContextKey = contextKey("user")

type UserClaims struct {
	Sub   string `json:"sub"`
	Role  string `json:"role"`
	Email string `json:"email"`
	jwt.RegisteredClaims
}

var (
	jwks     keyfunc.Keyfunc
	jwksOnce sync.Once
	jwksErr  error
)

var ()

func getJWKS() keyfunc.Keyfunc {
	jwksOnce.Do(func() {
		jwksURL := os.Getenv("SUPABASE_JWKS_URL")
		var err error
		jwks, err = keyfunc.NewDefault([]string{jwksURL})
		if err != nil {
			panic(fmt.Sprintf("Failed to initialize JWKS: %v", err))
		}
	})
	return jwks
}

func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			response.Error(w, http.StatusUnauthorized, "Missing Authorization header")
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			response.Error(w, http.StatusUnauthorized, "Invalid Authorization header format")
			return
		}

		tokenString := parts[1]

		// Verify signature using the ECDSA (ES256) public key
		token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, getJWKS().Keyfunc)

		if err != nil || !token.Valid {
			response.Error(w, http.StatusUnauthorized, "Invalid or expired token")
			return
		}

		claims, ok := token.Claims.(*UserClaims)
		if !ok {
			response.Error(w, http.StatusUnauthorized, "Invalid token claims structure")
			return
		}

		ctx := context.WithValue(r.Context(), UserContextKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// ResetJWKSForTest allows the testing suite to reset the JWKS singleton
// so it picks up the newly injected mock server URL.
func ResetJWKSForTest() {
	jwksOnce = sync.Once{}
	jwks = nil
	jwksErr = nil
}
