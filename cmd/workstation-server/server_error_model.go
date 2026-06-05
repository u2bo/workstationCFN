package main

type httpError struct {
	status  int
	code    string
	message string
}

func (e httpError) Error() string {
	return e.message
}
