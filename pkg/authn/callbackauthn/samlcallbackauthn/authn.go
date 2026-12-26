// Package samlcallbackauthn logs users in with any SAML 2.0 identity provider. SigNoz
// is the service provider of the web browser SSO profile: the request is sent with the
// HTTP-Redirect binding, the response arrives with the HTTP-POST binding.
//
// # What makes a response acceptable
//
// The SAML library verifies the signature and returns the assertion from the bytes that
// the signature covers. It also checks the status, issuer, audience, recipient,
// destination, times and InResponseTo. On top of that:
//
//   - A response is tied to one login by callbackauthn.LoginAttempts. The ID of the
//     request is the nonce of the login attempt, and the assertion must be an answer to
//     that ID. The attempt can be consumed once, so an assertion works once.
//   - Logins that start at the identity provider are refused. They answer no request, so
//     nothing would tie the assertion to a login or to a browser.
//   - The audience and the recipient follow from the address of the site, which the client
//     sends. It must be a configured origin. Otherwise the operator of another service of
//     the same identity provider could start a login for the address of that service, and
//     use the assertions that its visitors bring.
package samlcallbackauthn

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/xml"
	"io"
	"log/slog"
	"net/url"
	"path"
	"time"

	"github.com/crewjam/saml"
	dsig "github.com/russellhaering/goxmldsig"

	"github.com/SigNoz/signoz/pkg/authn"
	"github.com/SigNoz/signoz/pkg/authn/callbackauthn"
	"github.com/SigNoz/signoz/pkg/cache"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/global"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

const (
	redirectPath string = "/api/v1/complete/saml"

	maxClockSkew = time.Minute
)

// rejectionReasons are shown to the user. The first match is used, the log has the details.
var rejectionReasons = []struct {
	err    error
	reason string
}{
	{err: saml.ErrCertificateNotValidNow, reason: "the certificate of the identity provider has expired or is not valid yet"},
	{err: saml.ErrInvalidSignature, reason: "the signature is not valid or was not made with the configured certificate"},
	{err: saml.ErrIssuerMismatch, reason: "the issuer is not the configured entity ID"},
	{err: saml.ErrAudienceMismatch, reason: "the audience is a different service provider"},
	{err: saml.ErrDestinationMismatch, reason: "the destination or recipient is a different URL"},
	{err: saml.ErrRequestIDMismatch, reason: "it does not answer the request of this login"},
	{err: saml.ErrNotYetValid, reason: "it is not valid yet"},
	{err: saml.ErrExpired, reason: "it has expired"},
}

var _ authn.CallbackAuthN = (*AuthN)(nil)

type AuthN struct {
	store         authtypes.AuthNStore
	loginAttempts *callbackauthn.LoginAttempts
	settings      factory.ScopedProviderSettings
	globalConfig  global.Config
}

// consumedByLoginAttempt lets the library accept assertions with a OneTimeUse condition:
// the login attempt, which every assertion must answer, is already consumed.
type consumedByLoginAttempt struct{}

func New(store authtypes.AuthNStore, cache cache.Cache, providerSettings factory.ProviderSettings, globalConfig global.Config) *AuthN {
	return &AuthN{
		store:         store,
		loginAttempts: callbackauthn.NewLoginAttempts(cache),
		settings:      factory.NewScopedProviderSettings(providerSettings, "github.com/SigNoz/signoz/pkg/authn/callbackauthn/samlcallbackauthn"),
		globalConfig:  globalConfig,
	}
}

func (a *AuthN) LoginURL(ctx context.Context, siteURL *url.URL, authDomain *authtypes.AuthDomain) (string, error) {
	samlConfig, err := authDomain.Config().SamlConfig()
	if err != nil {
		return "", err
	}

	if !a.globalConfig.IsOriginConfigured(siteURL) {
		return "", errors.Newf(errors.TypeInvalidInput, global.ErrCodeOriginNotAllowed, "saml: %q is not the configured address of SigNoz, set global.external_url", siteURL.Scheme+"://"+siteURL.Host)
	}

	serviceProvider, err := a.newServiceProvider(siteURL, samlConfig)
	if err != nil {
		return "", err
	}

	if !samlConfig.InsecureSkipAuthNRequestsSigned {
		if err := addSigningKey(serviceProvider, authDomain.SAMLSigningKey()); err != nil {
			return "", err
		}
	}

	location, err := url.Parse(samlConfig.Location)
	if err != nil || (location.Scheme != "https" && location.Scheme != "http") || location.Host == "" {
		return "", errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "saml: the SSO URL of the identity provider is not a valid http or https URL")
	}

	request, err := serviceProvider.MakeAuthenticationRequest(location.String(), saml.HTTPRedirectBinding, saml.HTTPPostBinding)
	if err != nil {
		return "", errors.Wrapf(err, errors.TypeInternal, errors.CodeInternal, "saml: failed to create the request")
	}

	state, attempt, err := a.loginAttempts.Start(ctx, authDomain.StorableAuthDomain().ID, siteURL)
	if err != nil {
		return "", err
	}

	request.ID = requestID(attempt)
	loginURL, err := request.Redirect(state, serviceProvider)
	if err != nil {
		return "", errors.Wrapf(err, errors.TypeInternal, errors.CodeInternal, "saml: failed to create the request")
	}

	return loginURL.String(), nil
}

