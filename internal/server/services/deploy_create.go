package services

import "fmt"

type CreateServiceDeploymentPlanInput struct {
	ServiceID      string
	TaskID         string
	LogID          string
	TemplateID     string
	TemplateType   string
	DefaultImage   string
	NodeID         string
	NodeIP         string
	PoolID         string
	SchedulingMode string
	Params         map[string]any
	CreatedBy      string
	RequestJSON    string
	NowMillis      int64
}

func BuildCreateServiceDeploymentRequest(input CreateServiceDeploymentPlanInput) CreateServiceDeploymentRequest {
	params := MergeMaps(map[string]any{}, input.Params)
	name := stringDefault(params["name"], input.TemplateType+"-01")
	image := stringDefault(params["image"], input.DefaultImage)
	containerPort := ContainerPort(input.TemplateType, intValue(params["port"]), params)
	hostPort := HostPort(intValue(params["port"]), params)
	workloadName := SafeName(fmt.Sprintf("%s-%s", name, suffixLast(input.ServiceID, 6)))
	ports := []map[string]any{{"container": containerPort, "host": hostPort}}
	accessURL := ""
	if input.NodeIP != "" {
		accessURL = fmt.Sprintf("http://%s:%d", input.NodeIP, hostPort)
	}
	return CreateServiceDeploymentRequest{
		ServiceID:      input.ServiceID,
		TaskID:         input.TaskID,
		LogID:          input.LogID,
		Name:           name,
		TemplateID:     input.TemplateID,
		TemplateType:   input.TemplateType,
		NodeID:         input.NodeID,
		PoolID:         input.PoolID,
		SchedulingMode: input.SchedulingMode,
		Image:          image,
		Version:        ImageVersion(image),
		Ports:          ports,
		Volumes:        VolumesForTemplate(input.TemplateType, params),
		Env:            EnvForTemplate(input.TemplateType, params),
		Parameters:     params,
		AccessURL:      accessURL,
		Namespace:      "workstation-system",
		WorkloadKind:   "Deployment",
		WorkloadName:   workloadName,
		ServiceName:    workloadName + "-svc",
		CreatedBy:      input.CreatedBy,
		RequestJSON:    input.RequestJSON,
		NowMillis:      input.NowMillis,
	}
}

func suffixLast(value string, max int) string {
	if max <= 0 || len(value) <= max {
		return value
	}
	return value[len(value)-max:]
}
