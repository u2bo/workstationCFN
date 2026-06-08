package compute

import (
	"database/sql"
	"strconv"
	"testing"

	_ "modernc.org/sqlite"
)

func TestCountActiveReservationsForNodeCountsOnlyActiveReservations(t *testing.T) {
	sqlDB := newReservationReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_task_reservations (id, node_id, status) VALUES ('res_active_1', 'node_1', 'active')`,
		`INSERT INTO compute_task_reservations (id, node_id, status) VALUES ('res_active_2', 'node_1', 'active')`,
		`INSERT INTO compute_task_reservations (id, node_id, status) VALUES ('res_released', 'node_1', 'released')`,
		`INSERT INTO compute_task_reservations (id, node_id, status) VALUES ('res_other_node', 'node_2', 'active')`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed reservation: %v", err)
		}
	}

	got, err := CountActiveReservationsForNode(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("count active reservations: %v", err)
	}
	if got != 2 {
		t.Fatalf("unexpected active reservation count: %d", got)
	}
}

func TestListActiveReservationsReturnsNewestActiveReservations(t *testing.T) {
	sqlDB := newActiveReservationReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_old', 'task_1', NULL, 'node_1', 'active', 1000, 2048, 1, 0, 'scheduled', 1000, 1000, 1000)`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_new', 'task_2', 'run_2', 'node_2', 'active', 2000, 4096, 0, 1, NULL, 2000, 2000, 2000)`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, released_at, created_at, updated_at) VALUES ('res_released', 'task_3', 'run_3', 'node_3', 'released', 3000, 8192, 0, 0, 'done', 3000, 3500, 3000, 3000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed reservation: %v", err)
		}
	}

	got, err := ListActiveReservations(sqlDB)
	if err != nil {
		t.Fatalf("list active reservations: %v", err)
	}
	if len(got) != 2 || got[0].ID != "res_new" || got[1].ID != "res_old" {
		t.Fatalf("unexpected active reservations: %+v", got)
	}
	if got[0].RunID != "run_2" || got[0].Reason != "" || got[1].RunID != "" || got[1].Reason != "scheduled" {
		t.Fatalf("unexpected nullable fields: %+v", got)
	}
}

func TestListActiveReservationsForNodeReturnsOnlyNodeActiveReservations(t *testing.T) {
	sqlDB := newActiveReservationReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_old', 'task_1', NULL, 'node_1', 'active', 1000, 2048, 1, 0, 'scheduled', 1000, 1000, 1000)`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_new', 'task_2', 'run_2', 'node_1', 'active', 2000, 4096, 0, 1, NULL, 2000, 2000, 2000)`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_other_node', 'task_3', NULL, 'node_2', 'active', 3000, 8192, 0, 0, 'other', 3000, 3000, 3000)`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, released_at, created_at, updated_at) VALUES ('res_released', 'task_4', NULL, 'node_1', 'released', 4000, 16384, 0, 0, 'done', 4000, 4500, 4000, 4000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed node reservation: %v", err)
		}
	}

	got, err := ListActiveReservationsForNode(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("list active reservations for node: %v", err)
	}
	if len(got) != 2 || got[0].ID != "res_old" || got[1].ID != "res_new" {
		t.Fatalf("unexpected node reservations: %+v", got)
	}
}

func TestComputePoolDeleteReferencesCountsQueuesServicesAndTasks(t *testing.T) {
	sqlDB := newComputePoolReferenceReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_queues (id, compute_pool_id) VALUES ('queue_1', 'pool_1')`,
		`INSERT INTO compute_queues (id, compute_pool_id) VALUES ('queue_other', 'pool_2')`,
		`INSERT INTO service_instances (id, pool_id, deleted_at) VALUES ('svc_1', 'pool_1', NULL)`,
		`INSERT INTO service_instances (id, pool_id, deleted_at) VALUES ('svc_deleted', 'pool_1', 1000)`,
		`INSERT INTO compute_tasks (id, pool_id, status, deleted_at, created_at) VALUES ('task_1', 'pool_1', 'running', NULL, 1000)`,
		`INSERT INTO compute_tasks (id, pool_id, status, deleted_at, created_at) VALUES ('task_deleted', 'pool_1', 'running', 2000, 2000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed reference: %v", err)
		}
	}

	got, err := ComputePoolDeleteReferences(sqlDB, "pool_1")
	if err != nil {
		t.Fatalf("compute pool delete references: %v", err)
	}
	if got.QueueCount != 1 || got.ServiceCount != 1 || got.TaskCount != 1 {
		t.Fatalf("unexpected references: %+v", got)
	}
}

func TestCountActiveTasksForPoolUsesSchedulingPullingAndRunningOnly(t *testing.T) {
	sqlDB := newComputePoolReferenceReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_tasks (id, pool_id, status, deleted_at, created_at) VALUES ('task_scheduling', 'pool_1', 'scheduling', NULL, 1000)`,
		`INSERT INTO compute_tasks (id, pool_id, status, deleted_at, created_at) VALUES ('task_pulling', 'pool_1', 'pulling', NULL, 2000)`,
		`INSERT INTO compute_tasks (id, pool_id, status, deleted_at, created_at) VALUES ('task_running', 'pool_1', 'running', NULL, 3000)`,
		`INSERT INTO compute_tasks (id, pool_id, status, deleted_at, created_at) VALUES ('task_succeeded', 'pool_1', 'succeeded', NULL, 4000)`,
		`INSERT INTO compute_tasks (id, pool_id, status, deleted_at, created_at) VALUES ('task_deleted', 'pool_1', 'running', 5000, 5000)`,
		`INSERT INTO compute_tasks (id, pool_id, status, deleted_at, created_at) VALUES ('task_other', 'pool_2', 'running', NULL, 6000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed task: %v", err)
		}
	}

	got, err := CountActiveTasksForPool(sqlDB, "pool_1")
	if err != nil {
		t.Fatalf("count active tasks for pool: %v", err)
	}
	if got != 3 {
		t.Fatalf("unexpected active task count: %d", got)
	}
}

