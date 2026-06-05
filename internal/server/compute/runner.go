package compute

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const TaskNamespace = "workstation-tasks"

type RunSpec struct {
	TaskID          string
	RunID           string
	Attempt         int64
	Name            string
	TemplateID      string
	TaskType        string
	NodeID          string
	NodeSelector    string
	Image           string
	Command         []string
	Env             map[string]any
	Parameters      map[string]any
	ResourceRequest map[string]any
}

type RunnerResult struct {
	OK            bool
	Status        string
	Progress      int64
	CurrentStep   string
	Terminal      bool
	ExternalJobID string
	Result        map[string]any
	Logs          []string
	ErrorCode     string
	ErrorMessage  string
}

type JobRunner interface {
	RunnerType() string
	Submit(context.Context, RunSpec) RunnerResult
	Refresh(context.Context, string) RunnerResult
	Run(context.Context, RunSpec) RunnerResult
	Cancel(context.Context, string) RunnerResult
}

type K3sJobRunner struct {
	DryRun       bool
	PollInterval time.Duration
	Timeout      time.Duration
	NewCommand   func(context.Context, ...string) *exec.Cmd
}

type FakeJobRunner struct{}

type JobManifestRuntimeContext struct {
	Namespace    string
	JobName      string
	NodeSelector string
	Spec         RunSpec
}

func (K3sJobRunner) RunnerType() string {
	return "k3s_job"
}

func (r K3sJobRunner) Submit(ctx context.Context, spec RunSpec) RunnerResult {
	if ctx.Err() != nil {
		return RunnerResult{OK: false, Status: "failed", Terminal: true, ErrorCode: "CONTEXT_CANCELED", ErrorMessage: ctx.Err().Error()}
	}
	namespace := TaskNamespace
	jobName := K3sJobName(spec.TaskID, spec.Attempt)
	externalJobID := ExternalJobID(namespace, jobName)
	result := map[string]any{
		"namespace":     namespace,
		"job_name":      jobName,
		"output_dir":    stringValueOrDefault(spec.Parameters["output_dir"], "/data/output"),
		"task_id":       spec.TaskID,
		"run_id":        spec.RunID,
		"node_id":       spec.NodeID,
		"node_selector": spec.NodeSelector,
	}
	if r.DryRun || os.Getenv("WORKSTATION_DRY_RUN") == "1" {
		return RunnerResult{
			OK:            true,
			Status:        "running",
			Progress:      30,
			CurrentStep:   "k3s job submitted (dry-run)",
			ExternalJobID: externalJobID,
			Result:        result,
			Logs:          []string{"dry-run: k3s job manifest rendered", "dry-run: " + externalJobID},
		}
	}
	manifest := RenderJobManifest(JobManifestContext{
		Namespace:    namespace,
		JobName:      jobName,
		NodeSelector: firstNonEmpty(spec.NodeSelector, spec.NodeID),
		Spec:         spec,
	})
	dir, err := os.MkdirTemp("", "workstation-cfn-task-")
	if err != nil {
		return RunnerResult{OK: false, Status: "failed", Terminal: true, ExternalJobID: externalJobID, Result: result, ErrorCode: "TASK_FAILED", ErrorMessage: err.Error()}
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, jobName+".yaml")
	if err := os.WriteFile(file, []byte(manifest), 0o644); err != nil {
		return RunnerResult{OK: false, Status: "failed", Terminal: true, ExternalJobID: externalJobID, Result: result, ErrorCode: "TASK_FAILED", ErrorMessage: err.Error()}
	}
	applyOut, err := r.command(ctx, "apply", "-f", file).CombinedOutput()
	logs := []string{"kubectl apply -f " + file, strings.TrimSpace(string(applyOut))}
	if err != nil {
		return RunnerResult{
			OK:            false,
			Status:        "failed",
			Terminal:      true,
			ExternalJobID: externalJobID,
			Result:        result,
			Logs:          CompactLines(logs),
			ErrorCode:     "KUBE_JOB_CREATE_FAILED",
			ErrorMessage:  firstNonEmpty(strings.TrimSpace(string(applyOut)), err.Error()),
		}
	}
	return RunnerResult{
		OK:            true,
		Status:        "running",
		Progress:      30,
		CurrentStep:   "k3s job submitted",
		ExternalJobID: externalJobID,
		Result:        result,
		Logs:          CompactLines(logs),
	}
}

