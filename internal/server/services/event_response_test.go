package services

import "testing"

func TestServiceEventResponsesFromRecords(t *testing.T) {
	got := ServiceEventResponsesFromRecords([]ServiceEventRecord{{
		ID:         "evt_1",
		ServiceID:  "svc_1",
		NodeID:     "node_1",
		Severity:   "warning",
		Reason:     "IMAGE_PULL_BACKOFF",
		Message:    "pulling image",
		Source:     "runtime",
		OccurredAt: 1_717_171_717_000,
	}})
	if len(got) != 1 {
		t.Fatalf("len(got)=%d", len(got))
	}
	if got[0].ID != "evt_1" || got[0].ServiceID != "svc_1" || got[0].OccurredAt != formatUnixMillis(1_717_171_717_000) {
		t.Fatalf("unexpected event response: %+v", got[0])
	}
}