func TestListActiveReservationsForPoolReturnsPoolNodeReservations(t *testing.T) {
	sqlDB := newPoolReservationReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_pool_nodes (pool_id, node_id) VALUES ('pool_1', 'node_1')`,
		`INSERT INTO compute_pool_nodes (pool_id, node_id) VALUES ('pool_1', 'node_2')`,
		`INSERT INTO compute_pool_nodes (pool_id, node_id) VALUES ('pool_2', 'node_3')`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_new', 'task_2', 'run_2', 'node_2', 'active', 2000, 4096, 0, 1, NULL, 2000, 2000, 2000)`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_old', 'task_1', NULL, 'node_1', 'active', 1000, 2048, 1, 0, 'scheduled', 1000, 1000, 1000)`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_other_pool', 'task_3', NULL, 'node_3', 'active', 3000, 8192, 0, 0, 'other', 3000, 3000, 3000)`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, released_at, created_at, updated_at) VALUES ('res_released', 'task_4', NULL, 'node_1', 'released', 4000, 16384, 0, 0, 'done', 4000, 4500, 4000, 4000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed pool reservation: %v", err)
		}
	}

	got, err := ListActiveReservationsForPool(sqlDB, "pool_1")
	if err != nil {
		t.Fatalf("list active reservations for pool: %v", err)
	}
	if len(got) != 2 || got[0].ID != "res_old" || got[1].ID != "res_new" {
		t.Fatalf("unexpected pool reservations: %+v", got)
	}
}

func TestListRecentTasksForPoolReturnsNewestNonDeletedTasks(t *testing.T) {
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
		computeTaskInsertSQL("task_old", "pool_1", "queued", 1000, "queue_1", "node_1", "run old"),
		computeTaskInsertSQL("task_new", "pool_1", "running", 3000, "queue_1", "", "run new"),
		computeTaskInsertSQL("task_other_pool", "pool_2", "running", 4000, "queue_2", "", "other"),
		computeTaskInsertSQL("task_deleted", "pool_1", "running", 5000, "queue_1", "", "deleted"),
		`UPDATE compute_tasks SET deleted_at = 6000 WHERE id = 'task_deleted'`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed compute task: %v", err)
		}
	}

	got, err := ListRecentTasksForPool(sqlDB, "pool_1", 10)
	if err != nil {
		t.Fatalf("list recent tasks for pool: %v", err)
	}
	if len(got) != 2 || got[0].ID != "task_new" || got[1].ID != "task_old" {
		t.Fatalf("unexpected recent tasks: %+v", got)
	}
	if got[0].NodeID != "" || got[1].NodeID != "node_1" || got[0].CurrentStep != "run new" || got[0].QueueID != "queue_1" {
		t.Fatalf("unexpected task nullable fields: %+v", got)
	}
}

func TestListComputeTasksAndGetComputeTaskUseNonDeletedTasks(t *testing.T) {
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
		computeTaskInsertSQL("task_old", "pool_1", "queued", 1000, "queue_1", "", "old"),
		computeTaskInsertSQL("task_new", "pool_1", "running", 3000, "queue_1", "node_1", "new"),
		computeTaskInsertSQL("task_deleted", "pool_1", "failed", 4000, "queue_1", "", "deleted"),
		`UPDATE compute_tasks SET deleted_at = 5000 WHERE id = 'task_deleted'`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed compute task list: %v", err)
		}
	}

	got, err := ListComputeTasks(sqlDB, 10, 0)
	if err != nil {
		t.Fatalf("list compute tasks: %v", err)
	}
	task, err := GetComputeTask(sqlDB, "task_new")
	if err != nil {
		t.Fatalf("get compute task: %v", err)
	}

	if len(got) != 2 || got[0].ID != "task_new" || got[1].ID != "task_old" {
		t.Fatalf("unexpected compute tasks: %+v", got)
	}
	if task.ID != "task_new" || task.NodeID != "node_1" || task.CurrentStep != "new" {
		t.Fatalf("unexpected compute task detail: %+v", task)
	}
}

func TestComputeTaskTemplateReadModelsReturnEnabledTemplates(t *testing.T) {
	sqlDB := newComputeTaskTemplateReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_task_templates (id, name, type, version, description, default_image, parameters_schema_json, default_values_json, resource_requirements_json, enabled, created_at, updated_at) VALUES ('tmpl_enabled', 'LLM Batch', 'llm_batch', '1.0', 'desc', 'image:v1', '[]', '{"name":"job"}', '{"cpu":1}', 1, 1000, 1000)`,
		`INSERT INTO compute_task_templates (id, name, type, version, description, default_image, parameters_schema_json, default_values_json, resource_requirements_json, enabled, created_at, updated_at) VALUES ('tmpl_disabled', 'Disabled', 'llm_batch', '1.0', NULL, 'image:v1', '[]', '{}', '{}', 0, 1000, 1000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed task template: %v", err)
		}
	}

	templates, err := ListComputeTaskTemplates(sqlDB)
	if err != nil {
		t.Fatalf("list compute task templates: %v", err)
	}
	template, err := GetComputeTaskTemplate(sqlDB, "tmpl_enabled")
	if err != nil {
		t.Fatalf("get compute task template: %v", err)
	}

	if len(templates) != 1 || templates[0].ID != "tmpl_enabled" || template.DefaultImage != "image:v1" || template.Description != "desc" {
		t.Fatalf("unexpected task templates: list=%+v get=%+v", templates, template)
	}
}

func TestCountQueuedComputeTasksBeforeHonorsQueuePriorityAndAnchor(t *testing.T) {
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
		computeTaskInsertSQL("task_high", "pool_1", "queued", 1000, "queue_1", "", "high"),
		`UPDATE compute_tasks SET priority = 90, queued_at = 1000 WHERE id = 'task_high'`,
		computeTaskInsertSQL("task_same_early", "pool_1", "queued", 1100, "queue_1", "", "same early"),
		`UPDATE compute_tasks SET priority = 50, queued_at = 1100 WHERE id = 'task_same_early'`,
		computeTaskInsertSQL("task_same_late", "pool_1", "queued", 1300, "queue_1", "", "same late"),
		`UPDATE compute_tasks SET priority = 50, queued_at = 1300 WHERE id = 'task_same_late'`,
		computeTaskInsertSQL("task_other_queue", "pool_1", "queued", 900, "queue_2", "", "other"),
		`UPDATE compute_tasks SET priority = 100, queued_at = 900 WHERE id = 'task_other_queue'`,
		computeTaskInsertSQL("task_running", "pool_1", "running", 800, "queue_1", "node_1", "running"),
		`UPDATE compute_tasks SET priority = 100, queued_at = 800 WHERE id = 'task_running'`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed queue position task: %v", err)
		}
	}

	global, err := CountQueuedComputeTasksBefore(sqlDB, QueuePositionRequest{Priority: 50, QueuedAt: 1200, TaskID: "task_current"})
	if err != nil {
		t.Fatalf("count global queued tasks before: %v", err)
	}
	inQueue, err := CountQueuedComputeTasksBefore(sqlDB, QueuePositionRequest{QueueID: "queue_1", Priority: 50, QueuedAt: 1200, TaskID: "task_current"})
	if err != nil {
		t.Fatalf("count queue queued tasks before: %v", err)
	}
	if global != 3 || inQueue != 2 {
		t.Fatalf("unexpected queue position counts: global=%d inQueue=%d", global, inQueue)
	}
}

func TestComputeTaskReservationReadModelsReturnActiveAndHistory(t *testing.T) {
	sqlDB := newActiveReservationReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_active', 'task_1', 'run_1', 'node_1', 'active', 1000, 2048, 1, 0, 'scheduled', 1000, 1000, 1000)`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, released_at, created_at, updated_at) VALUES ('res_released', 'task_1', 'run_2', 'node_1', 'released', 500, 1024, 0, 0, 'done', 500, 900, 500, 900)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed task reservation: %v", err)
		}
	}

	active, err := GetActiveComputeTaskReservation(sqlDB, "task_1")
	if err != nil {
		t.Fatalf("get active task reservation: %v", err)
	}
	history, err := ListComputeTaskReservations(sqlDB, "task_1")
	if err != nil {
		t.Fatalf("list task reservations: %v", err)
	}

	if active.ID != "res_active" || len(history) != 2 || history[0].ID != "res_active" || history[1].ID != "res_released" {
		t.Fatalf("unexpected task reservations: active=%+v history=%+v", active, history)
	}
}

