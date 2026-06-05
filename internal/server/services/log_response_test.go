package services

import "testing"

func TestServiceLogResponsesFromRecords(t *testing.T) {
	got := ServiceLogResponsesFromRecords([]ServiceLogRecord{{
		Source:    "runtime",
		Message:   "pod started",
		CreatedAt: 1_717_171_717_000,
	}})
	if len(got) != 1 {
		t.Fatalf("len(got)=%d", len(got))
	}
	if got[0].Source != "runtime" || got[0].Message != "pod started" || got[0].Timestamp != formatUnixMillis(1_717_171_717_000) {
		t.Fatalf("unexpected log response: %+v", got[0])
	}
}
