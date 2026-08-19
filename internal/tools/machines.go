package tools

import (
	"context"
	"fmt"

	"github.com/0xIDA/htb-mcp-server/pkg/htb"
	"github.com/0xIDA/htb-mcp-server/pkg/mcp"
)

// ListMachines tool for listing HTB machines
type ListMachines struct {
	client *htb.Client
}

func NewListMachines(client *htb.Client) *ListMachines {
	return &ListMachines{client: client}
}

func (t *ListMachines) Name() string {
	return "list_machines"
}

func (t *ListMachines) Description() string {
	return "Get a list of HackTheBox machines with optional filtering by status, difficulty, and OS"
}

func (t *ListMachines) Schema() mcp.ToolSchema {
	return mcp.ToolSchema{
		Type: "object",
		Properties: map[string]mcp.Property{
			"status": {
				Type:        "string",
				Description: "Filter by machine status",
				Enum:        []string{"active", "retired"},
				Default:     "active",
			},
			"difficulty": {
				Type:        "string",
				Description: "Filter by difficulty level",
				Enum:        []string{"Easy", "Medium", "Hard", "Insane"},
			},
			"os": {
				Type:        "string",
				Description: "Filter by operating system",
				Enum:        []string{"Linux", "Windows"},
			},
			"page": {
				Type:        "integer",
				Description: "Page number for pagination",
				Default:     1,
			},
			"per_page": {
				Type:        "integer",
				Description: "Number of machines per page",
				Default:     20,
			},
		},
	}
}

func (t *ListMachines) Execute(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResponse, error) {
	// Extract parameters
	status := "active"
	if s, ok := args["status"].(string); ok {
		status = s
	}

	page, err := positiveIntArg(args, "page", 1, 10000)
	if err != nil {
		return nil, err
	}
	perPage, err := positiveIntArg(args, "per_page", 20, 100)
	if err != nil {
		return nil, err
	}

	difficultyFilter := ""
	if d, ok := args["difficulty"].(string); ok {
		difficultyFilter = d
	}

	osFilter := ""
	if o, ok := args["os"].(string); ok {
		osFilter = o
	}

	// Build endpoint URL based on status
	var endpoint string
	if status == "retired" {
		endpoint = fmt.Sprintf("/machine/list/retired/paginated/?page=%d&per_page=%d&sort_by=release-date", page, perPage)
	} else {
		endpoint = fmt.Sprintf("/machine/paginated/?page=%d&per_page=%d", page, perPage)
	}

	// Make API request
	data, err := t.client.GetWithParsing(ctx, endpoint, "data")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch machines: %w", err)
	}

	// Apply client-side filtering if difficulty or os specified
	if (difficultyFilter != "" || osFilter != "") && data != nil {
		if machines, ok := data.([]interface{}); ok {
			var filtered []interface{}
			for _, m := range machines {
				machine, ok := m.(map[string]interface{})
				if !ok {
					continue
				}
				if difficultyFilter != "" {
					if dt, _ := machine["difficultyText"].(string); dt != difficultyFilter {
						continue
					}
				}
				if osFilter != "" {
					if os, _ := machine["os"].(string); os != osFilter {
						continue
					}
				}
				filtered = append(filtered, m)
			}
			data = filtered
		}
	}

	// Create JSON content
	content, err := mcp.CreateJSONContent(data)
	if err != nil {
		return nil, fmt.Errorf("failed to create JSON content: %w", err)
	}

	return &mcp.CallToolResponse{
		Content: []mcp.Content{content},
	}, nil
}

// StartMachine tool for starting a HTB machine
type StartMachine struct {
	client *htb.Client
}

func NewStartMachine(client *htb.Client) *StartMachine {
	return &StartMachine{client: client}
}

func (t *StartMachine) Name() string {
	return "start_machine"
}

func (t *StartMachine) Description() string {
	return "Start a HackTheBox machine by ID and get connection details"
}

func (t *StartMachine) Schema() mcp.ToolSchema {
	return mcp.ToolSchema{
		Type: "object",
		Properties: map[string]mcp.Property{
			"machine_id": {
				Type:        "integer",
				Description: "The ID of the machine to start",
			},
		},
		Required: []string{"machine_id"},
	}
}

func (t *StartMachine) Execute(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResponse, error) {
	machineID, ok := args["machine_id"].(float64)
	if !ok {
		return nil, fmt.Errorf("machine_id is required")
	}

	// Build request payload — body must be {"machine_id": N}
	payload := htb.MachineActionRequest{
		MachineID: int(machineID),
	}

	// Spawn the machine via the correct v4 API endpoint
	data, err := t.client.PostWithParsing(ctx, "/vm/spawn", payload, "")
	if err != nil {
		return nil, fmt.Errorf("failed to start machine: %w", err)
	}

	// Create JSON content
	content, err := mcp.CreateJSONContent(data)
	if err != nil {
		return nil, fmt.Errorf("failed to create JSON content: %w", err)
	}

	return &mcp.CallToolResponse{
		Content: []mcp.Content{content},
	}, nil
}

