package collector

import (
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	agentdiagnostics "workstation-cfn/internal/agent/diagnostics"
)

func Payload(nodeID string) map[string]any {
	memTotal, memUsed := memoryUsage()
	diskTotal, diskUsed := diskUsage()
	return map[string]any{
		"node_id":      nodeID,
		"collected_at": time.Now().Format(time.RFC3339Nano),
		"cpu":          map[string]any{"usage_percent": cpuUsage()},
		"memory":       map[string]any{"total_bytes": memTotal, "used_bytes": memUsed},
		"disk":         map[string]any{"total_bytes": diskTotal, "used_bytes": diskUsed},
		"network":      NetworkCounters(),
	}
}

func cpuUsage() any {
	if runtime.GOOS == "windows" {
		output, err := runPowerShell(`$value=(Get-CimInstance Win32_Processor | Measure-Object -Property LoadPercentage -Average).Average; [math]::Round($value,2)`)
		if err != nil {
			return nil
		}
		if value, ok := parseWindowsCPU(output); ok {
			return value
		}
		return nil
	}
	if runtime.GOOS != "linux" {
		return nil
	}
	raw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return nil
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return nil
	}
	load, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return nil
	}
	return minFloat(100, (load/float64(maxInt(1, runtime.NumCPU())))*100)
}

func memoryUsage() (any, any) {
	if runtime.GOOS == "windows" {
		output, err := runPowerShell(`$m=Get-CimInstance Win32_OperatingSystem; [pscustomobject]@{TotalVisibleMemorySize=$m.TotalVisibleMemorySize;FreePhysicalMemory=$m.FreePhysicalMemory} | ConvertTo-Json -Compress`)
		if err != nil {
			return nil, nil
		}
		if total, used, ok := parseWindowsMemory(output); ok {
			return total, used
		}
		return nil, nil
	}
	if runtime.GOOS == "linux" {
		values := map[string]int64{}
		raw, err := os.ReadFile("/proc/meminfo")
		if err == nil {
			for _, line := range strings.Split(string(raw), "\n") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					key := strings.TrimSuffix(parts[0], ":")
					value, _ := strconv.ParseInt(parts[1], 10, 64)
					values[key] = value * 1024
				}
			}
			total := values["MemTotal"]
			available := values["MemAvailable"]
			if total > 0 {
				return total, total - available
			}
		}
	}
	return nil, nil
}

func diskUsage() (any, any) {
	if runtime.GOOS == "windows" {
		output, err := runPowerShell(`$drive=$env:SystemDrive; if (-not $drive) { $drive='C:' }; $d=Get-CimInstance Win32_LogicalDisk | Where-Object { $_.DeviceID -eq $drive } | Select-Object -First 1; [pscustomobject]@{Size=$d.Size;FreeSpace=$d.FreeSpace} | ConvertTo-Json -Compress`)
		if err != nil {
			return nil, nil
		}
		if total, used, ok := parseWindowsDisk(output); ok {
			return total, used
		}
		return nil, nil
	}
	output, err := exec.Command("df", "-k", "/").Output()
	if err != nil {
		return nil, nil
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) < 2 {
		return nil, nil
	}
	parts := strings.Fields(lines[len(lines)-1])
	if len(parts) < 3 {
		return nil, nil
	}
	total, _ := strconv.ParseInt(parts[1], 10, 64)
	used, _ := strconv.ParseInt(parts[2], 10, 64)
	return total * 1024, used * 1024
}

type ipCandidate struct {
	name  string
	flags net.Flags
	ip    net.IP
}

func FirstIP() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "127.0.0.1"
	}
	candidates := []ipCandidate{}
	for _, iface := range ifaces {
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			var ip net.IP
			switch value := addr.(type) {
			case *net.IPNet:
				ip = value.IP
			case *net.IPAddr:
				ip = value.IP
			}
			if ip4 := ip.To4(); ip4 != nil {
				candidates = append(candidates, ipCandidate{name: iface.Name, flags: iface.Flags, ip: ip4})
			}
		}
	}
	return selectPrimaryIP(candidates)
}

