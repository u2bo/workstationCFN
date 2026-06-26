import { useEffect, useState } from "react";
import { Alert, App as AntdApp, Button, Card, Form, Input, InputNumber, Modal, Select, Space, Switch, Typography, Upload } from "antd";
import { CheckCircleOutlined, ExperimentOutlined, PlusOutlined, ReloadOutlined, SaveOutlined, UploadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ApiClientError, apiClient, getStoredToken } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { MetricCard } from "../../../components/MetricCard";
import { OperationLinks, operationColumnWidth } from "../../../components/OperationLinks";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import { useAuthStore } from "../../../store/auth";
import type { BackupJob, BackupPolicy, BackupPolicyPatch, RestoreJob, RestorePackageRequest, RestoreUpload } from "../../../types";
import { formatBytes, formatTime, valueOrDash } from "../../../utils/format";
import { hasPermission, permissionCodes } from "../../../utils/permissions";

function scopeText(scope?: string[]) {
  return scope?.length ? scope.join(" / ") : "-";
}

function restoreJobTitle(job?: RestoreJob) {
  if (!job) return "尚未执行";
  if (job.job_type === "validate") return "校验备份包";
  if (job.job_type === "dry_run") return "恢复演练";
  if (job.job_type === "restore_current") return "正式恢复";
  return valueOrDash(job.job_type);
}

function restoreJobSummary(job?: RestoreJob) {
  const impact = job?.impact_summary;
  const warnings = [...(job?.precheck_report?.warnings || []), ...(impact?.warnings || [])];
  return {
    title: restoreJobTitle(job),
    status: job?.status || "unknown",
    backupId: job?.manifest?.backup_id || job?.precheck_report?.manifest?.backup_id || impact?.backup_id,
    willRestore: impact?.will_restore,
    willOverwrite: impact?.will_overwrite,
    warnings,
    failureReason: job?.failure_reason || job?.precheck_report?.failure_reason
  };
}

type BackupPolicyFormValues = {
  enabled: boolean;
  schedule_type: string;
  schedule_time: string;
  schedule_weekday: number;
  retention_count: number;
  retention_days: number;
  backup_dir: string;
  capacity_warning_bytes: number;
};

type BackupPolicyFieldName = keyof BackupPolicyFormValues;

type ApiFieldError = {
  field?: unknown;
  message?: unknown;
};

const backupPolicyFieldLabels: Record<BackupPolicyFieldName, string> = {
  enabled: "启用策略",
  schedule_type: "周期",
  schedule_time: "执行时间",
  schedule_weekday: "每周执行日",
  retention_count: "保留份数",
  retention_days: "保留天数",
  backup_dir: "备份目录",
  capacity_warning_bytes: "容量告警"
};

function isBackupPolicyFieldName(field: unknown): field is BackupPolicyFieldName {
  return typeof field === "string" && field in backupPolicyFieldLabels;
}

function apiFieldErrors(error: unknown): ApiFieldError[] {
  if (!(error instanceof ApiClientError)) return [];
  const fields = error.details?.fields;
  return Array.isArray(fields) ? fields : [];
}

function applyBackupPolicyFieldErrors(form: ReturnType<typeof Form.useForm<BackupPolicyFormValues>>[0], error: unknown) {
  const fields = apiFieldErrors(error)
    .filter((item) => isBackupPolicyFieldName(item.field))
    .map((item) => ({
      name: item.field as BackupPolicyFieldName,
      errors: [typeof item.message === "string" && item.message ? item.message : `${backupPolicyFieldLabels[item.field as BackupPolicyFieldName]}配置无效`]
    }));
  if (fields.length) form.setFields(fields);
  return fields.length > 0;
}

function backupPolicyFormValues(policy?: BackupPolicy): BackupPolicyFormValues {
  return {
    enabled: Boolean(policy?.enabled),
    schedule_type: policy?.schedule_type || "daily",
    schedule_time: policy?.schedule_time || "02:00",
    schedule_weekday: policy?.schedule_weekday || 1,
    retention_count: policy?.retention_count || 7,
    retention_days: policy?.retention_days || 30,
    backup_dir: policy?.backup_dir || "",
    capacity_warning_bytes: policy?.capacity_warning_bytes || 0
  };
}

