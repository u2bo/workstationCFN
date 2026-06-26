import { useEffect } from "react";
import { App as AntdApp, Button, Card, Col, Descriptions, Form, InputNumber, Row, Select, Space, Switch } from "antd";
import { ReloadOutlined, SaveOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { PageHeader } from "../../../components/PageHeader";
import { useAuthStore } from "../../../store/auth";
import type { ComputeSchedulerPolicy } from "../../../types";
import { formatDurationSeconds } from "../../../utils/format";
import { hasPermission, permissionCodes } from "../../../utils/permissions";

const manualNodePolicyOptions = [{ label: "保持排队", value: "keep_waiting" }];

export function SchedulerPolicyPage() {
  const [form] = Form.useForm<ComputeSchedulerPolicy>();
  const { message } = AntdApp.useApp();
  const queryClient = useQueryClient();
  const currentUser = useAuthStore((state) => state.user);
  const canUpdate = hasPermission(currentUser, permissionCodes.tasksSchedulerUpdate);
  const policyQuery = useQuery({ queryKey: ["compute-scheduler-policy"], queryFn: apiClient.computeSchedulerPolicy });
  const effectivePolicy = policyQuery.data?.effective_policy;

  const updatePolicy = useMutation({
    mutationFn: apiClient.updateComputeSchedulerPolicy,
    onSuccess: (data) => {
      form.setFieldsValue(data.effective_policy);
      queryClient.invalidateQueries({ queryKey: ["compute-scheduler-policy"] });
      queryClient.invalidateQueries({ queryKey: ["compute-task-overview"] });
      message.success("调度策略已保存");
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "调度策略保存失败")
  });

  useEffect(() => {
    if (effectivePolicy) form.setFieldsValue(effectivePolicy);
  }, [effectivePolicy, form]);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["compute-scheduler-policy"] });
  };

  const submit = (values: ComputeSchedulerPolicy) => {
    updatePolicy.mutate(values);
  };

  return (
    <>
      <PageHeader
        title="调度策略"
        subtitle="配置算力任务并发、超时、手动选节点和资源预留回收规则"
        actions={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={refresh}>
              刷新
            </Button>
          </Space>
        }
      />

      <Row gutter={[16, 16]}>
        <Col xs={24} xl={16}>
          <Card className="surface-card" loading={policyQuery.isLoading}>
            <Form
              form={form}
              layout="vertical"
              disabled={!canUpdate}
              onFinish={submit}
              initialValues={{
                max_active_tasks: 3,
                max_active_tasks_per_node: 1,
                queued_timeout_seconds: 0,
                scheduling_timeout_seconds: 900,
                running_timeout_seconds: 0,
                orphan_reservation_grace_seconds: 300,
                manual_node_selection_enabled: true,
                manual_node_unavailable_policy: "keep_waiting"
              }}
            >
              <Row gutter={16}>
                <Col xs={24} md={12}>
                  <Form.Item name="max_active_tasks" label="全局并发上限" rules={[{ required: true }]}>
                    <InputNumber min={0} style={{ width: "100%" }} />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="max_active_tasks_per_node" label="单节点并发上限" rules={[{ required: true }]}>
                    <InputNumber min={0} style={{ width: "100%" }} />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="queued_timeout_seconds" label="排队超时（秒）" rules={[{ required: true }]}>
                    <InputNumber min={0} style={{ width: "100%" }} />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="scheduling_timeout_seconds" label="调度超时（秒）" rules={[{ required: true }]}>
                    <InputNumber min={1} style={{ width: "100%" }} />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="running_timeout_seconds" label="运行超时（秒）" rules={[{ required: true }]}>
                    <InputNumber min={0} style={{ width: "100%" }} />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="orphan_reservation_grace_seconds" label="孤儿预留回收宽限（秒）" rules={[{ required: true }]}>
                    <InputNumber min={1} style={{ width: "100%" }} />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="manual_node_selection_enabled" label="允许手动选节点" valuePropName="checked" rules={[{ required: true }]}>
                    <Switch checkedChildren="开启" unCheckedChildren="关闭" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="manual_node_unavailable_policy" label="手动节点不可用策略" rules={[{ required: true }]}>
                    <Select options={manualNodePolicyOptions} />
                  </Form.Item>
                </Col>
              </Row>
              <Space>
                <Button type="primary" htmlType="submit" icon={<SaveOutlined />} loading={updatePolicy.isPending} disabled={!canUpdate}>
                  保存策略
                </Button>
              </Space>
            </Form>
          </Card>
        </Col>
        <Col xs={24} xl={8}>
          <Card className="surface-card" title="当前生效值" loading={policyQuery.isLoading}>
            <Descriptions column={1} size="small">
              <Descriptions.Item label="全局并发">{effectivePolicy?.max_active_tasks ?? "-"}</Descriptions.Item>
              <Descriptions.Item label="单节点并发">{effectivePolicy?.max_active_tasks_per_node ?? "-"}</Descriptions.Item>
              <Descriptions.Item label="排队超时">{formatDurationSeconds(effectivePolicy?.queued_timeout_seconds || 0)}</Descriptions.Item>
              <Descriptions.Item label="调度超时">{formatDurationSeconds(effectivePolicy?.scheduling_timeout_seconds || 0)}</Descriptions.Item>
              <Descriptions.Item label="运行超时">{formatDurationSeconds(effectivePolicy?.running_timeout_seconds || 0)}</Descriptions.Item>
              <Descriptions.Item label="预留回收">{formatDurationSeconds(effectivePolicy?.orphan_reservation_grace_seconds || 0)}</Descriptions.Item>
            </Descriptions>
          </Card>
        </Col>
      </Row>
    </>
  );
}
