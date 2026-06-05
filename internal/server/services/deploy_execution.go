package services

import "database/sql"

type DeploymentOutcomeInput struct {
	ServiceID   string
	TaskID      string
	LogID       string
	RuntimeID   string
	Result      DeployResult
	ResultJSON  string
	Observation *RuntimeObservation
	NowMillis   int64
}

type ServiceActionOutcomeInput struct {
	ServiceID  string
	TaskID     string
	LogID      string
	Action     string
	Result     DeployResult
	ResultJSON string
	NowMillis  int64
}

type ServiceActionOutcomeResult struct {
	TaskID string
	Status string
}

func FinishDeploymentOutcome(sqlDB *sql.DB, input DeploymentOutcomeInput) error {
	if input.Result.OK {
		return FinishServiceDeploymentSucceeded(sqlDB, FinishServiceDeploymentRequest{
			ServiceID:  input.ServiceID,
			TaskID:     input.TaskID,
			LogID:      input.LogID,
			ResultJSON: input.ResultJSON,
			NowMillis:  input.NowMillis,
		})
	}
	if DeployResultMayStillBeProgressing(input.Result) && input.Observation != nil {
		runtimeState := RuntimeSnapshotFromObservation(*input.Observation)
		if RuntimeSnapshotInProgress(runtimeState) {
			if err := RecordRuntimeObservation(sqlDB, input.RuntimeID, input.ServiceID, *input.Observation, input.NowMillis); err != nil {
				return err
			}
			return FinishServiceDeploymentProgressing(sqlDB, FinishServiceDeploymentRequest{
				ServiceID:  input.ServiceID,
				TaskID:     input.TaskID,
				LogID:      input.LogID,
				Message:    DeploymentProgressMessage(runtimeState, input.Result.Message),
				ResultJSON: input.ResultJSON,
				NowMillis:  input.NowMillis,
			})
		}
	}
	return FinishServiceDeploymentFailed(sqlDB, FinishServiceDeploymentRequest{
		ServiceID:  input.ServiceID,
		TaskID:     input.TaskID,
		LogID:      input.LogID,
		Code:       input.Result.Code,
		Message:    input.Result.Message,
		ResultJSON: input.ResultJSON,
		NowMillis:  input.NowMillis,
	})
}

func FinishServiceActionOutcome(sqlDB *sql.DB, input ServiceActionOutcomeInput) (ServiceActionOutcomeResult, error) {
	if input.Action == "delete" {
		warning := ""
		if !input.Result.OK {
			warning = firstNonEmpty(input.Result.Message, input.Result.Code, "cleanup failed")
		}
		if err := FinishServiceActionDelete(sqlDB, FinishServiceActionRequest{
			ServiceID:  input.ServiceID,
			TaskID:     input.TaskID,
			LogID:      input.LogID,
			Message:    warning,
			ResultJSON: input.ResultJSON,
			NowMillis:  input.NowMillis,
		}); err != nil {
			return ServiceActionOutcomeResult{}, err
		}
		return ServiceActionOutcomeResult{TaskID: input.TaskID, Status: "deleted"}, nil
	}
	if input.Result.OK {
		if err := FinishServiceActionSuccess(sqlDB, FinishServiceActionRequest{
			ServiceID:  input.ServiceID,
			TaskID:     input.TaskID,
			LogID:      input.LogID,
			Action:     input.Action,
			ResultJSON: input.ResultJSON,
			NowMillis:  input.NowMillis,
		}); err != nil {
			return ServiceActionOutcomeResult{}, err
		}
		return ServiceActionOutcomeResult{TaskID: input.TaskID}, nil
	}
	if err := FinishServiceActionFailed(sqlDB, FinishServiceActionRequest{
		ServiceID: input.ServiceID,
		TaskID:    input.TaskID,
		Action:    input.Action,
		Code:      input.Result.Code,
		Message:   input.Result.Message,
		NowMillis: input.NowMillis,
	}); err != nil {
		return ServiceActionOutcomeResult{}, err
	}
	return ServiceActionOutcomeResult{TaskID: input.TaskID}, nil
}
