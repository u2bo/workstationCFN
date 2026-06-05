package platform

import "net"

func SelectControlPlaneIP(values []string) string {
	bestIP := ""
	bestScore := -1
	for _, value := range values {
		ip := net.ParseIP(value)
		if ip == nil {
			continue
		}
		ipv4 := ip.To4()
		if ipv4 == nil {
			continue
		}
		score := controlPlaneIPScore(ipv4)
		if score > bestScore {
			bestIP = ipv4.String()
			bestScore = score
		}
	}
	return bestIP
}

func controlPlaneIPScore(ip net.IP) int {
	if ip == nil || ip.IsLoopback() || ip.IsUnspecified() {
		return -1
	}
	if ip[0] == 169 && ip[1] == 254 {
		return -1
	}
	if ip[0] == 198 && (ip[1] == 18 || ip[1] == 19) {
		return -1
	}
	if ip[0] == 192 && ip[1] == 168 {
		return 90
	}
	if ip[0] == 10 {
		return 80
	}
	if ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31 {
		return 70
	}
	return 10
}