func (r K3sJobRunner) Refresh(ctx context.Context, externalJobID string) RunnerResult {
	if ctx.Err() != nil {
		return RunnerResult{OK: false, Status: "running", ExternalJobID: externalJobID, ErrorCode: "CONTEXT_CANCELED", ErrorMessage: ctx.Err().Error()}
	}
	namespace, jobName, ok := ParseExternalJobID(externalJobID)
	if !ok {
		return RunnerResult{OK: false, Status: "failed", Terminal: true, ExternalJobID: externalJobID, ErrorCode: "INVALID_EXTERNAL_JOB_ID", ErrorMessage: "invalid k3s compute job id"}
	}
	result := map[string]any{"namespace": namespace, "job_name": jobName}
	if r.DryRun || os.Getenv("WORKSTATION_DRY_RUN") == "1" {
		return RunnerResult{
			OK:            true,
			Status:        "running",
			Progress:      50,
			CurrentStep:   "k3s job running (dry-run)",
			ExternalJobID: externalJobID,
			Result:        result,
		}
	}
	jobOut, err := r.command(ctx, "get", "job", jobName, "-n", namespace, "-o", "json").CombinedOutput()
	logs := []string{"kubectl get job " + jobName + " -n " + namespace + " -o json"}
	if err != nil {
		logs = append(logs, strings.TrimSpace(string(jobOut)))
		return RunnerResult{
			OK:            false,
			Status:        "running",
			Progress:      50,
			CurrentStep:   "unable to read k3s job status",
			ExternalJobID: externalJobID,
			Result:        result,
			Logs:          CompactLines(logs),
			ErrorCode:     "KUBE_JOB_STATUS_FAILED",
			ErrorMessage:  firstNonEmpty(strings.TrimSpace(string(jobOut)), err.Error()),
		}
	}
	job := ParseJobJSON(jobOut)
	pod := r.podSnapshotForJob(ctx, namespace, jobName)
	if pod.PodName != "" {
		result["pod_name"] = pod.PodName
		result["pod_phase"] = pod.Phase
		if pod.Reason != "" {
			result["pod_reason"] = pod.Reason
		}
		if pod.Message != "" {
			result["pod_message"] = pod.Message
		}
	}
	if job.Complete {
		logs = append(logs, r.jobLogs(ctx, namespace, jobName, 200)...)
		return RunnerResult{
			OK:            true,
			Status:        "succeeded",
			Progress:      100,
			CurrentStep:   "completed",
			Terminal:      true,
			ExternalJobID: externalJobID,
			Result:        result,
			Logs:          append(CompactLines(logs), "k3s job completed: "+jobName),
		}
	}
	if job.Failed || pod.Phase == "Failed" {
		message := firstNonEmpty(job.Message, pod.Message, pod.Reason, "k3s job failed")
		return RunnerResult{
			OK:            false,
			Status:        "failed",
			Progress:      100,
			CurrentStep:   "failed",
			Terminal:      true,
			ExternalJobID: externalJobID,
			Result:        result,
			Logs:          CompactLines(logs),
			ErrorCode:     K3sErrorCode(firstNonEmpty(job.Reason, pod.Reason)),
			ErrorMessage:  message,
		}
	}
	if pod.Reason != "" {
		status, step, progress := PodWaitingTaskState(pod.Reason)
		return RunnerResult{
			OK:            true,
			Status:        status,
			Progress:      progress,
			CurrentStep:   step,
			ExternalJobID: externalJobID,
			Result:        result,
			Logs:          CompactLines(logs),
		}
	}
	if strings.EqualFold(pod.Phase, "Pending") {
		return RunnerResult{OK: true, Status: "scheduling", Progress: 35, CurrentStep: "waiting for pod scheduling", ExternalJobID: externalJobID, Result: result, Logs: CompactLines(logs)}
	}
	if strings.EqualFold(pod.Phase, "Running") {
		return RunnerResult{OK: true, Status: "running", Progress: 70, CurrentStep: "running", ExternalJobID: externalJobID, Result: result, Logs: CompactLines(logs)}
	}
	return RunnerResult{
		OK:            true,
		Status:        "running",
		Progress:      50,
		CurrentStep:   "k3s job running",
		ExternalJobID: externalJobID,
		Result:        result,
	}
}

