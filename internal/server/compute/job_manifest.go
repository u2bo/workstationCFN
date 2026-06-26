package compute

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type JobManifestContext struct {
	Namespace    string
	JobName      string
	NodeSelector string
	Spec         RunSpec
}

func RenderJobManifest(ctx JobManifestContext) string {
	namespace := firstNonEmpty(ctx.Namespace, "workstation-tasks")
	jobName := firstNonEmpty(ctx.JobName, K3sJobName(ctx.Spec.TaskID, ctx.Spec.Attempt))
	nodeSelector := firstNonEmpty(ctx.NodeSelector, ctx.Spec.NodeSelector, ctx.Spec.NodeID)
	env := TaskEnv(ctx.Spec)
	cpu := TaskCPU(ctx.Spec.ResourceRequest)
	memory := TaskMemory(ctx.Spec.ResourceRequest)
	gpuCount := TaskGPUCount(ctx.Spec.ResourceRequest)
	gpuResourceName := TaskGPUResourceName(ctx.Spec.ResourceRequest)
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf(`apiVersion: v1
kind: Namespace
metadata:
  name: %s
---
apiVersion: batch/v1
kind: Job
metadata:
  name: %s
  namespace: %s
  labels:
    app.kubernetes.io/managed-by: workstation-cfn
    workstation.cfn/task-id: %s
    workstation.cfn/run-id: %s
    workstation.cfn/template-id: %s
spec:
  backoffLimit: 0
  template:
    metadata:
      labels:
        app.kubernetes.io/managed-by: workstation-cfn
        workstation.cfn/task-id: %s
        workstation.cfn/run-id: %s
        workstation.cfn/template-id: %s
    spec:
      restartPolicy: Never
      nodeSelector:
        kubernetes.io/hostname: %s
      containers:
      - name: task
        image: %s
`, namespace, jobName, namespace, ctx.Spec.TaskID, ctx.Spec.RunID, ctx.Spec.TemplateID, ctx.Spec.TaskID, ctx.Spec.RunID, ctx.Spec.TemplateID, nodeSelector, ctx.Spec.Image))
	if len(ctx.Spec.Command) > 0 {
		builder.WriteString("        command:\n")
		for _, item := range ctx.Spec.Command {
			builder.WriteString(fmt.Sprintf("        - %s\n", yamlScalar(item)))
		}
	}
	if len(env) > 0 {
		builder.WriteString("        env:\n")
		for _, key := range sortedMapKeys(env) {
			builder.WriteString(fmt.Sprintf("        - name: %s\n          value: %s\n", key, strconv.Quote(stringValue(env[key]))))
		}
	}
	builder.WriteString("        resources:\n")
	builder.WriteString("          requests:\n")
	builder.WriteString(fmt.Sprintf("            cpu: %s\n", strconv.Quote(cpu)))
	builder.WriteString(fmt.Sprintf("            memory: %s\n", yamlScalar(memory)))
	builder.WriteString("          limits:\n")
	builder.WriteString(fmt.Sprintf("            cpu: %s\n", strconv.Quote(cpu)))
	builder.WriteString(fmt.Sprintf("            memory: %s\n", yamlScalar(memory)))
	if gpuCount > 0 {
		builder.WriteString(fmt.Sprintf("            %s: %d\n", gpuResourceName, gpuCount))
	}
	volumes := TaskVolumes(ctx.Spec.Parameters)
	if len(volumes) > 0 {
		builder.WriteString("        volumeMounts:\n")
		for _, volume := range volumes {
			builder.WriteString(fmt.Sprintf("        - name: %s\n          mountPath: %s\n", stringDefault(volume["name"], "data"), yamlScalar(stringValue(volume["mount_path"]))))
		}
		builder.WriteString("      volumes:\n")
		for _, volume := range volumes {
			builder.WriteString(fmt.Sprintf("      - name: %s\n        hostPath:\n          path: %s\n          type: DirectoryOrCreate\n", stringDefault(volume["name"], "data"), yamlScalar(stringValue(volume["host_path"]))))
		}
	}
	return builder.String()
}

func TaskEnv(spec RunSpec) map[string]any {
	env := map[string]any{}
	for key, value := range spec.Env {
		env[key] = value
	}
	for key, value := range spec.Parameters {
		if value == nil || key == "" {
			continue
		}
		env[strings.ToUpper(strings.ReplaceAll(key, "-", "_"))] = value
	}
	return env
}

func sortedMapKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func yamlScalar(value string) string {
	if value == "" {
		return "\"\""
	}
	if strings.ContainsAny(value, "#{}[],'\"") || strings.Contains(value, " ") {
		return strconv.Quote(value)
	}
	return value
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
