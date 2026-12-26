# Login with OpenID Connect

Users can log in to the community server through any identity provider that supports OpenID Connect, such as Keycloak, Authentik or Microsoft Entra ID. No license is needed. For providers without OpenID Connect, see [Login with SAML 2.0](saml.md).

Login is configured per email domain. A user who enters `jane@example.com` on the login page is sent to the provider that is configured for `example.com`. The provider can only log in users whose email has exactly that domain: `jane@sub.example.com` needs its own entry.

## Setup

1. Find your **redirect URI**. It is the address of SigNoz in the browser, followed by `/api/v1/complete/oidc`:

   ```text
   https://signoz.example.com/api/v1/complete/oidc
   ```

   If SigNoz is served under a path, set `SIGNOZ_GLOBAL_EXTERNAL__URL` and include the path: `https://example.com/signoz/api/v1/complete/oidc`.

2. Register SigNoz at the provider as a confidential web application that uses the authorization code flow, with this redirect URI. See [Keycloak](#keycloak), [Authentik](#authentik) or [Microsoft Entra ID](#microsoft-entra-id).

3. In SigNoz, open **Settings → Single Sign-on**, choose **Add Domain**, then **OIDC Authentication**. Fill in the domain, the issuer URL, the client ID and the client secret.

4. Log in with a user of that domain in a private window. Keep your admin session open until this works.

New users get the Viewer role unless you set up [role mapping](#roles).

The root user can only log in with a password. If single sign-on is misconfigured, open `/login?password=Y` to log in with a password.

## Fields

| Field | API name | Meaning |
|---|---|---|
| Domain | `name` | Email domain of the users. Cannot be changed later. |
| Issuer URL | `issuer` | SigNoz reads `<issuer>/.well-known/openid-configuration`. Must be equal to `issuer` in that document, including a trailing slash. |
| Issuer Alias | `issuerAlias` | Only for providers whose tokens have a different issuer than the discovery URL. SigNoz then discovers at the issuer URL and accepts only tokens issued by the alias. |
| Client ID, Client Secret | `clientId`, `clientSecret` | From the provider. |
| Skip Email Verification | `insecureSkipEmailVerified` | Accept users without `email_verified: true`. Turn it on only if users cannot choose their own email address at the provider. Otherwise somebody can log in as another user of the domain. |
| Get User Info | `getUserInfo` | Also call the userinfo endpoint, for providers that leave claims out of the ID token. A claim in the ID token wins over the same claim in userinfo. |
| Claim mapping | `claimMapping` | Names of the claims for the email, name, groups and role. Defaults: `email`, `name`, `groups`, `role`. Only top-level claims work. |

SigNoz always requests the scopes `openid email profile`. The provider must send the groups with these scopes; other scopes cannot be configured.

### Roles

Set these under **Role Mapping**. The first rule that matches is used:

1. **Use role attribute directly**: the role claim holds the name of a SigNoz role, such as `ADMIN`, `EDITOR` or `VIEWER`. It must be a string, or a list with one string.
2. **Group mappings**: each group in the groups claim that is listed here gives its role. The names must be equal, including a leading `/`. The claim must be a list of strings, or a string with one group.
3. **Default role**, or Viewer if that is empty.

## Keycloak

1. In your realm, open **Clients → Create client**. The type is *OpenID Connect*.
2. Turn **Client authentication** on and keep **Standard flow** on.
3. Set **Valid redirect URIs** to the redirect URI. Do not use a wildcard.
4. Copy the secret from the **Credentials** tab.

| SigNoz field | Value |
|---|---|
| Issuer URL | `https://keycloak.example.com/realms/<realm>` |
| Issuer Alias | Empty |

If SigNoz reaches Keycloak under a different address than the browser, for example inside a cluster, set the internal address as the issuer URL and the public one as the issuer alias. Keycloak then needs a fixed public [hostname](https://www.keycloak.org/server/hostname) as a full URL, and `hostname-backchannel-dynamic=true`. Otherwise it rejects the access token at the userinfo endpoint.

Users need **Email verified** in Keycloak, otherwise SigNoz rejects them.

To send groups, open the client, then **Client scopes → `<client>-dedicated` → Add mapper → By configuration → Group Membership**. Set **Token Claim Name** to `groups`. **Full group path** is on by default and sends `/admins` instead of `admins`: turn it off or use the path in the group mapping. The mapper is described in the [Keycloak reference](https://www.keycloak.org/admin-api/protocol-mappers).

## Authentik

1. Create an application with an **OAuth2/OpenID** provider.
2. Keep the client type **Confidential** and add the redirect URI with *strict* matching.
3. Select a signing key, so that ID tokens are signed with RS256. Without one, Authentik signs with the client secret (HS256), which SigNoz does not accept.

| SigNoz field | Value |
|---|---|
| Issuer URL | `https://authentik.example.com/application/o/<application-slug>/`, with the slash at the end |
| Issuer Alias | Empty. If the issuer mode is *Global*: `https://authentik.example.com/` |

Since version 2025.10, Authentik sends [`email_verified: false`](https://docs.goauthentik.io/releases/2025.10) by default, and SigNoz rejects the login. Choose one:

- Create a scope mapping for `email` that returns the real state, as described in [Verify email addresses](https://docs.goauthentik.io/add-secure-apps/providers/oauth2/verify-email-address/), and use it instead of the default mapping.
- If only administrators can set email addresses, turn on **Skip Email Verification**.

The default `profile` scope sends the [group names](https://docs.goauthentik.io/add-secure-apps/providers/oauth2/) in the `groups` claim.

## Microsoft Entra ID

1. In the [Entra admin center](https://entra.microsoft.com), open **App registrations → New registration**. Choose accounts in **this organizational directory only**.
2. Add the redirect URI with the platform **Web**. The checkboxes for the implicit flow are not needed.
3. Under **Certificates & secrets**, create a client secret and copy its *value*, not its ID.
4. Under **Token configuration**, add the optional claim `email` for ID tokens.

| SigNoz field | Value |
|---|---|
| Issuer URL | `https://login.microsoftonline.com/<tenant-id>/v2.0` |
| Issuer Alias | Empty |
| Skip Email Verification | On, see below |

Use the tenant ID, not `common` or `organizations`: with those, the issuer in the token differs per tenant.

**Email verification.** `email_verified` is not among the [ID token claims](https://learn.microsoft.com/en-us/entra/identity-platform/id-token-claims-reference) or the [optional claims](https://learn.microsoft.com/en-us/entra/identity-platform/optional-claims-reference) of Entra ID, so the check has to be skipped. Microsoft also states that the `email` claim is not guaranteed to be correct. This is only acceptable if the app is limited to people you trust:

- Never use a multi-tenant registration.
- Under **Enterprise applications → your app → Properties**, set **Assignment required** to *Yes*, and assign only your own members and no guests.

If the email address of your users is the same as their user name, you can set the email claim to `preferred_username` instead of adding the optional claim.

**Groups.** Under **Token configuration**, choose **Add groups claim**. Entra ID sends [object IDs by default](https://learn.microsoft.com/en-us/entra/identity-platform/optional-claims#configure-groups-optional-claims), so use the object IDs in the group mapping. Above 200 groups per user the claim is left out, and the user gets the default role. The option *Groups assigned to the application* avoids this.

App roles arrive as a list in the claim `roles`. To use one directly, set the role claim to `roles` and assign one role per user, with the value `ADMIN`, `EDITOR` or `VIEWER`.

## Troubleshooting

After a failed login the browser is back on the login page with the message. The server log has the details, in lines that start with `oidc:`. Tokens and secrets are not logged.

| Message | Cause |
|---|---|
| The login page asks for a password | The domain has no enabled entry, or SigNoz cannot reach the provider. In the second case the log has *failed to discover the identity provider*: check the issuer URL, also for the trailing slash, from the SigNoz server. |
| *the login has expired or was already used* | More than 10 minutes between opening the login page and coming back, or the callback page was reloaded. Start again. With several SigNoz replicas, all must share one Redis cache (`SIGNOZ_CACHE_PROVIDER=redis`). |
| *the login was not started in this browser* | The login URL was opened in another browser, or cookies are blocked, or the login page and the API have different host names. |
| *the identity provider rejected the login* | The provider sent an error, which is shown with it. |
| *failed to get token* | Wrong client secret, or a different redirect URI at the provider. |
| *failed to verify token* | Wrong issuer or client ID, a token signed with HS256, or a wrong clock on one of the servers. The log says which. |
| *no "email" claim* | The provider does not send the email. Check its scopes, the claim mapping, or turn on **Get User Info**. |
| *email is not verified* | The provider did not send `email_verified: true`. With a custom email claim, the claim must also have the same value as the standard `email` claim. |
| *the email does not belong to the domain* | The account at the provider has an email of a different domain than the entry. |
| *failed to get userinfo* | The userinfo endpoint cannot be reached from the server, or it rejects the access token. For Keycloak, see the note about [different addresses](#keycloak). |
| The user has the wrong role | See [Roles](#roles). Roles are set at the first login and do not follow later changes at the provider. |

## Security

The login uses the authorization code flow with PKCE (S256), a nonce, and a random `state` that is stored on the server, works once, and is tied to the browser with a cookie. The ID token must have a valid signature, issuer, audience and expiry. The design is described in [`callbackauthn`](../../pkg/authn/callbackauthn/login_attempts.go) and [`oidccallbackauthn`](../../pkg/authn/callbackauthn/oidccallbackauthn/authn.go).
