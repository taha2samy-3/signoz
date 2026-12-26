# Login with SAML 2.0

Users can log in to the community server through any identity provider that supports SAML 2.0, such as Keycloak, Microsoft Entra ID, Okta or Authentik. No license is needed. If your provider also supports OpenID Connect, [use that](oidc.md): it is easier to set up.

Login is configured per email domain. A user who enters `jane@example.com` on the login page is sent to the provider that is configured for `example.com`. The provider can only log in users whose email has exactly that domain: `jane@sub.example.com` needs its own entry.

Only Keycloak is tested, version 26.3 in CI. The steps for the other providers come from their documentation.

## Setup

1. Set `SIGNOZ_GLOBAL_EXTERNAL__URL` to the address of SigNoz in the browser, with the path if there is one, and restart SigNoz:

   ```bash
   SIGNOZ_GLOBAL_EXTERNAL__URL=https://signoz.example.com
   ```

   With the [Compose file](install.md) of this fork, set `EXTERNAL_URL` instead.

   SAML works only from this address and from the origins in `SIGNOZ_GLOBAL_ALLOWED__ORIGINS`. Without either, the login page asks for a password.

2. Open SigNoz at that address. Under **Settings → Single Sign-on**, choose **Add Domain**, then **SAML Authentication**. The form shows the values for the provider:

   | Value | Example | Also called |
   |---|---|---|
   | Entity ID | `signoz.example.com`, with the port if the address has one, without `https://` | Audience, Identifier, Client ID |
   | ACS URL | `https://signoz.example.com/api/v1/complete/saml` | Reply URL, Single sign-on URL, Recipient, Destination |

