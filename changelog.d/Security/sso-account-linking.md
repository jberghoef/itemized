- **Safer single sign-on linking.** An identity is linked by email only when the provider verifies it and the account owner did not choose it; you can link your own account under Settings.
  Upgrade note: Adds SQLite migrations `026_email_self_set.sql` and `028_legacy_email_self_set.sql`; existing members may need to link manually. `OIDC_RECOVERY=true` turns off forced single sign-on.
