- **MCP server for AI assistants.** Connect assistants to your inventory at `/mcp` with an API token, or with OAuth for clients such as claude.ai, Home Assistant and Claude Code.
  Upgrade note: Adds SQLite migration `027_mcp_oauth.sql`. OAuth is off unless `MCP_OAUTH_ENABLED=true` and an HTTPS Base URL is set; building from source needs Go 1.27.
