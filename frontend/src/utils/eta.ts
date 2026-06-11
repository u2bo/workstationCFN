import type { ComputeTaskEta } from "../types";
import { formatDurationRangeSeconds, formatTime } from "./format";

export function etaStatusLabel(status?: string) {
  switch (status) {
    case "estimated":
      return "已估算";
    case "insufficient_data":
      return "历史数据不足";
    case "blocked":
      return "暂不可估算";
    case "not_applicable":
      return "-";
    case "unknown":
      return "无法估算";
    default:
      return status || "-";
  }
}

export function etaConfidenceLabel(confidence?: string) {
  switch (confidence) {
    case "high":
      return "高置信";
    case "medium":
      return "中置信";
    case "low":
      return "低置信";
    default:
      return confidence || "-";
  }
}

export function formatEtaWaitRange(eta?: ComputeTaskEta | null) {
  if (!eta) return "-";
  if (eta.status !== "estimated") return etaStatusLabel(eta.status);
  return formatDurationRangeSeconds(eta.estimated_wait_seconds_min, eta.estimated_wait_seconds_max);
}

export function formatEtaStartRange(eta?: ComputeTaskEta | null) {
  if (!eta || eta.status !== "estimated") return "-";
  const min = formatTime(eta.estimated_start_at_min);
  const max = formatTime(eta.estimated_start_at_max);
  if (min === "-" || max === "-") return "-";
  if (min === max) return min;
  return `${min} - ${max}`;
}

export function etaTooltipText(eta?: ComputeTaskEta | null) {
  if (!eta) return "暂无 ETA 数据";
  const lines = [
    `状态：${etaStatusLabel(eta.status)}`,
    eta.confidence ? `置信度：${etaConfidenceLabel(eta.confidence)}` : "",
    eta.queue_position ? `队列位置：#${eta.queue_position}` : "",
    eta.blocking_reason ? `阻塞原因：${eta.blocking_reason}` : "",
    ...(eta.basis || []).map((item) => `依据：${item}`)
  ].filter(Boolean);
  return lines.length ? lines.join("\n") : "暂无 ETA 数据";
}
