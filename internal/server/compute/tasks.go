package compute

type Reservation struct {
	CPUMilli    int64
	MemoryBytes int64
	GPUCount    int64
	NPUCount    int64
	Status      string
}

func ValidateTaskPriority(priority int64) error {
	if priority < 1 || priority > 100 {
		return RequestValidationError{Code: "VALIDATION_ERROR", Message: "priority must be between 1 and 100"}
	}
	return nil
}

func ReservationSummary(reservation Reservation) map[string]any {
	return map[string]any{
		"cpu_milli":    reservation.CPUMilli,
		"memory_bytes": reservation.MemoryBytes,
		"gpu_count":    reservation.GPUCount,
		"npu_count":    reservation.NPUCount,
		"status":       reservation.Status,
	}
}

func ReservationSummaryMap(row map[string]any) map[string]any {
	return map[string]any{
		"cpu_milli":    row["cpu_milli"],
		"memory_bytes": row["memory_bytes"],
		"gpu_count":    row["gpu_count"],
		"npu_count":    row["npu_count"],
		"status":       row["status"],
	}
}

func QueuePositionAnchor(createdAt, queuedAt int64, queuedAtValid bool) int64 {
	if queuedAtValid {
		return queuedAt
	}
	return createdAt
}

func QueueWaitSeconds(nowMillis, queuedAt int64, queuedAtValid bool) int64 {
	if !queuedAtValid {
		return 0
	}
	elapsed := nowMillis - queuedAt
	if elapsed < 0 {
		return 0
	}
	return elapsed / 1000
}

func CommandFromJSON(raw string) []string {
	var items []string
	if err := JSONUnmarshal(raw, &items); err != nil {
		return nil
	}
	return items
}

func FirstMap(value map[string]any) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	return value
}

func TimeoutMessage(code string) string {
	switch code {
	case "SCHEDULING_TIMEOUT":
		return "compute task scheduling timed out"
	case "RUNNING_TIMEOUT":
		return "compute task running timed out"
	default:
		return "compute task timed out"
	}
}
