package main

import "workstation-cfn/internal/server/httpapi"

func nodesAPIError(err error) error {
	if err == nil {
		return nil
	}
	if apiErr, ok := err.(httpError); ok {
		return httpapi.HTTPError{Status: apiErr.status, Code: apiErr.code, Message: apiErr.message}
	}
	return err
}
