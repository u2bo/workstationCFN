import { Tag } from "antd";

const statusMap: Record<string, { text: string; color: string }> = {
  checking: { text: "检查中", color: "processing" },
  active: { text: "启用", color: "success" },
  disabled: { text: "禁用", color: "default" },
  isolated: { text: "已隔离", color: "warning" },
  online: { text: "在线", color: "success" },
  offline: { text: "离线", color: "error" },
  joining: { text: "接入中", color: "processing" },
  running: { text: "运行中", color: "success" },
  stopped: { text: "已停止", color: "warning" },
  abnormal: { text: "异常", color: "error" },
  deploying: { text: "部署中", color: "processing" },
  pulling_image: { text: "拉取镜像中", color: "processing" },
  starting: { text: "启动中", color: "processing" },
  warming_model: { text: "模型加载中", color: "processing" },
  passing: { text: "健康", color: "success" },
  failing: { text: "失败", color: "error" },
  failed: { text: "失败", color: "error" },
  succeeded: { text: "成功", color: "success" },
  ready: { text: "就绪", color: "success" },
  healthy: { text: "健康", color: "success" },
  available: { text: "可用", color: "success" },
  passed: { text: "通过", color: "success" },
  not_ready: { text: "未就绪", color: "warning" },
  unavailable: { text: "不可用", color: "error" },
  missing: { text: "未安装", color: "warning" },
  dry_run: { text: "演练", color: "processing" },
  queued: { text: "排队中", color: "processing" },
  scheduling: { text: "调度中", color: "processing" },
  blocked: { text: "已阻塞", color: "warning" },
  canceling: { text: "取消中", color: "warning" },
  canceled: { text: "已取消", color: "default" },
  pending: { text: "等待中", color: "processing" },
  warning: { text: "告警", color: "warning" },
  high_load: { text: "高负载", color: "warning" },
  unknown: { text: "未知", color: "default" },
  deleted: { text: "已删除", color: "default" },
  discovered: { text: "已发现", color: "processing" },
  manual: { text: "手动录入", color: "default" },
  invited: { text: "待接入", color: "processing" },
  registered: { text: "已注册", color: "success" },
  open: { text: "未处理", color: "error" },
  acknowledged: { text: "已确认", color: "warning" },
  resolved: { text: "已恢复", color: "success" },
  info: { text: "信息", color: "processing" },
  critical: { text: "严重", color: "error" },
  error: { text: "错误", color: "error" }
};

export function statusText(status?: string) {
  if (!status) return "未知";
  return statusMap[status]?.text || status;
}

export function StatusTag({ status }: { status?: string }) {
  const item = statusMap[status || "unknown"] || { text: status || "未知", color: "default" };
  return <Tag color={item.color}>{item.text}</Tag>;
}