func (r K3sJobRunner) Run(ctx context.Context, spec RunSpec) RunnerResult {
	if ctx.Err() != nil {
		return RunnerResult{OK: false, ErrorCode: "CONTEXT_CANCELED", ErrorMessage: ctx.Err().Error()}
	}
	namespace := TaskNamespace
	jobName := K3sJobName(spec.TaskID, spec.Attempt)
	externalJobID := ExternalJobID(namespace, jobName)
	result := map[string]any{
		"namespace":     namespace,
		"job_name":      jobName,
		"output_dir":    stringValueOrDefault(spec.Parameters["output_dir"], "/data/output"),
		"task_id":       spec.TaskID,
		"run_id":        spec.RunID,
		"node_id":       spec.NodeID,
		"node_selector": spec.NodeSelector,
	}
	if r.DryRun || os.Getenv("WORKSTATION_DRY_RUN") == "1" {
		return RunnerResult{
			OK:            true,
			ExternalJobID: externalJobID,
			Result:        result,
			Logs:          []string{"dry-run: k3s job manifest rendered", "dry-run: " + externalJobID},
		}
	}
	manifest := RenderJobManifest(JobManifestContext{
		Namespace:    namespace,
		JobName:      jobName,
		NodeSelector: firstNonEmpty(spec.NodeSelector, spec.NodeID),
		Spec:         spec,
	})
	dir, err := os.MkdirTemp("", "workstation-cfn-task-")
	if err != nil {
		return RunnerResult{OK: false, ExternalJobID: externalJobID, Result: result, ErrorCode: "TASK_FAILED", ErrorMessage: err.Error()}
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, jobName+".yaml")
	if err := os.WriteFile(file, []byte(manifest), 0o644); err != nil {
		return RunnerResult{OK: false, ExternalJobID: externalJobID, Result: result, ErrorCode: "TASK_FAILED", ErrorMessage: err.Error()}
	}
	applyOut, err := r.command(ctx, "apply", "-f", file).CombinedOutput()
	logs := []string{"kubectl apply -f " + file, strings.TrimSpace(string(applyOut))}
	if err != nil {
		return RunnerResult{
			OK:            false,
			ExternalJobID: externalJobID,
			Result:        result,
			Logs:          CompactLines(logs),
			ErrorCode:     "KUBE_JOB_CREATE_FAILED",
			ErrorMessage:  firstNonEmpty(strings.TrimSpace(string(applyOut)), err.Error()),
		}
	}
	job, pod, waitLogs := r.waitForJob(ctx, namespace, jobName, spec.TaskID)
	logs = append(logs, waitLogs...)
	if pod.PodName != "" {
		result["pod_name"] = pod.PodName
		result["pod_phase"] = pod.Phase
	}
	if job.Complete {
		containerLogs := r.jobLogs(ctx, namespace, jobName, 200)
		logs = append(logs, containerLogs...)
		return RunnerResult{
			OK:            true,
			ExternalJobID: externalJobID,
			Result:        result,
			Logs:          append(CompactLines(logs), "k3s job completed: "+jobName),
		}
	}
	if job.Failed || pod.Phase == "Failed" || pod.Reason != "" {
		message := firstNonEmpty(job.Message, pod.Message, pod.Reason, "k3s job failed")
		return RunnerResult{
			OK:            false,
			ExternalJobID: externalJobID,
			Result:        result,
			Logs:          CompactLines(logs),
			ErrorCode:     K3sErrorCode(firstNonEmpty(job.Reason, pod.Reason)),
			ErrorMessage:  message,
		}
	}
	return RunnerResult{
		OK:            false,
		ExternalJobID: externalJobID,
		Result:        result,
		Logs:          CompactLines(logs),
		ErrorCode:     "KUBE_JOB_TIMEOUT",
		ErrorMessage:  "k3s job did not finish before timeout",
	}
}

