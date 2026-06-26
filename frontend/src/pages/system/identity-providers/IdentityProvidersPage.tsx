import { useEffect, useMemo, useState } from "react";
import {
  App as AntdApp,
  Button,
  Card,
  Drawer,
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
import { PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { OperationLinks, operationColumnWidth } from "../../../components/OperationLinks";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import { useAuthStore } from "../../../store/auth";
import type { IdentityProvider, IdentityProviderMapping, ManagedRole } from "../../../types";
import { hasPermission, permissionCodes } from "../../../utils/permissions";

interface ProviderFormValues {
  provider_type: "oidc" | "saml";
  name: string;
  enabled: boolean;
  login_label: string;
  default_login: boolean;
  default_role_id?: string;
  issuer_url: string;
  client_id: string;
  client_secret?: string;
  scopes?: string;
  authorization_url?: string;
  token_url?: string;
  userinfo_url?: string;
  jwks_url?: string;
  subject_claim: string;
  username_claim: string;
  display_name_claim: string;
  email_claim: string;
  groups_claim: string;
  allow_unverified_email: boolean;
  sp_entity_id?: string;
  acs_url?: string;
  idp_metadata_url?: string;
  idp_metadata_xml?: string;
  idp_entity_id?: string;
  idp_sso_url?: string;
  idp_certificate?: string;
  name_id_format?: string;
  subject_attribute?: string;
  username_attribute?: string;
  display_name_attribute?: string;
  email_attribute?: string;
  groups_attribute?: string;
  require_signed_response?: boolean;
  require_signed_assertion?: boolean;
  clock_skew_seconds?: number;
}

interface MappingFormValues {
  mapping_type: "group" | "claim" | "attribute";
  source_key: string;
  match_type: "equals" | "contains" | "regex";
  match_value: string;
  role_id: string;
  priority: number;
  enabled: boolean;
}

const defaultProviderValues: ProviderFormValues = {
  provider_type: "oidc",
  name: "",
  enabled: true,
  login_label: "企业身份登录",
  default_login: false,
  default_role_id: "",
  issuer_url: "",
  client_id: "",
  client_secret: "",
  scopes: "openid profile email",
  authorization_url: "",
  token_url: "",
  userinfo_url: "",
  jwks_url: "",
  subject_claim: "sub",
  username_claim: "preferred_username",
  display_name_claim: "name",
  email_claim: "email",
  groups_claim: "groups",
  allow_unverified_email: false,
  sp_entity_id: "",
  acs_url: "",
  idp_metadata_url: "",
  idp_metadata_xml: "",
  idp_entity_id: "",
  idp_sso_url: "",
  idp_certificate: "",
  name_id_format: "urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified",
  subject_attribute: "",
  username_attribute: "uid",
  display_name_attribute: "displayName",
  email_attribute: "mail",
  groups_attribute: "groups",
  require_signed_response: false,
  require_signed_assertion: true,
  clock_skew_seconds: 120
};

function roleOptionsFromRoles(roles: ManagedRole[]) {
  return roles
    .filter((role) => role.status !== "disabled")
    .map((role) => ({ label: `${role.name} (${role.code})`, value: role.id }));
}

function roleName(roleID: string | undefined, roles: ManagedRole[]) {
  if (!roleID) return "-";
  const role = roles.find((item) => item.id === roleID);
  return role ? `${role.name} (${role.code})` : roleID;
}

function EllipsisText({ value, width = 260 }: { value?: string; width?: number }) {
  const text = value || "-";
  return (
    <Tooltip title={text}>
      <Typography.Text ellipsis style={{ maxWidth: width }}>
        {text}
      </Typography.Text>
    </Tooltip>
  );
}

function providerToFormValues(provider: IdentityProvider): ProviderFormValues {
  return {
    provider_type: provider.type === "saml" ? "saml" : "oidc",
    name: provider.name,
    enabled: provider.enabled,
    login_label: provider.login_label,
    default_login: provider.default_login,
    default_role_id: provider.default_role_id || "",
    issuer_url: provider.oidc?.issuer_url || "",
    client_id: provider.oidc?.client_id || "",
    client_secret: "",
    scopes: (provider.oidc?.scopes || ["openid", "profile", "email"]).join(" "),
    authorization_url: provider.oidc?.authorization_url || "",
    token_url: provider.oidc?.token_url || "",
    userinfo_url: provider.oidc?.userinfo_url || "",
    jwks_url: provider.oidc?.jwks_url || "",
    subject_claim: provider.oidc?.subject_claim || "sub",
    username_claim: provider.oidc?.username_claim || "preferred_username",
    display_name_claim: provider.oidc?.display_name_claim || "name",
    email_claim: provider.oidc?.email_claim || "email",
    groups_claim: provider.oidc?.groups_claim || "groups",
    allow_unverified_email: Boolean(provider.oidc?.allow_unverified_email),
    sp_entity_id: provider.saml?.sp_entity_id || "",
    acs_url: provider.saml?.acs_url || "",
    idp_metadata_url: provider.saml?.idp_metadata_url || "",
    idp_metadata_xml: provider.saml?.idp_metadata_xml || "",
    idp_entity_id: provider.saml?.idp_entity_id || "",
    idp_sso_url: provider.saml?.idp_sso_url || "",
    idp_certificate: provider.saml?.idp_certificate || "",
    name_id_format: provider.saml?.name_id_format || "urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified",
    subject_attribute: provider.saml?.subject_attribute || "",
    username_attribute: provider.saml?.username_attribute || "uid",
    display_name_attribute: provider.saml?.display_name_attribute || "displayName",
    email_attribute: provider.saml?.email_attribute || "mail",
    groups_attribute: provider.saml?.groups_attribute || "groups",
    require_signed_response: Boolean(provider.saml?.require_signed_response),
    require_signed_assertion: provider.saml?.require_signed_assertion !== false,
    clock_skew_seconds: provider.saml?.clock_skew_seconds || 120
  };
}

function providerPayload(values: ProviderFormValues): Partial<IdentityProvider> {
  if (values.provider_type === "saml") {
    return {
      type: "saml",
      provider_type: "saml",
      name: values.name,
      enabled: values.enabled,
      login_label: values.login_label,
      default_login: values.default_login,
      default_role_id: values.default_role_id,
      saml: {
        sp_entity_id: values.sp_entity_id,
        acs_url: values.acs_url,
        idp_metadata_url: values.idp_metadata_url,
        idp_metadata_xml: values.idp_metadata_xml,
        idp_entity_id: values.idp_entity_id,
        idp_sso_url: values.idp_sso_url,
        idp_certificate: values.idp_certificate,
        name_id_format: values.name_id_format,
        subject_attribute: values.subject_attribute,
        username_attribute: values.username_attribute,
        display_name_attribute: values.display_name_attribute,
        email_attribute: values.email_attribute,
        groups_attribute: values.groups_attribute,
        require_signed_response: values.require_signed_response,
        require_signed_assertion: values.require_signed_assertion,
        clock_skew_seconds: values.clock_skew_seconds
      }
    };
  }
  const scopes = (values.scopes || "openid profile email").split(/\s+/).filter(Boolean);
  return {
    type: "oidc",
    provider_type: "oidc",
    name: values.name,
    enabled: values.enabled,
    login_label: values.login_label,
    default_login: values.default_login,
    default_role_id: values.default_role_id,
    client_secret: values.client_secret || undefined,
    oidc: {
      issuer_url: values.issuer_url,
      client_id: values.client_id,
      scopes,
      authorization_url: values.authorization_url,
      token_url: values.token_url,
      userinfo_url: values.userinfo_url,
      jwks_url: values.jwks_url,
      subject_claim: values.subject_claim,
      username_claim: values.username_claim,
      display_name_claim: values.display_name_claim,
      email_claim: values.email_claim,
      groups_claim: values.groups_claim,
      allow_unverified_email: values.allow_unverified_email
    }
  };
}

function redirectURI() {
  if (typeof window === "undefined") return "/api/v1/auth/oidc/callback";
  return `${window.location.origin}/api/v1/auth/oidc/callback`;
}

function samlMetadataURL(provider?: IdentityProvider | null) {
  if (!provider?.id) return "保存后生成";
  if (typeof window === "undefined") return `/api/v1/auth/saml/metadata/${provider.id}`;
  return `${window.location.origin}/api/v1/auth/saml/metadata/${provider.id}`;
}

function samlACSURL(provider?: IdentityProvider | null) {
  if (!provider?.id) return "保存后生成";
  if (typeof window === "undefined") return `/api/v1/auth/saml/acs/${provider.id}`;
  return `${window.location.origin}/api/v1/auth/saml/acs/${provider.id}`;
}

function hasFormValue(value: unknown) {
  return String(value ?? "").trim().length > 0;
}

function validateSamlIdPConfig(getFieldValue: (name: string) => unknown) {
  return {
    validator() {
      const hasMetadataXML = hasFormValue(getFieldValue("idp_metadata_xml"));
      const hasManualConfig = hasFormValue(getFieldValue("idp_sso_url")) && hasFormValue(getFieldValue("idp_certificate"));
      if (hasMetadataXML || hasManualConfig) return Promise.resolve();
      return Promise.reject(new Error("请粘贴 Metadata XML，或填写 SSO URL 与证书"));
    }
  };
}

export function IdentityProvidersPage() {
  const queryClient = useQueryClient();
  const { message } = AntdApp.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const [providerForm] = Form.useForm<ProviderFormValues>();
  const [mappingForm] = Form.useForm<MappingFormValues>();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editingProvider, setEditingProvider] = useState<IdentityProvider | null>(null);
  const [selectedProvider, setSelectedProvider] = useState<IdentityProvider | null>(null);
  const [mappingOpen, setMappingOpen] = useState(false);
  const [editingMapping, setEditingMapping] = useState<IdentityProviderMapping | null>(null);
  const providerType = Form.useWatch("provider_type", providerForm) || "oidc";

  const canManage = hasPermission(currentUser, permissionCodes.identityProviderManage);
  const canTest = hasPermission(currentUser, permissionCodes.identityProviderTest);
  const canViewRoles = hasPermission(currentUser, permissionCodes.rolesView);

  const providersQuery = useQuery({ queryKey: ["identity-providers"], queryFn: apiClient.identityProviders });
  const rolesQuery = useQuery({ queryKey: ["roles"], queryFn: apiClient.roles, enabled: canViewRoles || canManage });
  const mappingsQuery = useQuery({
    queryKey: ["identity-provider-mappings", selectedProvider?.id],
    queryFn: () => apiClient.identityProviderMappings(selectedProvider?.id || ""),
    enabled: Boolean(selectedProvider?.id)
  });

  const providers = providersQuery.data || [];
  const roles = rolesQuery.data || [];
  const mappings = mappingsQuery.data || [];
  const roleOptions = useMemo(() => roleOptionsFromRoles(roles), [roles]);
  const providerActionWidth = operationColumnWidth([
    canManage ? { key: "edit", label: "编辑" } : null,
    canTest ? { key: "test", label: "测试连接" } : null,
    { key: "mapping", label: "角色映射" },
    canManage ? { key: "delete", label: "删除" } : null
  ]);
  const mappingActionWidth = operationColumnWidth([
    canManage ? { key: "edit", label: "编辑" } : null,
    canManage ? { key: "delete", label: "删除" } : null
  ]);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["identity-providers"] });
    queryClient.invalidateQueries({ queryKey: ["identity-provider-mappings"] });
    queryClient.invalidateQueries({ queryKey: ["login-options"] });
  };

  useEffect(() => {
    if (!providers.length) {
      setSelectedProvider(null);
      return;
    }
    if (!selectedProvider || !providers.some((provider) => provider.id === selectedProvider.id)) {
      setSelectedProvider(providers[0]);
      return;
    }
    const latest = providers.find((provider) => provider.id === selectedProvider.id);
    if (latest) setSelectedProvider(latest);
  }, [providers, selectedProvider]);

  useEffect(() => {
    if (!drawerOpen) return;
    if (editingProvider) providerForm.setFieldsValue(providerToFormValues(editingProvider));
    else providerForm.setFieldsValue(defaultProviderValues);
  }, [drawerOpen, editingProvider, providerForm]);

  useEffect(() => {
    if (!mappingOpen) return;
    if (editingMapping) {
      mappingForm.setFieldsValue({
        mapping_type: editingMapping.mapping_type as MappingFormValues["mapping_type"],
        source_key: editingMapping.source_key,
        match_type: editingMapping.match_type as MappingFormValues["match_type"],
        match_value: editingMapping.match_value,
        role_id: editingMapping.role_id,
        priority: editingMapping.priority,
        enabled: editingMapping.enabled
      });
      return;
    }
    mappingForm.setFieldsValue({
      mapping_type: "group",
      source_key: "groups",
      match_type: "equals",
      match_value: "",
      role_id: roleOptions[0]?.value || "",
      priority: mappings.length + 1,
      enabled: true
    });
  }, [editingMapping, mappingForm, mappingOpen, mappings.length, roleOptions]);

  const createProviderMutation = useMutation({
    mutationFn: (payload: Partial<IdentityProvider>) => apiClient.createIdentityProvider(payload),
    onSuccess: (provider) => {
      message.success("身份提供商已创建");
      setDrawerOpen(false);
      setSelectedProvider(provider);
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "身份提供商创建失败")
  });

  const updateProviderMutation = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: Partial<IdentityProvider> }) => apiClient.updateIdentityProvider(id, payload),
    onSuccess: (provider) => {
      message.success("身份提供商已更新");
      setDrawerOpen(false);
      setEditingProvider(null);
      setSelectedProvider(provider);
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "身份提供商更新失败")
  });

  const deleteProviderMutation = useMutation({
    mutationFn: (id: string) => apiClient.deleteIdentityProvider(id),
    onSuccess: () => {
      message.success("身份提供商已删除");
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "身份提供商删除失败")
  });

  const testProviderMutation = useMutation({
    mutationFn: (id: string) => apiClient.testIdentityProviderConnection(id),
    onSuccess: (result) => {
      message.success(result.message || "身份提供商连接测试通过");
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "身份提供商连接测试失败")
  });

  const createMappingMutation = useMutation({
    mutationFn: (payload: Partial<IdentityProviderMapping>) => apiClient.createIdentityProviderMapping(selectedProvider?.id || "", payload),
    onSuccess: () => {
      message.success("角色映射已创建");
      setMappingOpen(false);
      queryClient.invalidateQueries({ queryKey: ["identity-provider-mappings", selectedProvider?.id] });
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "角色映射创建失败")
  });

  const updateMappingMutation = useMutation({
    mutationFn: ({ mappingId, payload }: { mappingId: string; payload: Partial<IdentityProviderMapping> }) =>
      apiClient.updateIdentityProviderMapping(selectedProvider?.id || "", mappingId, payload),
    onSuccess: () => {
      message.success("角色映射已更新");
      setMappingOpen(false);
      setEditingMapping(null);
      queryClient.invalidateQueries({ queryKey: ["identity-provider-mappings", selectedProvider?.id] });
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "角色映射更新失败")
  });

  const deleteMappingMutation = useMutation({
    mutationFn: (mappingId: string) => apiClient.deleteIdentityProviderMapping(selectedProvider?.id || "", mappingId),
    onSuccess: () => {
      message.success("角色映射已删除");
      queryClient.invalidateQueries({ queryKey: ["identity-provider-mappings", selectedProvider?.id] });
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "角色映射删除失败")
  });

  const submitProvider = async () => {
    const values = await providerForm.validateFields();
    const payload = providerPayload(values);
    if (editingProvider) updateProviderMutation.mutate({ id: editingProvider.id, payload });
    else createProviderMutation.mutate(payload);
  };

  const submitMapping = async () => {
    const values = await mappingForm.validateFields();
    if (editingMapping) updateMappingMutation.mutate({ mappingId: editingMapping.id, payload: values });
    else createMappingMutation.mutate(values);
  };

  const openCreateProvider = () => {
    setEditingProvider(null);
    setDrawerOpen(true);
  };

  const readDiscovery = () => {
    const issuer = providerForm.getFieldValue("issuer_url");
    if (!issuer) {
      message.warning("请先填写 Issuer URL");
      return;
    }
    const base = String(issuer).replace(/\/$/, "");
    providerForm.setFieldsValue({
      authorization_url: `${base}/oauth2/authorize`,
      token_url: `${base}/oauth2/token`,
      userinfo_url: `${base}/oauth2/userinfo`,
      jwks_url: `${base}/.well-known/jwks.json`
    });
  };

  return (
    <>
      <PageHeader
        title="身份提供商"
        subtitle={`${providers.length} 个提供商 · ${providers.filter((item) => item.enabled).length} 个已启用`}
        actions={
          <Space wrap>
            <Button icon={<ReloadOutlined />} onClick={refresh}>
              刷新
            </Button>
            {canManage ? (
              <Button type="primary" icon={<PlusOutlined />} onClick={openCreateProvider}>
                新建身份提供商
              </Button>
            ) : null}
          </Space>
        }
      />

      <Card className="surface-card" loading={providersQuery.isLoading || rolesQuery.isLoading}>
        <ConsoleTable<IdentityProvider>
          rowKey="id"
          dataSource={providers}
          pagination={false}
          columns={[
            {
              title: "名称",
              dataIndex: "name",
              width: 220,
              render: (name: string, row: IdentityProvider) => (
                <Space direction="vertical" size={2}>
                  <Typography.Text strong>{name}</Typography.Text>
                  <Typography.Text type="secondary">{row.login_label}</Typography.Text>
                </Space>
              )
            },
            {
              title: "类型",
              dataIndex: "type",
              width: 90,
              render: (value: string) => <Tag>{String(value || "oidc").toUpperCase()}</Tag>
            },
            {
              title: "状态",
              dataIndex: "enabled",
              width: 100,
              render: (enabled: boolean) => <StatusTag status={enabled ? "active" : "disabled"} />
            },
            {
              title: "Issuer URL",
              dataIndex: ["oidc", "issuer_url"],
              width: 260,
              ellipsis: true,
              render: (_: string, row: IdentityProvider) => <EllipsisText value={row.oidc?.issuer_url} />
            },
            {
              title: "Client ID",
              dataIndex: ["oidc", "client_id"],
              width: 180,
              ellipsis: true,
              render: (_: string, row: IdentityProvider) => <EllipsisText value={row.oidc?.client_id} width={180} />
            },
            {
              title: "默认角色",
              dataIndex: "default_role_id",
              width: 200,
              render: (value: string) => roleName(value, roles)
            },
            {
              title: "测试状态",
              dataIndex: "last_test_status",
              width: 130,
              render: (value: string, row: IdentityProvider) => (
                <Tooltip title={row.last_test_message || value || "-"}>
                  <span>
                    <StatusTag status={value === "success" ? "healthy" : value === "failed" ? "failed" : "unknown"} />
                  </span>
                </Tooltip>
              )
            },
            {
              title: "操作",
              key: "actions",
              width: providerActionWidth,
              fixed: "right",
              render: (_: unknown, row: IdentityProvider) => (
                <OperationLinks
                  items={[
                    canManage ? { key: "edit", label: "编辑", primary: true, onClick: () => {
                      setEditingProvider(row);
                      setDrawerOpen(true);
                    } } : null,
                    canTest
                      ? {
                          key: "test",
                          label: "测试连接",
                          loading: testProviderMutation.isPending && testProviderMutation.variables === row.id,
                          onClick: () => testProviderMutation.mutate(row.id)
                        }
                      : null,
                    { key: "mapping", label: "角色映射", onClick: () => setSelectedProvider(row) },
                    canManage
                      ? {
                          key: "delete",
                          label: "删除",
                          loading: deleteProviderMutation.isPending && deleteProviderMutation.variables === row.id,
                          onClick: () => deleteProviderMutation.mutate(row.id),
                          confirm: { title: "删除身份提供商", description: "已有关联外部用户时建议先禁用，确认无影响后再删除。", okText: "删除" }
                        }
                      : null
                  ]}
                />
              )
            }
          ]}
        />
      </Card>

      <Card
        className="surface-card"
        title={selectedProvider ? `角色映射 · ${selectedProvider.name}` : "角色映射"}
        loading={mappingsQuery.isLoading}
        extra={
          canManage && selectedProvider ? (
            <Button type="primary" icon={<PlusOutlined />} onClick={() => {
              setEditingMapping(null);
              setMappingOpen(true);
            }}>
              新建映射
            </Button>
          ) : null
        }
      >
        <ConsoleTable<IdentityProviderMapping>
          rowKey="id"
          dataSource={selectedProvider ? mappings : []}
          pagination={false}
          columns={[
            { title: "类型", dataIndex: "mapping_type", width: 100, render: (value: string) => <Tag>{value}</Tag> },
            { title: "来源字段", dataIndex: "source_key", width: 160 },
            {
              title: "匹配规则",
              key: "match",
              width: 260,
              ellipsis: true,
              render: (_: unknown, row: IdentityProviderMapping) => <EllipsisText value={`${row.match_type}: ${row.match_value}`} />
            },
            { title: "平台角色", dataIndex: "role_id", width: 220, render: (value: string) => roleName(value, roles) },
            { title: "优先级", dataIndex: "priority", width: 90 },
            { title: "状态", dataIndex: "enabled", width: 100, render: (enabled: boolean) => <StatusTag status={enabled ? "active" : "disabled"} /> },
            {
              title: "操作",
              key: "actions",
              width: mappingActionWidth,
              fixed: "right",
              render: (_: unknown, row: IdentityProviderMapping) => (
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
                          confirm: { title: "删除角色映射", description: "删除后匹配该规则的外部用户将使用后续映射或默认角色。", okText: "删除" }
                        }
                      : null
                  ]}
                />
              )
            }
          ]}
        />
      </Card>

      <Drawer
        title={editingProvider ? "编辑身份提供商" : "新建身份提供商"}
        open={drawerOpen}
        width={760}
        onClose={() => {
          setDrawerOpen(false);
          setEditingProvider(null);
        }}
        extra={
          <Space>
            {providerType === "oidc" ? <Button onClick={readDiscovery}>读取 Discovery</Button> : null}
            <Button
              type="primary"
              loading={createProviderMutation.isPending || updateProviderMutation.isPending}
              onClick={submitProvider}
            >
              保存
            </Button>
          </Space>
        }
        destroyOnClose
      >
        <Space direction="vertical" size={16} style={{ width: "100%" }}>
          <Card size="small" title="基础配置">
            <Form form={providerForm} layout="vertical" initialValues={defaultProviderValues}>
              <div className="form-grid two-columns">
                <Form.Item name="provider_type" label="协议类型" rules={[{ required: true, message: "请选择协议类型" }]}>
                  <Select
                    disabled={!canManage || Boolean(editingProvider)}
                    options={[
                      { label: "OIDC / OAuth2", value: "oidc" },
                      { label: "SAML 2.0", value: "saml" }
                    ]}
                  />
                </Form.Item>
                <Form.Item name="name" label="名称" rules={[{ required: true, message: "请输入名称" }]}>
                  <Input disabled={!canManage} />
                </Form.Item>
                <Form.Item name="login_label" label="登录按钮文案" rules={[{ required: true, message: "请输入登录按钮文案" }]}>
                  <Input disabled={!canManage} />
                </Form.Item>
                <Form.Item name="enabled" label="启用" valuePropName="checked">
                  <Switch disabled={!canManage} />
                </Form.Item>
                <Form.Item name="default_login" label="默认登录入口" valuePropName="checked">
                  <Switch disabled={!canManage} />
                </Form.Item>
                <Form.Item name="default_role_id" label="默认角色">
                  <Select allowClear disabled={!canManage} options={roleOptions} placeholder="未命中角色映射时使用" />
                </Form.Item>
              </div>
            </Form>
          </Card>

          {providerType === "oidc" ? (
            <>
              <Card size="small" title="OIDC 基础配置">
                <Form form={providerForm} layout="vertical">
                  <div className="form-grid two-columns">
                    <Form.Item label="Redirect URI">
                      <Input readOnly value={redirectURI()} />
                    </Form.Item>
                    <Form.Item name="issuer_url" label="Issuer URL" rules={[{ required: providerType === "oidc", message: "请输入 Issuer URL" }]}>
                      <Input disabled={!canManage} placeholder="https://team-ai.example.com" />
                    </Form.Item>
                    <Form.Item name="client_id" label="Client ID" rules={[{ required: providerType === "oidc", message: "请输入 Client ID" }]}>
                      <Input disabled={!canManage} />
                    </Form.Item>
                    <Form.Item name="client_secret" label="Client Secret">
                      <Input.Password disabled={!canManage} placeholder={editingProvider?.client_secret_set ? "留空表示不修改" : "请输入 Client Secret"} />
                    </Form.Item>
                    <Form.Item name="scopes" label="Scopes">
                      <Input disabled={!canManage} placeholder="openid profile email" />
                    </Form.Item>
                  </div>
                </Form>
              </Card>

              <Card size="small" title="Discovery 与声明映射">
                <Form form={providerForm} layout="vertical">
                  <div className="form-grid two-columns">
                    <Form.Item name="authorization_url" label="Authorization URL">
                      <Input disabled={!canManage} />
                    </Form.Item>
                    <Form.Item name="token_url" label="Token URL">
                      <Input disabled={!canManage} />
                    </Form.Item>
                    <Form.Item name="userinfo_url" label="UserInfo URL">
                      <Input disabled={!canManage} />
                    </Form.Item>
                    <Form.Item name="jwks_url" label="JWKS URL">
                      <Input disabled={!canManage} />
                    </Form.Item>
                    <Form.Item name="subject_claim" label="Subject Claim">
                      <Input disabled={!canManage} />
                    </Form.Item>
                    <Form.Item name="username_claim" label="Username Claim">
                      <Input disabled={!canManage} />
                    </Form.Item>
                    <Form.Item name="display_name_claim" label="Display Name Claim">
                      <Input disabled={!canManage} />
                    </Form.Item>
                    <Form.Item name="email_claim" label="Email Claim">
                      <Input disabled={!canManage} />
                    </Form.Item>
                    <Form.Item name="groups_claim" label="Groups Claim">
                      <Input disabled={!canManage} />
                    </Form.Item>
                    <Form.Item name="allow_unverified_email" label="允许未验证邮箱" valuePropName="checked">
                      <Switch disabled={!canManage} />
                    </Form.Item>
                  </div>
                </Form>
              </Card>
            </>
          ) : (
            <Card size="small" title="SAML 2.0 配置">
              <Form form={providerForm} layout="vertical">
                <div className="form-grid two-columns">
                  <Form.Item label="SP Entity ID">
                    <Input readOnly value={editingProvider?.saml?.sp_entity_id || samlMetadataURL(editingProvider)} />
                  </Form.Item>
                  <Form.Item label="ACS URL">
                    <Input readOnly value={editingProvider?.saml?.acs_url || samlACSURL(editingProvider)} />
                  </Form.Item>
                  <Form.Item name="idp_metadata_url" label="IdP Metadata URL">
                    <Input disabled={!canManage} placeholder="https://idp.example.com/metadata" />
                  </Form.Item>
                  <Form.Item name="idp_entity_id" label="IdP Entity ID">
                    <Input disabled={!canManage} placeholder="https://idp.example.com/metadata" />
                  </Form.Item>
                  <Form.Item
                    name="idp_sso_url"
                    label="IdP SSO URL"
                    dependencies={["idp_metadata_xml", "idp_certificate"]}
                    rules={[({ getFieldValue }) => validateSamlIdPConfig(getFieldValue)]}
                  >
                    <Input disabled={!canManage} placeholder="https://idp.example.com/sso" />
                  </Form.Item>
                  <Form.Item
                    name="idp_certificate"
                    label="IdP Certificate"
                    dependencies={["idp_metadata_xml", "idp_sso_url"]}
                    rules={[({ getFieldValue }) => validateSamlIdPConfig(getFieldValue)]}
                  >
                    <Input.TextArea disabled={!canManage} rows={3} placeholder="-----BEGIN CERTIFICATE----- 或 X509Certificate 内容" />
                  </Form.Item>
                  <Form.Item name="name_id_format" label="NameID Format">
                    <Input disabled={!canManage} />
                  </Form.Item>
                  <Form.Item name="subject_attribute" label="Subject Attribute">
                    <Input disabled={!canManage} placeholder="留空则使用 NameID" />
                  </Form.Item>
                  <Form.Item name="username_attribute" label="Username Attribute">
                    <Input disabled={!canManage} placeholder="uid" />
                  </Form.Item>
                  <Form.Item name="display_name_attribute" label="Display Name Attribute">
                    <Input disabled={!canManage} placeholder="displayName" />
                  </Form.Item>
                  <Form.Item name="email_attribute" label="Email Attribute">
                    <Input disabled={!canManage} placeholder="mail" />
                  </Form.Item>
                  <Form.Item name="groups_attribute" label="Groups Attribute">
                    <Input disabled={!canManage} placeholder="groups" />
                  </Form.Item>
                  <Form.Item name="clock_skew_seconds" label="Clock Skew Seconds">
                    <InputNumber min={30} max={600} precision={0} disabled={!canManage} style={{ width: "100%" }} />
                  </Form.Item>
                  <Form.Item name="require_signed_response" label="Require Signed Response" valuePropName="checked">
                    <Switch disabled={!canManage} />
                  </Form.Item>
                  <Form.Item name="require_signed_assertion" label="Require Signed Assertion" valuePropName="checked">
                    <Switch disabled={!canManage} />
                  </Form.Item>
                </div>
                <Form.Item
                  name="idp_metadata_xml"
                  label="IdP Metadata XML"
                  dependencies={["idp_sso_url", "idp_certificate"]}
                  rules={[({ getFieldValue }) => validateSamlIdPConfig(getFieldValue)]}
                >
                  <Input.TextArea disabled={!canManage} rows={6} placeholder="<EntityDescriptor ...>" />
                </Form.Item>
              </Form>
            </Card>
          )}
        </Space>
      </Drawer>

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
          <Form.Item name="mapping_type" label="映射类型" rules={[{ required: true, message: "请选择映射类型" }]}>
            <Select
              options={[
                { label: "用户组", value: "group" },
                { label: "声明", value: "claim" },
                { label: "属性", value: "attribute" }
              ]}
            />
          </Form.Item>
          <Form.Item name="source_key" label="来源字段" rules={[{ required: true, message: "请输入来源字段" }]}>
            <Input placeholder="groups" />
          </Form.Item>
          <Form.Item name="match_type" label="匹配方式" rules={[{ required: true, message: "请选择匹配方式" }]}>
            <Select
              options={[
                { label: "等于", value: "equals" },
                { label: "包含", value: "contains" },
                { label: "正则", value: "regex" }
              ]}
            />
          </Form.Item>
          <Form.Item name="match_value" label="匹配值" rules={[{ required: true, message: "请输入匹配值" }]}>
            <Input placeholder="team-ai-admins" />
          </Form.Item>
          <Form.Item name="role_id" label="平台角色" rules={[{ required: true, message: "请选择平台角色" }]}>
            <Select options={roleOptions} />
          </Form.Item>
          <Form.Item name="priority" label="优先级" rules={[{ required: true, message: "请输入优先级" }]}>
            <InputNumber min={1} max={1000} precision={0} style={{ width: "100%" }} />
          </Form.Item>
          <Form.Item name="enabled" label="启用映射" valuePropName="checked">
            <Switch />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}
