package directory

import "testing"

func TestEscapeFilterValueEscapesLDAPSpecialCharacters(t *testing.T) {
	input := "a*b(c)\\" + string(rune(0))
	got := EscapeFilterValue(input)
	want := `a\2ab\28c\29\5c\00`
	if got != want {
		t.Fatalf("escaped=%q, want %q", got, want)
	}
}

func TestApplyFilterTemplateEscapesValues(t *testing.T) {
	got, err := ApplyFilterTemplate("(&(objectClass=user)(sAMAccountName={username}))", map[string]string{
		"username": `a*b(c)\`,
	})
	if err != nil {
		t.Fatalf("apply filter template: %v", err)
	}
	want := `(&(objectClass=user)(sAMAccountName=a\2ab\28c\29\5c))`
	if got != want {
		t.Fatalf("filter=%q, want %q", got, want)
	}
}

func TestApplyFilterTemplateRequiresKnownPlaceholders(t *testing.T) {
	if _, err := ApplyFilterTemplate("(member={unknown})", map[string]string{
		"username": "alice",
	}); err == nil {
		t.Fatal("expected unknown placeholder error")
	}
}
