package platform

import (
	"strings"
	"time"
)

func CombinedCommandOutput(stdout []byte, stderr []byte) []byte {
	if len(stderr) == 0 {
		return stdout
	}
	if len(stdout) == 0 {
		return stderr
	}
	output := make([]byte, 0, len(stdout)+1+len(stderr))
	output = append(output, stdout...)
	output = append(output, '\n')
	output = append(output, stderr...)
	return output
}

func KubectlStatusTimeout(value string, fallback time.Duration) time.Duration {
	timeout, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil || timeout <= 0 {
		return fallback
	}
	return timeout
}

func K3sNodeNameDetectTimeout(value string) time.Duration {
	return KubectlStatusTimeout(value, 250*time.Millisecond)
}
