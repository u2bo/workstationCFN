import type { ReactNode } from "react";
import { Space, Tooltip, Typography } from "antd";
import { StatusTag, statusText } from "./StatusTag";
import type { WorkstationNode } from "../types";

export interface NodeSelectOptionItem {
  value: string;
  label: ReactNode;
  labelText: string;
  title: string;
  node: WorkstationNode;
  disabled?: boolean;
  disabledReason?: string;
}

export function isControlPlaneNode(node?: Pick<WorkstationNode, "node_role">) {
  return node?.node_role === "control-plane";
}

export function nodeSchedulerStatus(node: WorkstationNode) {
  return String(node.scheduler_status?.status || (node.k8s_ready ? "ready" : "unknown"));
}

export function nodeSchedulerReadyForWorkloads(node: WorkstationNode) {
  const status = nodeSchedulerStatus(node);
  return status === "ready" || status === "dry_run";
}

export function nodeSelectDisabledReason(node: WorkstationNode) {
  if (isControlPlaneNode(node)) return "控制节点不可承载服务或任务";
  if (node.status === "offline") return "节点离线";
  if ((node.scheduling_state || "active") !== "active") return "节点已隔离";
  if (!nodeSchedulerReadyForWorkloads(node)) return "调度器未就绪";
  return "";
}

function nodeSelectLabelText(node: WorkstationNode, disabledReason?: string) {
  const parts = [
    node.name,
    node.ip,
    node.node_type || "node",
    node.node_role || "worker",
    `运行:${statusText(String(node.status || "unknown"))}`,
    `调度:${statusText(String(node.scheduling_state || "active"))}`,
    `调度器:${statusText(nodeSchedulerStatus(node))}`,
    disabledReason
  ].filter(Boolean);
  return parts.join(" ");
}

export function nodeSelectSelectedLabel(node: WorkstationNode) {
  return [node.name, node.ip].filter(Boolean).join(" ");
}

export function NodeSelectOption({ node, disabledReason }: { node: WorkstationNode; disabledReason?: string }) {
  const scheduler = node.scheduler_status;
  const schedulerMessage = scheduler?.message || scheduler?.cluster_status || disabledReason || "";
  const content = (
    <Space direction="vertical" size={4} style={{ width: "100%" }}>
      <Space size={8} wrap>
        <Typography.Text strong>{node.name}</Typography.Text>
        <Typography.Text type="secondary">{node.ip || "-"}</Typography.Text>
        <Typography.Text type="secondary">{node.node_type || "node"}</Typography.Text>
        <Typography.Text type="secondary">{node.node_role || "worker"}</Typography.Text>
      </Space>
      <Space size={6} wrap>
        <span>运行</span>
        <StatusTag status={String(node.status || "unknown")} />
        <span>可调度</span>
        <StatusTag status={String(node.scheduling_state || "active")} />
        <span>调度器</span>
        <StatusTag status={nodeSchedulerStatus(node)} />
        {disabledReason ? <Typography.Text type="danger">{disabledReason}</Typography.Text> : null}
      </Space>
    </Space>
  );
  return schedulerMessage ? (
    <Tooltip title={schedulerMessage} placement="right">
      {content}
    </Tooltip>
  ) : (
    content
  );
}

export function renderNodeSelectDropdownOption(option: any) {
  const item = option?.data as NodeSelectOptionItem | undefined;
  if (!item?.node) return option?.label;
  return <NodeSelectOption node={item.node} disabledReason={item.disabledReason} />;
}

export function buildNodeSelectOptions(nodes: WorkstationNode[]): NodeSelectOptionItem[] {
  return nodes.map((node) => {
    const disabledReason = nodeSelectDisabledReason(node);
    const labelText = nodeSelectLabelText(node, disabledReason);
    return {
      value: node.id,
      label: nodeSelectSelectedLabel(node),
      labelText,
      title: labelText,
      node,
      disabled: Boolean(disabledReason),
      disabledReason: disabledReason || undefined
    };
  });
}
