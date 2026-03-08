package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lukaszkaleta/vipps"
)

func TestHttpAccessToken_Get(t *testing.T) {
	t.Setenv("CLIENT_ID", "_")
	t.Setenv("CLIENT_SECRET", "_")
	t.Setenv("OCP_APIM_SUBSCRIPTION_KEY", "_")
	t.Setenv("MERCHANT_SERIAL_NUMBER", "_")
	t.Setenv("VIPPS_API_ENDPOINT", "https://apitest.vipps.no")

	expectedToken := vipps.Token{
		AccessToken: "test-access-token",
		TokenType:   "Bearer",
		ExpiresIn:   "3600",
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST request, got %s", r.Method)
		}

		if r.Header.Get("client_id") != "test-client-id" {
			t.Errorf("expected client_id test-client-id, got %s", r.Header.Get("client_id"))
		}

		if r.Header.Get("client_secret") != "test-client-secret" {
			t.Errorf("expected client_secret test-client-secret, got %s", r.Header.Get("client_secret"))
		}

		if r.Header.Get("Ocp-Apim-Subscription-Key") != "test-subscription-key" {
			t.Errorf("expected Ocp-Apim-Subscription-Key test-subscription-key, got %s", r.Header.Get("Ocp-Apim-Subscription-Key"))
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(expectedToken)
	}))
	defer server.Close()

	// We'll update NewAccessToken to accept the URL.
	// For now, let's assume we'll use a constructor or a setter.
	tokenService := NewDefaultAccessToken()
	token, err := tokenService.Get(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if token.AccessToken != expectedToken.AccessToken {
		t.Errorf("expected access token %s, got %s", expectedToken.AccessToken, token.AccessToken)
	}
}
