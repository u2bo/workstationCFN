import { useEffect, useMemo, useState } from "react";
import {
  App as AntdApp,
  Button,
  Card,
  Form,
  Input,
  Modal,
  Select,
  Space,
  Tag,
  Tooltip,
  Typography
} from "antd";
import {
  PlusOutlined,
  ReloadOutlined
} from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { OperationLinks, operationColumnWidth } from "../../../components/OperationLinks";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import { useAuthStore } from "../../../store/auth";
import type { ManagedRole, ManagedUser } from "../../../types";
import { formatTime } from "../../../utils/format";
import { hasPermission, permissionCodes } from "../../../utils/permissions";

interface CreateUserValues {
  username: string;
  display_name: string;
  description?: string;
  password: string;
  role_id: string;
}

interface EditUserValues {
  display_name: string;
  description?: string;
  role_id: string;
}

interface ResetPasswordValues {
  password: string;
}

function isSystemUser(user: ManagedUser) {
  return Boolean(user.is_system);
}

function isDirectoryUser(user: ManagedUser) {
  return user.source === "ldap";
}

const directoryUserPasswordDisabledReason = "企业账号密码由外部目录管理";

function userSourceTag(user: ManagedUser) {
  if (isDirectoryUser(user)) {
    return (
      <Tooltip title={directoryUserPasswordDisabledReason}>
        <Tag color="blue">企业账号</Tag>
      </Tooltip>
    );
  }
  return <Tag>本地账号</Tag>;
}

function EllipsisText({ value }: { value?: string }) {
  const text = value || "-";
  return (
    <Tooltip title={text}>
      <Typography.Text ellipsis style={{ maxWidth: 260 }}>
        {text}
      </Typography.Text>
    </Tooltip>
  );
}

