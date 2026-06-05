package services

import "database/sql"

func ListServiceLogResponses(sqlDB *sql.DB, serviceID string, tail int) ([]ServiceLogResponse, error) {
	rows, err := ListServiceLogs(sqlDB, serviceID, tail)
	if err != nil {
		return nil, err
	}
	return ServiceLogResponsesFromRecords(rows), nil
}
