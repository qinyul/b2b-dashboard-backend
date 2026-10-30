package handler

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/middleware"
)

// setupMockJWKS generates a real ECDSA keypair, spins up a mock JWKS server,
// overrides the environment variable, and returns the private key so we can sign test tokens.
func setupMockJWKS(t *testing.T) (*httptest.Server, *ecdsa.PrivateKey) {
	// 1. Generate a real P-256 ECDSA keypair (Matches Supabase's ES256)
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("Failed to generate ECDSA key: %v", err)
	}

	// 2. Extract and encode the X and Y coordinates of the Public Key for the JWK
	pubKey := privateKey.PublicKey
	x := base64.RawURLEncoding.EncodeToString(pubKey.X.Bytes())
	y := base64.RawURLEncoding.EncodeToString(pubKey.Y.Bytes())

	// 3. Build the JWKS JSON payload
	mockJWKSResponse := map[string]any{
		"keys": []map[string]any{
			{
				"kty": "EC",
				"crv": "P-256",
				"alg": "ES256",
				"use": "sig",
				"kid": "test-key-id",
				"x":   x,
				"y":   y,
			},
		},
	}

	// 4. Spin up the local test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockJWKSResponse)
	}))

	// 5. Override the environment variable so the auth middleware queries this mock server
	os.Setenv("SUPABASE_JWKS_URL", server.URL)

	t.Cleanup(func() {
		server.Close()
	})

	return server, privateKey
}

// generateMockJWT signs a real token using our test Private Key
func generateMockJWT(privateKey *ecdsa.PrivateKey, userID string) string {
	claims := middleware.UserClaims{
		Sub: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	token.Header["kid"] = "test-key-id" // MUST match the kid in the JWKS payload

	signedToken, _ := token.SignedString(privateKey)
	return signedToken
}

// withAuthHeader attaches the Bearer token instead of manually hacking the context
func withAuthHeader(r *http.Request, tokenString string) *http.Request {
	r.Header.Set("Authorization", "Bearer "+tokenString)
	return r
}
