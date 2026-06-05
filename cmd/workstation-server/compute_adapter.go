package main

import "workstation-cfn/internal/server/httpapi"

func computeQueueAPIError(err error) error {
	if err == nil {
		return nil
	}
	if converted := computeQueueHTTPError(err); converted != nil {
		if apiErr, ok := converted.(httpError); ok {
			return httpapi.HTTPError{Status: apiErr.status, Code: apiErr.code, Message: apiErr.message}
		}
		return converted
	}
	return nil
}

func computePoolAPIError(err error) error {
	if err == nil {
		return nil
	}
	if converted := computePoolHTTPError(err); converted != nil {
		if apiErr, ok := converted.(httpError); ok {
			return httpapi.HTTPError{Status: apiErr.status, Code: apiErr.code, Message: apiErr.message}
		}
		return converted
	}
	return nil
}

func computeQuotaAPIError(err error) error {
	if err == nil {
		return nil
	}
	if converted := computeQuotaHTTPError(err); converted != nil {
		if apiErr, ok := converted.(httpError); ok {
			return httpapi.HTTPError{Status: apiErr.status, Code: apiErr.code, Message: apiErr.message}
		}
		return converted
	}
	return nil
}