export function UsersPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const currentUser = useAuthStore((state) => state.user);
  const { message } = AntdApp.useApp();

  const canCreate = hasPermission(currentUser, permissionCodes.usersCreate);
  const canUpdate = hasPermission(currentUser, permissionCodes.usersUpdate);
  const canDisable = hasPermission(currentUser, permissionCodes.usersDisable);
  const canResetPassword = hasPermission(currentUser, permissionCodes.usersResetPassword);
  const canDelete = hasPermission(currentUser, permissionCodes.usersDelete);
  const canViewRoles = hasPermission(currentUser, permissionCodes.rolesView);
  const userActionWidth = operationColumnWidth(
    [
      canUpdate ? { key: "edit", label: "编辑" } : null,
      canResetPassword ? { key: "password", label: "重置密码" } : null,
      canDisable ? { key: "status", label: "禁用" } : null,
      canDisable ? { key: "logout", label: "强制下线" } : null,
      canDelete ? { key: "delete", label: "删除" } : null
    ],
    { max: 260 }
  );

  const usersQuery = useQuery({ queryKey: ["users"], queryFn: apiClient.users });
  const rolesQuery = useQuery({
    queryKey: ["roles"],
    queryFn: apiClient.roles,
    enabled: canViewRoles || canCreate || canUpdate
  });

  const users = usersQuery.data || [];
  const roles = rolesQuery.data || [];

  const [createOpen, setCreateOpen] = useState(false);
  const [editingUser, setEditingUser] = useState<ManagedUser | null>(null);
  const [passwordUser, setPasswordUser] = useState<ManagedUser | null>(null);

  const [createForm] = Form.useForm<CreateUserValues>();
  const [editForm] = Form.useForm<EditUserValues>();
  const [passwordForm] = Form.useForm<ResetPasswordValues>();

  const roleOptions = useMemo(
    () =>
      roles.map((role: ManagedRole) => ({
        label: `${role.name} (${role.code})`,
        value: role.id
      })),
    [roles]
  );

  const refreshLists = () => {
    queryClient.invalidateQueries({ queryKey: ["users"] });
    queryClient.invalidateQueries({ queryKey: ["roles"] });
    queryClient.invalidateQueries({ queryKey: ["me"] });
  };

  useEffect(() => {
    if (createOpen && roleOptions.length > 0) {
      createForm.setFieldsValue({ role_id: createForm.getFieldValue("role_id") || roleOptions[0]?.value });
    }
  }, [createForm, createOpen, roleOptions]);

  useEffect(() => {
    if (!editingUser) return;
    editForm.setFieldsValue({
      display_name: editingUser.display_name,
      description: editingUser.description,
      role_id: editingUser.role_id
    });
  }, [editForm, editingUser]);

  useEffect(() => {
    if (passwordUser) passwordForm.resetFields();
  }, [passwordForm, passwordUser]);

  const createUserMutation = useMutation({
    mutationFn: (payload: CreateUserValues) => apiClient.createUser(payload),
    onSuccess: () => {
      message.success("用户已创建");
      setCreateOpen(false);
      createForm.resetFields();
      refreshLists();
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "创建用户失败");
    }
  });

  const updateUserMutation = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: EditUserValues }) => apiClient.updateUser(id, payload),
    onSuccess: () => {
      message.success("用户信息已更新");
      setEditingUser(null);
      refreshLists();
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "更新用户失败");
    }
  });

  const resetPasswordMutation = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: ResetPasswordValues }) => apiClient.resetUserPassword(id, payload),
    onSuccess: () => {
      message.success("密码已重置");
      setPasswordUser(null);
      passwordForm.resetFields();
      refreshLists();
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "重置密码失败");
    }
  });

  const deleteUserMutation = useMutation({
    mutationFn: (id: string) => apiClient.deleteUser(id),
    onSuccess: () => {
      message.success("用户已删除");
      refreshLists();
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "删除用户失败");
    }
  });

  const userActionMutation = useMutation({
    mutationFn: async ({ id, action }: { id: string; action: "disable" | "enable" | "logout-all" }) => {
      if (action === "disable") return apiClient.disableUser(id);
      if (action === "enable") return apiClient.enableUser(id);
      return apiClient.logoutAllUserSessions(id);
    },
    onSuccess: (_, variables) => {
      const successText =
        variables.action === "disable"
          ? "用户已禁用"
          : variables.action === "enable"
            ? "用户已启用"
            : "该用户全部会话已强制下线";
      message.success(successText);
      refreshLists();
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "执行用户操作失败");
    }
  });

  const activeCount = users.filter((item) => item.status === "active").length;
  const systemCount = users.filter((item) => item.is_system).length;

  return (
    <>
      <PageHeader
        title="用户管理"
        subtitle={`${users.length} 个用户 · ${activeCount} 个启用 · ${systemCount} 个系统内置`}
        actions={
          <Space wrap>
            <Button icon={<ReloadOutlined />} onClick={refreshLists}>
              刷新
            </Button>
            {canViewRoles ? <Button onClick={() => navigate("#/roles")}>查看角色</Button> : null}
            {canCreate ? (
              <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateOpen(true)}>
                创建用户
              </Button>
            ) : null}
          </Space>
        }
      />

      <Card className="surface-card" loading={usersQuery.isLoading}>
        <ConsoleTable<ManagedUser>
          rowKey="id"
          dataSource={users}
          pagination={false}
          columns={[
            {
              title: "用户",
              dataIndex: "username",
              render: (username: string, row: ManagedUser) => (
                <Space direction="vertical" size={2}>
                  <Space size={8} wrap>
                    <Typography.Text strong>{row.display_name || username}</Typography.Text>
                    {row.is_system ? <Tag color="gold">系统内置</Tag> : null}
                  </Space>
                  <Typography.Text type="secondary">{username}</Typography.Text>
                </Space>
              )
            },
            {
              title: "角色",
              dataIndex: "role_name",
              width: 180,
              render: (_: string, row: ManagedUser) => (
                <Space direction="vertical" size={2}>
                  <Typography.Text>{row.role_name || row.role_code}</Typography.Text>
                  <Typography.Text type="secondary">{row.role_code}</Typography.Text>
                </Space>
              )
            },
            {
              title: "来源",
              dataIndex: "source",
              width: 110,
              render: (_: string, row: ManagedUser) => userSourceTag(row)
            },
            {
              title: "企业账号",
              key: "directory_identity",
              width: 240,
              ellipsis: true,
              render: (_: unknown, row: ManagedUser) =>
                isDirectoryUser(row) ? (
                  <Space direction="vertical" size={2} style={{ width: "100%" }}>
                    <EllipsisText value={row.external_username || row.username} />
                    <Typography.Text type="secondary" ellipsis={{ tooltip: row.email || "-" }}>
                      {row.email || "-"}
                    </Typography.Text>
                    <Typography.Text type="secondary" ellipsis={{ tooltip: row.external_dn || "-" }}>
                      {row.external_dn || "-"}
                    </Typography.Text>
                    <Typography.Text type="secondary">最近登录：{formatTime(row.last_directory_login_at)}</Typography.Text>
                  </Space>
                ) : (
                  <Typography.Text type="secondary">-</Typography.Text>
                )
            },
            {
              title: "描述",
              dataIndex: "description",
              width: 180,
              render: (description: string) => (
                <Typography.Text type={description ? undefined : "secondary"}>{description || "暂无描述"}</Typography.Text>
              )
            },
            {
              title: "状态",
              dataIndex: "status",
              render: (status: string) => <StatusTag status={status} />
            },
            {
              title: "权限数",
              dataIndex: "permissions",
              width: 100,
              render: (permissions: string[]) => <Tag>{permissions.length}</Tag>
            },
            {
              title: "操作",
              key: "actions",
              width: userActionWidth,
              fixed: "right",
              render: (_: unknown, row: ManagedUser) => {
                if (isSystemUser(row)) {
                  return <Typography.Text type="secondary">系统默认管理员不允许编辑</Typography.Text>;
                }

                return (
                  <OperationLinks
                    items={[
                      canUpdate ? { key: "edit", label: "编辑", primary: true, onClick: () => setEditingUser(row) } : null,
                      canResetPassword && !isDirectoryUser(row) ? { key: "password", label: "重置密码", onClick: () => setPasswordUser(row) } : null,
                      canDisable
                        ? {
                            key: "status",
                            label: row.status === "active" ? "禁用" : "启用",
                            loading: userActionMutation.isPending,
                            onClick: () =>
                              userActionMutation.mutate({
                                id: row.id,
                                action: row.status === "active" ? "disable" : "enable"
                              }),
                            confirm: { title: row.status === "active" ? "确认禁用该用户？" : "确认启用该用户？" }
                          }
                        : null,
                      canDisable
                        ? {
                            key: "logout",
                            label: "强制下线",
                            loading: userActionMutation.isPending,
                            onClick: () => userActionMutation.mutate({ id: row.id, action: "logout-all" }),
                            confirm: { title: "确认强制该用户全部会话下线？" }
                          }
                        : null,
                      canDelete
                        ? {
                            key: "delete",
                            label: "删除",
                            loading: deleteUserMutation.isPending,
                            onClick: () => deleteUserMutation.mutate(row.id),
                            confirm: { title: "确认删除该用户？删除后不可恢复。", okText: "删除" }
                          }
                        : null
                    ]}
                  />
                );
              }
            }
          ]}
        />
      </Card>

      <Modal
        title="创建用户"
        open={createOpen}
        okText="创建"
        cancelText="取消"
        confirmLoading={createUserMutation.isPending}
        onCancel={() => setCreateOpen(false)}
        onOk={() => createForm.submit()}
        destroyOnClose
      >
        <Form form={createForm} layout="vertical" onFinish={(values) => createUserMutation.mutate(values)}>
          <Form.Item name="username" label="用户名" rules={[{ required: true, message: "请输入用户名" }]}>
            <Input autoComplete="username" />
          </Form.Item>
          <Form.Item name="display_name" label="显示名称" rules={[{ required: true, message: "请输入显示名称" }]}>
            <Input />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={3} placeholder="例如：售后工程师、现场运维、只读审计用户" />
          </Form.Item>
          <Form.Item name="password" label="初始密码" rules={[{ required: true, message: "请输入初始密码" }]}>
            <Input.Password autoComplete="new-password" />
          </Form.Item>
          <Form.Item name="role_id" label="角色" rules={[{ required: true, message: "请选择角色" }]}>
            <Select options={roleOptions} placeholder="选择角色" />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={editingUser ? `编辑用户 · ${editingUser.username}` : "编辑用户"}
        open={Boolean(editingUser)}
        okText="保存"
        cancelText="取消"
        confirmLoading={updateUserMutation.isPending}
        onCancel={() => setEditingUser(null)}
        onOk={() => editForm.submit()}
        destroyOnClose
      >
        <Form form={editForm} layout="vertical" onFinish={(values) => editingUser && updateUserMutation.mutate({ id: editingUser.id, payload: values })}>
          <Form.Item name="display_name" label="显示名称" rules={[{ required: true, message: "请输入显示名称" }]}>
            <Input />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={3} />
          </Form.Item>
          <Form.Item name="role_id" label="角色" rules={[{ required: true, message: "请选择角色" }]}>
            <Select options={roleOptions} placeholder="选择角色" />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={passwordUser ? `重置密码 · ${passwordUser.username}` : "重置密码"}
        open={Boolean(passwordUser)}
        okText="重置"
        cancelText="取消"
        confirmLoading={resetPasswordMutation.isPending}
        onCancel={() => setPasswordUser(null)}
        onOk={() => passwordForm.submit()}
        destroyOnClose
      >
        <Form form={passwordForm} layout="vertical" onFinish={(values) => passwordUser && resetPasswordMutation.mutate({ id: passwordUser.id, payload: values })}>
          <Form.Item name="password" label="新密码" rules={[{ required: true, message: "请输入新密码" }]}>
            <Input.Password autoComplete="new-password" />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}
