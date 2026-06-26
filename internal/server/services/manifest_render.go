package services

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type ManifestContext struct {
	Service  ManifestService
	Node     ManifestNode
	Template ManifestTemplate
}

type ManifestService struct {
	TemplateType string
	NodeID       string
	Image        string
	Ports        []map[string]any
	Volumes      []map[string]any
	Env          map[string]any
	Parameters   map[string]any
	Namespace    string
	WorkloadName string
	ServiceName  string
}

type ManifestNode struct {
	SchedulerStatus map[string]any
	K8sNodeName     string
	Hostname        string
	Name            string
}

type ManifestTemplate struct {
	Healthcheck map[string]any
}

func RenderManifest(ctx ManifestContext) string {
	port := intValue(ctx.Service.Ports[0]["container"])
	hostPort := intValue(firstNonNil(ctx.Service.Ports[0]["host"], port))
	selector := SchedulerNodeSelector(NodeSelectorInput{
		SchedulerStatus: ctx.Node.SchedulerStatus,
		K8sNodeName:     ctx.Node.K8sNodeName,
		Hostname:        ctx.Node.Hostname,
		Name:            ctx.Node.Name,
		ServiceNodeID:   ctx.Service.NodeID,
	})
	useBGERuntime := IsBGERuntimeTemplate(ctx.Service.TemplateType)
	runtimeConfigMapName := SafeName(ctx.Service.WorkloadName + "-runtime")
	env := ctx.Service.Env
	if len(env) == 0 {
		env = EnvForTemplate(ctx.Service.TemplateType, ctx.Service.Parameters)
	}
	volumes := ctx.Service.Volumes
	if len(volumes) == 0 {
		volumes = VolumesForTemplate(ctx.Service.TemplateType, ctx.Service.Parameters)
	}
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf(`apiVersion: v1
kind: Namespace
metadata:
  name: %s
`, ctx.Service.Namespace))
	if useBGERuntime {
		builder.WriteString(fmt.Sprintf(`---
apiVersion: v1
kind: ConfigMap
metadata:
  name: %s
  namespace: %s
data:
  app.py: |
%s
`, runtimeConfigMapName, ctx.Service.Namespace, IndentYAMLBlock(BGERuntimeAppSource(ctx.Service.TemplateType), "    ")))
	}
	builder.WriteString(fmt.Sprintf(`---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: %s
  namespace: %s
spec:
  replicas: 1
  selector:
    matchLabels:
      app: %s
  template:
    metadata:
      labels:
        app: %s
    spec:
`, ctx.Service.WorkloadName, ctx.Service.Namespace, ctx.Service.WorkloadName, ctx.Service.WorkloadName))
	if useBGERuntime {
		builder.WriteString("      dnsPolicy: Default\n")
	}
	builder.WriteString(fmt.Sprintf(`      nodeSelector:
        kubernetes.io/hostname: %s
      containers:
      - name: %s
        image: %s
        ports:
        - containerPort: %d
        readinessProbe:
          httpGet:
            path: %s
            port: %d
          initialDelaySeconds: 5
          periodSeconds: 10
          timeoutSeconds: 3
          failureThreshold: 30
`, selector, ctx.Service.WorkloadName, ctx.Service.Image, port, YAMLScalar(ManifestHealthPath(ctx.Service.TemplateType, ctx.Template.Healthcheck)), port))
	if useBGERuntime {
		builder.WriteString(fmt.Sprintf("        command:\n        - sh\n        - -lc\n        - %s\n", YAMLScalar(BGERuntimeCommand())))
	}
	if len(env) > 0 {
		builder.WriteString("        env:\n")
		for _, key := range sortedKeys(env) {
			builder.WriteString(fmt.Sprintf("        - name: %s\n          value: %s\n", key, strconv.Quote(stringValue(env[key]))))
		}
	}
	if NeedsGPU(ctx.Service.Parameters) {
		builder.WriteString(fmt.Sprintf("        resources:\n          limits:\n            %s: %d\n", ServiceGPUResourceName(ctx.Service.Parameters), intValue(firstNonNil(ctx.Service.Parameters["gpu_count"], 1))))
	}
	if useBGERuntime || len(volumes) > 0 {
		builder.WriteString("        volumeMounts:\n")
		if useBGERuntime {
			builder.WriteString("        - name: bge-runtime-app\n          mountPath: /tmp/app.py\n          subPath: app.py\n")
		}
		for _, volume := range volumes {
			builder.WriteString(fmt.Sprintf("        - name: %s\n          mountPath: %s\n", stringDefault(volume["name"], "data"), YAMLScalar(stringValue(volume["mount_path"]))))
		}
		builder.WriteString("      volumes:\n")
		if useBGERuntime {
			builder.WriteString(fmt.Sprintf("      - name: bge-runtime-app\n        configMap:\n          name: %s\n", runtimeConfigMapName))
		}
		for _, volume := range volumes {
			builder.WriteString(fmt.Sprintf("      - name: %s\n        hostPath:\n          path: %s\n          type: DirectoryOrCreate\n", stringDefault(volume["name"], "data"), YAMLScalar(stringValue(volume["host_path"]))))
		}
	}
	builder.WriteString(fmt.Sprintf(`---
apiVersion: v1
kind: Service
metadata:
  name: %s
  namespace: %s
spec:
  type: NodePort
  selector:
    app: %s
  ports:
  - port: %d
    targetPort: %d
    nodePort: %d
`, ctx.Service.ServiceName, ctx.Service.Namespace, ctx.Service.WorkloadName, port, port, hostPort))
	return builder.String()
}

func sortedKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
