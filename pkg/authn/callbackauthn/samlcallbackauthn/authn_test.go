package samlcallbackauthn

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"encoding/xml"
	"math/big"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/beevik/etree"
	"github.com/crewjam/saml"
	dsig "github.com/russellhaering/goxmldsig"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/SigNoz/signoz/pkg/cache"
	"github.com/SigNoz/signoz/pkg/cache/cachetest"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/global"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

const (
	testIDPEntityID = "https://idp.example.com/metadata"
	testLocation    = "https://idp.example.com/sso?tenant=1"
	testDomainName  = "example.com"
	testEntityID    = "signoz.example.com"
	testACSURL      = "https://signoz.example.com/signoz/api/v1/complete/saml"
)

type keyPair struct {
	key         *rsa.PrivateKey
	certificate *x509.Certificate
}

func newKeyPair(t *testing.T, notAfter time.Time) keyPair {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "idp"},
		NotBefore:    time.Now().Add(-48 * time.Hour),
		NotAfter:     notAfter,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, key.Public(), key)
	require.NoError(t, err)

	certificate, err := x509.ParseCertificate(der)
	require.NoError(t, err)

	return keyPair{key: key, certificate: certificate}
}

// fakeIDP answers AuthnRequests with signed responses.
type fakeIDP struct {
	t         *testing.T
	keyPair   keyPair
	requestID string

	signResponse    bool
	unsigned        bool
	signatureMethod string

	// These change the message before it is signed.
	editAssertion func(assertion *saml.Assertion)
	editResponse  func(response *saml.Response)

	// tamper changes the message after it is signed.
	tamper func(response *etree.Element)
}

func (idp *fakeIDP) respond() string {
	idp.t.Helper()

	now := time.Now().UTC()
	assertion := &saml.Assertion{
		ID:           "assertion-1",
		IssueInstant: now,
		Version:      "2.0",
		Issuer:       saml.Issuer{Value: testIDPEntityID},
		Subject: &saml.Subject{
			NameID: &saml.NameID{Format: string(saml.EmailAddressNameIDFormat), Value: "jane@example.com"},
			SubjectConfirmations: []saml.SubjectConfirmation{{
				Method: "urn:oasis:names:tc:SAML:2.0:cm:bearer",
				SubjectConfirmationData: &saml.SubjectConfirmationData{
					InResponseTo: idp.requestID,
					NotOnOrAfter: now.Add(5 * time.Minute),
					Recipient:    testACSURL,
				},
			}},
		},
		Conditions: &saml.Conditions{
			NotBefore:            now,
			NotOnOrAfter:         now.Add(5 * time.Minute),
			AudienceRestrictions: []saml.AudienceRestriction{{Audience: saml.Audience{Value: testEntityID}}},
		},
		AuthnStatements: []saml.AuthnStatement{{
			AuthnInstant: now,
			AuthnContext: saml.AuthnContext{AuthnContextClassRef: &saml.AuthnContextClassRef{Value: "urn:oasis:names:tc:SAML:2.0:ac:classes:Password"}},
		}},
	}
	if idp.editAssertion != nil {
		idp.editAssertion(assertion)
	}

	if !idp.signResponse && !idp.unsigned {
		assertion.Signature = idp.sign(assertion.Element())
	}

	response := &saml.Response{
		ID:           "response-1",
		InResponseTo: idp.requestID,
		IssueInstant: now,
		Version:      "2.0",
		Destination:  testACSURL,
		Issuer:       &saml.Issuer{Value: testIDPEntityID},
		Status:       saml.Status{StatusCode: saml.StatusCode{Value: saml.StatusSuccess}},
		Assertion:    assertion,
	}
	if idp.editResponse != nil {
		idp.editResponse(response)
	}

	if idp.signResponse {
		response.Signature = idp.sign(response.Element())
	}

	root := response.Element()
	if idp.tamper != nil {
		idp.tamper(root)
	}

	document := etree.NewDocument()
	document.SetRoot(root)
	raw, err := document.WriteToBytes()
	require.NoError(idp.t, err)

	return base64.StdEncoding.EncodeToString(raw)
}