func (r K3sJobRunner) Cancel(ctx context.Context, externalJobID string) RunnerResult {
	if ctx.Err() != nil {
		return RunnerResult{OK: false, ErrorCode: "CONTEXT_CANCELED", ErrorMessage: ctx.Err().Error()}
	}
	namespace, jobName, ok := ParseExternalJobID(externalJobID)
	if !ok {
		return RunnerResult{OK: false, ExternalJobID: externalJobID, ErrorCode: "INVALID_EXTERNAL_JOB_ID", ErrorMessage: "invalid k3s compute job id"}
	}
	if r.DryRun || os.Getenv("WORKSTATION_DRY_RUN") == "1" {
		return RunnerResult{OK: true, ExternalJobID: externalJobID, Result: map[string]any{"canceled": true, "namespace": namespace, "job_name": jobName}}
	}
	out, err := r.command(ctx, "delete", "job", jobName, "-n", namespace, "--ignore-not-found").CombinedOutput()
	if err != nil {
		return RunnerResult{OK: false, ExternalJobID: externalJobID, ErrorCode: "KUBE_JOB_DELETE_FAILED", ErrorMessage: firstNonEmpty(strings.TrimSpace(string(out)), err.Error())}
	}
	return RunnerResult{OK: true, ExternalJobID: externalJobID, Result: map[string]any{"canceled": true, "namespace": namespace, "job_name": jobName}, Logs: CompactLines([]string{strings.TrimSpace(string(out))})}
}

func (FakeJobRunner) RunnerType() string {
	return "fake"
}

func (r FakeJobRunner) Submit(ctx context.Context, spec RunSpec) RunnerResult {
	if ctx.Err() != nil {
		return RunnerResult{OK: false, Status: "failed", Terminal: true, ErrorCode: "CONTEXT_CANCELED", ErrorMessage: ctx.Err().Error()}
	}
	return r.Run(ctx, spec)
}

func (FakeJobRunner) Refresh(ctx context.Context, externalJobID string) RunnerResult {
	if ctx.Err() != nil {
		return RunnerResult{OK: false, Status: "running", ExternalJobID: externalJobID, ErrorCode: "CONTEXT_CANCELED", ErrorMessage: ctx.Err().Error()}
	}
	return RunnerResult{OK: true, Status: "succeeded", Progress: 100, CurrentStep: "completed", Terminal: true, ExternalJobID: externalJobID, Result: map[string]any{"external_job_id": externalJobID}}
}

func (FakeJobRunner) Run(ctx context.Context, spec RunSpec) RunnerResult {
	if ctx.Err() != nil {
		return RunnerResult{OK: false, Status: "failed", Terminal: true, ErrorCode: "CONTEXT_CANCELED", ErrorMessage: ctx.Err().Error()}
	}
	if boolValue(spec.Parameters["simulate_failure"]) {
		return RunnerResult{
			OK:           false,
			Status:       "failed",
			Terminal:     true,
			ErrorCode:    "SIMULATED_FAILURE",
			ErrorMessage: "simulated compute task failure",
			Logs: []string{
				"fake runner accepted task " + spec.TaskID,
				"simulated failure requested by parameters.simulate_failure",
			},
		}
	}
	result := map[string]any{
		"task_id":       spec.TaskID,
		"run_id":        spec.RunID,
		"template_id":   spec.TemplateID,
		"node_id":       spec.NodeID,
		"node_selector": spec.NodeSelector,
	}
	if outputDir := stringValue(spec.Parameters["output_dir"]); outputDir != "" {
		result["output_dir"] = outputDir
	}
	return RunnerResult{
		OK:            true,
		Status:        "succeeded",
		Progress:      100,
		CurrentStep:   "completed",
		Terminal:      true,
		ExternalJobID: "fake-job-" + spec.TaskID,
		Result:        result,
		Logs: []string{
			"fake runner accepted task " + spec.TaskID,
			"fake runner completed task " + spec.TaskID,
		},
	}
}

