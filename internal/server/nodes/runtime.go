package nodes

func RuntimeSummary(diagnostics []map[string]any) (string, string) {
	dockerStatus := "unknown"
	runtimeInfo := "unknown"
	for _, item := range diagnostics {
		key := stringValue(item["key"])
		if key == "runtime.docker" {
			dockerStatus = stringValue(item["status"])
			runtimeInfo = firstNonEmpty(stringValue(item["message"]), runtimeInfo)
		}
	}
	return dockerStatus, runtimeInfo
}