3. Register SigNoz at the provider with these values. See [Keycloak](#keycloak), [Microsoft Entra ID](#microsoft-entra-id), [Okta](#okta) or [Authentik](#authentik).

4. Fill in the domain and the [fields](#fields) from the provider, then save.

5. SigNoz signs its requests. The certificate for this is in the form of the saved domain. Providers that check the signature need it; most do not by default.

6. Log in with a user of that domain in a private window. Keep your admin session open until this works.

New users get the Viewer role unless you set up [role mapping](#roles).

The root user can only log in with a password. If single sign-on is misconfigured, open `/login?password=Y` to log in with a password.

## Fields

| Field | API name | Meaning |
|---|---|---|
| Domain | `name` | Email domain of the users. Cannot be changed later. |
| Identity Provider SSO URL | `location` | Address for the HTTP-Redirect binding, `SingleSignOnService` in the metadata of the provider. |
| Identity Provider Entity ID | `entityId` | `entityID` in the metadata. Must be equal to the issuer of the responses. |
| SAML X.509 Certificate | `certificate` | Certificate the provider signs with, as PEM or as the base64 text from the metadata. One certificate only: replace it when the provider changes its key. An expired certificate is rejected. |
| Skip Signing AuthN Requests | `insecureSkipAuthNRequestsSigned` | Send requests without a signature. Only for providers that reject signed requests. |
| Attribute mapping | `attributeMapping` | Names of the attributes for the email, name, groups and role. Defaults: `email`, `name`, `groups`, `role`. |

SigNoz compares the attribute mapping with the `Name` of an attribute, not with its `FriendlyName`. `Name` is often a long URI.

The email comes from the email attribute, which must have one value. If the response has no such attribute, SigNoz uses the NameID, but only if its format is `urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress`.

SAML has no standard way to say that an email address is verified. Do not send an email address that users can change on their own: they could log in as another user of the domain.

### Roles

Set these under **Role Mapping**. The first rule that matches is used:

1. **Use role attribute directly**: the role attribute holds the name of a SigNoz role, such as `ADMIN`, `EDITOR` or `VIEWER`. It must have one value.
2. **Group mappings**: each value of the groups attribute that is listed here gives its role. The names must be equal, including a leading `/`.
3. **Default role**, or Viewer if that is empty.

## Keycloak

SigNoz needs a host name. With an IP address and a port, such as `192.168.1.5:8080`, Keycloak cannot read the entity ID and stops with *Failed to process response*.

1. In your realm, open **Clients → Create client**. The type is *SAML* and the client ID is the entity ID of SigNoz.
2. Set **Valid redirect URIs** to the ACS URL. Do not use a wildcard.
3. Set **Name ID format** to `email` and turn **Force POST binding** on.
4. Keep **Sign documents** or **Sign assertions** on, with `RSA_SHA256` or stronger. Keep **Encrypt assertions** off.
5. **Client signature required** on the **Keys** tab is on by default. Import the certificate from the SigNoz form there, as *Certificate PEM*, or turn the option off.

| SigNoz field | Value |
|---|---|
| Identity Provider SSO URL | `https://keycloak.example.com/realms/<realm>/protocol/saml` |
| Identity Provider Entity ID | `https://keycloak.example.com/realms/<realm>` |
| SAML X.509 Certificate | **Realm settings → Keys**, the RS256 key, or `X509Certificate` in `https://keycloak.example.com/realms/<realm>/protocol/saml/descriptor` |

To send groups, open the client, then **Client scopes → `<client>-dedicated` → Add mapper → By configuration → Group list**. Set **Group attribute name** to `groups`. **Full group path** is on by default and sends `/admins` instead of `admins`: turn it off or use the path in the group mapping.

To send the name, add a *User Property* mapper with the property `firstName` and the **SAML Attribute Name** `name`.

## Microsoft Entra ID

Not tested.

1. In the [Entra admin center](https://entra.microsoft.com), open **Enterprise applications → New application → Create your own application**, for an application that is not in the gallery.
2. Open **Single sign-on → SAML**. Set the identifier to the entity ID and the reply URL to the ACS URL.
3. Under **Attributes & Claims**, set the NameID to the email address of the user, with the format *Email address*.
4. Under **Properties**, set **Assignment required** to *Yes*, and assign only your own members and no guests.

| SigNoz field | Value |
|---|---|
| Identity Provider SSO URL | *Login URL*, `https://login.microsoftonline.com/<tenant-id>/saml2` |
| Identity Provider Entity ID | *Microsoft Entra Identifier*, `https://sts.windows.net/<tenant-id>/` |
| SAML X.509 Certificate | *Certificate (Base64)* |

For groups, choose **Add a group claim**. Entra ID sends object IDs by default, so use the object IDs in the group mapping. The groups attribute is `http://schemas.microsoft.com/ws/2008/06/identity/claims/groups`.

## Okta

Not tested.

1. In the admin console, open **Applications → Create App Integration → SAML 2.0**.
2. Set **Single sign-on URL** to the ACS URL and **Audience URI** to the entity ID.
3. Set **Name ID format** to *EmailAddress* and **Application username** to *Email*.
4. For groups, add a group attribute statement with the name `groups`.

The SSO URL, the issuer and the certificate are in the setup instructions of the application.

## Authentik

Not tested.

1. Create an application with a **SAML** provider. Set **ACS URL** to the ACS URL, **Audience** to the entity ID, and the service provider binding to *Post*.
2. Select a **signing certificate** and keep **Sign assertions** on. Without it the login is rejected.
3. Set the **NameID property mapping** to the email mapping.

| SigNoz field | Value |
|---|---|
| Identity Provider SSO URL | The *SSO URL (Redirect)* of the provider |
| Identity Provider Entity ID | The *EntityID/Issuer* of the provider |
| SAML X.509 Certificate | The signing certificate |

## Tiles in the portal of the provider

A click on the tile of an application starts a login at the provider. SigNoz refuses these logins, because such a response answers no request: SigNoz cannot tell if the user wanted to log in, or if somebody else sent the response. The column **IDP Initiated SSO URL** always shows N/A.

Let the tile open the login page of SigNoz instead. In Okta, hide the SAML application and add a *Bookmark App*. In Entra ID, set the optional **Sign on URL**. In Keycloak, set the **Home URL** of the client.

## HTTP and HTTPS

SAML works over both. A login is tied to the browser with a cookie that browsers do not send along with a form from another site, such as the response of the provider. SigNoz therefore answers with a page that sends the form again, now from its own site. Without JavaScript, the user has to press **Continue** on this page.

Use HTTPS outside of tests. Over plain HTTP the response can be read on the network, and browsers warn when a provider with HTTPS sends it.

## Not supported

- Encrypted assertions, single logout, the artifact binding, and signatures with SHA-1.
- A metadata document of SigNoz. Copy the values from the form.
- More than one certificate for a provider.

## Troubleshooting

After a failed login the browser is back on the login page with the message. The server log has the details, in lines that start with `saml:`.

| Message | Cause |
|---|---|
| The login page asks for a password | The domain has no enabled entry, or the login page is not open at the address in `SIGNOZ_GLOBAL_EXTERNAL__URL`, or the entry has an invalid certificate or SSO URL. |
| *the login has expired or was already used* | More than 10 minutes between opening the login page and coming back, or the page was reloaded, or the login started at the [provider](#tiles-in-the-portal-of-the-provider). Start again from the login page of SigNoz. With several SigNoz replicas, all must share one Redis cache (`SIGNOZ_CACHE_PROVIDER=redis`). |
| *the login was not started in this browser* | The login URL was opened in another browser, or cookies are blocked. |
| *this domain has no key to sign requests* | The entry was created by a version without SAML. Save it again. |
| *the identity provider rejected the login* | The provider sent an error status. |
| *failed to verify the response* | The message has the reason, for example the wrong certificate, issuer or audience. An expired or not yet valid response points to a wrong clock: SigNoz accepts a difference of one minute. |
| *no single "email" attribute and no NameID with the email* | See [Fields](#fields) for where the email comes from. |
| *the email does not belong to the domain* | The account at the provider has an email of a different domain than the entry. |
| The provider reports an invalid signature or requester | It checks the signature of the request. Give it the certificate from the form. |
| The user has the wrong role | See [Roles](#roles). Roles are set at the first login and do not follow later changes at the provider. |

## Security

SigNoz only uses what the configured certificate has signed. The response must answer the request of this login, and must be meant for this SigNoz. It works once, and only in the browser that started the login. The key for signing requests is stored in the database, like the client secrets of OpenID Connect; to replace it, delete the domain entry and create it again. The design is described in [`samlcallbackauthn`](../../pkg/authn/callbackauthn/samlcallbackauthn/authn.go).
