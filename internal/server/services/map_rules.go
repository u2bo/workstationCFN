package services

func MergeMaps(base, override map[string]any) map[string]any {
	result := map[string]any{}
	for key, value := range base {
		result[key] = value
	}
	for key, value := range override {
		result[key] = value
	}
	return result
}

func MapValue(value any) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	if typed, ok := value.(map[string]any); ok {
		return typed
	}
	return map[string]any{}
}

func CheckMap(key string, ok bool, passMessage, failMessage string) map[string]any {
	status := "passing"
	message := passMessage
	if !ok {
		status = "failing"
		message = failMessage
	}
	return map[string]any{"key": key, "status": status, "message": message}
}
