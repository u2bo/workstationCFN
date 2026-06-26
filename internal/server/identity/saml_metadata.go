package identity

import (
	"encoding/xml"
	"fmt"
	"strings"
)

const (
	samlHTTPRedirectBinding = "urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect"
	samlHTTPPostBinding     = "urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST"
)

type ParsedSAMLMetadata struct {
	EntityID    string
	SSOURL      string
	Certificate string
}

type samlEntityDescriptorXML struct {
	XMLName  xml.Name                  `xml:"EntityDescriptor"`
	EntityID string                    `xml:"entityID,attr"`
	IDPSSO   []samlIDPSSODescriptorXML `xml:"IDPSSODescriptor"`
}

type samlIDPSSODescriptorXML struct {
	Keys []samlKeyDescriptorXML `xml:"KeyDescriptor"`
	SSO  []samlEndpointXML      `xml:"SingleSignOnService"`
}

type samlKeyDescriptorXML struct {
	Use  string      `xml:"use,attr"`
	Cert samlCertXML `xml:"KeyInfo>X509Data>X509Certificate"`
}

type samlCertXML struct {
	Value string `xml:",chardata"`
}

type samlEndpointXML struct {
	Binding  string `xml:"Binding,attr"`
	Location string `xml:"Location,attr"`
}

func ParseSAMLMetadata(rawXML string) (ParsedSAMLMetadata, error) {
	rawXML = strings.TrimSpace(rawXML)
	if rawXML == "" {
		return ParsedSAMLMetadata{}, ValidationError{Field: "saml_metadata", Reason: "is required"}
	}
	var entity samlEntityDescriptorXML
	if err := xml.Unmarshal([]byte(rawXML), &entity); err != nil {
		return ParsedSAMLMetadata{}, fmt.Errorf("%w: parse saml metadata", ErrValidation)
	}
	parsed := ParsedSAMLMetadata{EntityID: strings.TrimSpace(entity.EntityID)}
	for _, descriptor := range entity.IDPSSO {
		for _, endpoint := range descriptor.SSO {
			if endpoint.Binding == samlHTTPRedirectBinding {
				parsed.SSOURL = strings.TrimSpace(endpoint.Location)
				break
			}
		}
		if parsed.SSOURL == "" && len(descriptor.SSO) > 0 {
			parsed.SSOURL = strings.TrimSpace(descriptor.SSO[0].Location)
		}
		for _, key := range descriptor.Keys {
			if key.Use != "" && key.Use != "signing" {
				continue
			}
			parsed.Certificate = strings.Join(strings.Fields(key.Cert.Value), "")
			if parsed.Certificate != "" {
				break
			}
		}
	}
	if parsed.EntityID == "" {
		return ParsedSAMLMetadata{}, ValidationError{Field: "idp_entity_id", Reason: "is required"}
	}
	if parsed.SSOURL == "" {
		return ParsedSAMLMetadata{}, ValidationError{Field: "idp_sso_url", Reason: "is required"}
	}
	if parsed.Certificate == "" {
		return ParsedSAMLMetadata{}, ValidationError{Field: "idp_certificate", Reason: "is required"}
	}
	return parsed, nil
}

func samlACSURL(publicBaseURL, providerID string) string {
	return strings.TrimRight(defaultString(publicBaseURL, "http://localhost:63382"), "/") + "/api/v1/auth/saml/acs/" + strings.TrimSpace(providerID)
}

func samlMetadataURL(publicBaseURL, providerID string) string {
	return strings.TrimRight(defaultString(publicBaseURL, "http://localhost:63382"), "/") + "/api/v1/auth/saml/metadata/" + strings.TrimSpace(providerID)
}

func samlDefaultSPEntityID(publicBaseURL, providerID string) string {
	return samlMetadataURL(publicBaseURL, providerID)
}

func BuildSAMLSPMetadata(config SAMLConfig) (string, error) {
	config = normalizeSAMLConfig(config)
	if strings.TrimSpace(config.SPEntityID) == "" {
		return "", ValidationError{Field: "sp_entity_id", Reason: "is required"}
	}
	if strings.TrimSpace(config.ACSURL) == "" {
		return "", ValidationError{Field: "acs_url", Reason: "is required"}
	}
	type nameIDFormatXML struct {
		XMLName xml.Name `xml:"NameIDFormat"`
		Value   string   `xml:",chardata"`
	}
	type acsXML struct {
		XMLName  xml.Name `xml:"AssertionConsumerService"`
		Binding  string   `xml:"Binding,attr"`
		Location string   `xml:"Location,attr"`
		Index    int      `xml:"index,attr"`
		Default  bool     `xml:"isDefault,attr"`
	}
	type spSSODescriptorXML struct {
		XMLName                    xml.Name        `xml:"SPSSODescriptor"`
		ProtocolSupportEnumeration string          `xml:"protocolSupportEnumeration,attr"`
		NameIDFormat               nameIDFormatXML `xml:"NameIDFormat"`
		ACS                        acsXML          `xml:"AssertionConsumerService"`
	}
	type entityDescriptorXML struct {
		XMLName xml.Name           `xml:"EntityDescriptor"`
		Xmlns   string             `xml:"xmlns,attr"`
		Entity  string             `xml:"entityID,attr"`
		SPSSO   spSSODescriptorXML `xml:"SPSSODescriptor"`
	}
	payload := entityDescriptorXML{
		Xmlns:  "urn:oasis:names:tc:SAML:2.0:metadata",
		Entity: config.SPEntityID,
		SPSSO: spSSODescriptorXML{
			ProtocolSupportEnumeration: "urn:oasis:names:tc:SAML:2.0:protocol",
			NameIDFormat:               nameIDFormatXML{Value: config.NameIDFormat},
			ACS:                        acsXML{Binding: samlHTTPPostBinding, Location: config.ACSURL, Index: 0, Default: true},
		},
	}
	output, err := xml.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return xml.Header + string(output), nil
}
