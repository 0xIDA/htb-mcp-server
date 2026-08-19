# HackTheBox MCP Server

A Model Context Protocol (MCP) server that provides AI assistants with programmatic access to HackTheBox platform functionality.

## Features

The HTB MCP Server exposes **33 tools** for interacting with the HackTheBox platform:

### Challenge Management

- **`list_challenges`** - Get paginated list of challenges with filtering by category, difficulty
- **`get_challenge_info`** - Get detailed challenge info (description, Docker status, creator, downloads)
- **`start_challenge`** - Initialize a challenge environment
- **`spawn_challenge_container`** - Start a Docker instance for a challenge, returns IP:port
- **`stop_challenge_container`** - Stop a running Docker challenge instance
- **`download_challenge`** - Get signed download URL for challenge files
- **`submit_challenge_flag`** - Submit flags for challenge verification

### Machine Management

- **`list_machines`** - Get active/retired machines with client-side filtering by difficulty and OS
- **`get_machine_info`** - Get detailed machine profile (description, maker, ratings, user/root blood)
- **`start_machine`** - Start a machine and get connection details
- **`reset_machine`** - Reset a running machine instance
- **`stop_machine`** - Stop a running machine
- **`get_machine_ip`** - Retrieve IP address of active machine
- **`submit_user_flag`** - Submit user flags for machines
- **`submit_root_flag`** - Submit root flags for machines

### Sherlock (DFIR) Management

- **`list_sherlocks`** - List Sherlock DFIR challenges with pagination
- **`list_sherlock_categories`** - Get Sherlock category taxonomy
- **`get_sherlock_info`** - Get Sherlock description and related academy modules
- **`get_sherlock_play`** - Get scenario details, creators, download info, and play status
- **`get_sherlock_tasks`** - List tasks/questions for a Sherlock with hints and completion status
- **`get_sherlock_progress`** - Check solve progress (tasks answered, ownership status)
- **`submit_sherlock_flag`** - Submit answers for individual Sherlock tasks
- **`download_sherlock`** - Get signed download URL for Sherlock evidence files
- **`spawn_sherlock_vm`** - Start a VM-based Sherlock instance
- **`get_active_virtual_machine`** - Retrieve the active Sherlock or lab VM

### User Management

- **`get_user_profile`** - Retrieve legacy Labs statistics plus the current XP level, rank, grade, and weekly streak
- **`get_user_progress`** - Get completion status filtered by type (machines, challenges, overview)

### Platform & Connectivity

- **`get_vpn_status`** - Check VPN connection status (server, IP, bandwidth)
- **`get_active_resources`** - See what machines/containers are currently running
- **`list_challenge_categories`** - Get the full category list (Web, Pwn, Crypto, etc.)
- **`get_recommended`** - Get HTB staff-picked recommended machines or challenges

### Search & Utility

- **`search_content`** - Advanced search across challenges/machines/users
- **`get_server_status`** - Health check and server information

## Prerequisites

- Go 1.23 or later
- Valid HackTheBox account with API access
- HTB API token (JWT format)

## Installation

1. **Clone the repository:**

   ```bash
   git clone https://github.com/0xIDA/htb-mcp-server.git
   cd htb-mcp-server
   ```

2. **Build the binary:**

   ```bash
   go build -o htb-mcp-server main.go
   ```

