import { useState } from "react";
import { App as AntdApp, Button, Card, Space, Tag, Typography } from "antd";
import { PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient, getStoredToken } from "../api/client";
import { ConsoleTable } from "../components/ConsoleTable";
import { MetricCard } from "../components/MetricCard";
import { OperationLinks, operationColumnWidth } from "../components/OperationLinks";
import { PageHeader } from "../components/PageHeader";
import { StatusTag } from "../components/StatusTag";
import { useAuthStore } from "../store/auth";
import type { BackupJob, RestoreJob } from "../types";
import { formatBytes, formatTime, valueOrDash } from "../utils/format";
import { hasPermission, permissionCodes } from "../utils/permissions";

function scopeText(scope?: string[]) {
  return scope?.length ? scope.join(" / ") : "-";
}

function policyText(enabled?: boolean) {
  return enabled ? <Tag color="success">已启用</Tag> : <Tag>未启用</Tag>;
}

export function BackupRestorePage() {
  const queryClient = useQueryClient();
  const { message } = AntdApp.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const [backupPage, setBackupPage] = useState(1);
  const [backupPageSize, setBackupPageSize] = useState(20);
  const [restorePage, setRestorePage] = useState(1);
  const [restorePageSize, setRestorePageSize] = useState(20);

  const canCreate = hasPermission(currentUser, permissionCodes.backupCreate);
  const canDownload = hasPermission(currentUser, permissionCodes.backupDownload);
  const canDelete = hasPermission(currentUser, permissionCodes.backupDelete);

  const overviewQuery = useQuery({ queryKey: ["backup-overview"], queryFn: apiClient.backupOverview });
  const backupsQuery = useQuery({
    queryKey: ["backups", backupPage, backupPageSize],
    queryFn: () => apiClient.backups(backupPage, backupPageSize)
  });
  const restoreJobsQuery = useQuery({
    queryKey: ["restore-jobs", restorePage, restorePageSize],
    queryFn: () => apiClient.restoreJobs(restorePage, restorePageSize)
  });

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["backup-overview"] });
    queryClient.invalidateQueries({ queryKey: ["backups"] });
    queryClient.invalidateQueries({ queryKey: ["restore-jobs"] });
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

  const overview = overviewQuery.data;
  const backups = backupsQuery.data;
  const restoreJobs = restoreJobsQuery.data;
  const latestJob = overview?.latest_job;
  const policy = overview?.policy;
  const actionWidth = operationColumnWidth([
    canDownload ? { key: "download", label: "下载" } : null,
    canDelete ? { key: "delete", label: "删除" } : null
  ]);

  return (
    <>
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
        <Card className="surface-card" title="备份策略" loading={overviewQuery.isLoading}>
          <Space direction="vertical" size={8}>
            <Space>
              <Typography.Text type="secondary">状态</Typography.Text>
              {policyText(policy?.enabled)}
            </Space>
            <Typography.Text>目录：{valueOrDash(policy?.backup_dir)}</Typography.Text>
            <Typography.Text>计划：{valueOrDash(policy?.schedule_type)} {valueOrDash(policy?.schedule_time)}</Typography.Text>
            <Typography.Text>保留：{policy?.retention_count ?? "-"} 份 / {policy?.retention_days ?? "-"} 天</Typography.Text>
          </Space>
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
    </>
  );
}
