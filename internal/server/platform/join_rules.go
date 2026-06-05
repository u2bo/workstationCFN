package platform

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

func PublicK3sServerURL(baseURL, configured, publicOverride string) string {
	if public := strings.TrimSpace(publicOverride); public != "" {
		return public
	}
	configured = strings.TrimSpace(configured)
	baseHost := EndpointHost(baseURL)
	if baseHost != "" && !IsLoopbackHost(baseHost) {
		return DeriveK3sServerURL(baseURL)
	}
	if configured == "" {
		return DeriveK3sServerURL(baseURL)
	}
	return configured
}

func DeriveK3sServerURL(baseURL string) string {
	baseURL = strings.TrimSpace(baseURL)
	baseURL = strings.TrimPrefix(baseURL, "http://")
	baseURL = strings.TrimPrefix(baseURL, "https://")
	host := strings.Split(baseURL, "/")[0]
	if strings.Contains(host, ":") {
		host = strings.Split(host, ":")[0]
	}
	if host == "" {
		host = "localhost"
	}
	return "https://" + host + ":6443"
}

func EndpointHost(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return ""
	}
	if parsed, err := url.Parse(endpoint); err == nil && parsed.Hostname() != "" {
		return parsed.Hostname()
	}
	endpoint = strings.TrimPrefix(endpoint, "http://")
	endpoint = strings.TrimPrefix(endpoint, "https://")
	endpoint = strings.Split(endpoint, "/")[0]
	if strings.HasPrefix(endpoint, "[") {
		end := strings.Index(endpoint, "]")
		if end > 0 {
			return endpoint[1:end]
		}
	}
	if strings.Count(endpoint, ":") == 1 {
		return strings.Split(endpoint, ":")[0]
	}
	return endpoint
}

func IsLoopbackHost(host string) bool {
	host = strings.TrimSpace(strings.ToLower(host))
	if host == "" {
		return false
	}
	if host == "localhost" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	return strings.HasPrefix(host, "127.")
}

func JoinCommand(baseURL, token, osType, nodeType string) string {
	if osType == "windows" {
		script := strings.Join([]string{
			"$script=Join-Path $env:TEMP 'install-agent.ps1'",
			"Invoke-WebRequest -UseBasicParsing " + PowerShellQuote(baseURL+"/install-agent.ps1") + " -OutFile $script",
			"& powershell -NoProfile -ExecutionPolicy Bypass -File $script -Server " + PowerShellQuote(baseURL) + " -Token " + PowerShellQuote(token) + " -NodeType " + PowerShellQuote(nodeType),
		}, "; ")
		return "powershell -NoProfile -ExecutionPolicy Bypass -Command " + PowerShellQuote("& { "+script+" }")
	}
	return fmt.Sprintf("curl -fsSL %s/install-agent.sh | sudo bash -s -- --server %s --token %s --node-type %s", baseURL, baseURL, token, nodeType)
}

func ShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func PowerShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}
