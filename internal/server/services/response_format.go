package services

import (
	"strings"
	"time"
)

func buildDeployTaskName(row DeployTaskRecord) string {
	return strings.TrimSpace(row.Type + " " + row.TargetID)
}

func formatUnixMillis(ms int64) string {
	return time.UnixMilli(ms).Format(time.RFC3339Nano)
}

func formatUnixMillisPtr(value *int64) any {
	if value == nil {
		return nil
	}
	return formatUnixMillis(*value)
}
