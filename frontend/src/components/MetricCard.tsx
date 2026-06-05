import type { ReactNode } from "react";
import { Card, Statistic } from "antd";

export function MetricCard({ title, value, suffix, icon }: { title: string; value: string | number; suffix?: string; icon?: ReactNode }) {
  return (
    <Card className="metric-card">
      <div className="metric-icon">{icon}</div>
      <Statistic title={title} value={value} suffix={suffix} />
    </Card>
  );
}