// GetMachineIP tool for getting machine IP address
type GetMachineIP struct {
	client *htb.Client
}

func NewGetMachineIP(client *htb.Client) *GetMachineIP {
	return &GetMachineIP{client: client}
}

func (t *GetMachineIP) Name() string {
	return "get_machine_ip"
}

func (t *GetMachineIP) Description() string {
	return "Get the IP address of the currently active machine"
}

func (t *GetMachineIP) Schema() mcp.ToolSchema {
	return mcp.ToolSchema{
		Type: "object",
		Properties: map[string]mcp.Property{
			"machine_id": {
				Type:        "integer",
				Description: "Optional machine ID. If not provided, gets the active machine IP",
			},
		},
	}
}

func (t *GetMachineIP) Execute(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResponse, error) {
	// Get active machine information
	data, err := t.client.GetWithParsing(ctx, "/machine/active", "info")
	if err != nil {
		return nil, fmt.Errorf("failed to get active machine: %w", err)
	}

	if data == nil {
		content := mcp.CreateTextContent("No machine is currently active")
		return &mcp.CallToolResponse{
			Content: []mcp.Content{content},
		}, nil
	}

	// Create JSON content
	content, err := mcp.CreateJSONContent(data)
	if err != nil {
		return nil, fmt.Errorf("failed to create JSON content: %w", err)
	}

	return &mcp.CallToolResponse{
		Content: []mcp.Content{content},
	}, nil
}

// ResetMachine tool for resetting a HTB machine
type ResetMachine struct {
	client *htb.Client
}

func NewResetMachine(client *htb.Client) *ResetMachine {
	return &ResetMachine{client: client}
}

func (t *ResetMachine) Name() string {
	return "reset_machine"
}

func (t *ResetMachine) Description() string {
	return "Reset a HackTheBox machine by ID"
}

func (t *ResetMachine) Schema() mcp.ToolSchema {
	return mcp.ToolSchema{
		Type: "object",
		Properties: map[string]mcp.Property{
			"machine_id": {
				Type:        "integer",
				Description: "The ID of the machine to reset",
			},
		},
		Required: []string{"machine_id"},
	}
}

func (t *ResetMachine) Execute(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResponse, error) {
	machineID, ok := args["machine_id"].(float64)
	if !ok {
		return nil, fmt.Errorf("machine_id is required")
	}

	// Build request payload — body must be {"machine_id": N}
	payload := htb.MachineActionRequest{
		MachineID: int(machineID),
	}

	// Reset the machine via the v4 API endpoint
	data, err := t.client.PostWithParsing(ctx, "/vm/reset", payload, "")
	if err != nil {
		return nil, fmt.Errorf("failed to reset machine: %w", err)
	}

	// Create JSON content
	content, err := mcp.CreateJSONContent(data)
	if err != nil {
		return nil, fmt.Errorf("failed to create JSON content: %w", err)
	}

	return &mcp.CallToolResponse{
		Content: []mcp.Content{content},
	}, nil
}

// StopMachine tool for stopping/terminating a HTB machine
type StopMachine struct {
	client *htb.Client
}

func NewStopMachine(client *htb.Client) *StopMachine {
	return &StopMachine{client: client}
}

func (t *StopMachine) Name() string {
	return "stop_machine"
}

func (t *StopMachine) Description() string {
	return "Stop/terminate a running HackTheBox machine by ID"
}

func (t *StopMachine) Schema() mcp.ToolSchema {
	return mcp.ToolSchema{
		Type: "object",
		Properties: map[string]mcp.Property{
			"machine_id": {
				Type:        "integer",
				Description: "The ID of the machine to stop",
			},
		},
		Required: []string{"machine_id"},
	}
}

func (t *StopMachine) Execute(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResponse, error) {
	machineID, ok := args["machine_id"].(float64)
	if !ok {
		return nil, fmt.Errorf("machine_id is required")
	}

	// Build request payload — body must be {"machine_id": N}
	payload := htb.MachineActionRequest{
		MachineID: int(machineID),
	}

	// Terminate the machine via the v4 API endpoint
	data, err := t.client.PostWithParsing(ctx, "/vm/terminate", payload, "")
	if err != nil {
		return nil, fmt.Errorf("failed to stop machine: %w", err)
	}

	// Create JSON content
	content, err := mcp.CreateJSONContent(data)
	if err != nil {
		return nil, fmt.Errorf("failed to create JSON content: %w", err)
	}

	return &mcp.CallToolResponse{
		Content: []mcp.Content{content},
	}, nil
}

// SubmitUserFlag tool for submitting user flags
type SubmitUserFlag struct {
	client *htb.Client
}

func NewSubmitUserFlag(client *htb.Client) *SubmitUserFlag {
	return &SubmitUserFlag{client: client}
}

