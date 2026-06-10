package directory

import (
	"testing"

	ldap "github.com/go-ldap/ldap/v3"
)

func TestLDAPUserEntryFromSearchEntryUsesConfiguredAttributes(t *testing.T) {
	entry := ldap.NewEntry("CN=Alice,OU=Users,DC=example,DC=com", map[string][]string{
		"sAMAccountName": {"alice"},
		"displayName":    {"Alice"},
		"mail":           {"alice@example.com"},
	})

	got := ldapUserEntryFromSearchEntry(entry, Settings{
		UsernameAttribute:    "sAMAccountName",
		DisplayNameAttribute: "displayName",
		EmailAttribute:       "mail",
	})

	if got.ExternalID != "CN=Alice,OU=Users,DC=example,DC=com" || got.DN != "CN=Alice,OU=Users,DC=example,DC=com" {
		t.Fatalf("unexpected identity: %+v", got)
	}
	if got.Username != "alice" || got.DisplayName != "Alice" || got.Email != "alice@example.com" {
		t.Fatalf("unexpected mapped attributes: %+v", got)
	}
}

func TestLDAPGroupEntryFromSearchEntryUsesConfiguredName(t *testing.T) {
	entry := ldap.NewEntry("CN=Admins,OU=Groups,DC=example,DC=com", map[string][]string{
		"cn": {"Admins"},
	})

	got := ldapGroupEntryFromSearchEntry(entry, Settings{GroupNameAttribute: "cn"})

	if got.DN != "CN=Admins,OU=Groups,DC=example,DC=com" || got.Name != "Admins" {
		t.Fatalf("unexpected group entry: %+v", got)
	}
}
