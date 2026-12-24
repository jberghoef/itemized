- **OIDC account linking requires a verified email**: signing in through OIDC no longer links to an existing account by email unless your provider asserts `email_verified`. Already linked accounts keep working.
  Upgrade note: authentik sends `email_verified: false` by default. To link accounts that have not signed in through OIDC yet, use an `email` scope mapping that returns `true`.
