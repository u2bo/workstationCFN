package compute

const ManualNodeUnavailablePolicyKeepWaiting = "keep_waiting"

type SchedulerConfig struct {
	MaxActiveTasks                int64
	MaxActiveTasksPerNode         int64
	QueuedTimeoutSeconds          int64
	SchedulingTimeoutSeconds      int64
	RunningTimeoutSeconds         int64
	OrphanReservationGraceSeconds int64
}

type SchedulerPolicy struct {
	MaxActiveTasks                int64  `json:"max_active_tasks"`
	MaxActiveTasksPerNode         int64  `json:"max_active_tasks_per_node"`
	QueuedTimeoutSeconds          int64  `json:"queued_timeout_seconds"`
	SchedulingTimeoutSeconds      int64  `json:"scheduling_timeout_seconds"`
	RunningTimeoutSeconds         int64  `json:"running_timeout_seconds"`
	OrphanReservationGraceSeconds int64  `json:"orphan_reservation_grace_seconds"`
	ManualNodeSelectionEnabled    bool   `json:"manual_node_selection_enabled"`
	ManualNodeUnavailablePolicy   string `json:"manual_node_unavailable_policy"`
}

type PolicyValidationError struct {
	Message string
}

func (e PolicyValidationError) Error() string {
	return e.Message
}

func DefaultSchedulerConfig() SchedulerConfig {
	return SchedulerConfig{
		MaxActiveTasks:                3,
		MaxActiveTasksPerNode:         1,
		SchedulingTimeoutSeconds:      900,
		OrphanReservationGraceSeconds: 300,
	}
}

func DefaultSchedulerPolicy() SchedulerPolicy {
	config := DefaultSchedulerConfig()
	return SchedulerPolicy{
		MaxActiveTasks:                config.MaxActiveTasks,
		MaxActiveTasksPerNode:         config.MaxActiveTasksPerNode,
		QueuedTimeoutSeconds:          config.QueuedTimeoutSeconds,
		SchedulingTimeoutSeconds:      config.SchedulingTimeoutSeconds,
		RunningTimeoutSeconds:         config.RunningTimeoutSeconds,
		OrphanReservationGraceSeconds: config.OrphanReservationGraceSeconds,
		ManualNodeSelectionEnabled:    true,
		ManualNodeUnavailablePolicy:   ManualNodeUnavailablePolicyKeepWaiting,
	}
}

func SchedulerConfigFromPolicy(policy SchedulerPolicy) SchedulerConfig {
	return SchedulerConfig{
		MaxActiveTasks:                policy.MaxActiveTasks,
		MaxActiveTasksPerNode:         policy.MaxActiveTasksPerNode,
		QueuedTimeoutSeconds:          policy.QueuedTimeoutSeconds,
		SchedulingTimeoutSeconds:      policy.SchedulingTimeoutSeconds,
		RunningTimeoutSeconds:         policy.RunningTimeoutSeconds,
		OrphanReservationGraceSeconds: policy.OrphanReservationGraceSeconds,
	}
}

func ValidateSchedulerPolicy(policy SchedulerPolicy) error {
	if policy.MaxActiveTasks < 0 {
		return PolicyValidationError{Message: "max active tasks cannot be negative"}
	}
	if policy.MaxActiveTasksPerNode < 0 {
		return PolicyValidationError{Message: "max active tasks per node cannot be negative"}
	}
	if policy.QueuedTimeoutSeconds < 0 {
		return PolicyValidationError{Message: "queued timeout seconds cannot be negative"}
	}
	if policy.RunningTimeoutSeconds < 0 {
		return PolicyValidationError{Message: "running timeout seconds cannot be negative"}
	}
	if policy.SchedulingTimeoutSeconds <= 0 {
		return PolicyValidationError{Message: "scheduling timeout seconds must be greater than 0"}
	}
	if policy.OrphanReservationGraceSeconds <= 0 {
		return PolicyValidationError{Message: "orphan reservation grace seconds must be greater than 0"}
	}
	if policy.ManualNodeUnavailablePolicy != ManualNodeUnavailablePolicyKeepWaiting {
		return PolicyValidationError{Message: "unsupported manual node unavailable policy"}
	}
	return nil
}
