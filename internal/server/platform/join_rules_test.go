package platform

import (
	"strings"
	"testing"
)

func TestPublicK3sServerURLPrefersPublicOverrideAndBaseHost(t *testing.T) {
	if got := PublicK3sServerURL("http://10.1.1.10:63382", "https://127.0.0.1:6443", "https://public.example:6443"); got != "https://public.example:6443" {
		t.Fatalf("public override=%q", got)
	}
	if got := PublicK3sServerURL("http://10.1.1.10:63382", "https://127.0.0.1:6443", ""); got != "https://10.1.1.10:6443" {
		t.Fatalf("base host derived=%q", got)
	}
	if got := PublicK3sServerURL("http://localhost:63382", "https://10.1.1.20:6443", ""); got != "https://10.1.1.20:6443" {
		t.Fatalf("configured fallback=%q", got)
	}
	if got := PublicK3sServerURL("http://localhost:63382", "", ""); got != "https://localhost:6443" {
		t.Fatalf("derived fallback=%q", got)
	}
}

func TestEndpointHostAndLoopbackDetection(t *testing.T) {
	if got := EndpointHost("http://[::1]:63382/path"); got != "::1" {
		t.Fatalf("ipv6 host=%q", got)
	}
	if got := EndpointHost("10.1.1.10:63382/path"); got != "10.1.1.10" {
		t.Fatalf("plain host=%q", got)
	}
	for _, host := range []string{"localhost", "127.0.0.1", "::1"} {
		if !IsLoopbackHost(host) {
			t.Fatalf("%s should be loopback", host)
		}
	}
	if IsLoopbackHost("10.1.1.10") {
		t.Fatal("10.1.1.10 should not be loopback")
	}
}

func TestJoinCommandHidesK3sDetailsAndUsesInstallEntrypoints(t *testing.T) {
	linux := JoinCommand("http://10.1.1.10:63382", "join token", "linux", "gpu")
	for _, want := range []string{"install-agent.sh", "--server http://10.1.1.10:63382", "--token join token", "--node-type gpu"} {
		if !strings.Contains(linux, want) {
			t.Fatalf("linux command missing %q: %s", want, linux)
		}
	}
	if strings.Contains(linux, "--k3s-server") || strings.Contains(linux, "--k3s-token") {
		t.Fatalf("linux command should hide k3s details: %s", linux)
	}

	windows := JoinCommand("http://10.1.1.10:63382", "join'quote", "windows", "cpu")
	for _, want := range []string{"powershell", "install-agent.ps1", "Invoke-WebRequest", "-Server ''http://10.1.1.10:63382''", "-Token ''join''''quote''", "-NodeType ''cpu''"} {
		if !strings.Contains(windows, want) {
			t.Fatalf("windows command missing %q: %s", want, windows)
		}
	}
	if strings.Contains(windows, "-EncodedCommand") || strings.Contains(windows, "Register-ScheduledTask") {
		t.Fatalf("windows command should use install script entrypoint: %s", windows)
	}
}
