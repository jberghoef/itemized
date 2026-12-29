# Draft pull request (not opened)

Upstream's contributing guide says external pull requests are not accepted.
Ask the maintainers before opening this.

Branch: `jberghoef:feat/mcp-server` (one commit on `8d6c84b`)

## Add MCP server with OAuth and harden SSO account linking

- MCP server at `/mcp` exposing inventory tools, using personal API tokens
- Optional OAuth 2.1 with PKCE for MCP clients, off unless `MCP_OAUTH_ENABLED=true`
- OIDC linking by email needs a verified address the member did not choose;
  manual linking and an `OIDC_RECOVERY` lockout override
- Consumed items can't be opened or moved; invalid dates and foreign variants are rejected

**Upgrade notes:** three SQLite migrations (`026_email_self_set`, `027_mcp_oauth`,
`028_legacy_email_self_set`) that share numbers with existing ones and must keep
these names for existing installs; Go 1.27; some members may need to link SSO
manually. Translations for 13 locales are English placeholders.
