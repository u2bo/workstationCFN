import type { ReactNode } from "react";
import { Button, Empty } from "antd";

export function EmptyAction({ description, action }: { description: string; action?: ReactNode }) {
  return <Empty className="empty-action" description={description}>{action || <Button disabled>暂无操作</Button>}</Empty>;
}