3. **Get your HTB API token:**
   - Go to [HackTheBox Profile Settings](https://app.hackthebox.com/profile/settings)
   - Generate an App Token
   - Copy the JWT token (format: `xxx.yyy.zzz`)

## Configuration

The server is configured via environment variables:

### Required

- `HTB_TOKEN` - Your HackTheBox API token (JWT format)

### Optional

- `HTB_BASE_URL` - Override the HTB API v4 base URL for controlled test environments.
- `HTB_BASE_URL_V5` - Override the HTB API v5 base URL for controlled test environments.
- `HTB_EXPERIENCE_BASE_URL` - Override the HTB Experience API base URL for controlled test environments.
- `REQUEST_TIMEOUT_SECONDS` - Positive HTTP request timeout in seconds (default: `30`).

## Usage

### Standalone Mode

```bash
export HTB_TOKEN="your.jwt.token.here"
./htb-mcp-server
```

### Docker Mode

```bash
docker build -t htb-mcp-server .
docker run -e HTB_TOKEN="your.jwt.token.here" htb-mcp-server
```

### MCP Client Integration

Add to your MCP client configuration (e.g., Claude Desktop):

```json
{
  "mcpServers": {
    "htb": {
      "command": "/path/to/htb-mcp-server",
      "env": {
        "HTB_TOKEN": "your.jwt.token.here"
      }
    }
  }
}
```

## Example Usage

Once connected, you can use the tools through your AI assistant:

```
# List active challenges filtered by category
"Show me easy Web challenges on HackTheBox"

# Start a machine and get its IP
"Start machine ID 123 and get its IP address"

# Full machine workflow
"Search for 'Lame', start it, get the IP, and when I'm done submit my flags"

# Sherlock DFIR workflow
"List the Sherlock challenges, show me the tasks for Sherlock 42, and download the evidence files"

# Spawn a Docker challenge
"Start the Docker instance for challenge 15 and tell me the connection info"

# Check VPN and active resources
"Am I connected to the VPN? What machines do I have running?"

# Submit a flag
"Submit the user flag 'HTB{example_flag}' for machine 123"
```

## API Endpoints

The server implements the MCP protocol over stdio transport. All communication follows the JSON-RPC 2.0 specification.

### Core MCP Methods

- `initialize` - Initialize the MCP session
- `tools/list` - List available tools
- `tools/call` - Execute a specific tool

### HTB API Integration

The server uses the HackTheBox v4 API by default, v5 for endpoints available only there, and the Experience API for current XP progression fields.

- Base URLs: `https://labs.hackthebox.com/api/v4`, `https://labs.hackthebox.com/api/v5`, and `https://labs.hackthebox.com/api/experience/v1`
- Authentication: Bearer token (JWT)
- Error handling: Non-2xx HTB responses are returned to MCP clients as tool errors.

`get_user_profile` retains the legacy Labs fields and adds an `xp` object when the Experience API is available. It includes `level`, `levelTitle`, `rank`, `grade`, total XP, current-level XP progress, and `weeklyStreak`.

## Development

### Project Structure

```
htb-mcp-server/
├── main.go                    # Entry point
├── pkg/
│   ├── config/               # Configuration management
│   ├── htb/                  # HTB API client
│   └── mcp/                  # MCP protocol implementation
├── internal/
│   ├── server/               # MCP server core
│   └── tools/                # Tool implementations and integration tests
└── scripts/                  # Validation helpers
```

### Adding New Tools

1. Create a new tool struct implementing the `Tool` interface:

   ```go
   type MyTool struct {
       client *htb.Client
   }

   func (t *MyTool) Name() string { return "my_tool" }
   func (t *MyTool) Description() string { return "Description" }
   func (t *MyTool) Schema() mcp.ToolSchema { /* schema */ }
   func (t *MyTool) Execute(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResponse, error) {
       // Implementation
   }
   ```

2. Register the tool in `registry.go`:
   ```go
   r.RegisterTool(NewMyTool(r.htbClient))
   ```

### Testing

```bash
# Run unit tests
go test ./...

# Run with coverage
go test -cover ./...

# Run integration tests (requires HTB_TOKEN)
HTB_TOKEN="your.token" go test -tags=integration ./internal/tools/ -v

# Run lifecycle tests (spawns/stops a real machine — use with care)
RUN_LIFECYCLE_TESTS=1 HTB_TOKEN="your.token" go test -tags=integration ./internal/tools/ -v -run Lifecycle

# Run flag submission tests (submits a known-bad flag)
RUN_FLAG_TESTS=1 HTB_TOKEN="your.token" go test -tags=integration ./internal/tools/ -v -run Flag
```

Integration tests are organized by impact:
- **Read-only checks:** profile, search, list, and information endpoints.
- **Lifecycle checks:** machine start/stop and container spawn/stop, gated behind `RUN_LIFECYCLE_TESTS=1`.
- **Flag-route checks:** authenticated submission behavior, gated behind `RUN_FLAG_TESTS=1`.

## Security Considerations

- **Token Security**: Never commit your HTB token to version control
- **Input Validation**: Required IDs and list pagination values are validated before requests are sent.
- **Error Handling**: Non-success HTB responses are surfaced without including the token.
- **Credential Handling**: Pass `HTB_TOKEN` through your MCP client environment; never write it to a repository file.

## Troubleshooting

### Common Issues

1. **"HTB token appears invalid or expired"**

   - Verify your token is correct and not expired
   - Ensure token has proper JWT format (3 parts separated by dots)
   - Check token permissions in HTB profile settings

2. **"Connection refused"**

   - Verify network connectivity to labs.hackthebox.com
   - Check if corporate firewall blocks HTB API access

3. **"Rate limit exceeded"**
   - Reduce request frequency and retry after the period indicated by HackTheBox.

### Health Check

Because the server uses stdio transport, connect it through an MCP client and call `get_server_status` to verify HTB connectivity.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Submit a pull request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- HackTheBox team for providing the API
- Model Context Protocol community for the specification
- Go community for excellent tooling and libraries

## What Changed (fork)

This fork adds significant feature coverage beyond the original 12 tools:

- **+8 Sherlock tools** — full DFIR challenge lifecycle (list, info, tasks, progress, flag submission, downloads)
- **+4 Challenge instance tools** — Docker container spawn/stop, detailed challenge info, file downloads
- **+4 Platform tools** — VPN status, active resource check, challenge categories, recommendations
- **+3 Machine tools** — get_machine_info, reset_machine, stop_machine
- **Bug fixes** — `list_machines`/`list_challenges` now respect filter params (client-side filtering), `get_user_progress` respects the `type` parameter
- **JSON array parsing** — fixed `ParseResponse` to handle endpoints that return top-level arrays
- **Integration test suite** — 20 tests covering all tool categories, tiered by risk level

## Support

- **Issues**: [GitHub Issues](https://github.com/0xIDA/htb-mcp-server/issues)
- **Documentation**: [Wiki](https://github.com/0xIDA/htb-mcp-server/wiki)

---

Built with ❤️ for the cybersecurity community
