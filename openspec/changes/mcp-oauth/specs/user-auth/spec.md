## ADDED Requirements

### Requirement: OIDC email linking requires a verified email
The system SHALL link an OIDC identity to an existing account by email only when the ID token asserts `email_verified` as true.

#### Scenario: Unverified email matches an account
- **WHEN** an unlinked identity signs in with an existing account's email and `email_verified` is false or absent
- **THEN** sign-in is refused and the account stays unlinked

#### Scenario: Already linked identity
- **WHEN** a linked identity signs in without `email_verified`
- **THEN** sign-in succeeds, matched on issuer and subject

### Requirement: Password changes revoke OAuth grants
The system SHALL revoke a user's OAuth grants, codes and tokens in the same transaction as a password change or an admin password reset. Logout SHALL NOT revoke them.

#### Scenario: Admin resets a password
- **WHEN** an admin resets a user's password
- **THEN** that user's OAuth access and refresh tokens are rejected

#### Scenario: Logout
- **WHEN** a user signs out of the web app
- **THEN** their connected clients keep working