func (idp *fakeIDP) sign(element *etree.Element) *etree.Element {
	idp.t.Helper()

	signingContext := dsig.NewDefaultSigningContext(dsig.TLSCertKeyStore(tls.Certificate{
		Certificate: [][]byte{idp.keyPair.certificate.Raw},
		PrivateKey:  idp.keyPair.key,
	}))
	signingContext.Canonicalizer = dsig.MakeC14N10ExclusiveCanonicalizerWithPrefixList("")

	signatureMethod := idp.signatureMethod
	if signatureMethod == "" {
		signatureMethod = dsig.RSASHA256SignatureMethod
	}
	require.NoError(idp.t, signingContext.SetSignatureMethod(signatureMethod))

	signature, err := signingContext.ConstructSignature(element, true)
	require.NoError(idp.t, err)

	return signature
}

type fakeStore struct {
	authtypes.AuthNStore
	domain *authtypes.AuthDomain
}

func (store *fakeStore) GetAuthDomainFromID(_ context.Context, domainID valuer.UUID) (*authtypes.AuthDomain, error) {
	if store.domain.StorableAuthDomain().ID != domainID {
		return nil, errors.New(errors.TypeNotFound, authtypes.ErrCodeAuthDomainNotFound, "not found")
	}

	return store.domain, nil
}

type fixture struct {
	t         *testing.T
	idp       *fakeIDP
	authN     *AuthN
	domain    *authtypes.AuthDomain
	browserID string
	siteURL   *url.URL
}

func newFixture(t *testing.T, editConfig func(config *authtypes.SamlConfig)) *fixture {
	t.Helper()

	idp := &fakeIDP{t: t, keyPair: newKeyPair(t, time.Now().Add(time.Hour))}

	config := authtypes.SamlConfig{
		EntityID:         testIDPEntityID,
		Location:         testLocation,
		Certificate:      base64.StdEncoding.EncodeToString(idp.keyPair.certificate.Raw),
		AttributeMapping: authtypes.AttributeMapping{Email: "email", Name: "name", Groups: "groups", Role: "role"},
	}
	if editConfig != nil {
		editConfig(&config)
	}

	domain, err := authtypes.NewAuthDomainFromPostableAuthDomain(&authtypes.PostableAuthDomain{
		Name:    testDomainName,
		Enabled: true,
		Config:  authtypes.AuthDomainConfig{Kind: authtypes.AuthNProviderSAML, Spec: config},
	}, valuer.GenerateUUID())
	require.NoError(t, err)

	memoryCache, err := cachetest.New(cache.Config{Provider: "memory", Memory: cache.Memory{NumCounters: 1000, MaxCost: 1 << 20}})
	require.NoError(t, err)

	return &fixture{
		t:         t,
		idp:       idp,
		authN:     New(&fakeStore{domain: domain}, memoryCache, factorytest.NewSettings(), global.Config{ExternalURL: &url.URL{Scheme: "https", Host: "signoz.example.com", Path: "/signoz"}}),
		domain:    domain,
		browserID: authtypes.NewBrowserID(),
		siteURL:   &url.URL{Scheme: "https", Host: "signoz.example.com", Path: "/signoz/login"},
	}
}

func (f *fixture) context() context.Context {
	return authtypes.NewContextWithBrowserID(context.Background(), f.browserID)
}

// startLogin returns the query of the login URL, and lets the fake provider see the request.
func (f *fixture) startLogin() (url.Values, saml.AuthnRequest) {
	f.t.Helper()

	loginURL, err := f.authN.LoginURL(f.context(), f.siteURL, f.domain)
	require.NoError(f.t, err)

	parsed, err := url.Parse(loginURL)
	require.NoError(f.t, err)

	deflated, err := base64.StdEncoding.DecodeString(parsed.Query().Get("SAMLRequest"))
	require.NoError(f.t, err)

	var request saml.AuthnRequest
	require.NoError(f.t, xml.NewDecoder(flate.NewReader(bytes.NewReader(deflated))).Decode(&request))
	f.idp.requestID = request.ID

	return parsed.Query(), request
}

