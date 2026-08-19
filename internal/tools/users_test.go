package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/0xIDA/htb-mcp-server/pkg/config"
	"github.com/0xIDA/htb-mcp-server/pkg/htb"
)

func TestXPRankAndGrade(t *testing.T) {
	tests := []struct {
		level int
		rank  string
		grade string
	}{
		{1, "Beginner", "I"},
		{15, "Beginner", "III"},
		{16, "Apprentice", "I"},
		{61, "Master", "I"},
		{68, "Master", "II"},
		{91, "Grandmaster", "I"},
		{121, "Grandmaster", "I"},
	}

	for _, test := range tests {
		t.Run(test.rank, func(t *testing.T) {
			if got := xpRank(test.level); got != test.rank {
				t.Fatalf("xpRank(%d) = %q, want %q", test.level, got, test.rank)
			}
			if got := xpGrade(test.level); got != test.grade {
				t.Fatalf("xpGrade(%d) = %q, want %q", test.level, got, test.grade)
			}
		})
	}
}

func TestGetUserProfileAddsExperience(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v4/user/info":
			_, _ = w.Write([]byte(`{"info":{"id":7,"account_id":42,"name":"tester"}}`))
		case "/experience/v1/account/42":
			_, _ = w.Write([]byte(`{"level":68,"levelTitle":"Master","totalExperiencePoints":1406,"levelExperiencePoints":1406,"experienceUntilNextLevel":884,"streakData":{"counter":2}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := htb.NewClient(&config.Config{
		HTBToken:             "test",
		HTBBaseURL:           server.URL + "/v4",
		HTBExperienceBaseURL: server.URL + "/experience/v1",
		RequestTimeout:       time.Second,
	})

	response, err := NewGetUserProfile(client).Execute(context.Background(), nil)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	var profile map[string]interface{}
	if err := json.Unmarshal([]byte(response.Content[0].Text), &profile); err != nil {
		t.Fatalf("profile response is not JSON: %v", err)
	}
	xp, ok := profile["xp"].(map[string]interface{})
	if !ok {
		t.Fatalf("xp summary missing from profile: %#v", profile)
	}
	if xp["rank"] != "Master" || xp["grade"] != "II" || xp["weeklyStreak"] != float64(2) {
		t.Fatalf("unexpected XP summary: %#v", xp)
	}
}