func (a *AuthN) HandleCallback(ctx context.Context, form url.Values) (*authtypes.CallbackIdentity, error) {
	// Nothing else in the form can be trusted before this.
	attempt, err := a.loginAttempts.Consume(ctx, form.Get("RelayState"))
	if err != nil {
		return nil, err
	}

	siteURL, err := url.Parse(attempt.SiteURL)
	if err != nil {
		return nil, errors.Wrapf(err, errors.TypeInternal, authtypes.ErrCodeInvalidState, "saml: invalid site url")
	}

	authDomain, err := a.store.GetAuthDomainFromID(ctx, attempt.DomainID)
	if err != nil {
		return nil, err
	}

	if !authDomain.Enabled() {
		return nil, errors.New(errors.TypeForbidden, errors.CodeForbidden, "saml: single sign-on is disabled for this domain")
	}

	samlConfig, err := authDomain.Config().SamlConfig()
	if err != nil {
		return nil, err
	}

	assertion, err := a.getAssertion(ctx, form.Get("SAMLResponse"), siteURL, attempt, samlConfig)
	if err != nil {
		return nil, err
	}

	attributes := newAttributes(assertion)
	email, err := a.getEmail(ctx, assertion, attributes, samlConfig, authDomain)
	if err != nil {
		return nil, err
	}

	return authtypes.NewCallbackIdentity(
		attributes.getString(samlConfig.AttributeMapping.Name),
		email,
		authDomain.StorableAuthDomain().OrgID,
		authtypes.NewState(siteURL, attempt.DomainID),
		attributes.getStrings(samlConfig.AttributeMapping.Groups),
		attributes.getString(samlConfig.AttributeMapping.Role),
	), nil
}

func (a *AuthN) ProviderInfo(_ context.Context, authDomain *authtypes.AuthDomain) *authtypes.AuthNProviderInfo {
	info := &authtypes.AuthNProviderInfo{
		// Logins that start at the identity provider are refused.
		RelayStatePath: nil,
	}

	if samlConfig, err := authDomain.Config().SamlConfig(); err == nil && !samlConfig.InsecureSkipAuthNRequestsSigned {
		if signingKey := authDomain.SAMLSigningKey(); signingKey != nil {
			if certificate, err := signingKey.CertificatePEM(); err == nil {
				info.SigningCertificate = &certificate
			}
		}
	}

	return info
}

// getAssertion returns the assertion of a response after all checks.
func (a *AuthN) getAssertion(ctx context.Context, encodedResponse string, siteURL *url.URL, attempt *authtypes.LoginAttempt, samlConfig authtypes.SamlConfig) (*saml.Assertion, error) {
	response, err := base64.StdEncoding.DecodeString(encodedResponse)
	if err != nil || len(response) == 0 {
		return nil, errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "saml: the request has no valid SAMLResponse")
	}

	if err := rejectDTD(response); err != nil {
		a.settings.Logger().ErrorContext(ctx, "saml: malformed response", errors.Attr(err))
		return nil, err
	}

	serviceProvider, err := a.newServiceProvider(siteURL, samlConfig)
	if err != nil {
		return nil, err
	}

	assertion, err := serviceProvider.ParseXMLResponse(response, []string{requestID(attempt)}, serviceProvider.AcsURL)
	if err != nil {
		return nil, a.newRejection(ctx, err)
	}

	return assertion, nil
}