func (f *fixture) login() (*authtypes.CallbackIdentity, error) {
	f.t.Helper()

	query, _ := f.startLogin()
	return f.authN.HandleCallback(f.context(), url.Values{"RelayState": {query.Get("RelayState")}, "SAMLResponse": {f.idp.respond()}})
}

func requireError(t *testing.T, err error, message string) {
	t.Helper()

	require.Error(t, err)
	values := errors.AsURLValues(err)
	assert.Contains(t, values.Get("message")+values.Get("errors"), message)
}

func attribute(name string, values ...string) saml.Attribute {
	attribute := saml.Attribute{Name: name}
	for _, value := range values {
		attribute.Values = append(attribute.Values, saml.AttributeValue{Value: value})
	}

	return attribute
}

func TestLoginURL(t *testing.T) {
	f := newFixture(t, nil)
	query, request := f.startLogin()

	assert.Equal(t, "1", query.Get("tenant"))
	assert.Equal(t, testEntityID, request.Issuer.Value)
	assert.Equal(t, testACSURL, request.AssertionConsumerServiceURL)
	assert.Equal(t, saml.HTTPPostBinding, request.ProtocolBinding)
	assert.Equal(t, testLocation, request.Destination)
	assert.Equal(t, string(saml.EmailAddressNameIDFormat), *request.NameIDPolicy.Format)
	assert.LessOrEqual(t, len(query.Get("RelayState")), 80)

	second, secondRequest := f.startLogin()
	assert.NotEqual(t, query.Get("RelayState"), second.Get("RelayState"))
	assert.NotEqual(t, request.ID, secondRequest.ID)
}

func TestLoginURLSignature(t *testing.T) {
	f := newFixture(t, nil)

	loginURL, err := f.authN.LoginURL(f.context(), f.siteURL, f.domain)
	require.NoError(t, err)

	// The signature covers the parameters in the order and encoding of the URL (saml-bindings-2.0-os, 3.4.4.1).
	_, signed, _ := strings.Cut(loginURL, "&")
	signed, encodedSignature, found := strings.Cut(signed, "&Signature=")
	require.True(t, found)
	encodedSignature, err = url.QueryUnescape(encodedSignature)
	require.NoError(t, err)
	signature, err := base64.StdEncoding.DecodeString(encodedSignature)
	require.NoError(t, err)

	info := f.authN.ProviderInfo(context.Background(), f.domain)
	require.NotNil(t, info.SigningCertificate)
	assert.Nil(t, info.RelayStatePath)
	block, _ := pem.Decode([]byte(*info.SigningCertificate))
	require.NotNil(t, block)
	certificate, err := x509.ParseCertificate(block.Bytes)
	require.NoError(t, err)

	digest := sha256.Sum256([]byte(signed))
	require.NoError(t, rsa.VerifyPKCS1v15(certificate.PublicKey.(*rsa.PublicKey), crypto.SHA256, digest[:], signature))
}

func TestLoginURLWithoutSignature(t *testing.T) {
	f := newFixture(t, func(config *authtypes.SamlConfig) { config.InsecureSkipAuthNRequestsSigned = true })
	query, _ := f.startLogin()

	assert.False(t, query.Has("Signature"))
	assert.Nil(t, f.authN.ProviderInfo(context.Background(), f.domain).SigningCertificate)
}

func TestLoginURLRejected(t *testing.T) {
	testCases := []struct {
		name       string
		editConfig func(config *authtypes.SamlConfig)
		edit       func(f *fixture)
		message    string
	}{
		{
			// Assertions for another service of the same provider would be accepted otherwise.
			name:    "OtherSite",
			edit:    func(f *fixture) { f.siteURL = &url.URL{Scheme: "https", Host: "other-service.example.com"} },
			message: "not the configured address",
		},
		{
			name: "NoConfiguredSite",
			edit: func(f *fixture) {
				f.authN.globalConfig = global.Config{ExternalURL: &url.URL{Host: "<unset>"}}
			},
			message: "not the configured address",
		},
		{
			name:    "NoBrowserID",
			edit:    func(f *fixture) { f.browserID = "" },
			message: "not started in this browser",
		},
		{
			name:       "LocationIsScript",
			editConfig: func(config *authtypes.SamlConfig) { config.Location = "javascript:alert(1)" },
			message:    "not a valid http or https URL",
		},
		{
			name:       "CertificateIsNotBase64",
			editConfig: func(config *authtypes.SamlConfig) { config.Certificate = "saml-cert" },
			message:    "neither PEM nor base64",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newFixture(t, testCase.editConfig)
			if testCase.edit != nil {
				testCase.edit(f)
			}

			_, err := f.authN.LoginURL(f.context(), f.siteURL, f.domain)
			requireError(t, err, testCase.message)
		})
	}
}

