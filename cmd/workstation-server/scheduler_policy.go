package main

import (
	"context"
	"net/http"
	"time"

	servercompute "workstation-cfn/internal/server/compute"
)

const (
	computeSchedulerPolicySettingKey       = "compute_scheduler_policy"
	manualNodeUnavailablePolicyKeepWaiting = servercompute.ManualNodeUnavailablePolicyKeepWaiting
)

type computeSchedulerPolicy = servercompute.SchedulerPolicy

func defaultComputeSchedulerPolicy() computeSchedulerPolicy {
	return servercompute.DefaultSchedulerPolicy()
}

func computeSchedulerPolicyConfig(policy computeSchedulerPolicy) computeSchedulerConfig {
	return servercompute.SchedulerConfigFromPolicy(policy)
}

func (a *app) loadComputeSchedulerPolicy(ctx context.Context) (computeSchedulerPolicy, error) {
	return servercompute.LoadSchedulerPolicy(ctx, a.sqlDB, computeSchedulerPolicySettingKey, defaultComputeSchedulerPolicy())
}

func validateComputeSchedulerPolicy(policy computeSchedulerPolicy) error {
	if err := servercompute.ValidateSchedulerPolicy(policy); err != nil {
		return httpError{status: http.StatusBadRequest, code: "VALIDATION_ERROR", message: err.Error()}
	}
	return nil
}

func (a *app) saveComputeSchedulerPolicy(ctx context.Context, policy computeSchedulerPolicy, userID string) error {
	if err := validateComputeSchedulerPolicy(policy); err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	return servercompute.SaveSchedulerPolicy(ctx, a.sqlDB, computeSchedulerPolicySettingKey, policy, userID, now)
}
