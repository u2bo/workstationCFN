import type { ServiceInstance } from "../types";

type RuntimeStage = "pulling_image" | "starting" | "warming_model";

function runtimeValue(summary: Record<string, unknown> | undefined, key: string) {
  const value = summary?.[key];
  return typeof value === "string" ? value.trim() : "";
}

function runtimeBool(summary: Record<string, unknown> | undefined, key: string) {
  const value = summary?.[key];
  return typeof value === "boolean" ? value : undefined;
}

function normalizeRuntimeValue(value: string) {
  return value.toLowerCase().replace(/[\s_-]/g, "");
}

export function serviceRuntimeStage(service: ServiceInstance): RuntimeStage | undefined {
  if (service.status !== "deploying") {
    return undefined;
  }
  const summary = service.resource_summary;
  const reason = normalizeRuntimeValue(runtimeValue(summary, "reason"));
  const phase = normalizeRuntimeValue(runtimeValue(summary, "phase"));
  const ready = runtimeBool(summary, "ready");

  if (reason === "imagepullbackoff" || reason === "errimagepull" || reason === "containercreating") {
    return "pulling_image";
  }
  if (reason === "podinitializing" || phase === "pending" || phase === "containercreating") {
    return "starting";
  }
  if (reason === "containersnotready" || (phase === "running" && ready === false)) {
    return "warming_model";
  }
  return undefined;
}

export function serviceDisplayStatus(service: ServiceInstance) {
  return serviceRuntimeStage(service) || service.status;
}

export function serviceDisplayHealth(service: ServiceInstance) {
  return service.status === "deploying" && serviceRuntimeStage(service) ? "checking" : service.health_status;
}

export function serviceRuntimeMessage(service?: ServiceInstance) {
  const summary = service?.resource_summary;
  const reason = runtimeValue(summary, "reason");
  const message = runtimeValue(summary, "message");
  if (reason && message) {
    return `${reason}: ${message}`;
  }
  return reason || message || "";
}
