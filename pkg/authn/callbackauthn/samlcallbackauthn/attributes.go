package samlcallbackauthn

import (
	"strings"

	"github.com/crewjam/saml"
)

// attributes are the values of the attributes of an assertion by Name. The FriendlyName is
// not used, because it does not identify an attribute (saml-core-2.0-os, 2.7.3.1).
type attributes map[string][]string

// newAttributes merges attributes with the same name: some providers send one attribute
// for each group.
func newAttributes(assertion *saml.Assertion) attributes {
	attributes := make(attributes)
	for _, statement := range assertion.AttributeStatements {
		for _, attribute := range statement.Attributes {
			for _, value := range attribute.Values {
				if trimmed := strings.TrimSpace(value.Value); trimmed != "" {
					attributes[attribute.Name] = append(attributes[attribute.Name], trimmed)
				}
			}
		}
	}

	return attributes
}

func (attributes attributes) has(name string) bool {
	return len(attributes[name]) > 0
}

// getString returns the only value of an attribute. Several values are ambiguous and
// treated as missing.
func (attributes attributes) getString(name string) string {
	if values := attributes[name]; len(values) == 1 {
		return values[0]
	}

	return ""
}

func (attributes attributes) getStrings(name string) []string {
	return attributes[name]
}