func TestHandleCallback(t *testing.T) {
	testCases := []struct {
		name       string
		editConfig func(config *authtypes.SamlConfig)
		edit       func(idp *fakeIDP)
		email      string
		userName   string
		groups     []string
		role       string
	}{
		{
			name:  "SignedAssertion_EmailFromNameID",
			email: "jane@example.com",
		},
		{
			name:  "SignedResponse",
			edit:  func(idp *fakeIDP) { idp.signResponse = true },
			email: "jane@example.com",
		},
		{
			name: "PEMCertificate",
			editConfig: func(config *authtypes.SamlConfig) {
				der, _ := base64.StdEncoding.DecodeString(config.Certificate)
				config.Certificate = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
			},
			email: "jane@example.com",
		},
		{
			name: "CustomAttributeMapping",
			editConfig: func(config *authtypes.SamlConfig) {
				config.AttributeMapping = authtypes.AttributeMapping{Email: "urn:mail", Name: "urn:name", Groups: "urn:groups", Role: "urn:role"}
			},
			edit: func(idp *fakeIDP) {
				idp.editAssertion = func(assertion *saml.Assertion) {
					assertion.Subject.NameID = &saml.NameID{Format: string(saml.PersistentNameIDFormat), Value: "f81d4fae"}
					assertion.AttributeStatements = []saml.AttributeStatement{{Attributes: []saml.Attribute{
						attribute("urn:mail", "Joe@Example.com"),
						attribute("urn:name", "Joe Doe"),
						attribute("urn:groups", "admins", "devs"),
						attribute("urn:groups", "ops"),
						attribute("urn:role", "EDITOR"),
					}}}
				}
			},
			email:    "joe@example.com",
			userName: "Joe Doe",
			groups:   []string{"admins", "devs", "ops"},
			role:     "EDITOR",
		},
		{
			name: "FriendlyNameAndSeveralValuesAreIgnored",
			edit: func(idp *fakeIDP) {
				idp.editAssertion = func(assertion *saml.Assertion) {
					friendly := attribute("urn:other", "joe@example.com")
					friendly.FriendlyName = "email"
					assertion.AttributeStatements = []saml.AttributeStatement{{Attributes: []saml.Attribute{friendly, attribute("role", "ADMIN", "VIEWER")}}}
				}
			},
			email: "jane@example.com",
		},
		{
			// A comment does not change the signed bytes. It must not cut the value either.
			name: "CommentAddedAfterSigning",
			edit: func(idp *fakeIDP) {
				idp.tamper = func(response *etree.Element) {
					nameID := response.FindElement("./Assertion/Subject/NameID")
					nameID.SetText("jane@exam")
					nameID.CreateComment("x")
					nameID.CreateText("ple.com")
				}
			},
			email: "jane@example.com",
		},
		{
			name: "OneTimeUse",
			edit: func(idp *fakeIDP) {
				idp.editAssertion = func(assertion *saml.Assertion) { assertion.Conditions.OneTimeUse = &saml.OneTimeUse{} }
			},
			email: "jane@example.com",
		},
		{
			name: "SmallClockSkew",
			edit: func(idp *fakeIDP) {
				idp.editAssertion = func(assertion *saml.Assertion) {
					assertion.Conditions.NotBefore = time.Now().Add(30 * time.Second)
				}
			},
			email: "jane@example.com",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newFixture(t, testCase.editConfig)
			if testCase.edit != nil {
				testCase.edit(f.idp)
			}

			identity, err := f.login()
			require.NoError(t, err)

			assert.Equal(t, testCase.email, identity.Email.StringValue())
			assert.Equal(t, testCase.userName, identity.Name)
			assert.Equal(t, testCase.groups, identity.Groups)
			assert.Equal(t, testCase.role, identity.Role)
			assert.Equal(t, f.domain.StorableAuthDomain().OrgID, identity.OrgID)
			assert.Equal(t, f.domain.StorableAuthDomain().ID, identity.State.DomainID)
			assert.Equal(t, f.siteURL.Host, identity.State.URL.Host)
			assert.Equal(t, f.siteURL.Path, identity.State.URL.Path)
		})
	}
}