func TestListComputePoolsOrdersByCreatedThenName(t *testing.T) {
	sqlDB := newComputePoolReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at) VALUES ('pool_late', 'Late', '', 'mixed', 'active', NULL, '{}', NULL, 2000, 2000)`,
		`INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at) VALUES ('pool_b', 'Beta', '', 'gpu', 'maintenance', 3, '{"zone":"b"}', 'usr_admin', 1000, 1200)`,
		`INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at) VALUES ('pool_a', 'Alpha', '', 'cpu', 'disabled', NULL, '{}', NULL, 1000, 1100)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed compute pool: %v", err)
		}
	}

	got, err := ListComputePools(sqlDB)
	if err != nil {
		t.Fatalf("list compute pools: %v", err)
	}
	if len(got) != 3 || got[0].ID != "pool_a" || got[1].ID != "pool_b" || got[2].ID != "pool_late" {
		t.Fatalf("unexpected pool order: %+v", got)
	}
	if got[1].MaxActiveTasks == nil || *got[1].MaxActiveTasks != 3 || got[1].CreatedBy != "usr_admin" {
		t.Fatalf("unexpected nullable fields: %+v", got[1])
	}
}

func TestComputePoolNodeReadModelsReturnAssignments(t *testing.T) {
	sqlDB := newComputePoolNodeReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at) VALUES ('pool_1', 'Pool 1', '', 'mixed', 'active', NULL, '{}', NULL, 1000, 1000)`,
		`INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at) VALUES ('pool_2', 'Pool 2', '', 'gpu', 'active', 5, '{}', 'usr_admin', 2000, 2000)`,
		`INSERT INTO nodes (id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json, k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash, last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at, isolated_by, created_at, updated_at) VALUES ('node_b', 'Beta', 'beta-host', '10.0.0.2', 'linux', 'ubuntu', 'amd64', 'gpu', 'worker', 'online', '{}', 'beta', 1, '0.1.0', 1, 'hash', 1500, 1000, 'active', NULL, NULL, NULL, 1000, 1500)`,
		`INSERT INTO nodes (id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json, k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash, last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at, isolated_by, created_at, updated_at) VALUES ('node_a', 'Alpha', NULL, NULL, NULL, NULL, NULL, 'cpu', 'worker', 'offline', '{}', NULL, 0, NULL, 0, NULL, NULL, NULL, 'active', NULL, NULL, NULL, 1000, 1500)`,
		`INSERT INTO compute_pool_nodes (pool_id, node_id, created_at) VALUES ('pool_1', 'node_b', 3000)`,
		`INSERT INTO compute_pool_nodes (pool_id, node_id, created_at) VALUES ('pool_1', 'node_a', 3000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed pool node read model: %v", err)
		}
	}

	count, err := CountComputePoolNodes(sqlDB, "pool_1")
	if err != nil {
		t.Fatalf("count compute pool nodes: %v", err)
	}
	pool, err := GetComputePoolForNode(sqlDB, "node_b")
	if err != nil {
		t.Fatalf("get compute pool for node: %v", err)
	}
	node, err := GetComputeNode(sqlDB, "node_b")
	if err != nil {
		t.Fatalf("get compute node: %v", err)
	}
	nodes, err := ListComputePoolNodes(sqlDB, "pool_1")
	if err != nil {
		t.Fatalf("list compute pool nodes: %v", err)
	}
	allNodes, err := ListComputeNodes(sqlDB)
	if err != nil {
		t.Fatalf("list compute nodes: %v", err)
	}

	if count != 2 || pool.ID != "pool_1" {
		t.Fatalf("unexpected assignment count/pool: count=%d pool=%+v", count, pool)
	}
	if node.ID != "node_b" || node.Hostname != "beta-host" || node.K8sNodeName != "beta" {
		t.Fatalf("unexpected node lookup: %+v", node)
	}
	if len(nodes) != 2 || nodes[0].ID != "node_a" || nodes[1].ID != "node_b" {
		t.Fatalf("unexpected pool nodes: %+v", nodes)
	}
	if nodes[1].Hostname != "beta-host" || nodes[1].K8sReady != 1 || nodes[1].LastHeartbeatAt == nil || *nodes[1].LastHeartbeatAt != 1500 {
		t.Fatalf("unexpected node nullable fields: %+v", nodes[1])
	}
	if len(allNodes) != 2 || allNodes[0].ID == "" || allNodes[1].ID == "" {
		t.Fatalf("unexpected all nodes: %+v", allNodes)
	}
}

func TestComputeTaskStatusSummaryCountsNonDeletedTasks(t *testing.T) {
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
		computeTaskInsertSQL("task_queued", "pool_1", "queued", 1000, "queue_1", "", "queued"),
		computeTaskInsertSQL("task_running", "pool_1", "running", 2000, "queue_1", "node_1", "running"),
		computeTaskInsertSQL("task_failed", "pool_1", "failed", 3000, "queue_1", "node_1", "failed"),
		computeTaskInsertSQL("task_deleted", "pool_1", "running", 4000, "queue_1", "node_1", "deleted"),
		`UPDATE compute_tasks SET deleted_at = 5000 WHERE id = 'task_deleted'`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed compute task: %v", err)
		}
	}

	got, err := ComputeTaskStatusSummary(sqlDB)
	if err != nil {
		t.Fatalf("compute task status summary: %v", err)
	}
	if got["total"] != 3 || got["queued"] != 1 || got["running"] != 1 || got["failed"] != 1 {
		t.Fatalf("unexpected status summary: %+v", got)
	}
}

