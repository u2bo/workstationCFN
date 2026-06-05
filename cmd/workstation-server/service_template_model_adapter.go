package main

import serverservices "workstation-cfn/internal/server/services"

func apiTemplateFromResponse(response serverservices.TemplateResponse) apiTemplate {
	return apiTemplate{
		ID:                response.ID,
		Name:              response.Name,
		Type:              response.Type,
		Version:           response.Version,
		Description:       response.Description,
		DefaultImage:      response.DefaultImage,
		RecommendedDevice: response.RecommendedDevice,
		DefaultPort:       response.DefaultPort,
		Enabled:           response.Enabled,
		Parameters:        response.Parameters,
		ParametersSchema:  response.ParametersSchema,
		DefaultValues:     response.DefaultValues,
		Healthcheck:       response.Healthcheck,
	}
}
