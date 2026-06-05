package platform

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestKubeconfigCandidatesDeduplicateCwdAndExecutablePaths(t *testing.T) {
	cwd := filepath.Join("D:", "opc", "WorkstationCFN")
	executable := filepath.Join(cwd, "bin", "server.exe")
	got := KubeconfigCandidates(cwd, executable)
	want := []string{
		filepath.Join(cwd, ".cache", "k3s-kubeconfig.yaml"),
		filepath.Join(cwd, "bin", "k3s-kubeconfig.yaml"),
		filepath.Join(cwd, ".cache", "k3s-kubeconfig.yaml"),
	}
	want = []string{want[0], want[1]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("KubeconfigCandidates()=%#v, want %#v", got, want)
	}
}

func TestKubeconfigFallbackPathPrefersExplicitEnvironment(t *testing.T) {
	calls := 0
	exists := func(string) bool {
		calls++
		return true
	}

	if got := KubeconfigFallbackPath("already-set", "configured", []string{"candidate"}, exists); got != "" {
		t.Fatalf("existing KUBECONFIG should disable fallback, got %q", got)
	}
	if calls != 0 {
		t.Fatalf("exists should not be called when KUBECONFIG is already set")
	}
	if got := KubeconfigFallbackPath("", " configured ", []string{"candidate"}, exists); got != "configured" {
		t.Fatalf("configured fallback=%q", got)
	}
}

func TestKubeconfigFallbackPathUsesFirstExistingCandidate(t *testing.T) {
	candidates := []string{"missing", "found", "later"}
	got := KubeconfigFallbackPath("", "", candidates, func(path string) bool {
		return path == "found"
	})
	if got != "found" {
		t.Fatalf("fallback candidate=%q, want found", got)
	}
}

func TestEnvWithValueReplacesExistingKeyCaseInsensitively(t *testing.T) {
	got := EnvWithValue([]string{"Path=C:\\bin", "KUBECONFIG=old", "OTHER=value", "kubeconfig=duplicate"}, "KUBECONFIG", "new")
	want := []string{"Path=C:\\bin", "KUBECONFIG=new", "OTHER=value"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("EnvWithValue()=%#v, want %#v", got, want)
	}

	got = EnvWithValue([]string{"Path=C:\\bin"}, "KUBECONFIG", "new")
	want = []string{"Path=C:\\bin", "KUBECONFIG=new"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("EnvWithValue() append=%#v, want %#v", got, want)
	}
}

func TestCombinedCommandOutputPreservesStdoutAndStderr(t *testing.T) {
	if got := string(CombinedCommandOutput([]byte("out"), nil)); got != "out" {
		t.Fatalf("stdout only=%q", got)
	}
	if got := string(CombinedCommandOutput(nil, []byte("err"))); got != "err" {
		t.Fatalf("stderr only=%q", got)
	}
	if got := string(CombinedCommandOutput([]byte("out"), []byte("err"))); got != "out\nerr" {
		t.Fatalf("combined=%q", got)
	}
}

func TestKubectlStatusTimeoutFallsBackForInvalidOrNonPositiveValues(t *testing.T) {
	fallback := 3 * time.Second
	if got := KubectlStatusTimeout("", fallback); got != fallback {
		t.Fatalf("blank timeout=%v", got)
	}
	if got := KubectlStatusTimeout("-1s", fallback); got != fallback {
		t.Fatalf("non-positive timeout=%v", got)
	}
	if got := KubectlStatusTimeout("2s", fallback); got != 2*time.Second {
		t.Fatalf("configured timeout=%v", got)
	}
}

func TestK3sNodeNameDetectTimeoutUsesShortDefault(t *testing.T) {
	if got := K3sNodeNameDetectTimeout(""); got != 250*time.Millisecond {
		t.Fatalf("default detect timeout=%v, want 250ms", got)
	}
	if got := K3sNodeNameDetectTimeout("2s"); got != 2*time.Second {
		t.Fatalf("configured detect timeout=%v, want 2s", got)
	}
	if got := K3sNodeNameDetectTimeout("-1s"); got != 250*time.Millisecond {
		t.Fatalf("invalid detect timeout=%v, want 250ms", got)
	}
}
