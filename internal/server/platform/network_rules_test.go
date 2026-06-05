package platform

import "testing"

func TestSelectControlPlaneIPPrefersUsablePrivateAddresses(t *testing.T) {
	got := SelectControlPlaneIP([]string{
		"127.0.0.1",
		"169.254.1.1",
		"198.18.0.1",
		"8.8.8.8",
		"172.16.2.3",
		"10.2.3.4",
		"192.168.1.20",
	})
	if got != "192.168.1.20" {
		t.Fatalf("selected IP=%q, want 192.168.1.20", got)
	}
}

func TestSelectControlPlaneIPFallsBackAcrossPrivateAndPublicRanges(t *testing.T) {
	if got := SelectControlPlaneIP([]string{"8.8.8.8", "172.20.1.2", "10.1.2.3"}); got != "10.1.2.3" {
		t.Fatalf("selected IP=%q, want 10.1.2.3", got)
	}
	if got := SelectControlPlaneIP([]string{"8.8.8.8", "172.20.1.2"}); got != "172.20.1.2" {
		t.Fatalf("selected IP=%q, want 172.20.1.2", got)
	}
	if got := SelectControlPlaneIP([]string{"8.8.8.8"}); got != "8.8.8.8" {
		t.Fatalf("selected IP=%q, want 8.8.8.8", got)
	}
}

func TestSelectControlPlaneIPRejectsInvalidAndInfrastructureOnlyRanges(t *testing.T) {
	got := SelectControlPlaneIP([]string{"bad", "127.0.0.1", "0.0.0.0", "169.254.1.1", "198.19.0.1"})
	if got != "" {
		t.Fatalf("selected IP=%q, want empty", got)
	}
}
