import { Table } from "antd";
import type { TableProps } from "antd";

export function ConsoleTable<RecordType extends object = object>({
  className,
  scroll,
  tableLayout,
  ...props
}: TableProps<RecordType>) {
  return (
    <Table<RecordType>
      className={["console-table", className].filter(Boolean).join(" ")}
      scroll={scroll ?? { x: "max-content" }}
      tableLayout={tableLayout ?? "fixed"}
      {...props}
    />
  );
}
