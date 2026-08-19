package htb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/0xIDA/htb-mcp-server/pkg/config"
)

func TestRequestReturnsHTBAPIError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"message":"rate limited"}`))
	}))
	defer server.Close()

	client := NewClient(&config.Config{HTBToken: "test", HTBBaseURL: server.URL, RequestTimeout: time.Second})
	_, err := client.Get(context.Background(), "/machines")

	var apiErr *HTBAPIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected HTBAPIError, got %v", err)
	}
	if apiErr.StatusCode != http.StatusTooManyRequests || apiErr.Message != "rate limited" {
		t.Fatalf("unexpected API error: %#v", apiErr)
	}
}

func TestParseResponseRequiresExpectedField(t *testing.T) {
	t.Parallel()

	response := httptest.NewRecorder()
	response.Header().Set("Content-Type", "application/json")
	_, _ = response.Write([]byte(`{"data":[]}`))

	_, err := (&Client{}).ParseResponse(response.Result(), "url")
	if err == nil || err.Error() != `response is missing expected field "url"` {
		t.Fatalf("expected missing-field error, got %v", err)
	}
}
