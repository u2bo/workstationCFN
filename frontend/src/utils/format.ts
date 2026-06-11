export function formatTime(value?: string | number | null) {
  if (!value) return "-";
  const date = typeof value === "number" ? new Date(value) : new Date(value);
  if (Number.isNaN(date.getTime())) return String(value);
  return date.toLocaleString("zh-CN", { hour12: false });
}

export function formatBytes(value?: number | null) {
  if (!value || value <= 0) return "-";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let size = value;
  let index = 0;
  while (size >= 1024 && index < units.length - 1) {
    size /= 1024;
    index += 1;
  }
  return `${size.toFixed(index === 0 ? 0 : 1)} ${units[index]}`;
}

type ReservationSummaryLike = Partial<
  Record<
    | "cpu_milli"
    | "reserved_cpu_milli"
    | "memory_bytes"
    | "reserved_memory_bytes"
    | "gpu_count"
    | "reserved_gpu_count"
    | "npu_count"
    | "reserved_npu_count",
    unknown
  >
>;

function numericValue(record: ReservationSummaryLike | undefined | null, ...keys: Array<keyof ReservationSummaryLike>) {
  if (!record) return 0;
  for (const key of keys) {
    const raw = record[key];
    if (typeof raw === "number" && Number.isFinite(raw)) return raw;
    if (typeof raw === "string" && raw.trim() !== "") {
      const value = Number(raw);
      if (Number.isFinite(value)) return value;
    }
  }
  return 0;
}

export function formatCPUMilli(value?: number | null) {
  if (!value || value <= 0) return "-";
  if (value < 1000) return `${value}m`;
  const cores = value / 1000;
  return `${Number.isInteger(cores) ? cores.toFixed(0) : cores.toFixed(1)} 核`;
}

export function formatDurationSeconds(value?: number | null) {
  if (value === undefined || value === null || value < 0) return "-";
  const seconds = Math.floor(value);
  if (seconds < 60) return `${seconds} 秒`;
  const minutes = Math.floor(seconds / 60);
  const restSeconds = seconds % 60;
  if (minutes < 60) return restSeconds ? `${minutes} 分 ${restSeconds} 秒` : `${minutes} 分`;
  const hours = Math.floor(minutes / 60);
  const restMinutes = minutes % 60;
  return restMinutes ? `${hours} 小时 ${restMinutes} 分` : `${hours} 小时`;
}

export function formatDurationRangeSeconds(min?: number | null, max?: number | null) {
  if (min === undefined || min === null || max === undefined || max === null) return "-";
  if (min === max) return formatDurationSeconds(min);
  return `${formatDurationSeconds(min)} - ${formatDurationSeconds(max)}`;
}

export function formatComputeReservationSummary(summary?: ReservationSummaryLike | null) {
  const cpuMilli = numericValue(summary, "cpu_milli", "reserved_cpu_milli");
  const memoryBytes = numericValue(summary, "memory_bytes", "reserved_memory_bytes");
  const gpuCount = numericValue(summary, "gpu_count", "reserved_gpu_count");
  const npuCount = numericValue(summary, "npu_count", "reserved_npu_count");
  const parts = [
    cpuMilli > 0 ? `CPU ${formatCPUMilli(cpuMilli)}` : "",
    memoryBytes > 0 ? `内存 ${formatBytes(memoryBytes)}` : "",
    gpuCount > 0 ? `GPU ${gpuCount}` : "",
    npuCount > 0 ? `NPU ${npuCount}` : ""
  ].filter(Boolean);
  return parts.length ? parts.join(" / ") : "-";
}

export function valueOrDash(value: unknown) {
  if (value === undefined || value === null || value === "") return "-";
  return String(value);
}

export function parseLabels(raw: string) {
  return raw
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean)
    .reduce<Record<string, string>>((labels, line) => {
      const [key, ...rest] = line.split("=");
      if (key.trim()) labels[key.trim()] = rest.join("=").trim();
      return labels;
    }, {});
}

export function labelsToText(labels?: Record<string, unknown>) {
  return Object.entries(labels || {})
    .map(([key, value]) => `${key}=${String(value)}`)
    .join("\n");
}