func TestHandleCallbackRoleMapping(t *testing.T) {
	roleMapping := &authtypes.RoleMapping{DefaultRole: "signoz-viewer", GroupMappings: map[string]string{"devs": "signoz-editor"}}

	testCases := []struct {
		name      string
		groups    []string
		roleNames []string
	}{
		{name: "MappedGroup", groups: []string{"other", "devs"}, roleNames: []string{"signoz-editor"}},
		{name: "UnmappedGroup", groups: []string{"ops"}, roleNames: []string{"signoz-viewer"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newFixture(t, nil)
			f.idp.editAssertion = func(assertion *saml.Assertion) {
				assertion.AttributeStatements = []saml.AttributeStatement{{Attributes: []saml.Attribute{attribute("groups", testCase.groups...)}}}
			}

			identity, err := f.login()
			require.NoError(t, err)
			assert.Equal(t, testCase.roleNames, roleMapping.NewRolesFromCallbackIdentity(identity, false))
		})
	}
}

func TestHandleCallbackRejected(t *testing.T) {
	editAssertion := func(edit func(assertion *saml.Assertion)) func(idp *fakeIDP) {
		return func(idp *fakeIDP) { idp.editAssertion = edit }
	}
	editResponse := func(edit func(response *saml.Response)) func(idp *fakeIDP) {
		return func(idp *fakeIDP) { idp.editResponse = edit }
	}

	testCases := []struct {
		name    string
		edit    func(idp *fakeIDP)
		message string
	}{
		{
			name:    "WrongKey",
			edit:    func(idp *fakeIDP) { idp.keyPair = newKeyPair(idp.t, time.Now().Add(time.Hour)) },
			message: "signature is not valid",
		},
		{
			name: "WrongKeyWithConfiguredCertificate",
			edit: func(idp *fakeIDP) {
				idp.keyPair.key = newKeyPair(idp.t, time.Now().Add(time.Hour)).key
			},
			message: "signature is not valid",
		},
		{
			name:    "Unsigned",
			edit:    func(idp *fakeIDP) { idp.unsigned = true },
			message: "failed to verify the response",
		},
		{
			name:    "SHA1",
			edit:    func(idp *fakeIDP) { idp.signatureMethod = dsig.RSASHA1SignatureMethod },
			message: "signature is not valid",
		},
		{
			name: "AlteredAssertion",
			edit: func(idp *fakeIDP) {
				idp.tamper = func(response *etree.Element) {
					response.FindElement("./Assertion/Subject/NameID").SetText("admin@example.com")
				}
			},
			message: "signature is not valid",
		},
		{
			name: "AlteredResponse",
			edit: func(idp *fakeIDP) {
				idp.signResponse = true
				idp.tamper = func(response *etree.Element) {
					response.FindElement("./Assertion/Subject/NameID").SetText("admin@example.com")
				}
			},
			message: "signature is not valid",
		},
		{
			name: "Encrypted",
			edit: func(idp *fakeIDP) {
				idp.tamper = func(response *etree.Element) {
					response.RemoveChild(response.FindElement("./Assertion"))
					response.CreateElement("saml:EncryptedAssertion").CreateElement("xenc:EncryptedData").CreateAttr("xmlns:xenc", "http://www.w3.org/2001/04/xmlenc#")
				}
			},
			message: "failed to verify the response",
		},
		{
			name: "Expired",
			edit: editAssertion(func(assertion *saml.Assertion) {
				assertion.Conditions.NotBefore = time.Now().Add(-10 * time.Minute)
				assertion.Conditions.NotOnOrAfter = time.Now().Add(-2 * time.Minute)
			}),
			message: "it has expired",
		},
		{
			name: "SubjectConfirmationExpired",
			edit: editAssertion(func(assertion *saml.Assertion) {
				assertion.Subject.SubjectConfirmations[0].SubjectConfirmationData.NotOnOrAfter = time.Now().Add(-2 * time.Minute)
			}),
			message: "it has expired",
		},
		{
			name: "OldIssueInstant",
			edit: editAssertion(func(assertion *saml.Assertion) {
				assertion.IssueInstant = time.Now().Add(-time.Hour)
			}),
			message: "it has expired",
		},
		{
			name: "NotYetValid",
			edit: editAssertion(func(assertion *saml.Assertion) {
				assertion.Conditions.NotBefore = time.Now().Add(3 * time.Minute)
			}),
			message: "it is not valid yet",
		},
		{
			name: "WrongAudience",
			edit: editAssertion(func(assertion *saml.Assertion) {
				assertion.Conditions.AudienceRestrictions[0].Audience.Value = "other-service.example.com"
			}),
			message: "audience is a different service provider",
		},
		{
			name: "NoAudience",
			edit: editAssertion(func(assertion *saml.Assertion) {
				assertion.Conditions.AudienceRestrictions = nil
			}),
			message: "audience is a different service provider",
		},
		{
			name: "WrongRecipient",
			edit: editAssertion(func(assertion *saml.Assertion) {
				assertion.Subject.SubjectConfirmations[0].SubjectConfirmationData.Recipient = "https://other-service.example.com/acs"
			}),
			message: "destination or recipient",
		},
		{
			name:    "WrongDestination",
			edit:    editResponse(func(response *saml.Response) { response.Destination = "https://other-service.example.com/acs" }),
			message: "destination or recipient",
		},
		{
			name:    "WrongAssertionIssuer",
			edit:    editAssertion(func(assertion *saml.Assertion) { assertion.Issuer.Value = "https://other-idp.example.com" }),
			message: "issuer is not the configured entity ID",
		},
		{
			name:    "WrongResponseIssuer",
			edit:    editResponse(func(response *saml.Response) { response.Issuer.Value = "https://other-idp.example.com" }),
			message: "issuer is not the configured entity ID",
		},
		{
			name: "WrongAssertionInResponseTo",
			edit: editAssertion(func(assertion *saml.Assertion) {
				assertion.Subject.SubjectConfirmations[0].SubjectConfirmationData.InResponseTo = "id-other"
			}),
			message: "does not answer the request",
		},
		{
			name:    "WrongResponseInResponseTo",
			edit:    editResponse(func(response *saml.Response) { response.InResponseTo = "id-other" }),
			message: "does not answer the request",
		},
		{
			name: "NoInResponseTo",
			edit: func(idp *fakeIDP) {
				idp.editAssertion = func(assertion *saml.Assertion) {
					assertion.Subject.SubjectConfirmations[0].SubjectConfirmationData.InResponseTo = ""
				}
				idp.editResponse = func(response *saml.Response) { response.InResponseTo = "" }
			},
			message: "does not answer the request",
		},
		{
			name: "FailureStatus",
			edit: editResponse(func(response *saml.Response) {
				response.Status = saml.Status{StatusCode: saml.StatusCode{Value: saml.StatusResponder, StatusCode: &saml.StatusCode{Value: saml.StatusAuthnFailed}}}
			}),
			message: "identity provider rejected the login",
		},
		{
			name: "CommentInsideEmail",
			edit: func(idp *fakeIDP) {
				idp.editAssertion = func(assertion *saml.Assertion) { assertion.Subject.NameID.Value = "admin@example.com.evil.com" }
				idp.tamper = func(response *etree.Element) {
					nameID := response.FindElement("./Assertion/Subject/NameID")
					nameID.SetText("admin@example.com")
					nameID.CreateComment("")
					nameID.CreateText(".evil.com")
				}
			},
			message: "does not belong to the domain",
		},
		{
			name:    "EmailOfOtherDomain",
			edit:    editAssertion(func(assertion *saml.Assertion) { assertion.Subject.NameID.Value = "jane@other.com" }),
			message: "does not belong to the domain",
		},
		{
			name:    "EmailOfSubdomain",
			edit:    editAssertion(func(assertion *saml.Assertion) { assertion.Subject.NameID.Value = "jane@sub.example.com" }),
			message: "does not belong to the domain",
		},
		{
			name: "NameIDIsNoEmailAddress",
			edit: editAssertion(func(assertion *saml.Assertion) {
				assertion.Subject.NameID = &saml.NameID{Format: string(saml.UnspecifiedNameIDFormat), Value: "admin@example.com"}
			}),
			message: "no NameID with the email",
		},
		{
			name: "SeveralEmails",
			edit: editAssertion(func(assertion *saml.Assertion) {
				assertion.AttributeStatements = []saml.AttributeStatement{{Attributes: []saml.Attribute{attribute("email", "jane@example.com", "admin@example.com")}}}
			}),
			message: "sent no single",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newFixture(t, nil)
			testCase.edit(f.idp)

			_, err := f.login()
			requireError(t, err, testCase.message)
		})
	}
}

