## ADDED Requirements

### Requirement: OAuth is opt-in
The system SHALL serve OAuth endpoints and accept OAuth access tokens only when `MCP_OAUTH_ENABLED` is true, an `https` Base URL is configured, and neither demo mode nor Home Assistant mode is active.

#### Scenario: Disabled by default
- **WHEN** `MCP_OAUTH_ENABLED` is unset
- **THEN** no OAuth route or metadata document is served and `/mcp` authentication is unchanged

#### Scenario: No configured Base URL
- **WHEN** OAuth is enabled without a configured `https` Base URL
- **THEN** the OAuth routes answer 404, `/mcp` rejects OAuth tokens and the system logs the reason

#### Scenario: Base URL saved at runtime
- **WHEN** an admin saves an `https` Base URL while the server runs
- **THEN** OAuth works without a restart

#### Scenario: Base URL changed
- **WHEN** the Base URL changes after clients were authorized
- **THEN** their access and refresh tokens are rejected

### Requirement: Discovery
The system SHALL publish protected resource metadata (RFC 9728) and authorization server metadata (RFC 8414) derived from the configured Base URL.

#### Scenario: Unauthenticated MCP request
- **WHEN** a client calls `/mcp` without credentials
- **THEN** the system returns 401 with a `WWW-Authenticate` header naming the protected resource metadata URL

#### Scenario: Subpath deployment
- **WHEN** the Base URL includes a subpath
- **THEN** both the subpath-relative and the host-root well-known forms resolve

### Requirement: Client registration
The system SHALL accept Client ID Metadata Documents and Dynamic Client Registration from public clients.

#### Scenario: Metadata document client
- **WHEN** an authorization request uses an `https` URL as `client_id`
- **THEN** the system fetches and validates the document and accepts only the redirect URIs listed in it

#### Scenario: Metadata advertises document clients
- **WHEN** a client reads the authorization server metadata
- **THEN** it includes `client_id_metadata_document_supported: true` and lists `none` as a token endpoint authentication method

#### Scenario: Native client without optional metadata
- **WHEN** a client registers only loopback redirect URIs without `application_type` or `token_endpoint_auth_method`
- **THEN** it is registered as a native public client

#### Scenario: Localhost redirect
- **WHEN** a registered or metadata document client uses `http://localhost` with any port
- **THEN** registration and authorization accept it

#### Scenario: Metadata URL points at a private address
- **WHEN** the `client_id` URL resolves to a special-use address
- **THEN** the system refuses to fetch it

#### Scenario: Registration is rate limited
- **WHEN** one address exceeds the registration limit
- **THEN** the system answers 429

### Requirement: Authorization with consent
The system SHALL issue an authorization code only after a signed-in user approves the request, and SHALL require PKCE with `S256`.

#### Scenario: Signed-out user
- **WHEN** an authorization request arrives without a web session
- **THEN** the user signs in through the existing login and returns to the consent screen

#### Scenario: Consent screen content
- **WHEN** the consent screen is shown
- **THEN** it names the client, the redirect host and the signed-in user

#### Scenario: Approval with a token
- **WHEN** an approval is submitted with an API token, an OAuth token or from another origin
- **THEN** the system rejects it

#### Scenario: Unregistered redirect URI
- **WHEN** the redirect URI does not match the client's registration (loopback ports may differ)
- **THEN** the system shows an error and does not redirect

#### Scenario: Too many pending requests
- **WHEN** one address or all addresses together reach the pending authorization limit
- **THEN** the system answers 429 and stores nothing

#### Scenario: Missing PKCE
- **WHEN** a request has no `S256` code challenge
- **THEN** the system rejects it

### Requirement: Token lifecycle
The system SHALL issue access tokens valid for one hour and rotating refresh tokens valid for at most 30 days from consent, bound to the MCP resource and stored only as signatures.

#### Scenario: Refresh
- **WHEN** a client exchanges a valid refresh token
- **THEN** it receives a new pair and the old refresh token stops working

#### Scenario: Reused refresh token
- **WHEN** a rotated refresh token is used again
- **THEN** the system revokes every token of that grant

#### Scenario: Reused authorization code
- **WHEN** an authorization code is exchanged twice
- **THEN** the second exchange fails and the grant is revoked

### Requirement: Revocation
The system SHALL let a user list and revoke their own connected clients, SHALL let an admin list and revoke any user's, and SHALL remove grants when the user is deleted.

#### Scenario: Revoke in Settings
- **WHEN** a user revokes a connected client
- **THEN** its next request is rejected with 401

#### Scenario: Admin revokes another user's client
- **WHEN** an admin revokes a member's connected client
- **THEN** it is rejected with 401 and the account stays

#### Scenario: Member targets another user
- **WHEN** a member tries to list or revoke another user's client
- **THEN** the system rejects it

#### Scenario: Deleted user
- **WHEN** an admin deletes a user
- **THEN** that user's grants and tokens are removed
