const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");

function read(file) {
  return fs.readFileSync(path.join(root, file), "utf8");
}

function exists(file) {
  return fs.existsSync(path.join(root, file));
}

test("compute task management pages are wired into routes navigation API and permissions", () => {
  for (const file of [
    "src/pages/tasks/TasksOverviewPage.tsx",
    "src/pages/tasks/TasksPage.tsx",
    "src/pages/tasks/TaskDetailPage.tsx",
    "src/pages/tasks/TaskCreatePage.tsx"
  ]) {
    assert.equal(exists(file), true, `${file} should exist`);
  }

  const app = read("src/App.tsx");
  assert.match(app, /TasksOverviewPage/);
  assert.match(app, /TasksPage/);
  assert.match(app, /TaskDetailPage/);
  assert.match(app, /TaskCreatePage/);
  assert.match(app, /#\/tasks\/overview/);
  assert.match(app, /#\/tasks\/create/);
  assert.match(app, /#\/tasks/);

  const shell = read("src/app-shell-config.ts");
  assert.match(shell, /key:\s*"tasks"/);
  assert.match(shell, /label:\s*"任务管理"|label:\s*"浠诲姟绠＄悊"/);
  assert.match(shell, /#\/tasks\/overview/);

  const client = read("src/api/client.ts");
  for (const endpoint of [
    "/api/v1/compute-task-templates",
    "/api/v1/compute-tasks/overview",
    "/api/v1/compute-tasks/validate",
    "/api/v1/compute-tasks"
  ]) {
    assert.match(client, new RegExp(endpoint.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")));
  }
  assert.match(client, /createComputeTask/);
  assert.match(client, /retryComputeTask/);
  assert.match(client, /cancelComputeTask/);
  assert.match(client, /deleteComputeTask/);
  assert.match(client, /computeTaskLogs/);

  const permissions = read("src/utils/permissions.ts");
  for (const code of ["tasks:create", "tasks:cancel", "tasks:retry", "tasks:delete", "tasks:logs:view"]) {
    assert.match(permissions, new RegExp(code.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")));
  }
});

test("compute task pages use shared console table and fixed operation links", () => {
  for (const file of ["src/pages/tasks/TasksPage.tsx", "src/pages/tasks/TaskDetailPage.tsx", "src/pages/tasks/TasksOverviewPage.tsx"]) {
    const source = read(file);
    assert.match(source, /ConsoleTable/, `${file} should use ConsoleTable`);
    assert.doesNotMatch(source, /<Table(?:<|\s)/, `${file} should not use raw Ant Design Table`);
  }

  const list = read("src/pages/tasks/TasksPage.tsx");
  assert.match(list, /OperationLinks/);
  assert.match(list, /operationColumnWidth/);
  assert.match(list, /fixed:\s*"right"/);
  assert.match(list, /StatusTag/);

  const overview = read("src/pages/tasks/TasksOverviewPage.tsx");
  assert.match(overview, /OperationLinks/);
  assert.match(overview, /operationColumnWidth/);
  assert.match(overview, /fixed:\s*"right"/);
  assert.match(overview, /navigate\(`#\/tasks\/\$\{row\.id\}`\)/);

  const create = read("src/pages/tasks/TaskCreatePage.tsx");
  assert.match(create, /Steps/);
  assert.match(create, /validateComputeTask/);
  assert.match(create, /createComputeTask/);
  assert.match(create, /resource_request/);
  assert.match(create, /reserved/);
  assert.match(create, /available_after/);
  assert.match(create, /formatResourcePreview/);

  const detail = read("src/pages/tasks/TaskDetailPage.tsx");
  assert.match(detail, /runResultValue/);
  assert.match(detail, /namespace/);
  assert.match(detail, /job_name/);
  assert.match(detail, /pod_name/);
});

test("compute task create renders richer template parameter controls", () => {
  const create = read("src/pages/tasks/TaskCreatePage.tsx");
  const types = read("src/types.ts");

  assert.match(types, /"boolean"/);
  assert.match(types, /help\?:\s*string/);
  assert.match(create, /param\.type === "boolean"/);
  assert.match(create, /Input\.TextArea/);
  assert.match(create, /extra=\{param\.help\}/);
});

test("compute task pages expose queue and reservation state", () => {
  const create = read("src/pages/tasks/TaskCreatePage.tsx");
  const list = read("src/pages/tasks/TasksPage.tsx");
  assert.match(create, /computeQueues/);
  assert.match(create, /queue_id/);
  assert.match(create, /所属队列/);
  assert.match(list, /queue_position/);
  assert.match(list, /queue_wait_seconds/);
  assert.match(list, /formatEtaWaitRange/);
  assert.match(list, /etaTooltipText/);
  assert.match(list, /queue_name/);
  assert.match(list, /reservation_summary/);
  assert.match(list, /formatComputeReservationSummary/);

  const overview = read("src/pages/tasks/TasksOverviewPage.tsx");
  assert.match(overview, /reservation_summary/);
  assert.match(overview, /reserved_cpu_milli/);
  assert.match(overview, /reserved_memory_bytes/);
  assert.match(overview, /reserved_gpu_count/);
  assert.match(overview, /reserved_npu_count/);

  const detail = read("src/pages/tasks/TaskDetailPage.tsx");
  assert.match(detail, /queue_name/);
  assert.match(detail, /QUEUE_PAUSED|QUEUE_CONCURRENCY_LIMIT|QUEUE_POOL_CONFLICT/);
  assert.match(detail, /queue_position/);
  assert.match(detail, /queue_wait_seconds/);
  assert.match(detail, /formatEtaWaitRange/);
  assert.match(detail, /formatEtaStartRange/);
  assert.match(detail, /etaTooltipText/);
  assert.match(detail, /reservation_summary/);
  assert.match(detail, /reservations/);
  assert.match(detail, /ComputeTaskReservation/);
});

test("compute task pages expose scheduler governance state", () => {
  const overview = read("src/pages/tasks/TasksOverviewPage.tsx");
  assert.match(overview, /scheduler_config/);
  assert.match(overview, /waiting_reason_summary/);
  assert.match(overview, /active_task_summary/);
  assert.match(overview, /timeout_summary/);
  assert.match(overview, /max_active_tasks/);
  assert.match(overview, /max_active_tasks_per_node/);

  const detail = read("src/pages/tasks/TaskDetailPage.tsx");
  assert.match(detail, /schedule_result/);
  assert.match(detail, /governance/);
  assert.match(detail, /resources/);
  assert.match(detail, /reservation_summary/);
  assert.match(detail, /调度与预留|璋冨害涓庨鐣?/);
  assert.match(detail, /CONCURRENCY_LIMIT/);
  assert.match(detail, /NODE_CONCURRENCY_LIMIT/);
});

test("compute queue detail exposes ETA estimates for queued tasks", () => {
  const detail = read("src/pages/compute/queues/ComputeQueueDetailPage.tsx");

  assert.match(detail, /formatEtaWaitRange/);
  assert.match(detail, /etaTooltipText/);
  assert.match(detail, /etaConfidenceLabel/);
});

test("compute task create node selector displays runtime scheduling and scheduler states", () => {
  const create = read("src/pages/tasks/TaskCreatePage.tsx");
  const component = read("src/components/NodeSelectOption.tsx");

  assert.match(create, /buildNodeSelectOptions/);
  assert.match(create, /renderNodeSelectDropdownOption/);
  assert.match(create, /optionFilterProp="labelText"/);
  assert.match(create, /optionRender=\{renderNodeSelectDropdownOption\}/);
  assert.match(create, /options=\{nodeOptions\}/);
  assert.match(component, /label:\s*nodeSelectSelectedLabel\(node\)/);
  assert.match(component, /scheduler_status/);
  assert.match(component, /scheduling_state/);
  assert.match(component, /node\.status/);
});

test("compute task create wizard validates required fields before advancing", () => {
  const create = read("src/pages/tasks/TaskCreatePage.tsx");

  assert.match(create, /goNext/);
  assert.match(create, /validateFields\(\["template_id",\s*"name",\s*"scheduling_mode"/);
  assert.match(create, /schedulingMode === "pool" \? \["pool_id"\] : \[\]/);
  assert.match(create, /schedulingMode === "node" \? \["node_id"\] : \[\]/);
  assert.doesNotMatch(create, /onClick=\{\(\)\s*=>\s*setStep\(step \+ 1\)\}/);
});

test("compute task create and detail expose scheduling mode and compute pool", () => {
  const create = read("src/pages/tasks/TaskCreatePage.tsx");
  const detail = read("src/pages/tasks/TaskDetailPage.tsx");

  assert.match(create, /scheduling_mode/);
  assert.match(create, /pool_id/);
  assert.match(create, /computePools/);
  assert.match(create, /validateFields\(\["template_id",\s*"name",\s*"scheduling_mode"/);
  assert.match(detail, /scheduling_mode/);
  assert.match(detail, /pool_name|pool_id/);
  assert.match(detail, /scheduleResult\?\.pool/);
});

test("compute task create blocks pools rejected by admission", () => {
  const create = read("src/pages/tasks/TaskCreatePage.tsx");

  assert.match(create, /admission_status/);
  assert.match(create, /reason_code/);
  assert.match(create, /disabled:\s*!pool\.admission_status\?\.allowed/);
});

test("compute task detail exposes quota scheduling explanation", () => {
  const detail = read("src/pages/tasks/TaskDetailPage.tsx");
  const list = read("src/pages/tasks/TasksPage.tsx");

  assert.match(detail, /quota/);
  assert.match(detail, /quotaChecks/);
  assert.match(detail, /QUOTA_GPU_LIMIT/);
  assert.match(detail, /QUOTA_ACTIVE_TASKS_LIMIT/);
  assert.match(detail, /额度检查|棰濆害妫€鏌?/);
  assert.match(list, /QUOTA_/);
});

test("node detail exposes active compute reservations", () => {
  const detail = read("src/pages/nodes/NodeDetailPage.tsx");
  assert.match(detail, /nodeComputeReservations/);
  assert.match(detail, /资源预留|璧勬簮棰勭暀/);
  assert.match(detail, /reserved_cpu_milli/);
  assert.match(detail, /reserved_gpu_count/);
  assert.match(detail, /compute-reservations/);
});

test("compute task overview and ops workbench keep standard card spacing", () => {
  const overview = read("src/pages/tasks/TasksOverviewPage.tsx");
  const ops = read("src/pages/ops/workbench/OpsWorkbenchPage.tsx");
  const css = read("src/styles/theme.css");

  assert.match(overview, /tasks-overview-stack/);
  assert.match(css, /\.tasks-overview-stack/);
  assert.match(css, /gap:\s*18px/);

  assert.match(ops, /ops-workbench-grid/);
  assert.match(ops, /ops-workbench-card/);
  assert.match(ops, /ops-workbench-card-scroll/);
  assert.match(css, /\.ops-workbench-card/);
  assert.match(css, /height:\s*360px/);
  assert.match(css, /\.ops-workbench-card-scroll/);
  assert.match(css, /overflow-y:\s*auto/);
});