// The signature stays valid for the element that it was made for, but the message has a second,
// forged element at the place where a careless service provider looks.
func TestHandleCallbackSignatureWrapping(t *testing.T) {
	forge := func(signed *etree.Element, id string) *etree.Element {
		forged := signed.Copy()
		forged.CreateAttr("ID", id)
		forged.FindElement(".//NameID").SetText("admin@example.com")
		return forged
	}
	withoutSignature := func(element *etree.Element) *etree.Element {
		element.RemoveChild(element.FindElement("./Signature"))
		return element
	}

	testCases := []struct {
		name         string
		signResponse bool
		tamper       func(response *etree.Element)
	}{
		{
			name: "ForgedAssertionBeforeSigned",
			tamper: func(response *etree.Element) {
				signed := response.FindElement("./Assertion")
				response.InsertChildAt(signed.Index(), withoutSignature(forge(signed, "forged")))
			},
		},
		{
			name: "ForgedAssertionAfterSigned",
			tamper: func(response *etree.Element) {
				response.AddChild(withoutSignature(forge(response.FindElement("./Assertion"), "forged")))
			},
		},
		{
			name: "SignedAssertionInExtensions",
			tamper: func(response *etree.Element) {
				signed := response.FindElement("./Assertion")
				forged := forge(signed, "forged")
				response.RemoveChild(signed)
				response.CreateElement("samlp:Extensions").AddChild(signed)
				response.AddChild(forged)
			},
		},
		{
			name: "SignedAssertionInExtensions_SameID",
			tamper: func(response *etree.Element) {
				signed := response.FindElement("./Assertion")
				forged := forge(signed, "assertion-1")
				response.RemoveChild(signed)
				response.CreateElement("samlp:Extensions").AddChild(signed)
				response.AddChild(forged)
			},
		},
		{
			name: "SignedAssertionInSignatureObject",
			tamper: func(response *etree.Element) {
				signed := response.FindElement("./Assertion")
				forged := forge(signed, "forged")
				response.RemoveChild(signed)
				forged.FindElement("./Signature").CreateElement("ds:Object").AddChild(withoutSignature(signed))
				response.AddChild(forged)
			},
		},
		{
			name: "SignedAssertionInsideForged",
			tamper: func(response *etree.Element) {
				signed := response.FindElement("./Assertion")
				forged := withoutSignature(forge(signed, "forged"))
				response.RemoveChild(signed)
				forged.CreateElement("saml:Advice").AddChild(signed)
				response.AddChild(forged)
			},
		},
		{
			name:         "SignedResponseInSignatureObject",
			signResponse: true,
			tamper: func(response *etree.Element) {
				signed := response.Copy()
				response.CreateAttr("ID", "forged")
				response.FindElement(".//NameID").SetText("admin@example.com")
				response.FindElement("./Signature").CreateElement("ds:Object").AddChild(withoutSignature(signed))
			},
		},
		{
			name:         "SignedResponseInExtensions",
			signResponse: true,
			tamper: func(response *etree.Element) {
				signed := response.Copy()
				withoutSignature(response).CreateAttr("ID", "forged")
				response.FindElement(".//NameID").SetText("admin@example.com")
				response.CreateElement("samlp:Extensions").AddChild(signed)
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newFixture(t, nil)
			f.idp.signResponse = testCase.signResponse
			f.idp.tamper = testCase.tamper

			_, err := f.login()
			requireError(t, err, "failed to verify the response")
		})
	}
}

