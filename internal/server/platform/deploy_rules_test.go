package platform

import "testing"

func TestActionAllowedMatchesTargetAndOSMatrix(t *testing.T) {
	cases := []struct {
		target string
		os     string
		action string
		want   bool
	}{
		{"control-plane", "windows", "preflight", true},
		{"control-plane", "windows", "install", true},
		{"control-plane", "windows", "uninstall", false},
		{"control-plane", "linux", "uninstall", true},
		{"agent", "linux", "upgrade", true},
		{"agent", "windows", "uninstall", true},
		{"agent", "windows", "backup", false},
		{"unknown", "linux", "install", false},
	}
	for _, tt := range cases {
		if got := ActionAllowed(tt.target, tt.os, tt.action); got != tt.want {
			t.Fatalf("ActionAllowed(%q,%q,%q)=%v, want %v", tt.target, tt.os, tt.action, got, tt.want)
		}
	}
}

func TestDeployBaseURLUsesRequestedOrHostAndNormalizesScheme(t *testing.T) {
	cases := []struct {
		host      string
		requested string
		want      string
	}{
		{host: "10.1.1.10:63382", requested: "", want: "http://10.1.1.10:63382"},
		{host: "", requested: "", want: "http://localhost:63382"},
		{host: "ignored", requested: "10.1.1.20:63382/", want: "http://10.1.1.20:63382"},
		{host: "ignored", requested: "https://example.com/ws/", want: "https://example.com/ws"},
	}
	for _, tt := range cases {
		if got := DeployBaseURL(tt.host, tt.requested); got != tt.want {
			t.Fatalf("DeployBaseURL(%q,%q)=%q, want %q", tt.host, tt.requested, got, tt.want)
		}
	}
}