func TestComputeTaskWaitingReasonSummaryCountsQueuedErrorCodes(t *testing.T) {
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
		computeTaskInsertSQL("task_gpu_1", "pool_1", "queued", 1000, "queue_1", "", "waiting gpu"),
		`UPDATE compute_tasks SET error_code = 'INSUFFICIENT_GPU' WHERE id = 'task_gpu_1'`,
		computeTaskInsertSQL("task_gpu_2", "pool_1", "queued", 2000, "queue_1", "", "waiting gpu"),
		`UPDATE compute_tasks SET error_code = 'INSUFFICIENT_GPU' WHERE id = 'task_gpu_2'`,
		computeTaskInsertSQL("task_no_reason", "pool_1", "queued", 3000, "queue_1", "", "queued"),
		computeTaskInsertSQL("task_running", "pool_1", "running", 4000, "queue_1", "node_1", "running"),
		`UPDATE compute_tasks SET error_code = 'INSUFFICIENT_GPU' WHERE id = 'task_running'`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed compute task: %v", err)
		}
	}

	got, err := ComputeTaskWaitingReasonSummary(sqlDB)
	if err != nil {
		t.Fatalf("compute task waiting reason summary: %v", err)
	}
	if len(got) != 1 || got["INSUFFICIENT_GPU"] != 2 {
		t.Fatalf("unexpected waiting reason summary: %+v", got)
	}
}

func TestNodeHasAcceleratorMapsGPUToNvidiaGPU(t *testing.T) {
	sqlDB := newComputeNodeResourceReadStoreTestDB(t)
	if _, err := sqlDB.Exec(`INSERT INTO accelerators (id, node_id, type) VALUES ('acc_1', 'node_1', 'nvidia_gpu')`); err != nil {
		t.Fatalf("seed accelerator: %v", err)
	}

	got, err := NodeHasAccelerator(sqlDB, "node_1", "gpu")
	if err != nil {
		t.Fatalf("node has accelerator: %v", err)
	}
	if !got {
		t.Fatalf("expected gpu request to match nvidia_gpu accelerator")
	}
}

