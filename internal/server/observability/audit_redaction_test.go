package observability

import "testing"

func TestRedactAuditPayloadMasksSensitiveKeys(t *testing.T) {
	input := map[string]any{
		"username": "operator01",
		"password": "secret",
		"nested": map[string]any{
			"token":  "abc",
			"status": "active",
		},
	}

	got := RedactAuditMap(input)

	if got["password"] != "***" {
		t.Fatalf("password was not redacted: %+v", got)
	}
	nested := got["nested"].(map[string]any)
	if nested["token"] != "***" || nested["status"] != "active" {
		t.Fatalf("nested redaction failed: %+v", nested)
	}
	if input["password"] != "secret" {
		t.Fatalf("input map was mutated: %+v", input)
	}
}
