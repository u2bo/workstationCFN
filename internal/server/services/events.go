package services

import "database/sql"

func ListServiceEventResponses(sqlDB *sql.DB, serviceID string, limit int) ([]ServiceEventResponse, error) {
	rows, err := ListServiceEvents(sqlDB, serviceID, limit)
	if err != nil {
		return nil, err
	}
	return ServiceEventResponsesFromRecords(rows), nil
}
