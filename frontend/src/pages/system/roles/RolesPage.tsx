import { useEffect, useMemo, useState } from "react";
import {
  App as AntdApp,
  Button,
  Card,
  Checkbox,
  Form,
  Input,
  Modal,
  Select,
  Space,
  Tag,
  Typography
} from "antd";
import { PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { OperationLinks, operationColumnWidth } from "../../../components/OperationLinks";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import { useAuthStore } from "../../../store/auth";
import type { ManagedRole } from "../../../types";
import { hasPermission, permissionCodes, permissionGroupRows, permissionLabel } from "../../../utils/permissions";
import type { PermissionGroupRow } from "../../../utils/permissions";

interface CreateRoleValues {
  code: string;
  name: string;
  description?: string;
  permissions: string[];
}

interface EditRoleValues {
  name: string;
  description?: string;
  status: string;
  permissions: string[];
}

interface CloneRoleValues {
  code: string;
  name: string;
}

function PermissionChooser({
  permissions,
  value = [],
  onChange
}: {
  permissions: string[];
  value?: string[];
  onChange?: (next: string[]) => void;
}) {
  const groups = useMemo(() => permissionGroupRows(permissions), [permissions]);
  const orderedPermissions = useMemo(() => groups.flatMap((group) => group.permissions), [groups]);

  const updateGroup = (groupCodes: string[], nextGroupValue: string[]) => {
    const nextSelected = new Set(value.filter((permission) => !groupCodes.includes(permission)));
    for (const permission of nextGroupValue) nextSelected.add(permission);
    onChange?.(orderedPermissions.filter((permission) => nextSelected.has(permission)));
  };

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <Space wrap size={[8, 8]} style={{ width: "100%", justifyContent: "space-between" }}>
        <Typography.Text type="secondary">已选择 {value.length} 项权限</Typography.Text>
        <Space size={8}>
          <Button size="small" onClick={() => onChange?.([...orderedPermissions])}>
            全选全部
          </Button>
          <Button size="small" onClick={() => onChange?.([])}>
            清空全部
          </Button>
        </Space>
      </Space>

      <ConsoleTable<PermissionGroupRow>
        className="permission-chooser-table"
        size="small"
        rowKey="group"
        pagination={false}
        dataSource={groups}
        columns={[
          {
            title: "分类",
            dataIndex: "label",
            width: 190,
            render: (_: string, row) => {
              const selected = value.filter((permission) => row.permissions.includes(permission));
              return (
                <Space direction="vertical" size={2}>
                  <Typography.Text strong>{row.label}</Typography.Text>
                  <Typography.Text type="secondary">
                    已选择 {selected.length} / {row.permissions.length}
                  </Typography.Text>
                </Space>
              );
            }
          },
          {
            title: "权限",
            dataIndex: "permissions",
            render: (_: string[], row) => {
              const selected = value.filter((permission) => row.permissions.includes(permission));
              return (
                <Space direction="vertical" size={10} style={{ width: "100%" }}>
                  <Space size={8}>
                    <Button size="small" onClick={() => updateGroup(row.permissions, row.permissions)}>
                      全选本类
                    </Button>
                    <Button size="small" onClick={() => updateGroup(row.permissions, [])}>
                      清空本类
                    </Button>
                  </Space>
                  <div className="permission-chooser-options">
                    {row.permissions.map((code) => (
                      <Checkbox
                        key={code}
                        checked={selected.includes(code)}
                        onChange={(event) => {
                          const nextSelected = event.target.checked ? [...selected, code] : selected.filter((permission) => permission !== code);
                          updateGroup(row.permissions, nextSelected);
                        }}
                      >
                        {permissionLabel(code)}
                      </Checkbox>
                    ))}
                  </div>
                </Space>
              );
            }
          }
        ]}
      />
    </Space>
  );
}

