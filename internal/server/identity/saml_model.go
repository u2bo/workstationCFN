package identity

type SAMLConfig struct {
	SPEntityID             string `json:"sp_entity_id"`
	ACSURL                 string `json:"acs_url"`
	IDPMetadataURL         string `json:"idp_metadata_url"`
	IDPMetadataXML         string `json:"idp_metadata_xml"`
	IDPEntityID            string `json:"idp_entity_id"`
	IDPSSOURL              string `json:"idp_sso_url"`
	IDPCertificate         string `json:"idp_certificate"`
	NameIDFormat           string `json:"name_id_format"`
	SubjectAttribute       string `json:"subject_attribute"`
	UsernameAttribute      string `json:"username_attribute"`
	DisplayNameAttribute   string `json:"display_name_attribute"`
	EmailAttribute         string `json:"email_attribute"`
	GroupsAttribute        string `json:"groups_attribute"`
	RequireSignedResponse  bool   `json:"require_signed_response"`
	RequireSignedAssertion bool   `json:"require_signed_assertion"`
	ClockSkewSeconds       int    `json:"clock_skew_seconds"`
}
