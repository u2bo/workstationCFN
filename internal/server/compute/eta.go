package compute

import (
	"database/sql"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ETAStatus string

const (
	ETAStatusEstimated        ETAStatus = "estimated"
	ETAStatusInsufficientData ETAStatus = "insufficient_data"
	ETAStatusBlocked          ETAStatus = "blocked"
	ETAStatusNotApplicable    ETAStatus = "not_applicable"
	ETAStatusUnknown          ETAStatus = "unknown"
)

type ETAResult struct {
	Status                  ETAStatus
	QueuePosition           *int64
	EstimatedWaitSecondsMin *int64
	EstimatedWaitSecondsMax *int64
	EstimatedStartAtMin     *string
	EstimatedStartAtMax     *string
	Confidence              string
	Basis                   []string
	BlockingReason          string
}

type ETAEstimator struct {
	DB        *sql.DB
	NowMillis func() int64
}

func (r ETAResult) Map() map[string]any {
	item := map[string]any{
		"status": string(r.Status),
	}
	if r.QueuePosition != nil {
		item["queue_position"] = *r.QueuePosition
	}
	if r.EstimatedWaitSecondsMin != nil {
		item["estimated_wait_seconds_min"] = *r.EstimatedWaitSecondsMin
	}
	if r.EstimatedWaitSecondsMax != nil {
		item["estimated_wait_seconds_max"] = *r.EstimatedWaitSecondsMax
	}
	if r.EstimatedStartAtMin != nil {
		item["estimated_start_at_min"] = *r.EstimatedStartAtMin
	}
	if r.EstimatedStartAtMax != nil {
		item["estimated_start_at_max"] = *r.EstimatedStartAtMax
	}
	if strings.TrimSpace(r.Confidence) != "" {
		item["confidence"] = r.Confidence
	}
	if len(r.Basis) > 0 {
		item["basis"] = r.Basis
	}
	if strings.TrimSpace(r.BlockingReason) != "" {
		item["blocking_reason"] = r.BlockingReason
	}
	return item
}

func (e ETAEstimator) Estimate(task ComputeTaskRecord) ETAResult {
	if !etaAppliesToStatus(task.Status) {
		return ETAResult{Status: ETAStatusNotApplicable}
	}
	if reason := etaBlockingReason(task); reason != "" {
		return ETAResult{
			Status:         ETAStatusBlocked,
			QueuePosition:  e.queuePosition(task),
			Confidence:     "low",
			BlockingReason: reason,
			Basis:          []string{"当前任务存在调度阻塞原因"},
		}
	}
	samples := e.durationSamples(task)
	if len(samples) == 0 {
		return ETAResult{
			Status:        ETAStatusInsufficientData,
			QueuePosition: e.queuePosition(task),
			Confidence:    "low",
			Basis:         []string{"暂无可用的历史成功任务耗时"},
		}
	}

	position := e.queuePosition(task)
	queuePosition := int64(1)
	if position != nil && *position > 0 {
		queuePosition = *position
	}
	concurrency, concurrencyKnown := e.queueConcurrency(task.QueueID)
	activeCount := e.activeTasksInQueue(task.QueueID)
	waves := etaWaitingWaves(queuePosition, activeCount, concurrency)
	p50 := etaPercentileSeconds(samples, 0.50)
	p90 := etaPercentileSeconds(samples, 0.90)
	waitMin := p50 * waves
	waitMax := p90 * waves
	if waitMax < waitMin {
		waitMax = waitMin
	}
	startMin := isoMillis(e.nowMillis() + waitMin*1000)
	startMax := isoMillis(e.nowMillis() + waitMax*1000)
	confidence := etaConfidence(len(samples), concurrencyKnown)
	basis := []string{
		"前方 " + strconv.FormatInt(maxInt64(queuePosition-1, 0), 10) + " 个任务",
		"队列并发上限 " + strconv.FormatInt(concurrency, 10),
		"历史成功任务样本 " + strconv.Itoa(len(samples)) + " 个",
	}
	if !concurrencyKnown {
		basis = append(basis, "队列并发未知，按 1 估算")
	}
	return ETAResult{
		Status:                  ETAStatusEstimated,
		QueuePosition:           position,
		EstimatedWaitSecondsMin: &waitMin,
		EstimatedWaitSecondsMax: &waitMax,
		EstimatedStartAtMin:     &startMin,
		EstimatedStartAtMax:     &startMax,
		Confidence:              confidence,
		Basis:                   basis,
	}
}

func (e ETAEstimator) nowMillis() int64 {
	if e.NowMillis != nil {
		return e.NowMillis()
	}
	return time.Now().UnixMilli()
}

func etaAppliesToStatus(status string) bool {
	switch status {
	case "queued", "scheduling", "blocked":
		return true
	default:
		return false
	}
}

func (e ETAEstimator) queuePosition(task ComputeTaskRecord) *int64 {
	if e.DB == nil || strings.TrimSpace(task.QueueID) == "" {
		return nil
	}
	queuedAt := QueuePositionAnchor(task.CreatedAt, pointerInt64Value(task.QueuedAt), task.QueuedAt != nil)
	ahead, err := CountQueuedComputeTasksBefore(e.DB, QueuePositionRequest{
		QueueID:  task.QueueID,
		Priority: task.Priority,
		QueuedAt: queuedAt,
		TaskID:   task.ID,
	})
	if err != nil {
		return nil
	}
	position := ahead + 1
	return &position
}

func (e ETAEstimator) queueConcurrency(queueID string) (int64, bool) {
	if e.DB == nil || strings.TrimSpace(queueID) == "" {
		return 1, false
	}
	queue, err := GetComputeQueue(e.DB, queueID)
	if err != nil || queue.MaxActiveTasks <= 0 {
		return 1, false
	}
	return queue.MaxActiveTasks, true
}

func (e ETAEstimator) activeTasksInQueue(queueID string) int64 {
	if e.DB == nil || strings.TrimSpace(queueID) == "" {
		return 0
	}
	count, err := CountActiveComputeTasksByQueue(e.DB, queueID)
	if err != nil || count < 0 {
		return 0
	}
	return count
}

func (e ETAEstimator) durationSamples(task ComputeTaskRecord) []int64 {
	for _, query := range []etaDurationQuery{
		{where: "template_id = ?", arg: task.TemplateID},
		{where: "task_type = ?", arg: task.TaskType},
		{where: "queue_id = ?", arg: task.QueueID},
	} {
		if strings.TrimSpace(query.arg) == "" {
			continue
		}
		samples := e.queryDurationSamples(query.where, query.arg, task.ID)
		if len(samples) > 0 {
			return samples
		}
	}
	return nil
}

type etaDurationQuery struct {
	where string
	arg   string
}

func (e ETAEstimator) queryDurationSamples(where, arg, taskID string) []int64 {
	if e.DB == nil {
		return nil
	}
	rows, err := e.DB.Query(`
SELECT started_at, finished_at
FROM compute_tasks
WHERE deleted_at IS NULL
  AND status = 'succeeded'
  AND started_at IS NOT NULL
  AND finished_at IS NOT NULL
  AND finished_at > started_at
  AND id <> ?
  AND `+where+`
ORDER BY finished_at DESC
LIMIT 20
`, taskID, arg)
	if err != nil {
		return nil
	}
	defer rows.Close()
	samples := []int64{}
	for rows.Next() {
		var startedAt int64
		var finishedAt int64
		if err := rows.Scan(&startedAt, &finishedAt); err != nil {
			return nil
		}
		seconds := (finishedAt - startedAt) / 1000
		if seconds > 0 {
			samples = append(samples, seconds)
		}
	}
	return samples
}

func etaPercentileSeconds(samples []int64, percentile float64) int64 {
	if len(samples) == 0 {
		return 0
	}
	values := append([]int64(nil), samples...)
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	index := int(math.Ceil(percentile*float64(len(values)))) - 1
	if index < 0 {
		index = 0
	}
	if index >= len(values) {
		index = len(values) - 1
	}
	return values[index]
}

func etaWaitingWaves(queuePosition, activeCount, concurrency int64) int64 {
	if concurrency <= 0 {
		concurrency = 1
	}
	waitingSlots := activeCount + maxInt64(queuePosition-1, 0)
	if waitingSlots <= 0 {
		return 0
	}
	return (waitingSlots + concurrency - 1) / concurrency
}

func etaConfidence(sampleCount int, concurrencyKnown bool) string {
	if sampleCount >= 3 && concurrencyKnown {
		return "high"
	}
	if sampleCount >= 3 {
		return "medium"
	}
	if sampleCount > 0 && concurrencyKnown {
		return "medium"
	}
	return "low"
}

func etaBlockingReason(task ComputeTaskRecord) string {
	for _, value := range []string{task.ErrorCode, task.ErrorMessage} {
		if etaHardBlockingReason(value) {
			return strings.TrimSpace(value)
		}
	}
	data := JSONMap(task.ScheduleResultJSON)
	for _, path := range [][]string{
		{"governance", "blocked_by"},
		{"queue", "blocked_by"},
		{"quota", "blocked_by"},
		{"resources", "reason"},
		{"pool", "blocked_by"},
	} {
		if value := nestedString(data, path...); etaHardBlockingReason(value) {
			return value
		}
	}
	return ""
}

func etaHardBlockingReason(value string) bool {
	reason := strings.TrimSpace(value)
	if reason == "" {
		return false
	}
	switch reason {
	case "CONCURRENCY_LIMIT", "NODE_CONCURRENCY_LIMIT", "QUEUE_CONCURRENCY_LIMIT":
		return false
	case "QUEUE_PAUSED", "QUEUE_POOL_CONFLICT":
		return true
	}
	return strings.HasPrefix(reason, "QUOTA_") ||
		strings.HasPrefix(reason, "POOL_") ||
		strings.Contains(reason, "UNAVAILABLE") ||
		strings.Contains(reason, "INSUFFICIENT")
}

func nestedString(data map[string]any, path ...string) string {
	var current any = data
	for _, key := range path {
		record, ok := current.(map[string]any)
		if !ok {
			return ""
		}
		current = record[key]
	}
	value, ok := current.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(value)
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
