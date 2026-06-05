package platform

import (
	"reflect"
	"strings"
	"testing"
)

func TestLinuxDownloadAndRunCommandQuotesEnvAndArgs(t *testing.T) {
	got := LinuxDownloadAndRunCommand("http://host/install.sh", "install.sh", map[string]string{
		"B": "two words",
		"A": "one'quote",
	}, []string{"--path", "/opt/ws"})
	for _, want := range []string{
		"curl -fsSL 'http://host/install.sh' -o '/tmp/install.sh' && sudo env",
		"A='one'\"'\"'quote'",
		"B='two words'",
		"bash '/tmp/install.sh' '--path' '/opt/ws'",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("linux command missing %q: %s", want, got)
		}
	}
}

func TestWindowsDownloadAndRunCommandUsesScriptEntrypoint(t *testing.T) {
	got := WindowsDownloadAndRunCommand("http://host/install.ps1", "install.ps1", []string{"-Server", PowerShellQuote("http://host")})
	for _, want := range []string{"powershell -NoProfile", "install.ps1", "Invoke-WebRequest", "-Server ''http://host''"} {
		if !strings.Contains(got, want) {
			t.Fatalf("windows command missing %q: %s", want, got)
		}
	}
}

func TestPlanUtilityRules(t *testing.T) {
	if BoolToFlag(true) != "1" || BoolToFlag(false) != "0" {
		t.Fatal("unexpected bool flag")
	}
	if ValueOrDefault("  ", "fallback") != "fallback" || ValueOrDefault("value", "fallback") != "value" {
		t.Fatal("unexpected value default")
	}
	if TargetFromKind("control-plane") != "control plane" || TargetFromKind("agent") != "agent" || TargetFromKind("x") != "x" {
		t.Fatal("unexpected target label")
	}
	if !reflect.DeepEqual(EvidenceFilesForAgentAction("upgrade"), []string{"agent-upgrade-report.md", "agent-upgrade-report.json", "workstation-cfn-agent.log.tail.txt"}) {
		t.Fatal("unexpected upgrade evidence files")
	}
}