func (t *SubmitUserFlag) Name() string {
	return "submit_user_flag"
}

func (t *SubmitUserFlag) Description() string {
	return "Submit a user flag for a HackTheBox machine"
}

func (t *SubmitUserFlag) Schema() mcp.ToolSchema {
	return mcp.ToolSchema{
		Type: "object",
		Properties: map[string]mcp.Property{
			"machine_id": {
				Type:        "integer",
				Description: "The ID of the machine",
			},
			"flag": {
				Type:        "string",
				Description: "The user flag to submit",
			},
		},
		Required: []string{"machine_id", "flag"},
	}
}

func (t *SubmitUserFlag) Execute(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResponse, error) {
	machineID, ok := args["machine_id"].(float64)
	if !ok {
		return nil, fmt.Errorf("machine_id is required")
	}

	flag, ok := args["flag"].(string)
	if !ok {
		return nil, fmt.Errorf("flag is required")
	}

	// Build request payload
	payload := htb.FlagSubmissionRequest{
		ID:   int(machineID),
		Flag: flag,
	}

	// Machine own lives on API v5 only (v4 returns route not found).
	data, err := t.client.PostV5WithParsing(ctx, "/machine/own", payload, "message")
	if err != nil {
		return nil, fmt.Errorf("failed to submit user flag: %w", err)
	}

	// Create text content with result
	message := fmt.Sprintf("User flag submission result: %v", data)
	content := mcp.CreateTextContent(message)

	return &mcp.CallToolResponse{
		Content: []mcp.Content{content},
	}, nil
}

// SubmitRootFlag tool for submitting root flags
type SubmitRootFlag struct {
	client *htb.Client
}

func NewSubmitRootFlag(client *htb.Client) *SubmitRootFlag {
	return &SubmitRootFlag{client: client}
}

func (t *SubmitRootFlag) Name() string {
	return "submit_root_flag"
}

func (t *SubmitRootFlag) Description() string {
	return "Submit a root flag for a HackTheBox machine"
}

func (t *SubmitRootFlag) Schema() mcp.ToolSchema {
	return mcp.ToolSchema{
		Type: "object",
		Properties: map[string]mcp.Property{
			"machine_id": {
				Type:        "integer",
				Description: "The ID of the machine",
			},
			"flag": {
				Type:        "string",
				Description: "The root flag to submit",
			},
		},
		Required: []string{"machine_id", "flag"},
	}
}

func (t *SubmitRootFlag) Execute(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResponse, error) {
	machineID, ok := args["machine_id"].(float64)
	if !ok {
		return nil, fmt.Errorf("machine_id is required")
	}

	flag, ok := args["flag"].(string)
	if !ok {
		return nil, fmt.Errorf("flag is required")
	}

	// Build request payload
	payload := htb.FlagSubmissionRequest{
		ID:   int(machineID),
		Flag: flag,
	}

	// Machine own lives on API v5 only (HTB detects user vs root from the flag hash).
	data, err := t.client.PostV5WithParsing(ctx, "/machine/own", payload, "message")
	if err != nil {
		return nil, fmt.Errorf("failed to submit root flag: %w", err)
	}

	// Create text content with result
	message := fmt.Sprintf("Root flag submission result: %v", data)
	content := mcp.CreateTextContent(message)

	return &mcp.CallToolResponse{
		Content: []mcp.Content{content},
	}, nil
}

// GetMachineInfo tool for getting detailed machine profile
type GetMachineInfo struct {
	client *htb.Client
}

func NewGetMachineInfo(client *htb.Client) *GetMachineInfo {
	return &GetMachineInfo{client: client}
}

func (t *GetMachineInfo) Name() string {
	return "get_machine_info"
}

func (t *GetMachineInfo) Description() string {
	return "Get detailed machine profile including description, difficulty, maker, and setup instructions (info_status field)"
}

func (t *GetMachineInfo) Schema() mcp.ToolSchema {
	return mcp.ToolSchema{
		Type: "object",
		Properties: map[string]mcp.Property{
			"machine_id": {
				Type:        "integer",
				Description: "The ID of the machine to get info for",
			},
		},
		Required: []string{"machine_id"},
	}
}

func (t *GetMachineInfo) Execute(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResponse, error) {
	machineID, ok := args["machine_id"].(float64)
	if !ok {
		return nil, fmt.Errorf("machine_id is required")
	}

	endpoint := fmt.Sprintf("/machine/profile/%d", int(machineID))

	data, err := t.client.GetWithParsing(ctx, endpoint, "info")
	if err != nil {
		return nil, fmt.Errorf("failed to get machine info: %w", err)
	}

	content, err := mcp.CreateJSONContent(data)
	if err != nil {
		return nil, fmt.Errorf("failed to create JSON content: %w", err)
	}

	return &mcp.CallToolResponse{
		Content: []mcp.Content{content},
	}, nil
}
