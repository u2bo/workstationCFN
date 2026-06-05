package platform

import "testing"

func TestValidateServerConfigPatchRejectsReadonlyAndUnknownKeys(t *testing.T) {
	existing := DefaultServerConfig(installStoreTestRuntimeEnvironment())

	_, errs := ValidateServerConfigPatch(existing, map[string]string{
		"database_path": "/tmp/other.db",
		"unknown_key":   "value",
	})
	if len(errs) != 2 {
		t.Fatalf("expected readonly and unknown key errors, got %+v", errs)
	}
	if !hasFieldError(errs, "database_path") || !hasFieldError(errs, "unknown_key") {
		t.Fatalf("unexpected field errors: %+v", errs)
	}
}

func TestValidateServerConfigPatchAcceptsEditableKeys(t *testing.T) {
	existing := DefaultServerConfig(installStoreTestRuntimeEnvironment())

	items, errs := ValidateServerConfigPatch(existing, map[string]string{
		"public_base_url":                  "http://10.1.1.10:63382",
		"log_retention_days":               "30",
		"install_report_retention_enabled": "false",
	})
	if len(errs) != 0 {
		t.Fatalf("expected editable keys to be accepted, got %+v", errs)
	}
	publicURL := findServerConfigItem(t, items, "public_base_url")
	if publicURL.Value != "http://10.1.1.10:63382" {
		t.Fatalf("expected public_base_url value to be patched, got %+v", publicURL)
	}
	retention := findServerConfigItem(t, items, "log_retention_days")
	if retention.Value != "30" {
		t.Fatalf("expected log_retention_days value to be patched, got %+v", retention)
	}
}

func hasFieldError(errs []FieldError, field string) bool {
	for _, err := range errs {
		if err.Field == field {
			return true
		}
	}
	return false
}
