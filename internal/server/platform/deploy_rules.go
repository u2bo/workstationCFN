package platform

import "strings"

func ActionAllowed(targetKind, osType, action string) bool {
	switch targetKind {
	case "control-plane":
		if osType == "windows" {
			return action == "preflight" || action == "install"
		}
		return action == "preflight" || action == "install" || action == "uninstall"
	case "agent":
		return action == "preflight" || action == "install" || action == "upgrade" || action == "uninstall"
	default:
		return false
	}
}

func DeployBaseURL(host, requested string) string {
	base := strings.TrimSpace(requested)
	if base == "" {
		if host != "" {
			base = "http://" + host
		} else {
			base = "http://localhost:63382"
		}
	}
	if !strings.HasPrefix(strings.ToLower(base), "http://") && !strings.HasPrefix(strings.ToLower(base), "https://") {
		base = "http://" + base
	}
	return strings.TrimRight(base, "/")
}
