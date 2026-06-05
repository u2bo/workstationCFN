package compute

import (
	"strings"
	"testing"
)

func TestDefaultSchedulerPolicyUsesConfiguredDefaults(t *testing.T) {
	config := DefaultSchedulerConfig()
	if config.MaxActiveTasks != 3 || config.MaxActiveTasksPerNode != 1 || config.SchedulingTimeoutSeconds != 900 || config.OrphanReservationGraceSeconds != 300 {
		t.Fatalf("DefaultSchedulerConfig()=%+v", config)
	}

	policy := DefaultSchedulerPolicy()
	if policy.MaxActiveTasks != config.MaxActiveTasks ||
		policy.MaxActiveTasksPerNode != config.MaxActiveTasksPerNode ||
		policy.SchedulingTimeoutSeconds != config.SchedulingTimeoutSeconds ||
		policy.OrphanReservationGraceSeconds != config.OrphanReservationGraceSeconds ||
		!policy.ManualNodeSelectionEnabled ||
		policy.ManualNodeUnavailablePolicy != ManualNodeUnavailablePolicyKeepWaiting {
		t.Fatalf("DefaultSchedulerPolicy()=%+v config=%+v", policy, config)
	}
}

func TestSchedulerConfigFromPolicyCopiesRuntimeLimits(t *testing.T) {
	policy := SchedulerPolicy{
		MaxActiveTasks:                9,
		MaxActiveTasksPerNode:         4,
		QueuedTimeoutSeconds:          11,
		SchedulingTimeoutSeconds:      22,
		RunningTimeoutSeconds:         33,
		OrphanReservationGraceSeconds: 44,
	}
	config := SchedulerConfigFromPolicy(policy)
	if config.MaxActiveTasks != 9 ||
		config.MaxActiveTasksPerNode != 4 ||
		config.QueuedTimeoutSeconds != 11 ||
		config.SchedulingTimeoutSeconds != 22 ||
		config.RunningTimeoutSeconds != 33 ||
		config.OrphanReservationGraceSeconds != 44 {
		t.Fatalf("SchedulerConfigFromPolicy()=%+v", config)
	}
}

func TestValidateSchedulerPolicyAllowsZeroDisabledTimeouts(t *testing.T) {
	policy := DefaultSchedulerPolicy()
	policy.QueuedTimeoutSeconds = 0
	policy.RunningTimeoutSeconds = 0
	if err := ValidateSchedulerPolicy(policy); err != nil {
		t.Fatalf("ValidateSchedulerPolicy() unexpected error: %v", err)
	}
}

func TestValidateSchedulerPolicyRejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*SchedulerPolicy)
		message string
	}{
		{
			name:    "negative max active",
			mutate:  func(policy *SchedulerPolicy) { policy.MaxActiveTasks = -1 },
			message: "max active tasks cannot be negative",
		},
		{
			name:    "nonpositive scheduling timeout",
			mutate:  func(policy *SchedulerPolicy) { policy.SchedulingTimeoutSeconds = 0 },
			message: "scheduling timeout seconds must be greater than 0",
		},
		{
			name:    "nonpositive orphan grace",
			mutate:  func(policy *SchedulerPolicy) { policy.OrphanReservationGraceSeconds = 0 },
			message: "orphan reservation grace seconds must be greater than 0",
		},
		{
			name:    "unknown manual policy",
			mutate:  func(policy *SchedulerPolicy) { policy.ManualNodeUnavailablePolicy = "unknown" },
			message: "unsupported manual node unavailable policy",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			policy := DefaultSchedulerPolicy()
			tt.mutate(&policy)
			err := ValidateSchedulerPolicy(policy)
			if err == nil || !strings.Contains(err.Error(), tt.message) {
				t.Fatalf("ValidateSchedulerPolicy() error=%v, want %q", err, tt.message)
			}
		})
	}
}