func TestHandleCallbackExpiredCertificate(t *testing.T) {
	expired := newKeyPair(t, time.Now().Add(-time.Hour))
	f := newFixture(t, func(config *authtypes.SamlConfig) {
		config.Certificate = base64.StdEncoding.EncodeToString(expired.certificate.Raw)
	})
	f.idp.keyPair = expired

	_, err := f.login()
	requireError(t, err, "certificate of the identity provider has expired")
}

func TestHandleCallbackMalformed(t *testing.T) {
	encode := func(response string) string { return base64.StdEncoding.EncodeToString([]byte(response)) }

	testCases := []struct {
		name     string
		response string
		message  string
	}{
		{name: "Empty", response: "", message: "no valid SAMLResponse"},
		{name: "NotBase64", response: "%%%", message: "no valid SAMLResponse"},
		{name: "NotXML", response: encode("<a"), message: "not well-formed XML"},
		{name: "OtherXML", response: encode("<a/>"), message: "failed to verify the response"},
		{
			name:     "DTD",
			response: encode(`<!DOCTYPE r [<!ENTITY a "aaaa"><!ENTITY b "&a;&a;">]><r>x</r>`),
			message:  "document type declaration",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newFixture(t, nil)
			query, _ := f.startLogin()

			_, err := f.authN.HandleCallback(f.context(), url.Values{"RelayState": {query.Get("RelayState")}, "SAMLResponse": {testCase.response}})
			requireError(t, err, testCase.message)
		})
	}
}

