package compute

import (
	"reflect"
	"testing"
)

func TestValidateTaskPriorityAllowsInclusiveRange(t *testing.T) {
	for _, priority := range []int64{1, 50, 100} {
		if err := ValidateTaskPriority(priority); err != nil {
			t.Fatalf("ValidateTaskPriority(%d) unexpected error: %v", priority, err)
		}
	}
}

func TestValidateTaskPriorityRejectsOutOfRangeValues(t *testing.T) {
	for _, priority := range []int64{0, 101, -1} {
		err := ValidateTaskPriority(priority)
		if err == nil || err.Error() != "priority must be between 1 and 100" {
			t.Fatalf("ValidateTaskPriority(%d) error=%v", priority, err)
		}
	}
}

func TestReservationSummaryUsesResourceFieldsAndStatus(t *testing.T) {
	got := ReservationSummary(Reservation{
		CPUMilli:    1000,
		MemoryBytes: 4096,
		GPUCount:    1,
		NPUCount:    2,
		Status:      "active",
	})
	want := map[string]any{
		"cpu_milli":    int64(1000),
		"memory_bytes": int64(4096),
		"gpu_count":    int64(1),
		"npu_count":    int64(2),
		"status":       "active",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ReservationSummary()=%#v, want %#v", got, want)
	}
}

func TestReservationSummaryMapUsesExistingRowShape(t *testing.T) {
	row := map[string]any{
		"id":           "reservation_1",
		"cpu_milli":    int64(500),
		"memory_bytes": int64(2048),
		"gpu_count":    int64(0),
		"npu_count":    int64(1),
		"status":       "released",
	}
	got := ReservationSummaryMap(row)
	want := map[string]any{
		"cpu_milli":    int64(500),
		"memory_bytes": int64(2048),
		"gpu_count":    int64(0),
		"npu_count":    int64(1),
		"status":       "released",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ReservationSummaryMap()=%#v, want %#v", got, want)
	}
}

func TestQueuePositionAnchorUsesQueuedAtWhenPresent(t *testing.T) {
	if got := QueuePositionAnchor(1000, 2000, true); got != 2000 {
		t.Fatalf("QueuePositionAnchor()=%d, want 2000", got)
	}
	if got := QueuePositionAnchor(1000, 0, false); got != 1000 {
		t.Fatalf("QueuePositionAnchor()=%d, want 1000", got)
	}
}

func TestQueueWaitSecondsUsesQueuedAtAndClampsFutureTimes(t *testing.T) {
	if got := QueueWaitSeconds(10_000, 4_500, true); got != 5 {
		t.Fatalf("QueueWaitSeconds()=%d, want 5", got)
	}
	if got := QueueWaitSeconds(10_000, 0, false); got != 0 {
		t.Fatalf("QueueWaitSeconds(no queued_at)=%d, want 0", got)
	}
	if got := QueueWaitSeconds(10_000, 20_000, true); got != 0 {
		t.Fatalf("QueueWaitSeconds(future)=%d, want 0", got)
	}
}

func TestCommandFromJSONParsesStringListAndRejectsInvalidPayload(t *testing.T) {
	got := CommandFromJSON(`["sh","-lc","echo ok"]`)
	if !reflect.DeepEqual(got, []string{"sh", "-lc", "echo ok"}) {
		t.Fatalf("CommandFromJSON(valid)=%#v", got)
	}
	if got := CommandFromJSON(`not json`); got != nil {
		t.Fatalf("CommandFromJSON(invalid)=%#v, want nil", got)
	}
	if got := CommandFromJSON(`{"cmd":"echo"}`); got != nil {
		t.Fatalf("CommandFromJSON(non-list)=%#v, want nil", got)
	}
}

func TestFirstMapReturnsEmptyMapForNil(t *testing.T) {
	if got := FirstMap(nil); len(got) != 0 {
		t.Fatalf("FirstMap(nil)=%#v, want empty", got)
	}
	input := map[string]any{"ok": true}
	if got := FirstMap(input); !reflect.DeepEqual(got, input) {
		t.Fatalf("FirstMap(input)=%#v, want %#v", got, input)
	}
}

func TestTimeoutMessageMapsKnownCodes(t *testing.T) {
	cases := map[string]string{
		"SCHEDULING_TIMEOUT": "compute task scheduling timed out",
		"RUNNING_TIMEOUT":    "compute task running timed out",
		"OTHER_TIMEOUT":      "compute task timed out",
	}
	for code, expected := range cases {
		if got := TimeoutMessage(code); got != expected {
			t.Fatalf("TimeoutMessage(%q)=%q, want %q", code, got, expected)
		}
	}
}
