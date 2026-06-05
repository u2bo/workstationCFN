package services

import "strings"

type ServiceDependencyStatus struct {
	TemplateType string
	Status       string
}

type ServiceDependencyProbe struct {
	ReachableURL         func(string) bool
	LoadService          func(string) (ServiceDependencyStatus, error)
	ListTemplateServices func(string) ([]ServiceDependencyStatus, error)
}

func (p ServiceDependencyProbe) ExternalModelReachable(params map[string]any) bool {
	url := stringValue(params["external_model_url"])
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return false
	}
	return p.reachableURL(url)
}

func (p ServiceDependencyProbe) InternalOllamaAvailable(params map[string]any) bool {
	ollamaID := stringValue(params["ollama_service_id"])
	if ollamaID != "" {
		service, err := p.loadService(ollamaID)
		if err != nil {
			return false
		}
		return strings.EqualFold(strings.TrimSpace(service.TemplateType), "ollama") && strings.EqualFold(strings.TrimSpace(service.Status), "running")
	}
	services, err := p.listTemplateServices("ollama")
	if err != nil {
		return false
	}
	for _, service := range services {
		if strings.EqualFold(strings.TrimSpace(service.Status), "running") {
			return true
		}
	}
	return false
}

func (p ServiceDependencyProbe) reachableURL(target string) bool {
	if p.ReachableURL != nil {
		return p.ReachableURL(target)
	}
	return ReachableURL(target)
}

func (p ServiceDependencyProbe) loadService(serviceID string) (ServiceDependencyStatus, error) {
	if p.LoadService == nil {
		return ServiceDependencyStatus{}, nil
	}
	return p.LoadService(serviceID)
}

func (p ServiceDependencyProbe) listTemplateServices(templateType string) ([]ServiceDependencyStatus, error) {
	if p.ListTemplateServices == nil {
		return nil, nil
	}
	return p.ListTemplateServices(templateType)
}
