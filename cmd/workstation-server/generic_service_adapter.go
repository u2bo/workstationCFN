package main

import (
	"sort"

	serverservices "workstation-cfn/internal/server/services"
)

func serviceContainerPort(template apiTemplate, params map[string]any) int64 {
	return serverservices.ContainerPort(template.Type, intValue(template.DefaultPort), params)
}

func serviceHostPort(template apiTemplate, params map[string]any) int64 {
	return serverservices.HostPort(intValue(template.DefaultPort), params)
}

func mergeMaps(base, override map[string]any) map[string]any {
	return serverservices.MergeMaps(base, override)
}

func mapValue(value any) map[string]any {
	return serverservices.MapValue(value)
}

func checkMap(key string, ok bool, passMessage, failMessage string) map[string]any {
	return serverservices.CheckMap(key, ok, passMessage, failMessage)
}

func imageVersion(image string) string {
	return serverservices.ImageVersion(image)
}

func safeName(value string) string {
	return serverservices.SafeName(value)
}

func renderManifest(ctx deployContext) string {
	return serverservices.RenderManifest(serverservices.ManifestContext{
		Service: serverservices.ManifestService{
			TemplateType: ctx.Service.TemplateType,
			NodeID:       ctx.Service.NodeID,
			Image:        ctx.Service.Image,
			Ports:        ctx.Service.Ports,
			Volumes:      ctx.Service.Volumes,
			Env:          ctx.Service.Env,
			Parameters:   ctx.Service.Parameters,
			Namespace:    ctx.Service.Namespace,
			WorkloadName: ctx.Service.WorkloadName,
			ServiceName:  ctx.Service.ServiceName,
		},
		Node: serverservices.ManifestNode{
			SchedulerStatus: ctx.Node.SchedulerStatus,
			K8sNodeName:     ctx.Node.K8sNodeName,
			Hostname:        ctx.Node.Hostname,
			Name:            ctx.Node.Name,
		},
		Template: serverservices.ManifestTemplate{
			Healthcheck: ctx.Template.Healthcheck,
		},
	})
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
	return serverservices.YAMLScalar(value)
}

func needsGPU(params map[string]any) bool {
	return serverservices.NeedsGPU(params)
}