func TestNodeCapacityUsesLatestMemoryAndCountsAccelerators(t *testing.T) {
	sqlDB := newComputeNodeResourceReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO node_metrics (id, node_id, memory_total_bytes, collected_at) VALUES ('metric_old', 'node_1', 1024, 1000)`,
		`INSERT INTO node_metrics (id, node_id, memory_total_bytes, collected_at) VALUES ('metric_new', 'node_1', 4096, 2000)`,
		`INSERT INTO accelerators (id, node_id, type) VALUES ('acc_gpu_1', 'node_1', 'nvidia_gpu')`,
		`INSERT INTO accelerators (id, node_id, type) VALUES ('acc_gpu_2', 'node_1', 'GPU')`,
		`INSERT INTO accelerators (id, node_id, type) VALUES ('acc_npu', 'node_1', 'ascend_npu')`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed node resource: %v", err)
		}
	}

	got, err := NodeCapacity(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("node capacity: %v", err)
	}
	if !got.MemoryKnown || got.MemoryBytes != 4096 || got.GPUCount != 2 || got.NPUCount != 1 {
		t.Fatalf("unexpected node capacity: %+v", got)
	}
}

func TestActiveComputeTaskCountsAndReservationUsage(t *testing.T) {
	sqlDB := newComputeTaskReadStoreTestDB(t)
	if _, err := sqlDB.Exec(`CREATE TABLE compute_task_reservations (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL,
  run_id TEXT,
  node_id TEXT NOT NULL,
  status TEXT NOT NULL,
  cpu_milli INTEGER NOT NULL DEFAULT 0,
  memory_bytes INTEGER NOT NULL DEFAULT 0,
  gpu_count INTEGER NOT NULL DEFAULT 0,
  npu_count INTEGER NOT NULL DEFAULT 0,
  reason TEXT,
  reserved_at INTEGER NOT NULL,
  released_at INTEGER,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create reservation table: %v", err)
	}
	stmts := []string{
		computeTaskInsertSQL("task_running", "pool_1", "running", 1000, "queue_1", "node_1", "running"),
		computeTaskInsertSQL("task_scheduling", "pool_1", "scheduling", 1100, "queue_1", "node_1", "scheduling"),
		computeTaskInsertSQL("task_queued", "pool_1", "queued", 1200, "queue_1", "node_1", "queued"),
		computeTaskInsertSQL("task_other_node", "pool_1", "pulling", 1300, "queue_1", "node_2", "pulling"),
		`INSERT INTO compute_task_reservations (id, task_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reserved_at, created_at, updated_at) VALUES ('res_active_1', 'task_running', 'node_1', 'active', 1000, 2048, 1, 0, 1000, 1000, 1000)`,
		`INSERT INTO compute_task_reservations (id, task_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reserved_at, created_at, updated_at) VALUES ('res_released', 'task_running', 'node_1', 'released', 9000, 9000, 9, 9, 1000, 1000, 1000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed active task data: %v", err)
		}
	}

	global, err := CountActiveComputeTasks(sqlDB)
	if err != nil {
		t.Fatalf("count active tasks: %v", err)
	}
	byNode, err := CountActiveComputeTasksByNode(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("count active tasks by node: %v", err)
	}
	usage, err := ActiveReservationUsageByNode(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("active reservation usage: %v", err)
	}
	if global != 3 || byNode != 2 {
		t.Fatalf("unexpected active counts global=%d byNode=%d", global, byNode)
	}
	if usage.CPUMilli != 1000 || usage.MemoryBytes != 2048 || usage.GPUCount != 1 || usage.NPUCount != 0 {
		t.Fatalf("unexpected usage: %+v", usage)
	}
}

func TestActiveComputeQuotaConflictExistsHonorsScope(t *testing.T) {
	sqlDB := newComputeQuotaConflictReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_quota_policies (id, subject_type, subject_id, scope_type, queue_id, pool_id, status, deleted_at) VALUES ('quota_global', 'user', 'usr_1', 'global', NULL, NULL, 'active', NULL)`,
		`INSERT INTO compute_quota_policies (id, subject_type, subject_id, scope_type, queue_id, pool_id, status, deleted_at) VALUES ('quota_queue', 'user', 'usr_1', 'queue', 'queue_1', NULL, 'active', NULL)`,
		`INSERT INTO compute_quota_policies (id, subject_type, subject_id, scope_type, queue_id, pool_id, status, deleted_at) VALUES ('quota_deleted', 'user', 'usr_1', 'pool', NULL, 'pool_1', 'active', 1000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed quota policy: %v", err)
		}
	}

	global, err := ActiveComputeQuotaConflictExists(sqlDB, QuotaConflictCheckRequest{CurrentID: "new_quota", SubjectType: "user", SubjectID: "usr_1", ScopeType: "global"})
	if err != nil {
		t.Fatalf("check global quota conflict: %v", err)
	}
	queue, err := ActiveComputeQuotaConflictExists(sqlDB, QuotaConflictCheckRequest{CurrentID: "new_quota", SubjectType: "user", SubjectID: "usr_1", ScopeType: "queue", QueueID: "queue_1"})
	if err != nil {
		t.Fatalf("check queue quota conflict: %v", err)
	}
	pool, err := ActiveComputeQuotaConflictExists(sqlDB, QuotaConflictCheckRequest{CurrentID: "new_quota", SubjectType: "user", SubjectID: "usr_1", ScopeType: "pool", PoolID: "pool_1"})
	if err != nil {
		t.Fatalf("check pool quota conflict: %v", err)
	}
	if !global || !queue || pool {
		t.Fatalf("unexpected quota conflict results: global=%v queue=%v pool=%v", global, queue, pool)
	}
}

func TestComputeQuotaPolicyReadModelsReturnPoliciesUsageAndBlockedTasks(t *testing.T) {
	sqlDB := newComputeQuotaReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_quota_policies (id, name, description, subject_type, subject_id, scope_type, queue_id, pool_id, max_active_tasks, max_queued_tasks, max_gpu_count, max_npu_count, max_cpu_milli, max_memory_bytes, status, created_by, created_at, updated_at, deleted_at) VALUES ('quota_global', 'Global', '', 'user', 'usr_1', 'global', NULL, NULL, 2, 5, 1, NULL, 4000, NULL, 'active', 'usr_admin', 1000, 3000, NULL)`,
		`INSERT INTO compute_quota_policies (id, name, description, subject_type, subject_id, scope_type, queue_id, pool_id, max_active_tasks, max_queued_tasks, max_gpu_count, max_npu_count, max_cpu_milli, max_memory_bytes, status, created_by, created_at, updated_at, deleted_at) VALUES ('quota_queue', 'Queue', '', 'user', 'usr_1', 'queue', 'queue_1', NULL, 1, NULL, NULL, NULL, NULL, NULL, 'active', NULL, 1000, 2000, NULL)`,
		`INSERT INTO compute_quota_policies (id, name, description, subject_type, subject_id, scope_type, queue_id, pool_id, status, created_by, created_at, updated_at, deleted_at) VALUES ('quota_deleted', 'Deleted', '', 'user', 'usr_1', 'global', NULL, NULL, 'active', NULL, 1000, 4000, 4500)`,
		computeTaskInsertSQL("task_running", "pool_1", "running", 1000, "queue_1", "node_1", "running"),
		`UPDATE compute_tasks SET created_by = 'usr_1' WHERE id = 'task_running'`,
		computeTaskInsertSQL("task_queued", "pool_1", "queued", 2000, "queue_1", "", "queued"),
		`UPDATE compute_tasks SET created_by = 'usr_1' WHERE id = 'task_queued'`,
		computeTaskInsertSQL("task_blocked", "pool_1", "queued", 3000, "queue_1", "", "blocked"),
		`UPDATE compute_tasks SET created_by = 'usr_1', error_code = 'QUOTA_MAX_ACTIVE_TASKS' WHERE id = 'task_blocked'`,
		computeTaskInsertSQL("task_other_queue", "pool_2", "queued", 4000, "queue_2", "", "other"),
		`UPDATE compute_tasks SET created_by = 'usr_1', error_code = 'QUOTA_MAX_ACTIVE_TASKS' WHERE id = 'task_other_queue'`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_1', 'task_running', 'run_1', 'node_1', 'active', 1500, 2048, 1, 0, 'scheduled', 2500, 2500, 2500)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed quota read model: %v", err)
		}
	}

	policies, err := ListComputeQuotaPolicies(sqlDB)
	if err != nil {
		t.Fatalf("list quota policies: %v", err)
	}
	policy, err := GetComputeQuotaPolicy(sqlDB, "quota_global")
	if err != nil {
		t.Fatalf("get quota policy: %v", err)
	}
	active, err := ListActiveComputeQuotaPoliciesForUser(sqlDB, "usr_1", "queue_1", "pool_1")
	if err != nil {
		t.Fatalf("list active quota policies: %v", err)
	}
	usage, err := ComputeQuotaUsageForUserScope(sqlDB, "usr_1", "queue_1", "pool_1")
	if err != nil {
		t.Fatalf("quota usage: %v", err)
	}
	blocked, err := ListQuotaBlockedComputeTasks(sqlDB, "usr_1", "queue_1", "pool_1", 10)
	if err != nil {
		t.Fatalf("list quota blocked tasks: %v", err)
	}

	if len(policies) != 2 || policies[0].ID != "quota_global" || policies[1].ID != "quota_queue" {
		t.Fatalf("unexpected quota policy list: %+v", policies)
	}
	if policy.MaxActiveTasks == nil || *policy.MaxActiveTasks != 2 || policy.CreatedBy != "usr_admin" {
		t.Fatalf("unexpected quota policy fields: %+v", policy)
	}
	if len(active) != 2 || active[0].ID != "quota_global" || active[1].ID != "quota_queue" {
		t.Fatalf("unexpected active policies: %+v", active)
	}
	if usage.ActiveTasks != 1 || usage.QueuedTasks != 2 || usage.CPUMilli != 1500 || usage.MemoryBytes != 2048 || usage.GPUCount != 1 {
		t.Fatalf("unexpected quota usage: %+v", usage)
	}
	if len(blocked) != 1 || blocked[0].ID != "task_blocked" {
		t.Fatalf("unexpected blocked quota tasks: %+v", blocked)
	}
}

func TestListComputeQueuesOrdersDefaultThenPriority(t *testing.T) {
	sqlDB := newComputeQueueReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_queues (id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at) VALUES ('queue_low', 'Low', '', 'active', 10, 0, NULL, 0, 1000, 1000)`,
		`INSERT INTO compute_queues (id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at) VALUES ('queue_high', 'High', '', 'paused', 90, 2, 'pool_1', 0, 1000, 900)`,
		`INSERT INTO compute_queues (id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at) VALUES ('queue_default', 'Default', '', 'active', 50, 0, NULL, 1, 1000, 2000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed queue: %v", err)
		}
	}

	got, err := ListComputeQueues(sqlDB)
	if err != nil {
		t.Fatalf("list compute queues: %v", err)
	}
	if len(got) != 3 || got[0].ID != "queue_default" || got[1].ID != "queue_high" || got[2].ID != "queue_low" {
		t.Fatalf("unexpected queue order: %+v", got)
	}
	if !got[0].IsDefault || got[1].ComputePoolID != "pool_1" {
		t.Fatalf("unexpected queue nullable/default fields: %+v", got)
	}
}