export function RolesPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const currentUser = useAuthStore((state) => state.user);
  const { message } = AntdApp.useApp();

  const rolesQuery = useQuery({ queryKey: ["roles"], queryFn: apiClient.roles });
  const catalogQuery = useQuery({ queryKey: ["permission-catalog"], queryFn: apiClient.permissionCatalog });
  const roles = rolesQuery.data || [];
  const permissionCatalog = catalogQuery.data || [];

  const canCreate = hasPermission(currentUser, permissionCodes.rolesCreate);
  const canUpdate = hasPermission(currentUser, permissionCodes.rolesUpdate);
  const canDelete = hasPermission(currentUser, permissionCodes.rolesDelete);
  const canViewUsers = hasPermission(currentUser, permissionCodes.usersView);
  const roleActionWidth = operationColumnWidth([
    canUpdate ? { key: "edit", label: "编辑" } : null,
    canCreate ? { key: "clone", label: "克隆" } : null,
    canDelete ? { key: "delete", label: "删除" } : null
  ]);

  const [createOpen, setCreateOpen] = useState(false);
  const [editingRole, setEditingRole] = useState<ManagedRole | null>(null);
  const [cloningRole, setCloningRole] = useState<ManagedRole | null>(null);

  const [createForm] = Form.useForm<CreateRoleValues>();
  const [editForm] = Form.useForm<EditRoleValues>();
  const [cloneForm] = Form.useForm<CloneRoleValues>();

  const refreshLists = () => {
    queryClient.invalidateQueries({ queryKey: ["roles"] });
    queryClient.invalidateQueries({ queryKey: ["users"] });
    queryClient.invalidateQueries({ queryKey: ["me"] });
  };

  useEffect(() => {
    if (!editingRole) return;
    editForm.setFieldsValue({
      name: editingRole.name,
      description: editingRole.description,
      status: editingRole.status,
      permissions: editingRole.permissions
    });
  }, [editForm, editingRole]);

  useEffect(() => {
    if (!cloningRole) return;
    cloneForm.setFieldsValue({
      code: `${cloningRole.code}_copy`,
      name: `${cloningRole.name} 副本`
    });
  }, [cloneForm, cloningRole]);

  const createRoleMutation = useMutation({
    mutationFn: (payload: CreateRoleValues) => apiClient.createRole(payload),
    onSuccess: () => {
      message.success("角色已创建");
      setCreateOpen(false);
      createForm.resetFields();
      refreshLists();
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "创建角色失败");
    }
  });

  const updateRoleMutation = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: EditRoleValues }) => apiClient.updateRole(id, payload),
    onSuccess: () => {
      message.success("角色已更新");
      setEditingRole(null);
      refreshLists();
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "更新角色失败");
    }
  });

  const cloneRoleMutation = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: CloneRoleValues }) => apiClient.cloneRole(id, payload),
    onSuccess: () => {
      message.success("角色副本已创建");
      setCloningRole(null);
      cloneForm.resetFields();
      refreshLists();
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "克隆角色失败");
    }
  });

  const deleteRoleMutation = useMutation({
    mutationFn: (id: string) => apiClient.deleteRole(id),
    onSuccess: () => {
      message.success("角色已删除");
      refreshLists();
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "删除角色失败");
    }
  });

  const activeCount = roles.filter((item) => item.status === "active").length;
  const customCount = roles.filter((item) => !item.is_builtin).length;

  return (
    <>
      <PageHeader
        title="角色与权限"
        subtitle={`${roles.length} 个角色 · ${customCount} 个自定义角色 · ${activeCount} 个启用`}
        actions={
          <Space wrap>
            <Button icon={<ReloadOutlined />} onClick={refreshLists}>
              刷新
            </Button>
            {canViewUsers ? <Button onClick={() => navigate("#/users")}>查看用户</Button> : null}
            {canCreate ? (
              <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateOpen(true)}>
                创建角色
              </Button>
            ) : null}
          </Space>
        }
      />

      <Card className="surface-card" loading={rolesQuery.isLoading || catalogQuery.isLoading}>
        <ConsoleTable<ManagedRole>
          rowKey="id"
          dataSource={roles}
          pagination={false}
          expandable={{
            expandedRowRender: (role) => (
              <Space direction="vertical" size={10} style={{ width: "100%" }}>
                <Typography.Text type="secondary">{role.description || "暂无描述"}</Typography.Text>
                <Space wrap>
                  {role.permissions.map((permission) => (
                    <Tag key={permission}>{permissionLabel(permission)}</Tag>
                  ))}
                </Space>
              </Space>
            )
          }}
          columns={[
            {
              title: "角色",
              dataIndex: "name",
              render: (name: string, row: ManagedRole) => (
                <Space direction="vertical" size={2}>
                  <Typography.Text strong>{name}</Typography.Text>
                  <Typography.Text type="secondary">{row.code}</Typography.Text>
                </Space>
              )
            },
            {
              title: "类型",
              dataIndex: "is_builtin",
              render: (isBuiltin: boolean) => <Tag color={isBuiltin ? "gold" : "blue"}>{isBuiltin ? "预置" : "自定义"}</Tag>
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
              title: "版本",
              dataIndex: "permission_version",
              width: 100
            },
            {
              title: "操作",
              key: "actions",
              width: roleActionWidth,
              fixed: "right",
              render: (_: unknown, row: ManagedRole) => (
                <OperationLinks
                  items={[
                    canUpdate && !row.is_builtin ? { key: "edit", label: "编辑", primary: true, onClick: () => setEditingRole(row) } : null,
                    canCreate ? { key: "clone", label: "克隆", onClick: () => setCloningRole(row) } : null,
                    canDelete && !row.is_builtin
                      ? {
                          key: "delete",
                          label: "删除",
                          loading: deleteRoleMutation.isPending,
                          onClick: () => deleteRoleMutation.mutate(row.id),
                          confirm: { title: "确认删除该角色？", okText: "删除" }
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
        title="创建角色"
        open={createOpen}
        okText="创建"
        cancelText="取消"
        confirmLoading={createRoleMutation.isPending}
        onCancel={() => setCreateOpen(false)}
        onOk={() => createForm.submit()}
        width={960}
        destroyOnClose
      >
        <Form form={createForm} layout="vertical" onFinish={(values) => createRoleMutation.mutate(values)} initialValues={{ permissions: [] }}>
          <Form.Item name="code" label="角色编码" rules={[{ required: true, message: "请输入角色编码" }]}>
            <Input placeholder="ops_custom" />
          </Form.Item>
          <Form.Item name="name" label="角色名称" rules={[{ required: true, message: "请输入角色名称" }]}>
            <Input placeholder="现场运维" />
          </Form.Item>
          <Form.Item name="description" label="角色描述">
            <Input.TextArea rows={3} />
          </Form.Item>
          <Form.Item name="permissions" label="权限配置" rules={[{ required: true, message: "请至少选择一项权限" }]}>
            <PermissionChooser permissions={permissionCatalog} />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={editingRole ? `编辑角色 · ${editingRole.name}` : "编辑角色"}
        open={Boolean(editingRole)}
        okText="保存"
        cancelText="取消"
        confirmLoading={updateRoleMutation.isPending}
        onCancel={() => setEditingRole(null)}
        onOk={() => editForm.submit()}
        width={960}
        destroyOnClose
      >
        <Form form={editForm} layout="vertical" onFinish={(values) => editingRole && updateRoleMutation.mutate({ id: editingRole.id, payload: values })}>
          <Form.Item name="name" label="角色名称" rules={[{ required: true, message: "请输入角色名称" }]}>
            <Input />
          </Form.Item>
          <Form.Item name="description" label="角色描述">
            <Input.TextArea rows={3} />
          </Form.Item>
          <Form.Item name="status" label="角色状态" rules={[{ required: true, message: "请选择角色状态" }]}>
            <Select
              options={[
                { label: "启用", value: "active" },
                { label: "禁用", value: "disabled" }
              ]}
            />
          </Form.Item>
          <Form.Item name="permissions" label="权限配置" rules={[{ required: true, message: "请至少选择一项权限" }]}>
            <PermissionChooser permissions={permissionCatalog} />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={cloningRole ? `克隆角色 · ${cloningRole.name}` : "克隆角色"}
        open={Boolean(cloningRole)}
        okText="创建副本"
        cancelText="取消"
        confirmLoading={cloneRoleMutation.isPending}
        onCancel={() => setCloningRole(null)}
        onOk={() => cloneForm.submit()}
        destroyOnClose
      >
        <Form form={cloneForm} layout="vertical" onFinish={(values) => cloningRole && cloneRoleMutation.mutate({ id: cloningRole.id, payload: values })}>
          <Form.Item name="code" label="新角色编码" rules={[{ required: true, message: "请输入角色编码" }]}>
            <Input />
          </Form.Item>
          <Form.Item name="name" label="新角色名称" rules={[{ required: true, message: "请输入角色名称" }]}>
            <Input />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}
