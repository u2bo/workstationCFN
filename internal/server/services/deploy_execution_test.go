package services

import "testing"

func TestFinishDeploymentOutcomeMarksProgressingWhenRuntimeStillPending(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)

	err := FinishDeploymentOutcome(sqlDB, DeploymentOutcomeInput{
		ServiceID:  "svc_1",
		TaskID:     "task_1",
		LogID:      "log_progress",
		RuntimeID:  "rt_1",
		Result:     DeployResult{OK: false, Code: "KUBE_ROLLOUT_FAILED", Message: "timed out waiting for rollout to finish"},
		ResultJSON: `{"ok":false}`,
		Observation: &RuntimeObservation{
			Phase:   "Pending",
			Ready:   false,
			Reason:  "ContainerCreating",
			Message: "pulling image",
		},
		NowMillis: 7000,
	})
	if err != nil {
		t.Fatalf("finish deployment outcome: %v", err)
	}

	assertServiceDeploymentState(t, sqlDB, "deploying", "checking", "", 7000)
	assertDeployTaskState(t, sqlDB, "running", 70, "ContainerCreating: pulling image", `{"ok":false}`, "", "", 0)
}

func TestFinishDeploymentOutcomeMarksFailedWhenRuntimeIsTerminal(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)

	err := FinishDeploymentOutcome(sqlDB, DeploymentOutcomeInput{
		ServiceID:  "svc_1",
		TaskID:     "task_1",
		LogID:      "log_failed",
		Result:     DeployResult{OK: false, Code: "KUBE_APPLY_FAILED", Message: "apply failed"},
		ResultJSON: `{"ok":false}`,
		NowMillis:  7100,
	})
	if err != nil {
		t.Fatalf("finish deployment outcome: %v", err)
	}

	assertServiceDeploymentState(t, sqlDB, "abnormal", "failing", "apply failed", 7100)
	assertDeployTaskState(t, sqlDB, "failed", 100, "deployment failed", `{"ok":false}`, "KUBE_APPLY_FAILED", "apply failed", 7100)
}

func TestFinishServiceActionOutcomeHandlesDeleteAndFailure(t *testing.T) {
	t.Run("delete", func(t *testing.T) {
		sqlDB := newDeploymentStoreTestDB(t)
		seedDeploymentStoreServiceAndTask(t, sqlDB)
		if err := CreateServiceActionTask(sqlDB, ServiceActionTaskRequest{
			TaskID:    "task_delete",
			ServiceID: "svc_1",
			Action:    "delete",
			CreatedBy: "usr_admin",
			NowMillis: 7100,
		}); err != nil {
			t.Fatalf("create action task: %v", err)
		}

		outcome, err := FinishServiceActionOutcome(sqlDB, ServiceActionOutcomeInput{
			ServiceID:  "svc_1",
			TaskID:     "task_delete",
			LogID:      "log_delete",
			Action:     "delete",
			Result:     DeployResult{OK: false, Code: "DELETE_FAILED", Message: "cleanup timeout"},
			ResultJSON: `{"ok":false}`,
			NowMillis:  7200,
		})
		if err != nil {
			t.Fatalf("finish service action delete: %v", err)
		}
		if outcome.Status != "deleted" {
			t.Fatalf("unexpected delete outcome: %+v", outcome)
		}
	})

	t.Run("failure", func(t *testing.T) {
		sqlDB := newDeploymentStoreTestDB(t)
		seedDeploymentStoreServiceAndTask(t, sqlDB)
		if err := CreateServiceActionTask(sqlDB, ServiceActionTaskRequest{
			TaskID:    "task_fail",
			ServiceID: "svc_1",
			Action:    "restart",
			CreatedBy: "usr_admin",
			NowMillis: 7200,
		}); err != nil {
			t.Fatalf("create action task: %v", err)
		}

		outcome, err := FinishServiceActionOutcome(sqlDB, ServiceActionOutcomeInput{
			ServiceID: "svc_1",
			TaskID:    "task_fail",
			Action:    "restart",
			Result:    DeployResult{OK: false, Code: "RESTART_FAILED", Message: "restart failed"},
			NowMillis: 7300,
		})
		if err != nil {
			t.Fatalf("finish service action fail: %v", err)
		}
		if outcome.TaskID != "task_fail" || outcome.Status != "" {
			t.Fatalf("unexpected failed action outcome: %+v", outcome)
		}
	})
}
