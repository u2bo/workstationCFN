import type { ReactNode } from "react";
import { Button, Popconfirm, Tooltip } from "antd";

export interface OperationLinkItem {
  key: string;
  label: ReactNode;
  onClick?: () => void;
  disabled?: boolean;
  loading?: boolean;
  primary?: boolean;
  tooltip?: ReactNode;
  confirm?: {
    title: ReactNode;
    description?: ReactNode;
    okText?: string;
    cancelText?: string;
  };
}

function textWidth(label: ReactNode) {
  if (typeof label === "string" || typeof label === "number") {
    return Array.from(String(label)).reduce((total, char) => total + (char.charCodeAt(0) > 255 ? 2 : 1), 0);
  }
  return 4;
}

export function operationColumnWidth(
  items: Array<OperationLinkItem | false | null | undefined>,
  options: { min?: number; max?: number } = {}
) {
  const visibleItems = items.filter(Boolean) as OperationLinkItem[];
  if (visibleItems.length === 0) return options.min ?? 96;

  const textUnits = visibleItems.reduce((total, item) => total + textWidth(item.label), 0);
  const separatorWidth = Math.max(0, visibleItems.length - 1) * 18;
  const estimated = textUnits * 8 + separatorWidth + 32;
  const min = options.min ?? 104;
  const max = options.max ?? 240;
  return Math.min(Math.max(estimated, min), max);
}

export function OperationLinks({ items }: { items: Array<OperationLinkItem | false | null | undefined> }) {
  const visibleItems = items.filter(Boolean) as OperationLinkItem[];

  return (
    <span className="operation-links">
      {visibleItems.map((item, index) => {
        const button = (
          <Button
            type="link"
            size="small"
            className={["operation-action", item.primary ? "operation-action-primary" : ""].filter(Boolean).join(" ")}
            disabled={item.disabled}
            loading={item.loading}
            onClick={item.confirm || item.disabled ? undefined : item.onClick}
          >
            {item.label}
          </Button>
        );
        const action = item.tooltip ? (
          <Tooltip title={item.tooltip}>
            <span>{button}</span>
          </Tooltip>
        ) : (
          button
        );

        return (
          <span className="operation-item" key={item.key}>
            {index > 0 ? <span className="operation-separator">/</span> : null}
            {item.confirm && !item.disabled ? (
              <Popconfirm
                title={item.confirm.title}
                description={item.confirm.description}
                okText={item.confirm.okText || "确认"}
                cancelText={item.confirm.cancelText || "取消"}
                onConfirm={item.onClick}
              >
                {action}
              </Popconfirm>
            ) : (
              action
            )}
          </span>
        );
      })}
    </span>
  );
}
