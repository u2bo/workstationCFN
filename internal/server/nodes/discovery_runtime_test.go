package nodes

import (
	"errors"
	"net"
	"testing"
	"time"
)

type fakeDiscoveryConn struct{}

func (fakeDiscoveryConn) Read([]byte) (int, error)         { return 0, nil }
func (fakeDiscoveryConn) Write([]byte) (int, error)        { return 0, nil }
func (fakeDiscoveryConn) Close() error                     { return nil }
func (fakeDiscoveryConn) LocalAddr() net.Addr              { return nil }
func (fakeDiscoveryConn) RemoteAddr() net.Addr             { return nil }
func (fakeDiscoveryConn) SetDeadline(time.Time) error      { return nil }
func (fakeDiscoveryConn) SetReadDeadline(time.Time) error  { return nil }
func (fakeDiscoveryConn) SetWriteDeadline(time.Time) error { return nil }

func TestProbeDiscoveryHostBuildsReachableLinuxResult(t *testing.T) {
	result := ProbeDiscoveryHost(func(network, address string, timeout time.Duration) (net.Conn, error) {
		if network != "tcp" || timeout != 150*time.Millisecond {
			t.Fatalf("unexpected dial request network=%q timeout=%s", network, timeout)
		}
		if address == "10.0.0.8:22" {
			return fakeDiscoveryConn{}, nil
		}
		return nil, errors.New("closed")
	}, "10.0.0.8")

	if !result.OK || result.OSType != "linux" || result.Notes != "ssh reachable" {
		t.Fatalf("unexpected discovery probe result: %+v", result)
	}
	if len(result.OpenPorts) != 1 || result.OpenPorts[0] != 22 {
		t.Fatalf("unexpected open ports: %+v", result.OpenPorts)
	}
	if result.ManagementProtocol != "ssh" {
		t.Fatalf("unexpected management protocol: %+v", result)
	}
}

func TestProbeDiscoveryHostReturnsEmptyWhenHostIsNotRecognized(t *testing.T) {
	result := ProbeDiscoveryHost(func(network, address string, timeout time.Duration) (net.Conn, error) {
		if address == "10.0.0.9:80" {
			return fakeDiscoveryConn{}, nil
		}
		return nil, errors.New("closed")
	}, "10.0.0.9")

	if result.OK || result.OSType != "" || len(result.OpenPorts) != 0 {
		t.Fatalf("expected empty result for unrecognized host, got %+v", result)
	}
}

func TestNewTCPDiscoveryScannerUsesProbeRuntime(t *testing.T) {
	scanner := NewTCPDiscoveryScanner(func(network, address string, timeout time.Duration) (net.Conn, error) {
		if address == "10.0.0.1:22" {
			return fakeDiscoveryConn{}, nil
		}
		return nil, errors.New("closed")
	})

	items, err := scanner(DiscoveryScanHTTPRequest{
		Subnet:   "10.0.0.0/30",
		NodeType: "gpu",
	})
	if err != nil {
		t.Fatalf("scan subnet: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected one candidate, got %+v", items)
	}
	if items[0].IP != "10.0.0.1" || items[0].OSType != "linux" || items[0].NodeType != "gpu" {
		t.Fatalf("unexpected candidate: %+v", items[0])
	}
}
