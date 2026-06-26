import { useEffect, useMemo, useState } from "react";
import {
  Alert,
  App as AntdApp,
  Button,
  Card,
  Descriptions,
  Form,
  Input,
  InputNumber,
  Modal,
  Select,
  Space,
  Switch,
  Tag,
  Tooltip,
  Typography
} from "antd";
import { PlusOutlined, ReloadOutlined, SafetyCertificateOutlined, SaveOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { OperationLinks, operationColumnWidth } from "../../../components/OperationLinks";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import { useAuthStore } from "../../../store/auth";
import type { DirectoryLoginTestResult, DirectoryRoleMapping, DirectorySettings, ManagedRole } from "../../../types";
import { hasPermission, permissionCodes } from "../../../utils/permissions";

interface DirectorySettingsFormValues {
  enabled: boolean;
  login_label: string;
  default_login_method: "local" | "ldap";
  server_url: string;
  start_tls_enabled: boolean;
  tls_skip_verify: boolean;
  bind_dn: string;
  bind_password?: string;
  user_base_dn: string;
  user_filter: string;
  username_attribute: string;
  display_name_attribute: string;
  email_attribute: string;
  group_base_dn: string;
  group_filter: string;
  group_name_attribute: string;
  group_member_attribute: string;
  default_role_id: string;
}

interface DirectoryRoleMappingFormValues {
  group_match_type: "dn" | "name";
  group_value: string;
  role_id: string;
  priority: number;
  enabled: boolean;
}

interface DirectoryLoginTestFormValues {
  username: string;
  password: string;
}

const defaultSettingsFormValues: DirectorySettingsFormValues = {
  enabled: false,
  login_label: "企业账号",
  default_login_method: "local",
  server_url: "",
  start_tls_enabled: false,
  tls_skip_verify: false,
  bind_dn: "",
  user_base_dn: "",
  user_filter: "(&(objectClass=user)(sAMAccountName={username}))",
  username_attribute: "sAMAccountName",
  display_name_attribute: "displayName",
  email_attribute: "mail",
  group_base_dn: "",
  group_filter: "(member={user_dn})",
  group_name_attribute: "cn",
  group_member_attribute: "member",
  default_role_id: ""
};

function settingsToFormValues(settings: DirectorySettings): DirectorySettingsFormValues {
  return {
    enabled: settings.enabled,
    login_label: settings.login_label || defaultSettingsFormValues.login_label,
    default_login_method: settings.default_login_method || "local",
    server_url: settings.server_url || "",
    start_tls_enabled: settings.start_tls_enabled,
    tls_skip_verify: settings.tls_skip_verify,
    bind_dn: settings.bind_dn || "",
    user_base_dn: settings.user_base_dn || "",
    user_filter: settings.user_filter || defaultSettingsFormValues.user_filter,
    username_attribute: settings.username_attribute || defaultSettingsFormValues.username_attribute,
    display_name_attribute: settings.display_name_attribute || defaultSettingsFormValues.display_name_attribute,
    email_attribute: settings.email_attribute || defaultSettingsFormValues.email_attribute,
    group_base_dn: settings.group_base_dn || "",
    group_filter: settings.group_filter || defaultSettingsFormValues.group_filter,
    group_name_attribute: settings.group_name_attribute || defaultSettingsFormValues.group_name_attribute,
    group_member_attribute: settings.group_member_attribute || defaultSettingsFormValues.group_member_attribute,
    default_role_id: settings.default_role_id || ""
  };
}

function settingsPayloadFromValues(values: DirectorySettingsFormValues): Partial<DirectorySettings> & { bind_password?: string } {
  const payload: Partial<DirectorySettings> & { bind_password?: string } = {
    enabled: values.enabled,
    login_label: values.login_label,
    default_login_method: values.default_login_method,
    server_url: values.server_url,
    start_tls_enabled: values.start_tls_enabled,
    tls_skip_verify: values.tls_skip_verify,
    bind_dn: values.bind_dn,
    user_base_dn: values.user_base_dn,
    user_filter: values.user_filter,
    username_attribute: values.username_attribute,
    display_name_attribute: values.display_name_attribute,
    email_attribute: values.email_attribute,
    group_base_dn: values.group_base_dn,
    group_filter: values.group_filter,
    group_name_attribute: values.group_name_attribute,
    group_member_attribute: values.group_member_attribute,
    default_role_id: values.default_role_id
  };
  if (values.bind_password) payload.bind_password = values.bind_password;
  return payload;
}

function roleOptionsFromRoles(roles: ManagedRole[]) {
  return roles
    .filter((role) => role.status !== "disabled")
    .map((role) => ({
      label: `${role.name} (${role.code})`,
      value: role.id
    }));
}

function roleName(roleId: string, roles: ManagedRole[]) {
  const role = roles.find((item) => item.id === roleId);
  return role ? `${role.name} (${role.code})` : roleId || "-";
}

function EllipsisValue({ value }: { value: string }) {
  return (
    <Tooltip title={value}>
      <Typography.Text ellipsis style={{ maxWidth: 360 }}>
        {value || "-"}
      </Typography.Text>
    </Tooltip>
  );
}

function loginTestSummary(result?: DirectoryLoginTestResult | null) {
  if (!result) return null;
  const groupCount = result.groups?.length || 0;
  return (
    <Descriptions column={1} size="small" bordered>
      <Descriptions.Item label="账号">{result.username || "-"}</Descriptions.Item>
      <Descriptions.Item label="显示名称">{result.display_name || "-"}</Descriptions.Item>
      <Descriptions.Item label="邮箱">{result.email || "-"}</Descriptions.Item>
      <Descriptions.Item label="用户 DN">
        <EllipsisValue value={result.user_dn || "-"} />
      </Descriptions.Item>
      <Descriptions.Item label="命中角色">{result.role_code || result.role_id || "-"}</Descriptions.Item>
      <Descriptions.Item label="命中映射">{result.matched_mapping || "-"}</Descriptions.Item>
      <Descriptions.Item label="企业组">{groupCount}</Descriptions.Item>
    </Descriptions>
  );
}

export function DirectorySettingsPage() {
  const queryClient = useQueryClient();
  const { message } = AntdApp.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const [settingsForm] = Form.useForm<DirectorySettingsFormValues>();
  const [mappingForm] = Form.useForm<DirectoryRoleMappingFormValues>();
  const [loginTestForm] = Form.useForm<DirectoryLoginTestFormValues>();
  const [mappingOpen, setMappingOpen] = useState(false);
  const [editingMapping, setEditingMapping] = useState<DirectoryRoleMapping | null>(null);
  const [loginTestOpen, setLoginTestOpen] = useState(false);
  const [loginResult, setLoginResult] = useState<DirectoryLoginTestResult | null>(null);

  const canManage = hasPermission(currentUser, permissionCodes.directoryManage);
  const canTest = hasPermission(currentUser, permissionCodes.directoryTest);

  const settingsQuery = useQuery({ queryKey: ["directory-settings"], queryFn: apiClient.directorySettings });
  const mappingsQuery = useQuery({ queryKey: ["directory-role-mappings"], queryFn: apiClient.directoryRoleMappings });
  const rolesQuery = useQuery({ queryKey: ["roles"], queryFn: apiClient.roles });

  const settings = settingsQuery.data;
  const mappings = mappingsQuery.data || [];
  const roles = rolesQuery.data || [];
  const roleOptions = useMemo(() => roleOptionsFromRoles(roles), [roles]);
  const mappingActionWidth = operationColumnWidth([
    canManage ? { key: "edit", label: "编辑" } : null,
    canManage ? { key: "delete", label: "删除" } : null
  ]);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["directory-settings"] });
    queryClient.invalidateQueries({ queryKey: ["directory-role-mappings"] });
    queryClient.invalidateQueries({ queryKey: ["roles"] });
    queryClient.invalidateQueries({ queryKey: ["login-options"] });
  };

  useEffect(() => {
    if (settings) settingsForm.setFieldsValue(settingsToFormValues(settings));
  }, [settings, settingsForm]);

  useEffect(() => {
    if (!mappingOpen) return;
    if (editingMapping) {
      mappingForm.setFieldsValue({
        group_match_type: editingMapping.group_match_type,
        group_value: editingMapping.group_value,
        role_id: editingMapping.role_id,
        priority: editingMapping.priority,
        enabled: editingMapping.enabled
      });
      return;
    }
    mappingForm.setFieldsValue({
      group_match_type: "dn",
      group_value: "",
      role_id: roleOptions[0]?.value || "",
      priority: mappings.length + 1,
      enabled: true
    });
  }, [editingMapping, mappingForm, mappingOpen, mappings.length, roleOptions]);

  const updateSettingsMutation = useMutation({
    mutationFn: (payload: Partial<DirectorySettings> & { bind_password?: string }) => apiClient.updateDirectorySettings(payload),
    onSuccess: (nextSettings) => {
      settingsForm.setFieldsValue(settingsToFormValues(nextSettings));
      settingsForm.setFieldValue("bind_password", undefined);
      queryClient.invalidateQueries({ queryKey: ["directory-settings"] });
      queryClient.invalidateQueries({ queryKey: ["login-options"] });
      message.success("企业账号配置已保存");
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "企业账号配置保存失败")
  });

  const testConnectionMutation = useMutation({
    mutationFn: apiClient.testDirectoryConnection,
    onSuccess: (result) => message.success(result.message || "企业目录连接测试通过"),
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "企业目录连接测试失败")
  });

  const testLoginMutation = useMutation({
    mutationFn: (payload: DirectoryLoginTestFormValues) => apiClient.testDirectoryLogin(payload),
    onSuccess: (result) => {
      setLoginResult(result);
      message.success("企业账号登录测试通过");
    },
    onError: (error: unknown) => {
      setLoginResult(null);
      message.error(error instanceof Error ? error.message : "企业账号登录测试失败");
    }
  });

  const createMappingMutation = useMutation({
    mutationFn: (payload: DirectoryRoleMappingFormValues) => apiClient.createDirectoryRoleMapping(payload),
    onSuccess: () => {
      message.success("角色映射已创建");
      setMappingOpen(false);
      mappingForm.resetFields();
      queryClient.invalidateQueries({ queryKey: ["directory-role-mappings"] });
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "角色映射创建失败")
  });

  const updateMappingMutation = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: DirectoryRoleMappingFormValues }) => apiClient.updateDirectoryRoleMapping(id, payload),
    onSuccess: () => {
      message.success("角色映射已更新");
      setMappingOpen(false);
      setEditingMapping(null);
      queryClient.invalidateQueries({ queryKey: ["directory-role-mappings"] });
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "角色映射更新失败")
  });

  const deleteMappingMutation = useMutation({
    mutationFn: (id: string) => apiClient.deleteDirectoryRoleMapping(id),
    onSuccess: () => {
      message.success("角色映射已删除");
      queryClient.invalidateQueries({ queryKey: ["directory-role-mappings"] });
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "角色映射删除失败")
  });

  const saveSettings = async () => {
    const values = await settingsForm.validateFields();
    updateSettingsMutation.mutate(settingsPayloadFromValues(values));
  };

  const openCreateMapping = () => {
    setEditingMapping(null);
    setMappingOpen(true);
  };

  const openLoginTest = () => {
    setLoginResult(null);
    loginTestForm.resetFields();
    setLoginTestOpen(true);
  };

  const closeLoginTest = () => {
    setLoginTestOpen(false);
    setLoginResult(null);
  };

  const submitMapping = async () => {
    const values = await mappingForm.validateFields();
    if (editingMapping) updateMappingMutation.mutate({ id: editingMapping.id, payload: values });
    else createMappingMutation.mutate(values);
  };

  return (
    <>
      <PageHeader
        title="企业账号"
        subtitle="配置 LDAP/AD 登录、连通性测试和企业组到平台角色的授权映射"
        actions={
          <Space wrap>
            <Button icon={<ReloadOutlined />} onClick={refresh}>
              刷新
            </Button>
            <Button icon={<SafetyCertificateOutlined />} disabled={!canTest} loading={testConnectionMutation.isPending} onClick={() => testConnectionMutation.mutate()}>
              测试连接
            </Button>
            <Button disabled={!canTest} onClick={openLoginTest}>
              测试登录
            </Button>
            <Button type="primary" icon={<SaveOutlined />} disabled={!canManage} loading={updateSettingsMutation.isPending} onClick={saveSettings}>
              保存配置
            </Button>
          </Space>
        }
      />

      {!canManage ? <Alert className="page-alert" type="info" showIcon message="当前账号只有查看权限，配置保存和角色映射变更已禁用。" /> : null}

      <Card className="surface-card" title="目录连接配置" loading={settingsQuery.isLoading || rolesQuery.isLoading}>
        <Form form={settingsForm} layout="vertical" initialValues={defaultSettingsFormValues}>
          <div className="form-grid two-columns">
            <Form.Item name="enabled" label="启用企业账号" valuePropName="checked">
              <Switch disabled={!canManage} />
            </Form.Item>
            <Form.Item name="default_login_method" label="默认登录方式" rules={[{ required: true, message: "请选择默认登录方式" }]}>
              <Select
                disabled={!canManage}
                options={[
                  { label: "本地账号", value: "local" },
                  { label: "企业账号", value: "ldap" }
                ]}
              />
            </Form.Item>
            <Form.Item name="login_label" label="登录显示名称" rules={[{ required: true, message: "请输入登录显示名称" }]}>
              <Input disabled={!canManage} placeholder="企业账号" />
            </Form.Item>
            <Form.Item name="server_url" label="目录服务地址" rules={[{ required: true, message: "请输入目录服务地址" }]}>
              <Input disabled={!canManage} placeholder="ldap://ad.example.com:389" />
            </Form.Item>
            <Form.Item name="start_tls_enabled" label="启用 StartTLS" valuePropName="checked">
              <Switch disabled={!canManage} />
            </Form.Item>
            <Form.Item name="tls_skip_verify" label="跳过证书校验" valuePropName="checked">
              <Switch disabled={!canManage} />
            </Form.Item>
            <Form.Item name="bind_dn" label="Bind DN">
              <Input disabled={!canManage} placeholder="CN=ldap-reader,OU=Service,DC=example,DC=com" />
            </Form.Item>
            <Form.Item name="bind_password" label="Bind Password">
              <Input.Password
                disabled={!canManage}
                autoComplete="new-password"
                placeholder={settings?.bind_password_set ? "已保存密码；留空表示不修改" : "请输入目录查询账号密码"}
              />
            </Form.Item>
            <Form.Item name="user_base_dn" label="用户 Base DN" rules={[{ required: true, message: "请输入用户 Base DN" }]}>
              <Input disabled={!canManage} placeholder="OU=Users,DC=example,DC=com" />
            </Form.Item>
            <Form.Item name="user_filter" label="用户过滤器" rules={[{ required: true, message: "请输入用户过滤器" }]}>
              <Input disabled={!canManage} />
            </Form.Item>
            <Form.Item name="username_attribute" label="用户名属性" rules={[{ required: true, message: "请输入用户名属性" }]}>
              <Input disabled={!canManage} />
            </Form.Item>
            <Form.Item name="display_name_attribute" label="显示名属性">
              <Input disabled={!canManage} />
            </Form.Item>
            <Form.Item name="email_attribute" label="邮箱属性">
              <Input disabled={!canManage} />
            </Form.Item>
            <Form.Item name="group_base_dn" label="用户组 Base DN">
              <Input disabled={!canManage} placeholder="OU=Groups,DC=example,DC=com" />
            </Form.Item>
            <Form.Item name="group_filter" label="用户组过滤器">
              <Input disabled={!canManage} />
            </Form.Item>
            <Form.Item name="group_name_attribute" label="用户组名称属性">
              <Input disabled={!canManage} />
            </Form.Item>
            <Form.Item name="group_member_attribute" label="用户组成员属性">
              <Input disabled={!canManage} />
            </Form.Item>
            <Form.Item name="default_role_id" label="默认角色" rules={[{ required: true, message: "请选择默认角色" }]}>
              <Select disabled={!canManage} options={roleOptions} placeholder="企业账号未命中映射时使用的角色" />
            </Form.Item>
          </div>
        </Form>
      </Card>

      <Card
        className="surface-card"
        title="企业组角色映射"
        loading={mappingsQuery.isLoading || rolesQuery.isLoading}
        extra={
          canManage ? (
            <Button type="primary" icon={<PlusOutlined />} onClick={openCreateMapping}>
              新建映射
            </Button>
          ) : null
        }
      >
        <ConsoleTable<DirectoryRoleMapping>
          rowKey="id"
          dataSource={mappings}
          pagination={false}
          columns={[
            {
              title: "匹配方式",
              dataIndex: "group_match_type",
              width: 110,
              render: (value: DirectoryRoleMapping["group_match_type"]) => <Tag>{value === "dn" ? "组 DN" : "组名"}</Tag>
            },
            {
              title: "企业组",
              dataIndex: "group_value",
              width: 360,
              ellipsis: true,
              render: (value: string) => <EllipsisValue value={value} />
            },
            {
              title: "平台角色",
              dataIndex: "role_id",
              width: 220,
              ellipsis: true,
              render: (value: string) => roleName(value, roles)
            },
            { title: "优先级", dataIndex: "priority", width: 90 },
            {
              title: "状态",
              dataIndex: "enabled",
              width: 100,
              render: (enabled: boolean) => <StatusTag status={enabled ? "active" : "disabled"} />
            },
            {
              title: "操作",
              key: "actions",
              width: mappingActionWidth,
              fixed: "right",
              render: (_: unknown, row: DirectoryRoleMapping) => (
                <OperationLinks
                  items={[
                    canManage ? { key: "edit", label: "编辑", primary: true, onClick: () => {
                      setEditingMapping(row);
                      setMappingOpen(true);
                    } } : null,
                    canManage
                      ? {
                          key: "delete",
                          label: "删除",
                          loading: deleteMappingMutation.isPending && deleteMappingMutation.variables === row.id,
                          onClick: () => deleteMappingMutation.mutate(row.id),
                          confirm: { title: "删除角色映射", description: "删除后该企业组将不再自动授权到此平台角色。", okText: "删除" }
                        }
                      : null
                  ]}
                />
              )
            }
          ]}
        />
      </Card>

      <Modal
        title={editingMapping ? "编辑角色映射" : "新建角色映射"}
        open={mappingOpen}
        okText="确认"
        cancelText="取消"
        confirmLoading={createMappingMutation.isPending || updateMappingMutation.isPending}
        onCancel={() => {
          setMappingOpen(false);
          setEditingMapping(null);
        }}
        onOk={submitMapping}
        destroyOnClose
      >
        <Form form={mappingForm} layout="vertical">
          <Form.Item name="group_match_type" label="匹配方式" rules={[{ required: true, message: "请选择匹配方式" }]}>
            <Select
              options={[
                { label: "组 DN", value: "dn" },
                { label: "组名", value: "name" }
              ]}
            />
          </Form.Item>
          <Form.Item name="group_value" label="企业组值" rules={[{ required: true, message: "请输入企业组 DN 或组名" }]}>
            <Input placeholder="CN=AI-Operators,OU=Groups,DC=example,DC=com" />
          </Form.Item>
          <Form.Item name="role_id" label="平台角色" rules={[{ required: true, message: "请选择平台角色" }]}>
            <Select options={roleOptions} placeholder="选择授权角色" />
          </Form.Item>
          <Form.Item name="priority" label="优先级" rules={[{ required: true, message: "请输入优先级" }]}>
            <InputNumber min={1} max={1000} precision={0} style={{ width: "100%" }} />
          </Form.Item>
          <Form.Item name="enabled" label="启用映射" valuePropName="checked">
            <Switch />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="企业账号登录测试"
        open={loginTestOpen}
        okText="测试登录"
        cancelText="取消"
        confirmLoading={testLoginMutation.isPending}
        onCancel={closeLoginTest}
        onOk={() => loginTestForm.submit()}
        destroyOnClose
      >
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          <Form form={loginTestForm} layout="vertical" onFinish={(values) => testLoginMutation.mutate(values)}>
            <Form.Item name="username" label="企业账号" rules={[{ required: true, message: "请输入企业账号" }]}>
              <Input autoComplete="username" />
            </Form.Item>
            <Form.Item name="password" label="密码" rules={[{ required: true, message: "请输入密码" }]}>
              <Input.Password autoComplete="current-password" />
            </Form.Item>
          </Form>
          {loginResult ? loginTestSummary(loginResult) : null}
        </Space>
      </Modal>
    </>
  );
}