func selectPrimaryIP(candidates []ipCandidate) string {
	bestIP := ""
	bestScore := -1000
	for _, candidate := range candidates {
		ip4 := candidate.ip.To4()
		if ip4 == nil || !isUsableHostIPv4(ip4) {
			continue
		}
		score := 10
		if candidate.flags&net.FlagUp != 0 {
			score += 20
		}
		if ip4.IsPrivate() {
			score += 30
		}
		if isLikelyVirtualInterface(candidate.name) {
			score -= 40
		}
		if score > bestScore {
			bestScore = score
			bestIP = ip4.String()
		}
	}
	if bestIP == "" {
		return "127.0.0.1"
	}
	return bestIP
}

func isUsableHostIPv4(ip net.IP) bool {
	if ip == nil || ip.IsLoopback() || ip.IsUnspecified() || ip.IsMulticast() || ip.IsLinkLocalUnicast() {
		return false
	}
	if ip[0] == 169 && ip[1] == 254 {
		return false
	}
	if ip[0] == 198 && (ip[1] == 18 || ip[1] == 19) {
		return false
	}
	if ip[0] == 192 && ip[1] == 0 && ip[2] == 2 {
		return false
	}
	if ip[0] == 198 && ip[1] == 51 && ip[2] == 100 {
		return false
	}
	if ip[0] == 203 && ip[1] == 0 && ip[2] == 113 {
		return false
	}
	return true
}

func isLikelyVirtualInterface(name string) bool {
	value := strings.ToLower(name)
	for _, marker := range []string{"vethernet", "virtual", "vmware", "virtualbox", "hyper-v", "wsl", "docker", "loopback", "tap", "vpn", "tailscale", "zerotier"} {
		if strings.Contains(value, marker) {
			return true
		}
	}
	return false
}

func OSVersion() string {
	if runtime.GOOS == "windows" {
		output, err := runPowerShell(`$p=Get-ItemProperty 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion'; $p.ProductName; $major=$p.CurrentMajorVersionNumber; $minor=$p.CurrentMinorVersionNumber; $build=$p.CurrentBuildNumber; $ubr=$p.UBR; if ($major -eq $null) { $major=10 }; if ($minor -eq $null) { $minor=0 }; if ($ubr -eq $null) { '{0}.{1}.{2}' -f $major,$minor,$build } else { '{0}.{1}.{2}.{3}' -f $major,$minor,$build,$ubr }`)
		if err == nil {
			return formatWindowsOSVersion(output)
		}
	}
	if raw, err := os.ReadFile("/etc/os-release"); err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), `"`)
			}
		}
	}
	return runtime.GOOS
}

func runPowerShell(script string) (string, error) {
	output, err := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", "$OutputEncoding=[Console]::OutputEncoding=[System.Text.UTF8Encoding]::new($false); "+script).Output()
	return agentdiagnostics.CommandOutputString(output), err
}

func formatWindowsOSVersion(raw string) string {
	lines := []string{}
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) >= 2 {
		return strings.TrimSpace(lines[0] + " " + lines[1])
	}
	if len(lines) == 1 {
		return lines[0]
	}
	return "windows"
}

func parseWindowsCPU(raw string) (float64, bool) {
	value, ok := parseNumberOK(strings.TrimSpace(raw))
	return value, ok
}

func parseWindowsMemory(raw string) (int64, int64, bool) {
	var payload struct {
		TotalVisibleMemorySize json.Number `json:"TotalVisibleMemorySize"`
		FreePhysicalMemory     json.Number `json:"FreePhysicalMemory"`
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&payload); err != nil {
		return 0, 0, false
	}
	totalKB, errTotal := payload.TotalVisibleMemorySize.Int64()
	freeKB, errFree := payload.FreePhysicalMemory.Int64()
	if errTotal != nil || errFree != nil || totalKB <= 0 || freeKB < 0 {
		return 0, 0, false
	}
	total := totalKB * 1024
	used := (totalKB - freeKB) * 1024
	return total, used, true
}

func parseWindowsDisk(raw string) (int64, int64, bool) {
	var payload struct {
		Size      json.Number `json:"Size"`
		FreeSpace json.Number `json:"FreeSpace"`
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&payload); err != nil {
		return 0, 0, false
	}
	total, errTotal := payload.Size.Int64()
	free, errFree := payload.FreeSpace.Int64()
	if errTotal != nil || errFree != nil || total <= 0 || free < 0 {
		return 0, 0, false
	}
	return total, total - free, true
}
