package platform

import (
	"path/filepath"
	"strings"
)

func KubeconfigCandidates(cwd, executable string) []string {
	candidates := []string{}
	if strings.TrimSpace(cwd) != "" {
		candidates = append(candidates, filepath.Join(cwd, ".cache", "k3s-kubeconfig.yaml"))
	}
	if strings.TrimSpace(executable) != "" {
		executableDir := filepath.Dir(executable)
		candidates = append(candidates,
			filepath.Join(executableDir, "k3s-kubeconfig.yaml"),
			filepath.Join(filepath.Dir(executableDir), ".cache", "k3s-kubeconfig.yaml"),
		)
	}
	return uniqueStrings(candidates)
}

func KubeconfigFallbackPath(kubeconfigEnv, configured string, candidates []string, exists func(string) bool) string {
	if strings.TrimSpace(kubeconfigEnv) != "" {
		return ""
	}
	if configured := strings.TrimSpace(configured); configured != "" {
		return configured
	}
	if exists == nil {
		return ""
	}
	for _, candidate := range candidates {
		if exists(candidate) {
			return candidate
		}
	}
	return ""
}

func EnvWithValue(env []string, key, value string) []string {
	prefix := strings.ToLower(key + "=")
	next := make([]string, 0, len(env)+1)
	replaced := false
	for _, item := range env {
		if strings.HasPrefix(strings.ToLower(item), prefix) {
			if !replaced {
				next = append(next, key+"="+value)
				replaced = true
			}
			continue
		}
		next = append(next, item)
	}
	if !replaced {
		next = append(next, key+"="+value)
	}
	return next
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	unique := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		unique = append(unique, value)
	}
	return unique
}