// getEmail reads the email attribute. The NameID is only used without that attribute, and
// only if the provider says that it is an email address: in other formats it can be a name
// that the user chose.
func (a *AuthN) getEmail(ctx context.Context, assertion *saml.Assertion, attributes attributes, samlConfig authtypes.SamlConfig, authDomain *authtypes.AuthDomain) (valuer.Email, error) {
	rawEmail := attributes.getString(samlConfig.AttributeMapping.Email)
	if !attributes.has(samlConfig.AttributeMapping.Email) && assertion.Subject.NameID != nil && assertion.Subject.NameID.Format == string(saml.EmailAddressNameIDFormat) {
		rawEmail = assertion.Subject.NameID.Value
	}

	if rawEmail == "" {
		a.settings.Logger().ErrorContext(ctx, "saml: no email in assertion", slog.String("attribute", samlConfig.AttributeMapping.Email))
		return valuer.Email{}, errors.Newf(errors.TypeForbidden, errors.CodeForbidden, "saml: the identity provider sent no single %q attribute and no NameID with the email", samlConfig.AttributeMapping.Email)
	}

	email, err := valuer.NewEmail(rawEmail)
	if err != nil {
		return valuer.Email{}, errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "saml: failed to parse email").WithAdditional(err.Error())
	}

	// The provider is only trusted for the domain it is configured for.
	if !authDomain.HasEmail(email) {
		a.settings.Logger().ErrorContext(ctx, "saml: unexpected email domain", slog.String("expected", authDomain.StorableAuthDomain().Name), slog.String("email", email.StringValue()))
		return valuer.Email{}, errors.Newf(errors.TypeForbidden, errors.CodeForbidden, "saml: the email does not belong to the domain %q", authDomain.StorableAuthDomain().Name)
	}

	return email, nil
}

func (a *AuthN) newServiceProvider(siteURL *url.URL, samlConfig authtypes.SamlConfig) (*saml.ServiceProvider, error) {
	certificate, err := samlConfig.IDPCertificate()
	if err != nil {
		return nil, err
	}

	encodedCertificate := base64.StdEncoding.EncodeToString(certificate.Raw)

	return &saml.ServiceProvider{
		EntityID: siteURL.Host,
		AcsURL: url.URL{
			Scheme: siteURL.Scheme,
			Host:   siteURL.Host,
			Path:   path.Join(a.globalConfig.ExternalPath(), redirectPath),
		},
		IDPMetadata:             &saml.EntityDescriptor{EntityID: samlConfig.EntityID},
		IDPCertificate:          &encodedCertificate,
		AuthnNameIDFormat:       saml.EmailAddressNameIDFormat,
		MaxClockSkew:            maxClockSkew,
		RejectSHA1Signatures:    true,
		RejectUnknownConditions: true,
		ReplayCache:             consumedByLoginAttempt{},
	}, nil
}

func (a *AuthN) newRejection(ctx context.Context, err error) error {
	cause := err

	// The library hides the reason in the message of this error.
	var invalidResponseError *saml.InvalidResponseError
	if errors.As(err, &invalidResponseError) {
		cause = invalidResponseError.PrivateErr
	}

	a.settings.Logger().ErrorContext(ctx, "saml: rejected the response", errors.Attr(cause))

	var badStatusError saml.ErrBadStatus
	if errors.As(cause, &badStatusError) {
		return errors.New(errors.TypeForbidden, errors.CodeForbidden, "saml: the identity provider rejected the login").WithAdditional(badStatusError.Error())
	}

	rejection := errors.New(errors.TypeForbidden, errors.CodeForbidden, "saml: failed to verify the response")
	for _, rejectionReason := range rejectionReasons {
		if errors.Is(cause, rejectionReason.err) {
			return rejection.WithAdditional(rejectionReason.reason)
		}
	}

	return rejection
}

func (consumedByLoginAttempt) Consume(string, time.Time) error {
	return nil
}

func addSigningKey(serviceProvider *saml.ServiceProvider, signingKey *authtypes.SAMLSigningKey) error {
	if signingKey == nil {
		return errors.New(errors.TypeInternal, errors.CodeInternal, "saml: this domain has no key to sign requests, save the domain again to create one")
	}

	privateKey, certificate, err := signingKey.KeyPair()
	if err != nil {
		return err
	}

	serviceProvider.Key = privateKey
	serviceProvider.Certificate = certificate
	serviceProvider.SignatureMethod = dsig.RSASHA256SignatureMethod

	return nil
}

// requestID is an xs:ID, which must not start with a digit.
func requestID(attempt *authtypes.LoginAttempt) string {
	return "id-" + attempt.Nonce
}

// rejectDTD exists because the library accepts a document type declaration, although it
// does not expand entities. SAML messages never have one (saml-bindings-2.0-os, 3.1).
func rejectDTD(response []byte) error {
	decoder := xml.NewDecoder(bytes.NewReader(response))
	for {
		token, err := decoder.RawToken()
		if err == io.EOF {
			return nil
		}

		if err != nil {
			return errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "saml: the response is not well-formed XML")
		}

		if _, ok := token.(xml.Directive); ok {
			return errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "saml: the response has a document type declaration")
		}
	}
}