function normalizeBackupPolicyValues(values: BackupPolicyFormValues): BackupPolicyPatch {
  return {
    enabled: Boolean(values.enabled),
    schedule_type: values.schedule_type || "daily",
    schedule_time: String(values.schedule_time || "").trim(),
    schedule_weekday: Number(values.schedule_weekday || 1),
    retention_count: Number(values.retention_count || 1),
    retention_days: Number(values.retention_days || 1),
    backup_dir: String(values.backup_dir || "").trim(),
    capacity_warning_bytes: Number(values.capacity_warning_bytes || 0)
  };
}

export function BackupRestorePage() {
  const queryClient = useQueryClient();
  const { message } = AntdApp.useApp();
  const [backupPolicyForm] = Form.useForm<BackupPolicyFormValues>();
  const currentUser = useAuthStore((state) => state.user);
  const [backupPage, setBackupPage] = useState(1);
  const [backupPageSize, setBackupPageSize] = useState(20);
  const [restorePage, setRestorePage] = useState(1);
  const [restorePageSize, setRestorePageSize] = useState(20);
  const [restoreUpload, setRestoreUpload] = useState<RestoreUpload | null>(null);
  const [restoreValidationJob, setRestoreValidationJob] = useState<RestoreJob | null>(null);
  const [restoreDryRunJob, setRestoreDryRunJob] = useState<RestoreJob | null>(null);
  const [restoreExecuteJob, setRestoreExecuteJob] = useState<RestoreJob | null>(null);
  const [executeModalOpen, setExecuteModalOpen] = useState(false);
  const [confirmationValue, setConfirmationValue] = useState("");

  const canCreate = hasPermission(currentUser, permissionCodes.backupCreate);
  const canDownload = hasPermission(currentUser, permissionCodes.backupDownload);
  const canDelete = hasPermission(currentUser, permissionCodes.backupDelete);
  const canUpdatePolicy = hasPermission(currentUser, permissionCodes.backupPolicyUpdate);
  const canRestore = hasPermission(currentUser, permissionCodes.backupRestore);

  const overviewQuery = useQuery({ queryKey: ["backup-overview"], queryFn: apiClient.backupOverview });
  const backupsQuery = useQuery({
    queryKey: ["backups", backupPage, backupPageSize],
    queryFn: () => apiClient.backups(backupPage, backupPageSize)
  });
  const restoreJobsQuery = useQuery({
    queryKey: ["restore-jobs", restorePage, restorePageSize],
    queryFn: () => apiClient.restoreJobs(restorePage, restorePageSize)
  });

  const overview = overviewQuery.data;
  const backups = backupsQuery.data;
  const restoreJobs = restoreJobsQuery.data;
  const latestJob = overview?.latest_job;
  const policy = overview?.policy;
  const scheduleType = Form.useWatch("schedule_type", backupPolicyForm) || "daily";
  const latestRestoreAction = restoreExecuteJob || restoreDryRunJob || restoreValidationJob;
  const restoreSummary = restoreJobSummary(latestRestoreAction || undefined);
  const restoreCanExecute = Boolean(restoreUpload && (restoreValidationJob?.status === "succeeded" || restoreDryRunJob?.status === "succeeded"));
  const restoreConfirmationMatched = Boolean(restoreUpload && confirmationValue === restoreUpload.file_name);

  useEffect(() => {
    backupPolicyForm.setFieldsValue(backupPolicyFormValues(policy));
  }, [backupPolicyForm, policy]);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["backup-overview"] });
    queryClient.invalidateQueries({ queryKey: ["backups"] });
    queryClient.invalidateQueries({ queryKey: ["restore-jobs"] });
  };

  const restorePackagePayload = (): RestorePackageRequest | null => {
    if (!restoreUpload) return null;
    return { uploaded_file_ref: restoreUpload.uploaded_file_ref };
  };

  const createBackup = useMutation({
    mutationFn: apiClient.createBackup,
    onSuccess: () => {
      message.success("备份任务已创建");
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "备份任务创建失败")
  });

  const deleteBackup = useMutation({
    mutationFn: (id: string) => apiClient.deleteBackup(id),
    onSuccess: () => {
      message.success("备份已删除");
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "备份删除失败")
  });

  const updateBackupPolicy = useMutation({
    mutationFn: (values: BackupPolicyFormValues) => apiClient.updateBackupPolicy(normalizeBackupPolicyValues(values)),
    onSuccess: (nextPolicy) => {
      backupPolicyForm.setFieldsValue(backupPolicyFormValues(nextPolicy));
      message.success("备份策略已保存");
      refresh();
    },
    onError: (error: unknown) => {
      const hasFieldErrors = applyBackupPolicyFieldErrors(backupPolicyForm, error);
      message.error(hasFieldErrors ? "备份策略校验失败，请检查标红字段" : error instanceof Error ? error.message : "备份策略保存失败");
    }
  });

  const uploadRestorePackage = useMutation({
    mutationFn: (file: File) => apiClient.uploadRestorePackage(file),
    onSuccess: (upload) => {
      setRestoreUpload(upload);
      setRestoreValidationJob(null);
      setRestoreDryRunJob(null);
      setRestoreExecuteJob(null);
      setConfirmationValue("");
      message.success("备份包已上传，请继续校验");
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "备份包上传失败")
  });

  const validateRestore = useMutation({
    mutationFn: () => {
      const payload = restorePackagePayload();
      if (!payload) throw new Error("请先上传备份包");
      return apiClient.validateRestore(payload);
    },
    onSuccess: (job) => {
      setRestoreValidationJob(job);
      refresh();
      if (job.status === "succeeded") message.success("备份包校验通过");
      else message.warning(job.failure_reason || "备份包校验未通过，请查看校验结果");
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "备份包校验失败")
  });

  const dryRunRestore = useMutation({
    mutationFn: () => {
      const payload = restorePackagePayload();
      if (!payload) throw new Error("请先上传备份包");
      return apiClient.dryRunRestore(payload);
    },
    onSuccess: (job) => {
      setRestoreDryRunJob(job);
      refresh();
      if (job.status === "succeeded") message.success("恢复演练完成");
      else message.warning(job.failure_reason || "恢复演练未通过，请查看演练结果");
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "恢复演练失败")
  });

  const executeRestore = useMutation({
    mutationFn: () => {
      const payload = restorePackagePayload();
      if (!payload) throw new Error("请先上传备份包");
      return apiClient.executeRestore(payload);
    },
    onSuccess: (job) => {
      setRestoreExecuteJob(job);
      setExecuteModalOpen(false);
      setConfirmationValue("");
      refresh();
      message.success("正式恢复已提交，恢复完成后请重新登录");
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "正式恢复失败")
  });

  const downloadBackup = async (job: BackupJob) => {
    try {
      const token = getStoredToken();
      const response = await fetch(apiClient.backupDownloadUrl(job.id), {
        headers: {
          authorization: token ? `Bearer ${token}` : "",
          "x-workstation-client": "web_console"
        }
      });
      if (!response.ok) throw new Error(response.statusText || "备份下载失败");
      const blob = await response.blob();
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = job.backup_file_name || `${job.id}.zip`;
      link.click();
      URL.revokeObjectURL(url);
    } catch (error) {
      message.error(error instanceof Error ? error.message : "备份下载失败");
    }
  };

  const actionWidth = operationColumnWidth([
    canDownload ? { key: "download", label: "下载" } : null,
    canDelete ? { key: "delete", label: "删除" } : null
  ]);

  return (
    <div className="page-stack backup-restore-page">
      <PageHeader
        title="备份恢复"
        subtitle="管理平台配置与数据库备份，执行恢复前校验、演练和恢复记录追踪"
        actions={
          <Space wrap>
            <Button icon={<ReloadOutlined />} onClick={refresh}>
              刷新
            </Button>
            {canCreate ? (
              <Button type="primary" icon={<PlusOutlined />} loading={createBackup.isPending} onClick={() => createBackup.mutate()}>
                创建备份
              </Button>
            ) : null}
          </Space>
        }
      />

      <div className="metric-grid">
        <MetricCard title="备份总数" value={overview?.jobs?.total ?? backups?.total ?? 0} />
        <MetricCard title="最近备份" value={latestJob?.status || "-"} />
        <MetricCard title="最近备份大小" value={formatBytes(latestJob?.backup_size_bytes)} />
        <MetricCard title="备份策略" value={policy?.enabled ? "已启用" : "未启用"} />
      </div>

      <div className="section-grid">
        <Card
          className="surface-card"
          title="备份策略"
          loading={overviewQuery.isLoading}
          extra={
            <Button
              type="primary"
              icon={<SaveOutlined />}
              loading={updateBackupPolicy.isPending}
              disabled={!canUpdatePolicy}
              onClick={() => backupPolicyForm.submit()}
            >
              保存策略
            </Button>
          }
        >
          <Form form={backupPolicyForm} layout="vertical" onFinish={(values) => updateBackupPolicy.mutate(values)}>
            <div className="backup-policy-form-grid">
              <Form.Item name="enabled" label="启用策略" valuePropName="checked">
                <Switch disabled={!canUpdatePolicy} checkedChildren="开启" unCheckedChildren="关闭" />
              </Form.Item>
              <Form.Item name="schedule_type" label="周期" rules={[{ required: true, message: "请选择备份周期" }]}>
                <Select
                  disabled={!canUpdatePolicy}
                  options={[
                    { label: "每天", value: "daily" },
                    { label: "每周", value: "weekly" }
                  ]}
                />
              </Form.Item>
              <Form.Item name="schedule_time" label="执行时间" rules={[{ required: true, pattern: /^([01]\d|2[0-3]):[0-5]\d$/, message: "请输入 HH:mm 格式" }]}>
                <Input disabled={!canUpdatePolicy} placeholder="02:00" />
              </Form.Item>
              <Form.Item name="schedule_weekday" label="每周执行日" rules={[{ required: true, message: "请选择每周执行日" }]}>
                <Select
                  disabled={!canUpdatePolicy || scheduleType !== "weekly"}
                  options={[
                    { label: "周一", value: 1 },
                    { label: "周二", value: 2 },
                    { label: "周三", value: 3 },
                    { label: "周四", value: 4 },
                    { label: "周五", value: 5 },
                    { label: "周六", value: 6 },
                    { label: "周日", value: 7 }
                  ]}
                />
              </Form.Item>
              <Form.Item name="retention_count" label="保留份数" rules={[{ required: true, type: "number", min: 1, message: "保留份数至少为 1" }]}>
                <InputNumber disabled={!canUpdatePolicy} min={1} precision={0} style={{ width: "100%" }} />
              </Form.Item>
              <Form.Item name="retention_days" label="保留天数" rules={[{ required: true, type: "number", min: 1, message: "保留天数至少为 1" }]}>
                <InputNumber disabled={!canUpdatePolicy} min={1} precision={0} style={{ width: "100%" }} />
              </Form.Item>
              <Form.Item name="capacity_warning_bytes" label="容量告警（字节）" rules={[{ required: true, type: "number", min: 0, message: "容量告警不能小于 0" }]}>
                <InputNumber disabled={!canUpdatePolicy} min={0} precision={0} style={{ width: "100%" }} />
              </Form.Item>
              <Form.Item className="backup-policy-form-wide" name="backup_dir" label="备份目录" rules={[{ required: true, message: "请输入备份目录" }]}>
                <Input disabled={!canUpdatePolicy} placeholder="/var/lib/workstation-cfn/backups" />
              </Form.Item>
            </div>
          </Form>
          <div className="backup-policy-meta">
            <Typography.Text type="secondary">最近执行：{formatTime(policy?.last_run_at)}</Typography.Text>
            <Typography.Text type="secondary">最近状态：{valueOrDash(policy?.last_status)}</Typography.Text>
            <Typography.Text type="secondary">更新人：{valueOrDash(policy?.updated_by)}</Typography.Text>
          </div>
        </Card>
        <Card className="surface-card" title="最近备份" loading={overviewQuery.isLoading}>
          <Space direction="vertical" size={8}>
            <Typography.Text>{valueOrDash(latestJob?.backup_file_name || latestJob?.id)}</Typography.Text>
            <Space>
              <StatusTag status={latestJob?.status || "unknown"} />
              <Typography.Text type="secondary">{formatTime(latestJob?.updated_at)}</Typography.Text>
            </Space>
            <Typography.Text type="secondary">{valueOrDash(latestJob?.failure_reason)}</Typography.Text>
          </Space>
        </Card>
      </div>

      <Card className="surface-card restore-center-card" title="恢复中心">
        <div className="restore-center-stack">
          <Alert
            type="warning"
            showIcon
            message="恢复范围提醒"
            description="当前备份恢复只覆盖控制面数据库、配置和平台元数据；模型文件、镜像、k3s workloads、PVC/data volumes 不会随控制面备份恢复，请在恢复前确认目标环境已准备。"
          />
          <div className="restore-center-grid">
            <div className="restore-upload-panel">
              <Typography.Text strong>上传备份包</Typography.Text>
              <Typography.Text type="secondary">上传从本平台导出的备份 zip 包后，先校验再恢复。</Typography.Text>
              <Upload
                accept=".zip,application/zip"
                maxCount={1}
                showUploadList={false}
                beforeUpload={(file) => {
                  uploadRestorePackage.mutate(file);
                  return false;
                }}
              >
                <Button icon={<UploadOutlined />} loading={uploadRestorePackage.isPending} disabled={!canRestore}>
                  上传备份包
                </Button>
              </Upload>
              <div className="restore-package-info">
                <Typography.Text type="secondary">文件名</Typography.Text>
                <Typography.Text ellipsis={{ tooltip: restoreUpload?.file_name }}>{valueOrDash(restoreUpload?.file_name)}</Typography.Text>
                <Typography.Text type="secondary">文件大小</Typography.Text>
                <Typography.Text>{formatBytes(restoreUpload?.size_bytes)}</Typography.Text>
                <Typography.Text type="secondary">上传引用</Typography.Text>
                <Typography.Text ellipsis={{ tooltip: restoreUpload?.uploaded_file_ref }}>{valueOrDash(restoreUpload?.uploaded_file_ref)}</Typography.Text>
              </div>
            </div>
            <div className="restore-action-panel">
              <Space wrap>
                <Button
                  icon={<CheckCircleOutlined />}
                  disabled={!canRestore || !restoreUpload}
                  loading={validateRestore.isPending}
                  onClick={() => validateRestore.mutate()}
                >
                  校验备份包
                </Button>
                <Button
                  icon={<ExperimentOutlined />}
                  disabled={!canRestore || !restoreUpload}
                  loading={dryRunRestore.isPending}
                  onClick={() => dryRunRestore.mutate()}
                >
                  恢复演练
                </Button>
                <Button type="primary" danger disabled={!canRestore || !restoreCanExecute} onClick={() => setExecuteModalOpen(true)}>
                  执行恢复
                </Button>
              </Space>
              <div className="restore-result-panel">
                <div className="restore-result-head">
                  <Typography.Text strong>{restoreSummary.title}</Typography.Text>
                  <StatusTag status={restoreSummary.status} />
                </div>
                <div className="restore-result-grid">
                  <Typography.Text type="secondary">备份ID</Typography.Text>
                  <Typography.Text ellipsis={{ tooltip: restoreSummary.backupId }}>{valueOrDash(restoreSummary.backupId)}</Typography.Text>
                  <Typography.Text type="secondary">将恢复</Typography.Text>
                  <Typography.Text>{scopeText(restoreSummary.willRestore)}</Typography.Text>
                  <Typography.Text type="secondary">将覆盖</Typography.Text>
                  <Typography.Text>{scopeText(restoreSummary.willOverwrite)}</Typography.Text>
                  <Typography.Text type="secondary">失败原因</Typography.Text>
                  <Typography.Text ellipsis={{ tooltip: restoreSummary.failureReason }}>{valueOrDash(restoreSummary.failureReason)}</Typography.Text>
                  <Typography.Text type="secondary">提醒</Typography.Text>
                  <Typography.Text ellipsis={{ tooltip: restoreSummary.warnings.join(" / ") }}>{scopeText(restoreSummary.warnings)}</Typography.Text>
                </div>
              </div>
            </div>
          </div>
        </div>
      </Card>

      <Card className="surface-card" title="备份列表" loading={backupsQuery.isLoading}>
        <ConsoleTable<BackupJob>
          rowKey="id"
          dataSource={backups?.items || []}
          pagination={{
            current: backups?.page || backupPage,
            pageSize: backups?.page_size || backupPageSize,
            total: backups?.total || 0,
            showSizeChanger: true,
            onChange: (nextPage, nextPageSize) => {
              setBackupPage(nextPage);
              setBackupPageSize(nextPageSize || 20);
            }
          }}
          columns={[
            { title: "备份文件", dataIndex: "backup_file_name", width: 240, ellipsis: true, render: valueOrDash },
            { title: "类型", dataIndex: "job_type", width: 150, render: valueOrDash },
            { title: "状态", dataIndex: "status", width: 120, render: (status: string) => <StatusTag status={status} /> },
            { title: "大小", dataIndex: "backup_size_bytes", width: 120, render: formatBytes },
            { title: "范围", dataIndex: "backup_scope", width: 180, render: scopeText },
            { title: "创建人", dataIndex: "created_by", width: 150, render: valueOrDash },
            { title: "更新时间", dataIndex: "updated_at", width: 180, render: formatTime },
            {
              title: "操作",
              key: "actions",
              fixed: "right",
              width: actionWidth,
              render: (_, job) => (
                <OperationLinks
                  items={[
                    canDownload
                      ? { key: "download", label: "下载", disabled: job.status !== "succeeded", onClick: () => downloadBackup(job) }
                      : null,
                    canDelete
                      ? {
                          key: "delete",
                          label: "删除",
                          disabled: job.status === "running",
                          onClick: () => deleteBackup.mutate(job.id),
                          confirm: { title: "确认删除该备份？", okText: "删除", cancelText: "取消" }
                        }
                      : null
                  ]}
                />
              )
            }
          ]}
        />
      </Card>

      <Card className="surface-card" title="恢复记录" loading={restoreJobsQuery.isLoading}>
        <ConsoleTable<RestoreJob>
          rowKey="id"
          dataSource={restoreJobs?.items || []}
          pagination={{
            current: restoreJobs?.page || restorePage,
            pageSize: restoreJobs?.page_size || restorePageSize,
            total: restoreJobs?.total || 0,
            showSizeChanger: true,
            onChange: (nextPage, nextPageSize) => {
              setRestorePage(nextPage);
              setRestorePageSize(nextPageSize || 20);
            }
          }}
          columns={[
            { title: "任务ID", dataIndex: "id", width: 220, ellipsis: true },
            { title: "类型", dataIndex: "job_type", width: 160, render: valueOrDash },
            { title: "状态", dataIndex: "status", width: 120, render: (status: string) => <StatusTag status={status} /> },
            { title: "备份ID", dataIndex: "backup_job_id", width: 220, ellipsis: true, render: valueOrDash },
            { title: "失败原因", dataIndex: "failure_reason", ellipsis: true, render: valueOrDash },
            { title: "更新时间", dataIndex: "updated_at", width: 180, render: formatTime }
          ]}
        />
      </Card>

      <Modal
        title="确认执行恢复"
        open={executeModalOpen}
        okText="执行恢复"
        cancelText="取消"
        okButtonProps={{
          danger: true,
          disabled: !restoreConfirmationMatched,
          loading: executeRestore.isPending
        }}
        onOk={() => executeRestore.mutate()}
        onCancel={() => {
          setExecuteModalOpen(false);
          setConfirmationValue("");
        }}
      >
        <Space direction="vertical" size={12} className="restore-confirm-content">
          <Alert
            type="error"
            showIcon
            message="该操作会覆盖当前控制台数据"
            description="系统会先创建恢复前快照，但恢复过程中会暂停调度和部署操作。恢复完成后当前会话可能失效，需要重新登录。"
          />
          <Typography.Text>请输入备份文件名确认恢复：</Typography.Text>
          <Typography.Text code>{valueOrDash(restoreUpload?.file_name)}</Typography.Text>
          <Input value={confirmationValue} onChange={(event) => setConfirmationValue(event.target.value)} placeholder="输入完整备份文件名" />
        </Space>
      </Modal>
    </div>
  );
}
