package tools

import (
	"context"
	"fmt"
	"strconv"

	"github.com/0xIDA/htb-mcp-server/pkg/htb"
	"github.com/0xIDA/htb-mcp-server/pkg/mcp"
)

// GetUserProfile tool for getting user profile information
type GetUserProfile struct {
	client *htb.Client
}

func NewGetUserProfile(client *htb.Client) *GetUserProfile {
	return &GetUserProfile{client: client}
}

func (t *GetUserProfile) Name() string {
	return "get_user_profile"
}

func (t *GetUserProfile) Description() string {
	return "Get the authenticated user's profile information including points, rank, and subscription status"
}

func (t *GetUserProfile) Schema() mcp.ToolSchema {
	return mcp.ToolSchema{
		Type:       "object",
		Properties: map[string]mcp.Property{},
	}
}

func (t *GetUserProfile) Execute(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResponse, error) {
	data, err := t.client.GetWithParsing(ctx, "/user/info", "info")
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}

	profile, ok := data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected user profile response")
	}

	if accountID, ok := integerValue(profile["account_id"]); ok {
		experience, err := t.client.GetExperienceWithParsing(ctx, "/account/"+strconv.Itoa(accountID), "")
		if err == nil {
			profile["xp"] = summarizeExperience(experience)
		} else {
			profile["xp_status"] = "unavailable"
		}
	}

	content, err := mcp.CreateJSONContent(profile)
	if err != nil {
		return nil, fmt.Errorf("failed to create JSON content: %w", err)
	}

	return &mcp.CallToolResponse{
		Content: []mcp.Content{content},
	}, nil
}

func integerValue(value interface{}) (int, bool) {
	switch value := value.(type) {
	case float64:
		if value != float64(int(value)) {
			return 0, false
		}
		return int(value), true
	case int:
		return value, true
	default:
		return 0, false
	}
}

func summarizeExperience(value interface{}) map[string]interface{} {
	experience, ok := value.(map[string]interface{})
	if !ok {
		return map[string]interface{}{"status": "unavailable"}
	}

	summary := make(map[string]interface{})
	for _, key := range []string{"level", "levelTitle", "totalExperiencePoints", "levelExperiencePoints", "experienceUntilNextLevel"} {
		if field, exists := experience[key]; exists {
			summary[key] = field
		}
	}
	if streakData, ok := experience["streakData"].(map[string]interface{}); ok {
		if streak, exists := streakData["counter"]; exists {
			summary["weeklyStreak"] = streak
		}
	}
	if level, ok := integerValue(experience["level"]); ok && level > 0 {
		summary["rank"] = xpRank(level)
		summary["grade"] = xpGrade(level)
	}

	return summary
}

func xpRank(level int) string {
	ranks := []string{"Beginner", "Apprentice", "Skilled", "Professional", "Master", "Prodigy", "Grandmaster"}
	index := (level - 1) / 15
	if index >= len(ranks) {
		return ranks[len(ranks)-1]
	}
	return ranks[index]
}

func xpGrade(level int) string {
	grades := []string{"I", "II", "III"}
	return grades[((level-1)%15)/5]
}

// GetUserProgress tool for getting user progress and statistics
type GetUserProgress struct {
	client *htb.Client
}

func NewGetUserProgress(client *htb.Client) *GetUserProgress {
	return &GetUserProgress{client: client}
}

func (t *GetUserProgress) Name() string {
	return "get_user_progress"
}

func (t *GetUserProgress) Description() string {
	return "Get user progress including completed challenges, machines, and achievements"
}

func (t *GetUserProgress) Schema() mcp.ToolSchema {
	return mcp.ToolSchema{
		Type: "object",
		Properties: map[string]mcp.Property{
			"type": {
				Type:        "string",
				Description: "Type of progress to retrieve",
				Enum:        []string{"overview", "machines", "challenges"},
				Default:     "overview",
			},
			"limit": {
				Type:        "integer",
				Description: "Limit the number of results",
				Default:     50,
			},
		},
	}
}

func (t *GetUserProgress) Execute(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResponse, error) {
	progressType := "overview"
	if pt, ok := args["type"].(string); ok {
		progressType = pt
	}

	// Fetch full user info — the HTB API doesn't have separate progress endpoints,
	// but /user/info contains all the relevant fields. We filter client-side.
	data, err := t.client.GetWithParsing(ctx, "/user/info", "info")
	if err != nil {
		return nil, fmt.Errorf("failed to get user progress: %w", err)
	}

	// Filter response based on requested type
	if dataMap, ok := data.(map[string]interface{}); ok && progressType != "overview" {
		filtered := make(map[string]interface{})
		switch progressType {
		case "machines":
			for _, key := range []string{"id", "name", "user_owns", "system_owns", "user_bloods", "system_bloods", "rank", "rank_id", "ranking", "points"} {
				if v, exists := dataMap[key]; exists {
					filtered[key] = v
				}
			}
		case "challenges":
			for _, key := range []string{"id", "name", "challenge_owns", "challenge_owns_count", "rank", "rank_id", "ranking", "points"} {
				if v, exists := dataMap[key]; exists {
					filtered[key] = v
				}
			}
		}
		data = filtered
	}

	content, err := mcp.CreateJSONContent(data)
	if err != nil {
		return nil, fmt.Errorf("failed to create JSON content: %w", err)
	}

	return &mcp.CallToolResponse{
		Content: []mcp.Content{content},
	}, nil
}
