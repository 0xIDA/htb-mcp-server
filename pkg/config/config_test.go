package config

import (
	"testing"
	"time"
)

const testToken = "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJpc3MiOiJodGIiLCJpYXQiOjE2NzA0MjE2MDAsImV4cCI6MTY3MDQyNTIwMCwidXNlcl9pZCI6MTIzNDV9.abc123def456"

func TestLoad(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		t.Setenv("HTB_TOKEN", testToken)
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if cfg.HTBBaseURL != "https://labs.hackthebox.com/api/v4" || cfg.HTBBaseURLV5 != "https://labs.hackthebox.com/api/v5" || cfg.HTBExperienceBaseURL != "https://labs.hackthebox.com/api/experience/v1" {
			t.Fatalf("unexpected default API URLs: %#v", cfg)
		}
		if cfg.RequestTimeout != 30*time.Second {
			t.Fatalf("timeout = %v, want 30s", cfg.RequestTimeout)
		}
	})

	t.Run("overrides", func(t *testing.T) {
		t.Setenv("HTB_TOKEN", testToken)
		t.Setenv("HTB_BASE_URL", "https://example.test/v4")
		t.Setenv("HTB_BASE_URL_V5", "https://example.test/v5")
		t.Setenv("HTB_EXPERIENCE_BASE_URL", "https://example.test/experience/v1")
		t.Setenv("REQUEST_TIMEOUT_SECONDS", "60")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if cfg.HTBBaseURL != "https://example.test/v4" || cfg.HTBBaseURLV5 != "https://example.test/v5" || cfg.HTBExperienceBaseURL != "https://example.test/experience/v1" || cfg.RequestTimeout != time.Minute {
			t.Fatalf("unexpected overrides: %#v", cfg)
		}
	})

	for _, timeout := range []string{"0", "-1", "invalid"} {
		t.Run("invalid timeout "+timeout, func(t *testing.T) {
			t.Setenv("HTB_TOKEN", testToken)
			t.Setenv("REQUEST_TIMEOUT_SECONDS", timeout)
			if _, err := Load(); err == nil {
				t.Fatal("Load() succeeded with invalid timeout")
			}
		})
	}

	t.Run("missing token", func(t *testing.T) {
		t.Setenv("HTB_TOKEN", "")
		if _, err := Load(); err == nil {
			t.Fatal("Load() succeeded without HTB_TOKEN")
		}
	})
}

func TestValidateHTBToken(t *testing.T) {
	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{"valid JWT token", testToken, false},
		{"empty token", "", true},
		{"no dots", "invalidtoken", true},
		{"one dot", "header.payload", true},
		{"too many dots", "header.payload.signature.extra", true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := validateHTBToken(test.token); (err != nil) != test.wantErr {
				t.Fatalf("validateHTBToken() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

func TestGetHTBAPIURL(t *testing.T) {
	cfg := &Config{HTBBaseURL: "https://labs.hackthebox.com/api/v4"}
	if got := cfg.GetHTBAPIURL("/user/info"); got != "https://labs.hackthebox.com/api/v4/user/info" {
		t.Fatalf("GetHTBAPIURL() = %s", got)
	}
}