func TestComputeQueueReadModelsReturnCountsReservationsAndTasks(t *testing.T) {
	sqlDB := newComputeQueueReadModelTestDB(t)
	stmts := []string{
		`INSERT INTO compute_tasks (id, name, template_id, task_type, node_id, status, priority, image, command_json, env_json, parameters_json, resource_request_json, schedule_result_json, runner_type, progress_percent, current_step, error_code, created_by, created_at, updated_at, queue_id, pool_id, scheduling_mode) VALUES ('task_queued', 'Queued', 'tmpl_1', 'llm_batch', NULL, 'queued', 80, 'image', '[]', '{}', '{}', '{}', '{}', 'k3s_job', 0, 'waiting', 'QUEUE_PAUSED', 'usr_1', 1000, 1000, 'queue_1', 'pool_1', 'pool')`,
		`INSERT INTO compute_tasks (id, name, template_id, task_type, node_id, status, priority, image, command_json, env_json, parameters_json, resource_request_json, schedule_result_json, runner_type, progress_percent, current_step, created_by, created_at, updated_at, queue_id, pool_id, scheduling_mode) VALUES ('task_running', 'Running', 'tmpl_1', 'llm_batch', 'node_1', 'running', 50, 'image', '[]', '{}', '{}', '{}', '{}', 'k3s_job', 50, 'running', 'usr_1', 2000, 2000, 'queue_1', 'pool_1', 'pool')`,
		`INSERT INTO compute_tasks (id, name, template_id, task_type, node_id, status, priority, image, command_json, env_json, parameters_json, resource_request_json, schedule_result_json, runner_type, progress_percent, current_step, created_by, created_at, updated_at, queue_id, pool_id, scheduling_mode) VALUES ('task_other', 'Other', 'tmpl_1', 'llm_batch', NULL, 'queued', 50, 'image', '[]', '{}', '{}', '{}', '{}', 'k3s_job', 0, 'queued', 'usr_1', 3000, 3000, 'queue_2', 'pool_1', 'pool')`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_1', 'task_running', 'run_1', 'node_1', 'active', 1000, 2048, 1, 0, 'scheduled', 2500, 2500, 2500)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed queue read model: %v", err)
		}
	}

	status, err := ComputeQueueTaskStatusSummary(sqlDB, "queue_1")
	if err != nil {
		t.Fatalf("queue status summary: %v", err)
	}
	waiting, err := ComputeQueueWaitingReasonSummary(sqlDB, "queue_1")
	if err != nil {
		t.Fatalf("queue waiting summary: %v", err)
	}
	reservations, err := ListActiveReservationsForQueue(sqlDB, "queue_1")
	if err != nil {
		t.Fatalf("queue reservations: %v", err)
	}
	queuedTasks, err := ListTasksByQueueAndStatus(sqlDB, "queue_1", "queued", 10)
	if err != nil {
		t.Fatalf("queue queued tasks: %v", err)
	}
	activeTasks, err := ListActiveTasksByQueue(sqlDB, "queue_1", 10)
	if err != nil {
		t.Fatalf("queue active tasks: %v", err)
	}

	if status["queued"] != 1 || status["running"] != 1 || waiting["QUEUE_PAUSED"] != 1 {
		t.Fatalf("unexpected queue summaries: status=%+v waiting=%+v", status, waiting)
	}
	if len(reservations) != 1 || reservations[0].ID != "res_1" {
		t.Fatalf("unexpected queue reservations: %+v", reservations)
	}
	if len(queuedTasks) != 1 || queuedTasks[0].ID != "task_queued" || len(activeTasks) != 1 || activeTasks[0].ID != "task_running" {
		t.Fatalf("unexpected queue task lists: queued=%+v active=%+v", queuedTasks, activeTasks)
	}
}

func TestListQueuedTasksForQueueFiltersRunnerAndOrdersPriority(t *testing.T) {
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
		computeTaskInsertSQL("task_low", "pool_1", "queued", 1000, "queue_1", "", "queued low"),
		`UPDATE compute_tasks SET priority = 10, runner_type = 'k3s_job' WHERE id = 'task_low'`,
		computeTaskInsertSQL("task_high", "pool_1", "queued", 2000, "queue_1", "", "queued high"),
		`UPDATE compute_tasks SET priority = 90, runner_type = 'k3s_job' WHERE id = 'task_high'`,
		computeTaskInsertSQL("task_other_runner", "pool_1", "queued", 3000, "queue_1", "", "other runner"),
		`UPDATE compute_tasks SET priority = 100, runner_type = 'docker' WHERE id = 'task_other_runner'`,
		computeTaskInsertSQL("task_running", "pool_1", "running", 4000, "queue_1", "node_1", "running"),
		`UPDATE compute_tasks SET priority = 100, runner_type = 'k3s_job' WHERE id = 'task_running'`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed queued task: %v", err)
		}
	}

	got, err := ListQueuedTasksForQueue(sqlDB, "k3s_job", "queue_1", 10)
	if err != nil {
		t.Fatalf("list queued tasks for queue: %v", err)
	}
	if len(got) != 2 || got[0].ID != "task_high" || got[1].ID != "task_low" {
		t.Fatalf("unexpected queued tasks: %+v", got)
	}
}