func (FakeJobRunner) Cancel(ctx context.Context, externalJobID string) RunnerResult {
	if ctx.Err() != nil {
		return RunnerResult{OK: false, ErrorCode: "CONTEXT_CANCELED", ErrorMessage: ctx.Err().Error()}
	}
	return RunnerResult{OK: true, ExternalJobID: externalJobID, Result: map[string]any{"canceled": true}}
}

func (r K3sJobRunner) waitForJob(ctx context.Context, namespace, jobName, taskID string) (JobSnapshot, PodSnapshot, []string) {
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = ParseDurationDefault(os.Getenv("WORKSTATION_COMPUTE_JOB_TIMEOUT"), 30*time.Minute)
	}
	interval := r.PollInterval
	if interval <= 0 {
		interval = ParseDurationDefault(os.Getenv("WORKSTATION_COMPUTE_JOB_POLL_INTERVAL"), 2*time.Second)
	}
	deadline := time.Now().Add(timeout)
	logs := []string{}
	for {
		if ctx.Err() != nil {
			return JobSnapshot{Failed: true, Reason: "CONTEXT_CANCELED", Message: ctx.Err().Error()}, PodSnapshot{}, logs
		}
		jobOut, err := r.command(ctx, "get", "job", jobName, "-n", namespace, "-o", "json").CombinedOutput()
		if err != nil {
			logs = append(logs, strings.TrimSpace(string(jobOut)))
			return JobSnapshot{Failed: true, Reason: "KUBE_JOB_STATUS_FAILED", Message: firstNonEmpty(strings.TrimSpace(string(jobOut)), err.Error())}, PodSnapshot{}, logs
		}
		job := ParseJobJSON(jobOut)
		pod := r.podSnapshot(ctx, namespace, taskID)
		if job.Complete || job.Failed || pod.Phase == "Failed" || pod.Reason != "" {
			return job, pod, logs
		}
		if time.Now().After(deadline) {
			return job, pod, logs
		}
		time.Sleep(interval)
	}
}

func (r K3sJobRunner) podSnapshot(ctx context.Context, namespace, taskID string) PodSnapshot {
	out, err := r.command(ctx, "get", "pods", "-n", namespace, "-l", "workstation.cfn/task-id="+taskID, "-o", "json").CombinedOutput()
	if err != nil {
		return PodSnapshot{}
	}
	snapshot, _ := ParsePodJSON(out)
	return snapshot
}

func (r K3sJobRunner) podSnapshotForJob(ctx context.Context, namespace, jobName string) PodSnapshot {
	for _, selector := range []string{"batch.kubernetes.io/job-name=" + jobName, "job-name=" + jobName} {
		out, err := r.command(ctx, "get", "pods", "-n", namespace, "-l", selector, "-o", "json").CombinedOutput()
		if err != nil {
			continue
		}
		if snapshot, ok := ParsePodJSON(out); ok {
			return snapshot
		}
	}
	return PodSnapshot{}
}

func (r K3sJobRunner) jobLogs(ctx context.Context, namespace, jobName string, tail int) []string {
	if tail <= 0 {
		tail = 200
	}
	out, err := r.command(ctx, "logs", "job/"+jobName, "-n", namespace, "--tail", strconv.Itoa(tail)).CombinedOutput()
	if err != nil {
		return CompactLines([]string{strings.TrimSpace(string(out))})
	}
	return CompactLines(strings.Split(string(out), "\n"))
}

func (r K3sJobRunner) command(ctx context.Context, args ...string) *exec.Cmd {
	if r.NewCommand != nil {
		return r.NewCommand(ctx, args...)
	}
	return exec.CommandContext(ctx, "kubectl", args...)
}

func boolValue(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "true", "yes", "on":
			return true
		}
	case int:
		return v != 0
	case int64:
		return v != 0
	case float64:
		return v != 0
	}
	return false
}

func stringValueOrDefault(value any, fallback string) string {
	if raw := stringValue(value); raw != "" {
		return raw
	}
	return fallback
}
