package app

import (
	"database/sql"
	"net"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	servernodes "workstation-cfn/internal/server/nodes"
	serverplatform "workstation-cfn/internal/server/platform"
)

type KubectlNodeNameRunner func(time.Duration, ...string) ([]byte, error, bool)

var (
	detectedK3sNodeNameOnce  sync.Once
	detectedK3sNodeNameValue string
)

func BootstrapControlPlaneNode(sqlDB *sql.DB, dryRun bool, run KubectlNodeNameRunner) error {
	now := time.Now().UnixMilli()
	hostname, _ := os.Hostname()
	if strings.TrimSpace(hostname) == "" {
		hostname = "control-plane"
	}
	ip := firstNonEmpty(os.Getenv("WORKSTATION_CONTROL_PLANE_IP"), primaryNonLoopbackIP())
	k3sNodeName := strings.TrimSpace(os.Getenv("WORKSTATION_K3S_NODE_NAME"))
	if k3sNodeName == "" && !dryRun {
		k3sNodeName = detectK3sNodeName(run)
	}
	k3sNodeName = firstNonEmpty(k3sNodeName, hostname)
	k3sReady := dryRun || os.Getenv("WORKSTATION_K3S_SERVER") != ""

	return servernodes.SeedControlPlaneNode(sqlDB, servernodes.ControlPlaneNodeSeed{
		Hostname:    hostname,
		IP:          ip,
		OS:          runtime.GOOS,
		OSVersion:   runtime.GOOS,
		Arch:        runtime.GOARCH,
		K3sNodeName: k3sNodeName,
		K3sReady:    k3sReady,
		NowMillis:   now,
	})
}

func DetectK3sNodeNameWithRunner(timeout time.Duration, run KubectlNodeNameRunner) string {
	if run == nil {
		return ""
	}
	out, err, timedOut := run(timeout, "get", "nodes", "-o", "jsonpath={.items[0].metadata.name}")
	if err != nil || timedOut {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func detectK3sNodeName(run KubectlNodeNameRunner) string {
	if run == nil {
		return ""
	}
	detectedK3sNodeNameOnce.Do(func() {
		detectedK3sNodeNameValue = DetectK3sNodeNameWithRunner(
			serverplatform.K3sNodeNameDetectTimeout(os.Getenv("WORKSTATION_K3S_NODE_NAME_DETECT_TIMEOUT")),
			run,
		)
	})
	return detectedK3sNodeNameValue
}

func primaryNonLoopbackIP() string {
	interfaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	candidates := make([]string, 0, len(interfaces))
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch value := addr.(type) {
			case *net.IPNet:
				ip = value.IP
			case *net.IPAddr:
				ip = value.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			if ipv4 := ip.To4(); ipv4 != nil {
				candidates = append(candidates, ipv4.String())
			}
		}
	}
	return serverplatform.SelectControlPlaneIP(candidates)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
