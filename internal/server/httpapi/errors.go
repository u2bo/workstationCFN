package httpapi

type HTTPError struct {
	Status  int
	Code    string
	Message string
	Details map[string]any
}

func (e HTTPError) Error() string {
	return e.Message
}
