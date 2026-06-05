package main

import (
	"os"

	servercompute "workstation-cfn/internal/server/compute"
)

func defaultRuntimeCollector(dryRun bool) func(apiService) (runtimeSnapshot, bool) {
	return func(service apiService) (runtimeSnapshot, bool) {
		if dryRun || os.Getenv("WORKSTATION_DRY_RUN") == "1" {
			return runtimeSnapshot{}, false
		}
		out, err := newKubectlCommand("get", "pods", "-n", service.Namespace, "-l", "app="+service.WorkloadName, "-o", "json").CombinedOutput()
		if err != nil {
			return runtimeSnapshot{}, false
		}
		snapshot, ok := parseKubectlPodJSON(out)
		if !ok || snapshot.PodName == "" {
			return runtimeSnapshot{}, false
		}
		if topOut, err := newKubectlCommand("top", "pod", snapshot.PodName, "-n", service.Namespace, "--no-headers").CombinedOutput(); err == nil {
			mergeTopMetrics(&snapshot, string(topOut))
		}
		return snapshot, true
	}
}

func parseKubectlPodJSON(raw []byte) (runtimeSnapshot, bool) {
	return servercompute.ParsePodJSON(raw)
}

func mergeTopMetrics(snapshot *runtimeSnapshot, raw string) {
	servercompute.MergeTopMetrics(snapshot, raw)
}
