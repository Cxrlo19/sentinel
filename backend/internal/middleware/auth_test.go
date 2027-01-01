package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthRoles(t *testing.T) {
	admin, ingest := strings.Repeat("a", 64), strings.Repeat("b", 64)
	handler := Auth(admin, ingest)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	tests := []struct {
		name, method, path, token string
		want                      int
	}{
		{"missing", "GET", "/api/v1/applications", "", 401},
		{"invalid", "GET", "/api/v1/applications", "fake", 401},
		{"admin reads", "GET", "/api/v1/applications", admin, 204},
		{"admin writes", "PATCH", "/api/v1/alerts/1", admin, 204},
		{"ingest writes", "POST", "/api/v1/telemetry", ingest, 204},
		{"ingest cannot read", "GET", "/api/v1/applications", ingest, 403},
		{"ingest cannot resolve", "PATCH", "/api/v1/alerts/1", ingest, 403},
		{"ingest cannot register", "POST", "/api/v1/applications", ingest, 403},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tt.want {
				t.Fatalf("got %d want %d", res.Code, tt.want)
			}
		})
	}
}
func TestValidateTokens(t *testing.T) {
	valid := strings.Repeat("a", 64)
	if ValidateTokens(valid, strings.Repeat("b", 64)) != nil {
		t.Fatal("valid tokens rejected")
	}
	for _, tt := range [][2]string{{"", ""}, {"short", valid}, {valid, valid}, {"REPLACE_WITH_ADMIN_TOKEN_0123456789", valid}} {
		if ValidateTokens(tt[0], tt[1]) == nil {
			t.Errorf("invalid tokens accepted")
		}
	}
}
