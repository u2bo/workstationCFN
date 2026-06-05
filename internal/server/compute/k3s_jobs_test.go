package compute

import "testing"

func TestK3sJobNameNormalizesTaskIDAndAttempt(t *testing.T) {
	got := K3sJobName("ctask_abc123", 0)
	if got != "wscfn-task-abc123-1" {
		t.Fatalf("K3sJobName()=%q, want %q", got, "wscfn-task-abc123-1")
	}
}

func TestK3sJobNameSanitizesAndTruncatesID(t *testing.T) {
	got := K3sJobName("ctask_ABC_1234567890_extra", 2)
	if got != "wscfn-task-abc-1234567890-e-2" {
		t.Fatalf("K3sJobName()=%q, want %q", got, "wscfn-task-abc-1234567890-e-2")
	}
}

func TestK3sJobNameFallsBackForBlankAndInvalidID(t *testing.T) {
	if got := K3sJobName("ctask_", 1); got != "wscfn-task-task-1" {
		t.Fatalf("blank task id name=%q", got)
	}
	if got := K3sJobName("ctask_---", 1); got != "wscfn-task-service-1" {
		t.Fatalf("invalid task id name=%q", got)
	}
}

func TestExternalJobIDRoundTrip(t *testing.T) {
	id := ExternalJobID("workstation-tasks", "wscfn-task-abc123-1")
	if id != "k3s:workstation-tasks:wscfn-task-abc123-1" {
		t.Fatalf("ExternalJobID()=%q", id)
	}
	namespace, jobName, ok := ParseExternalJobID(id)
	if !ok || namespace != "workstation-tasks" || jobName != "wscfn-task-abc123-1" {
		t.Fatalf("ParseExternalJobID()=(%q,%q,%v)", namespace, jobName, ok)
	}
}

func TestParseExternalJobIDRejectsInvalidValues(t *testing.T) {
	for _, value := range []string{
		"",
		"docker:ns:job",
		"k3s::job",
		"k3s:ns:",
		"k3s:ns:job:extra",
	} {
		if namespace, jobName, ok := ParseExternalJobID(value); ok {
			t.Fatalf("ParseExternalJobID(%q)=(%q,%q,true), want false", value, namespace, jobName)
		}
	}
}
