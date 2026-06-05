package compute

import "testing"

func TestRequiredParamsPresentAcceptsCompleteRequiredValues(t *testing.T) {
	schema := `[{"key":"input","required":true},{"key":"optional","required":false}]`
	if !RequiredParamsPresent(schema, map[string]any{"input": "/data/input"}) {
		t.Fatal("RequiredParamsPresent()=false, want true")
	}
}

func TestRequiredParamsPresentRejectsMissingRequiredValues(t *testing.T) {
	schema := `[{"key":"input","required":true},{"key":"model-name","required":"yes"}]`
	if RequiredParamsPresent(schema, map[string]any{"input": "/data/input"}) {
		t.Fatal("RequiredParamsPresent()=true, want false")
	}
}

func TestRequiredParamsPresentIgnoresBlankSchemaAndOptionalItems(t *testing.T) {
	if !RequiredParamsPresent("", nil) {
		t.Fatal("blank schema should be accepted")
	}
	schema := `[{"key":"optional","required":false}]`
	if !RequiredParamsPresent(schema, nil) {
		t.Fatal("optional-only schema should be accepted")
	}
}

func TestRequiredParamsPresentRejectsInvalidSchema(t *testing.T) {
	if RequiredParamsPresent(`not json`, map[string]any{"input": "value"}) {
		t.Fatal("invalid schema should be rejected")
	}
}
