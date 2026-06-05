package services

type ServiceEndpoint struct {
	ServiceName string
	Namespace   string
	Ports       []map[string]any
	AccessURL   string
}

func ResolveServiceParameters(templateType string, params map[string]any, internalOllama *ServiceEndpoint) map[string]any {
	resolved := MergeMaps(map[string]any{}, params)
	if templateType != "openwebui" {
		return resolved
	}
	if stringDefault(resolved["model_service_source"], "internal_ollama") == "external" {
		resolved["ollama_base_url"] = stringValue(resolved["external_model_url"])
		return resolved
	}
	if stringValue(resolved["ollama_base_url"]) != "" {
		return resolved
	}
	if internalOllama != nil {
		if internalURL := ClusterURL(internalOllama.ServiceName, internalOllama.Namespace, internalOllama.Ports); internalURL != "" {
			resolved["ollama_base_url"] = internalURL
		} else if internalOllama.AccessURL != "" {
			resolved["ollama_base_url"] = internalOllama.AccessURL
		}
	}
	return resolved
}
