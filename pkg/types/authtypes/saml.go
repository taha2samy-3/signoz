package authtypes

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
)

const samlSigningKeyValidity = 10 * 365 * 24 * time.Hour

type SamlConfig struct {
	// The entityID of the SAML identity provider. It can typically be found in the EntityID attribute of the EntityDescriptor element in the SAML metadata of the identity provider. Example: <md:EntityDescriptor xmlns:md="urn:oasis:names:tc:SAML:2.0:metadata" entityID="{entityId}">
	EntityID string `json:"entityId" required:"true"`

	// The SSO endpoint of the SAML identity provider. It can typically be found in the Location attribute of the SingleSignOnService element in the SAML metadata of the identity provider. Example: <md:SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST" Location="{location}"/>
	Location string `json:"location" required:"true"`

	// The certificate of the SAML identity provider. It can typically be found in the X509Certificate element in the SAML metadata of the identity provider. Example: <ds:X509Certificate><ds:X509Certificate>{certificate}</ds:X509Certificate></ds:X509Certificate>
	Certificate string `json:"certificate" required:"true"`

	// Whether to skip signing the SAML requests. It can typically be found in the WantAuthnRequestsSigned attribute of the IDPSSODescriptor element in the SAML metadata of the identity provider. Example: <md:IDPSSODescriptor WantAuthnRequestsSigned="false" protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol">
	// For providers like jumpcloud, this should be set to true.
	// Note: This is the reverse of WantAuthnRequestsSigned. If WantAuthnRequestsSigned is false, then InsecureSkipAuthNRequestsSigned should be true.
	InsecureSkipAuthNRequestsSigned bool `json:"insecureSkipAuthNRequestsSigned"`

	// Mapping of SAML assertion attributes
	AttributeMapping AttributeMapping `json:"attributeMapping"`
}

// SAMLSigningKey signs the requests to the identity provider.
type SAMLSigningKey struct {
	// Base64 of the PKCS #8 key.
	PrivateKey string `json:"privateKey"`

	// Base64 of the self-signed DER certificate.
	Certificate string `json:"certificate"`
}

func (config *SamlConfig) UnmarshalJSON(data []byte) error {
	type Alias SamlConfig

	var temp Alias
	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}

	samlConfig := SamlConfig(temp)
	if err := samlConfig.validate(); err != nil {
		return err
	}

	*config = samlConfig
	return nil
}

// IDPCertificate parses the certificate, which can be PEM or only the base64 that is in the SAML metadata.
func (config *SamlConfig) IDPCertificate() (*x509.Certificate, error) {
	der, err := decodeCertificate(config.Certificate)
	if err != nil {
		return nil, err
	}

	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "the certificate of the identity provider is not a valid X.509 certificate").WithAdditional(err.Error())
	}

	return certificate, nil
}

// CertificatePEM is what the identity provider needs to verify requests.
func (key *SAMLSigningKey) CertificatePEM() (string, error) {
	certificateDER, err := base64.StdEncoding.DecodeString(key.Certificate)
	if err != nil {
		return "", errors.Wrapf(err, errors.TypeInternal, errors.CodeInternal, "failed to decode the saml signing certificate")
	}

	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificateDER})), nil
}

// KeyPair returns the parsed private key and certificate.
func (key *SAMLSigningKey) KeyPair() (*rsa.PrivateKey, *x509.Certificate, error) {
	privateKeyDER, err := base64.StdEncoding.DecodeString(key.PrivateKey)
	if err != nil {
		return nil, nil, errors.Wrapf(err, errors.TypeInternal, errors.CodeInternal, "failed to decode the saml signing key")
	}

	parsed, err := x509.ParsePKCS8PrivateKey(privateKeyDER)
	if err != nil {
		return nil, nil, errors.Wrapf(err, errors.TypeInternal, errors.CodeInternal, "failed to parse the saml signing key")
	}

	privateKey, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, nil, errors.New(errors.TypeInternal, errors.CodeInternal, "the saml signing key is not an RSA key")
	}

	certificateDER, err := base64.StdEncoding.DecodeString(key.Certificate)
	if err != nil {
		return nil, nil, errors.Wrapf(err, errors.TypeInternal, errors.CodeInternal, "failed to decode the saml signing certificate")
	}

	certificate, err := x509.ParseCertificate(certificateDER)
	if err != nil {
		return nil, nil, errors.Wrapf(err, errors.TypeInternal, errors.CodeInternal, "failed to parse the saml signing certificate")
	}

	return privateKey, certificate, nil
}

// validate also assigns the default attribute mapping when none is present.
func (config *SamlConfig) validate() error {
	if config.EntityID == "" {
		return errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "entityId is required")
	}

	if config.Location == "" {
		return errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "location is required")
	}

	if config.Certificate == "" {
		return errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "certificate is required")
	}

	if config.AttributeMapping == (AttributeMapping{}) {
		if err := json.Unmarshal([]byte("{}"), &config.AttributeMapping); err != nil {
			return err
		}
	}

	return nil
}

func newSAMLSigningKey() (*SAMLSigningKey, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, errors.Wrapf(err, errors.TypeInternal, errors.CodeInternal, "failed to generate the saml signing key")
	}

	privateKeyDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return nil, errors.Wrapf(err, errors.TypeInternal, errors.CodeInternal, "failed to encode the saml signing key")
	}

	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(now.UnixNano()),
		Subject:      pkix.Name{CommonName: "SAML request signing"},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(samlSigningKeyValidity),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}

	certificateDER, err := x509.CreateCertificate(rand.Reader, template, template, privateKey.Public(), privateKey)
	if err != nil {
		return nil, errors.Wrapf(err, errors.TypeInternal, errors.CodeInternal, "failed to create the saml signing certificate")
	}

	return &SAMLSigningKey{
		PrivateKey:  base64.StdEncoding.EncodeToString(privateKeyDER),
		Certificate: base64.StdEncoding.EncodeToString(certificateDER),
	}, nil
}

func decodeCertificate(certificate string) ([]byte, error) {
	if block, rest := pem.Decode([]byte(certificate)); block != nil {
		if strings.TrimSpace(string(rest)) != "" {
			return nil, errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "only one certificate of the identity provider can be configured")
		}

		return block.Bytes, nil
	}

	der, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(certificate), ""))
	if err != nil {
		return nil, errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "the certificate of the identity provider is neither PEM nor base64").WithAdditional(err.Error())
	}

	return der, nil
}
