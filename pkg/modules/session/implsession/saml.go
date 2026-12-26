package implsession

import (
	"crypto/rand"
	"html/template"
	"net/http"
	"net/url"
)

const (
	maxSAMLFormBytes = 1 << 20

	// samlResubmittedField stops the resubmit page from being sent twice when the browser has no cookie.
	samlResubmittedField = "signoz_resubmitted"
)

// The form has no action, so it goes to the URL of the page itself, with any base path.
var samlResubmitPage = template.Must(template.New("saml_resubmit").Parse(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>Logging in</title></head>
<body>
<form method="post">
<input type="hidden" name="RelayState" value="{{ .RelayState }}">
<input type="hidden" name="SAMLResponse" value="{{ .SAMLResponse }}">
<input type="hidden" name="{{ .ResubmittedField }}" value="true">
<button type="submit">Continue</button>
</form>
<script nonce="{{ .Nonce }}">document.forms[0].submit();</script>
</body>
</html>
`))

// writeSAMLResubmitPage makes the browser send the same form again. The response of the identity
// provider is a POST from another site, and browsers leave SameSite=Lax cookies out of those. The second
// POST comes from this site and has the cookie. SameSite=None would need HTTPS.
func writeSAMLResubmitPage(rw http.ResponseWriter, form url.Values) {
	nonce := rand.Text()

	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	rw.Header().Set("Cache-Control", "no-store")
	rw.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'; base-uri 'none'; frame-ancestors 'none'")
	rw.WriteHeader(http.StatusOK)

	_ = samlResubmitPage.Execute(rw, map[string]string{
		"RelayState":       form.Get("RelayState"),
		"SAMLResponse":     form.Get("SAMLResponse"),
		"ResubmittedField": samlResubmittedField,
		"Nonce":            nonce,
	})
}
