package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

func ValidateTokens(admin, ingest string) error {
	if len(admin) < 32 || len(ingest) < 32 || admin == ingest || strings.Contains(strings.ToLower(admin), "replace") || strings.Contains(strings.ToLower(ingest), "replace") {
		return errors.New("set distinct SENTINEL_ADMIN_TOKEN and SENTINEL_INGEST_TOKEN values, at least 32 characters each")
	}
	return nil
}
func Auth(admin, ingest string) func(http.Handler) http.Handler {
	adminHash := sha256.Sum256([]byte(admin))
	ingestHash := sha256.Sum256([]byte(ingest))
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			scheme, token, ok := strings.Cut(header, " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
				deny(w, 401, "Bearer token required")
				return
			}
			h := sha256.Sum256([]byte(token))
			if subtle.ConstantTimeCompare(h[:], adminHash[:]) == 1 {
				next.ServeHTTP(w, r)
				return
			}
			if subtle.ConstantTimeCompare(h[:], ingestHash[:]) == 1 {
				if r.Method == http.MethodPost && r.URL.Path == "/api/v1/telemetry" {
					next.ServeHTTP(w, r)
					return
				}
				deny(w, 403, "Ingestion token cannot access this endpoint")
				return
			}
			deny(w, 401, "Invalid token")
		})
	}
}
func deny(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	if status == 401 {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
func LimitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		next.ServeHTTP(w, r)
	})
}