func TestComputeWorkerReadModelsReturnRefreshableTimedOutRunsEventsAndLogs(t *testing.T) {
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
		computeTaskInsertSQL("task_refresh", "pool_1", "running", 1000, "queue_1", "node_1", "refresh"),
		`UPDATE compute_tasks SET runner_type = 'k3s_job', external_job_id = 'job_1', started_at = 900, updated_at = 1000 WHERE id = 'task_refresh'`,
		computeTaskInsertSQL("task_queued_timeout", "pool_1", "queued", 800, "queue_1", "", "queued"),
		`UPDATE compute_tasks SET queued_at = 700 WHERE id = 'task_queued_timeout'`,
		computeTaskInsertSQL("task_scheduling_timeout", "pool_1", "scheduling", 850, "queue_1", "node_1", "scheduling"),
		`UPDATE compute_tasks SET scheduled_at = 750 WHERE id = 'task_scheduling_timeout'`,
		computeTaskInsertSQL("task_running_timeout", "pool_1", "running", 900, "queue_1", "node_1", "running"),
		`UPDATE compute_tasks SET started_at = 790 WHERE id = 'task_running_timeout'`,
		`INSERT INTO compute_task_runs (id, task_id, attempt, status, runner_type, external_job_id, node_id, started_at, result_json, created_at) VALUES ('run_1', 'task_refresh', 1, 'running', 'k3s_job', 'job_1', 'node_1', 900, '{}', 900)`,
		`INSERT INTO compute_task_events (id, task_id, run_id, severity, reason, message, payload_json, created_at) VALUES ('evt_1', 'task_refresh', 'run_1', 'info', 'running', 'started', '{}', 910)`,
		`INSERT INTO compute_task_logs (id, task_id, run_id, source, message, created_at) VALUES ('log_old', 'task_refresh', 'run_1', 'runner', 'old', 920), ('log_new', 'task_refresh', 'run_1', 'runner', 'new', 930)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed worker read model: %v\nsql=%s", err, stmt)
		}
	}

	refreshable, err := ListRefreshableComputeTasks(sqlDB, "k3s_job", 10)
	if err != nil {
		t.Fatalf("list refreshable tasks: %v", err)
	}
	if len(refreshable) != 1 || refreshable[0].ID != "task_refresh" {
		t.Fatalf("unexpected refreshable tasks: %+v", refreshable)
	}
	queuedTimedOut, err := ListTimedOutQueuedComputeTasks(sqlDB, 750, 10)
	if err != nil {
		t.Fatalf("list queued timeout tasks: %v", err)
	}
	if len(queuedTimedOut) != 1 || queuedTimedOut[0].ID != "task_queued_timeout" {
		t.Fatalf("unexpected queued timeouts: %+v", queuedTimedOut)
	}
	schedulingTimedOut, err := ListTimedOutSchedulingComputeTasks(sqlDB, 760, 10)
	if err != nil {
		t.Fatalf("list scheduling timeout tasks: %v", err)
	}
	if len(schedulingTimedOut) != 1 || schedulingTimedOut[0].ID != "task_scheduling_timeout" {
		t.Fatalf("unexpected scheduling timeouts: %+v", schedulingTimedOut)
	}
	runningTimedOut, err := ListTimedOutRunningComputeTasks(sqlDB, 800, 10)
	if err != nil {
		t.Fatalf("list running timeout tasks: %v", err)
	}
	if len(runningTimedOut) != 1 || runningTimedOut[0].ID != "task_running_timeout" {
		t.Fatalf("unexpected running timeouts: %+v", runningTimedOut)
	}
	runCount, err := CountComputeTaskRuns(sqlDB, "task_refresh")
	if err != nil {
		t.Fatalf("count task runs: %v", err)
	}
	if runCount != 1 {
		t.Fatalf("run count=%d, want 1", runCount)
	}
	runs, err := ListComputeTaskRuns(sqlDB, "task_refresh")
	if err != nil {
		t.Fatalf("list task runs: %v", err)
	}
	if len(runs) != 1 || runs[0].ID != "run_1" || runs[0].ExternalJobID != "job_1" {
		t.Fatalf("unexpected task runs: %+v", runs)
	}
	events, err := ListComputeTaskEvents(sqlDB, "task_refresh")
	if err != nil {
		t.Fatalf("list task events: %v", err)
	}
	if len(events) != 1 || events[0].Reason != "running" {
		t.Fatalf("unexpected task events: %+v", events)
	}
	logs, err := ListComputeTaskLogs(sqlDB, "task_refresh", 1)
	if err != nil {
		t.Fatalf("list task logs: %v", err)
	}
	if len(logs) != 1 || logs[0].ID != "log_new" {
		t.Fatalf("unexpected task logs: %+v", logs)
	}
}

func newReservationReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE compute_task_reservations (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  status TEXT NOT NULL
)`); err != nil {
		t.Fatalf("create reservation table: %v", err)
	}
	return sqlDB
}

func newComputePoolReferenceReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE compute_queues (id TEXT PRIMARY KEY, compute_pool_id TEXT)`,
		`CREATE TABLE service_instances (id TEXT PRIMARY KEY, pool_id TEXT, deleted_at INTEGER)`,
		`CREATE TABLE compute_tasks (id TEXT PRIMARY KEY, pool_id TEXT, status TEXT NOT NULL, deleted_at INTEGER, created_at INTEGER NOT NULL)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create reference table: %v", err)
		}
	}
	return sqlDB
}

func newPoolReservationReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB := newActiveReservationReadStoreTestDB(t)
	if _, err := sqlDB.Exec(`CREATE TABLE compute_pool_nodes (pool_id TEXT NOT NULL, node_id TEXT NOT NULL)`); err != nil {
		t.Fatalf("create pool node table: %v", err)
	}
	return sqlDB
}

func newComputePoolReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE compute_pools (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  pool_type TEXT NOT NULL DEFAULT 'mixed',
  status TEXT NOT NULL DEFAULT 'active',
  max_active_tasks INTEGER,
  labels_json TEXT NOT NULL DEFAULT '{}',
  schedulable INTEGER NOT NULL DEFAULT 1,
  maintenance_enabled INTEGER NOT NULL DEFAULT 0,
  maintenance_starts_at TEXT,
  maintenance_ends_at TEXT,
  allowed_task_types_json TEXT NOT NULL DEFAULT '[]',
  default_queue_id TEXT,
  admission_rules_json TEXT NOT NULL DEFAULT '{}',
  resource_mapping_json TEXT NOT NULL DEFAULT '{}',
  created_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create compute pool table: %v", err)
	}
	return sqlDB
}

func newComputePoolNodeReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB := newComputePoolReadStoreTestDB(t)
	stmts := []string{
		`CREATE TABLE nodes (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			hostname TEXT,
			ip TEXT,
			os TEXT,
			os_version TEXT,
			arch TEXT,
			node_type TEXT NOT NULL,
			node_role TEXT NOT NULL,
			status TEXT NOT NULL,
			labels_json TEXT NOT NULL DEFAULT '{}',
			k8s_node_name TEXT,
			k8s_ready INTEGER NOT NULL DEFAULT 0,
			agent_version TEXT,
			agent_online INTEGER NOT NULL DEFAULT 0,
			agent_token_hash TEXT,
			last_heartbeat_at INTEGER,
			joined_at INTEGER,
			scheduling_state TEXT NOT NULL DEFAULT 'active',
			isolation_reason TEXT,
			isolated_at INTEGER,
			isolated_by TEXT,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
		`CREATE TABLE compute_pool_nodes (
			pool_id TEXT NOT NULL,
			node_id TEXT NOT NULL UNIQUE,
			created_at INTEGER NOT NULL,
			PRIMARY KEY (pool_id, node_id)
		)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create compute pool node read table: %v", err)
		}
	}
	return sqlDB
}

func newComputeTaskReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE compute_tasks (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  template_id TEXT NOT NULL,
  task_type TEXT NOT NULL,
  node_id TEXT,
  status TEXT NOT NULL,
  priority INTEGER NOT NULL DEFAULT 50,
  image TEXT NOT NULL,
  command_json TEXT NOT NULL DEFAULT '[]',
  env_json TEXT NOT NULL DEFAULT '{}',
  parameters_json TEXT NOT NULL DEFAULT '{}',
  resource_request_json TEXT NOT NULL DEFAULT '{}',
  schedule_result_json TEXT NOT NULL DEFAULT '{}',
  runner_type TEXT NOT NULL DEFAULT 'fake',
  external_job_id TEXT,
  progress_percent INTEGER NOT NULL DEFAULT 0,
  current_step TEXT,
  error_code TEXT,
  error_message TEXT,
  created_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  queued_at INTEGER,
  scheduled_at INTEGER,
  started_at INTEGER,
  finished_at INTEGER,
  deleted_at INTEGER,
  pool_id TEXT,
  scheduling_mode TEXT NOT NULL DEFAULT 'pool',
  queue_id TEXT
)`); err != nil {
		t.Fatalf("create compute task table: %v", err)
	}
	stmts := []string{
		`CREATE TABLE compute_task_runs (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL,
  attempt INTEGER NOT NULL,
  status TEXT NOT NULL,
  runner_type TEXT NOT NULL,
  external_job_id TEXT,
  node_id TEXT,
  started_at INTEGER,
  finished_at INTEGER,
  result_json TEXT NOT NULL DEFAULT '{}',
  error_code TEXT,
  error_message TEXT,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE compute_task_events (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL,
  run_id TEXT,
  severity TEXT NOT NULL,
  reason TEXT NOT NULL,
  message TEXT NOT NULL,
  payload_json TEXT NOT NULL DEFAULT '{}',
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE compute_task_logs (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL,
  run_id TEXT,
  source TEXT NOT NULL,
  message TEXT NOT NULL,
  created_at INTEGER NOT NULL
)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create compute worker read table: %v", err)
		}
	}
	return sqlDB
}

func newComputeTaskTemplateReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE compute_task_templates (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  version TEXT NOT NULL,
  description TEXT,
  default_image TEXT NOT NULL,
  parameters_schema_json TEXT NOT NULL DEFAULT '[]',
  default_values_json TEXT NOT NULL DEFAULT '{}',
  resource_requirements_json TEXT NOT NULL DEFAULT '{}',
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create compute task template table: %v", err)
	}
	return sqlDB
}

func newComputeNodeResourceReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE node_metrics (id TEXT PRIMARY KEY, node_id TEXT NOT NULL, memory_total_bytes INTEGER, collected_at INTEGER NOT NULL)`,
		`CREATE TABLE accelerators (id TEXT PRIMARY KEY, node_id TEXT NOT NULL, type TEXT NOT NULL)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create node resource table: %v", err)
		}
	}
	return sqlDB
}

func newComputeQuotaConflictReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE compute_quota_policies (
  id TEXT PRIMARY KEY,
  subject_type TEXT NOT NULL,
  subject_id TEXT NOT NULL,
  scope_type TEXT NOT NULL,
  queue_id TEXT,
  pool_id TEXT,
  status TEXT NOT NULL,
  deleted_at INTEGER
)`); err != nil {
		t.Fatalf("create quota table: %v", err)
	}
	return sqlDB
}

func newComputeQuotaReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
		`CREATE TABLE compute_quota_policies (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			subject_type TEXT NOT NULL,
			subject_id TEXT NOT NULL,
			scope_type TEXT NOT NULL,
			queue_id TEXT,
			pool_id TEXT,
			max_active_tasks INTEGER,
			max_queued_tasks INTEGER,
			max_gpu_count INTEGER,
			max_npu_count INTEGER,
			max_cpu_milli INTEGER,
			max_memory_bytes INTEGER,
			status TEXT NOT NULL,
			created_by TEXT,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL,
			deleted_at INTEGER
		)`,
		`CREATE TABLE compute_task_reservations (
			id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL,
			run_id TEXT,
			node_id TEXT NOT NULL,
			status TEXT NOT NULL,
			cpu_milli INTEGER NOT NULL DEFAULT 0,
			memory_bytes INTEGER NOT NULL DEFAULT 0,
			gpu_count INTEGER NOT NULL DEFAULT 0,
			npu_count INTEGER NOT NULL DEFAULT 0,
			reason TEXT,
			reserved_at INTEGER NOT NULL,
			released_at INTEGER,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create quota read table: %v", err)
		}
	}
	return sqlDB
}

func newComputeQueueReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE compute_queues (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  priority INTEGER NOT NULL DEFAULT 50,
  max_active_tasks INTEGER NOT NULL DEFAULT 0,
  compute_pool_id TEXT,
  is_default INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create compute queue table: %v", err)
	}
	return sqlDB
}

func newComputeQueueReadModelTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
		`CREATE TABLE compute_task_reservations (
			id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL,
			run_id TEXT,
			node_id TEXT NOT NULL,
			status TEXT NOT NULL,
			cpu_milli INTEGER NOT NULL DEFAULT 0,
			memory_bytes INTEGER NOT NULL DEFAULT 0,
			gpu_count INTEGER NOT NULL DEFAULT 0,
			npu_count INTEGER NOT NULL DEFAULT 0,
			reason TEXT,
			reserved_at INTEGER NOT NULL,
			released_at INTEGER,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create queue read model table: %v", err)
		}
	}
	return sqlDB
}

func computeTaskInsertSQL(id, poolID, status string, createdAt int64, queueID, nodeID, currentStep string) string {
	nodeValue := "NULL"
	if nodeID != "" {
		nodeValue = "'" + nodeID + "'"
	}
	return `INSERT INTO compute_tasks (id, name, template_id, task_type, node_id, status, priority, image, command_json, env_json, parameters_json, resource_request_json, schedule_result_json, runner_type, progress_percent, current_step, created_by, created_at, updated_at, pool_id, scheduling_mode, queue_id) VALUES ('` + id + `', '` + id + `', 'tmpl_1', 'llm_batch', ` + nodeValue + `, '` + status + `', 50, 'image', '[]', '{}', '{}', '{}', '{}', 'k3s_job', 10, '` + currentStep + `', 'usr_admin', ` + int64String(createdAt) + `, ` + int64String(createdAt) + `, '` + poolID + `', 'pool', '` + queueID + `')`
}

func int64String(value int64) string {
	return strconv.FormatInt(value, 10)
}

func newActiveReservationReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE compute_task_reservations (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL,
  run_id TEXT,
  node_id TEXT NOT NULL,
  status TEXT NOT NULL,
  cpu_milli INTEGER NOT NULL DEFAULT 0,
  memory_bytes INTEGER NOT NULL DEFAULT 0,
  gpu_count INTEGER NOT NULL DEFAULT 0,
  npu_count INTEGER NOT NULL DEFAULT 0,
  reason TEXT,
  reserved_at INTEGER NOT NULL,
  released_at INTEGER,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create reservation table: %v", err)
	}
	return sqlDB
}
