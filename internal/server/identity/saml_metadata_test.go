package identity

import (
	"strings"
	"testing"
)

func TestParseSAMLMetadataExtractsEntityIDSSOURLAndCertificate(t *testing.T) {
	parsed, err := ParseSAMLMetadata(sampleSAMLMetadataXML())
	if err != nil {
		t.Fatalf("parse metadata: %v", err)
	}
	if parsed.EntityID != "https://idp.example.com/metadata" {
		t.Fatalf("entity id=%q", parsed.EntityID)
	}
	if parsed.SSOURL != "https://idp.example.com/sso" {
		t.Fatalf("sso url=%q", parsed.SSOURL)
	}
	if parsed.Certificate != "MIIB" {
		t.Fatalf("certificate=%q", parsed.Certificate)
	}
}

func TestSAMLSPMetadataContainsEntityIDAndACS(t *testing.T) {
	metadata, err := BuildSAMLSPMetadata(SAMLConfig{
		SPEntityID:   "https://console.example.com/api/v1/auth/saml/metadata/idp_saml",
		ACSURL:       "https://console.example.com/api/v1/auth/saml/acs/idp_saml",
		NameIDFormat: "urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified",
	})
	if err != nil {
		t.Fatalf("build metadata: %v", err)
	}
	for _, want := range []string{
		`EntityDescriptor`,
		`entityID="https://console.example.com/api/v1/auth/saml/metadata/idp_saml"`,
		`AssertionConsumerService`,
		`Location="https://console.example.com/api/v1/auth/saml/acs/idp_saml"`,
		`NameIDFormat`,
	} {
		if !strings.Contains(metadata, want) {
			t.Fatalf("metadata missing %q: %s", want, metadata)
		}
	}
}
