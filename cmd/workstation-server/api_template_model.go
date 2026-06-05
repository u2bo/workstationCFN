package main

type apiTemplate struct {
	ID                string         `json:"id"`
	Name              string         `json:"name"`
	Type              string         `json:"type"`
	Version           string         `json:"version"`
	Description       string         `json:"description"`
	DefaultImage      string         `json:"default_image"`
	RecommendedDevice map[string]any `json:"recommended_device"`
	DefaultPort       any            `json:"default_port"`
	Enabled           bool           `json:"enabled"`
	Parameters        []any          `json:"parameters"`
	ParametersSchema  []any          `json:"parameters_schema"`
	DefaultValues     map[string]any `json:"default_values"`
	Healthcheck       map[string]any `json:"healthcheck"`
}