func TestHandleCallbackLoginAttempt(t *testing.T) {
	t.Run("Replay", func(t *testing.T) {
		f := newFixture(t, nil)
		query, _ := f.startLogin()
		form := url.Values{"RelayState": {query.Get("RelayState")}, "SAMLResponse": {f.idp.respond()}}

		_, err := f.authN.HandleCallback(f.context(), form)
		require.NoError(t, err)

		_, err = f.authN.HandleCallback(f.context(), form)
		requireError(t, err, "expired or was already used")

		// The assertion does not fit a new login either.
		query, _ = f.startLogin()
		form.Set("RelayState", query.Get("RelayState"))
		_, err = f.authN.HandleCallback(f.context(), form)
		requireError(t, err, "does not answer the request")
	})

	t.Run("OtherBrowser", func(t *testing.T) {
		f := newFixture(t, nil)
		query, _ := f.startLogin()
		f.browserID = authtypes.NewBrowserID()

		_, err := f.authN.HandleCallback(f.context(), url.Values{"RelayState": {query.Get("RelayState")}, "SAMLResponse": {f.idp.respond()}})
		requireError(t, err, "not started in this browser")
	})

	t.Run("StartedAtIdentityProvider", func(t *testing.T) {
		f := newFixture(t, nil)

		for _, relayState := range []string{"", "https://signoz.example.com/login", authtypes.NewState(f.siteURL, f.domain.StorableAuthDomain().ID).URL.String()} {
			_, err := f.authN.HandleCallback(f.context(), url.Values{"RelayState": {relayState}, "SAMLResponse": {f.idp.respond()}})
			requireError(t, err, "expired or was already used")
		}
	})

	t.Run("DisabledDomain", func(t *testing.T) {
		f := newFixture(t, nil)
		query, _ := f.startLogin()
		require.NoError(t, f.domain.Update(&authtypes.UpdatableAuthDomain{Enabled: false, Config: f.domain.Config()}))

		_, err := f.authN.HandleCallback(f.context(), url.Values{"RelayState": {query.Get("RelayState")}, "SAMLResponse": {f.idp.respond()}})
		requireError(t, err, "disabled for this domain")
	})
}
