# WorkstationCFN 交付级备份恢复设计方案

日期：2026-06-09

状态：已确认范围，待实施计划

适用范围：WorkstationCFN 控制面关键数据、平台配置、证据包、模板与交付验收场景的备份、恢复、恢复演练和定时策略。

## 1. 背景

WorkstationCFN 已经具备节点管理、服务管理、任务管理、算力池化、队列、额度、调度策略、平台配置、安装引导、日志告警和操作审计等能力。随着产品进入私有化交付阶段，客户和交付团队需要一套清晰、可演练、可验收的备份恢复能力，用于：

1. 升级前保护控制面数据。
2. 管理员误操作后的本机回滚。
3. 主控机重装或迁移后的新环境恢复。
4. 交付验收时证明关键数据具备备份与恢复路径。

本设计采用“交付级备份策略”，不是完整灾备平台。第一版优先保护控制面关键数据和交付证据，不承诺恢复 k3s 集群运行态、容器镜像、模型文件和业务数据卷。

## 2. 目标

1. 支持手动备份和定时备份。
2. 支持备份策略配置，包括周期、保留份数、保留天数、备份目录和容量预警。
3. 支持备份列表、详情、下载、删除和校验。
4. 支持上传备份包并进行恢复前预检。
5. 支持恢复到当前控制台，用于误操作回滚和升级前回退。
6. 支持新主控机导入恢复，用于重装、迁移和交付恢复。
7. 支持恢复演练，只做校验和差异报告，不覆盖当前数据。
8. 所有备份、恢复、下载、上传、删除、策略修改和演练操作进入操作审计。
9. 恢复过程清晰暴露风险，不用静默兜底掩盖环境不一致、版本不兼容或文件损坏。

## 3. 非目标

第一版明确不做：

1. 不备份模型大文件。
2. 不备份容器镜像。
3. 不备份 k3s 集群完整状态。
4. 不备份运行中 Pod、PVC、容器卷和业务产物。
5. 不做跨机器自动同步。
6. 不做增量备份。
7. 不做多副本异地灾备。
8. 不做外部对象存储对接。
9. 不做备份包在线编辑。
10. 不做将备份包恢复为旧版本程序的降级能力。

这些能力可以作为 V2/V3 演进，但不进入当前设计第一阶段。

## 4. 产品定位

功能名称建议为：备份恢复。

菜单建议放在：

```text
平台管理
  - Server 状态配置
  - 备份恢复
```

运维总览可以展示最近一次备份、最近一次恢复、定时策略和备份异常摘要，但备份恢复的主操作入口归属平台管理。原因是备份恢复管理的是控制面自身状态，而不是普通运行日志或告警。

## 5. 备份范围

### 5.1 必备范围

备份包第一版必须包含：

1. SQLite 数据库文件。
   - 用户、角色、权限。
   - 节点、节点标签、节点状态快照、接入令牌记录。
   - 服务模板、服务实例、服务事件和服务配置。
   - 任务模板、任务实例、队列、额度、调度策略、资源预留。
   - 算力池、池规则、节点归属关系。
   - 平台配置、安装状态、预检报告索引。
   - 告警、日志索引、操作审计记录。
2. 平台配置快照。
   - `platform_server_config` 当前值和待生效值。
   - 镜像源、模型源、公开访问地址、日志保留天数、安装报告保留策略。
   - k3s 必要项状态和 kubeconfig 路径摘要。
3. 证据包和报告。
   - 首次安装预检报告。
   - 手动平台预检报告。
   - Agent 安装报告。
   - 备份恢复自身产生的校验报告和演练报告。
4. 模板资源。
   - 内置服务模板。
   - 内置任务模板。
   - 默认镜像和默认模型参数。
5. 备份清单。
   - 备份 ID。
   - 创建时间。
   - 来源主控 ID。
   - 系统版本。
   - Git commit 或构建版本。
   - 数据库 schema 版本。
   - 备份范围。
   - 文件列表。
   - 文件大小。
   - SHA-256 校验值。

### 5.2 不包含但需要显式说明的范围

备份包不包含：

1. 模型权重文件。
2. Docker 镜像 tar 包。
3. k3s etcd/sqlite 后端数据。
4. k3s Secret、ConfigMap、Deployment、Job、PVC 等完整集群资源。
5. 运行中服务容器数据卷。
6. 批处理任务产物。
7. Agent 本机日志文件。

页面和恢复预检报告必须明确提示这些不在备份范围内，避免客户误解为完整业务灾备。

## 6. 恢复目标

采用恢复目标 C：同时支持当前控制台恢复和新主控机导入恢复。

### 6.1 当前控制台恢复

适用于：

1. 升级前回退。
2. 管理员误删、误改后的恢复。
3. 演示环境快速还原。

规则：

1. 正式恢复前必须自动生成当前快照，类型为 `pre_restore_snapshot`。
2. 恢复前必须展示影响范围。
3. 恢复期间暂停定时备份、任务调度、服务部署和后台刷新类写操作。
4. 恢复成功后强制当前登录会话失效，要求重新登录。
5. 恢复后重新执行平台预检和运行态重算。

### 6.2 新主控机导入恢复

适用于：

1. 控制节点重装。
2. 控制节点迁移。
3. 新机器验收恢复演练。

前置条件：

1. 新环境已经完成基础安装。
2. 新环境可以进入安装引导或恢复入口。
3. `/data` 目录可写，数据库可创建或可替换。
4. 当前程序版本与备份包兼容。
5. k3s server 必要组件可用或可在恢复后重新初始化。

规则：

1. 未初始化环境可以进入“从备份恢复”流程。
2. 已初始化环境导入备份按当前控制台恢复处理，必须二次确认。
3. 如果恢复后平台访问地址变化，页面必须提示 Agent 可能需要重新接入或更新 server 地址。
4. 节点恢复后默认不直接认为在线，必须等待 Agent 心跳重新确认。
5. 服务和任务恢复的是控制面记录，不代表 k3s workload 或容器运行态已经恢复。

### 6.3 恢复演练

恢复演练只做：

1. 解包。
2. manifest 校验。
3. checksum 校验。
4. schema 版本兼容检查。
5. 程序版本兼容检查。
6. 备份范围检查。
7. 平台配置差异检查。
8. 目录权限检查。
9. 预计恢复影响范围计算。
10. 生成演练报告。

恢复演练不覆盖数据库，不修改配置，不重启服务，不改变当前运行状态。

## 7. 备份包格式

备份文件扩展名建议使用：

```text
workstation-cfn-backup-20260609-153000.wsbak
```

第一版 `.wsbak` 本质为 zip 包，目录结构：

```text
manifest.json
checksums.json
database/
  workstation-cfn.db
config/
  platform-config.json
  runtime-summary.json
evidence/
  install-preflight/
  platform-preflight/
  agent-install-reports/
templates/
  service-templates.json
  task-templates.json
reports/
  backup-report.json
```

### 7.1 `manifest.json`

建议字段：

```json
{
  "format_version": "1",
  "backup_id": "backup_20260609_153000_xxxxxx",
  "backup_type": "manual",
  "created_at": "2026-06-09T15:30:00+08:00",
  "source_control_plane_id": "control_xxxxxx",
  "source_hostname": "wcfn-control",
  "source_public_base_url": "http://10.105.0.36:63382",
  "app_version": "0.1.0",
  "git_commit": "a5d7196",
  "schema_version": 20,
  "backup_scope": ["database", "platform_config", "evidence", "templates"],
  "requires_min_app_version": "0.1.0",
  "notes": ""
}
```

### 7.2 `checksums.json`

每个文件记录：

```json
{
  "files": [
    {
      "path": "database/workstation-cfn.db",
      "size_bytes": 10485760,
      "sha256": "..."
    }
  ]
}
```

### 7.3 文件一致性

SQLite 备份必须使用一致性快照，不能直接复制正在写入的 db 文件。建议第一版使用 SQLite Online Backup API 或 `VACUUM INTO` 生成临时数据库，再打包。若当前连接或 SQLite 版本不支持，应返回明确错误，不允许静默复制主库。

## 8. 数据模型

新增表建议放入后续 migration，例如 `0021_backup_restore.sql`。

### 8.1 `backup_jobs`

记录每次备份任务。

字段建议：

```text
id
job_type                  manual / scheduled / pre_restore_snapshot
status                    pending / running / succeeded / failed / canceled
backup_file_name
backup_file_path
backup_size_bytes
backup_scope_json
manifest_json
checksum_json
failure_reason
started_at
finished_at
created_by
created_at
updated_at
```

### 8.2 `restore_jobs`

记录恢复、校验和演练任务。

字段建议：

```text
id
job_type                  validate / dry_run / restore_current / restore_migration
status                    pending / running / succeeded / failed / canceled
backup_job_id
uploaded_file_path
manifest_json
precheck_report_json
impact_summary_json
failure_reason
started_at
finished_at
created_by
created_at
updated_at
```

### 8.3 `backup_policies`

记录备份策略。

字段建议：

```text
id
enabled
schedule_type             daily / weekly
schedule_time             HH:mm
schedule_weekday          1-7, weekly 时使用
retention_count
retention_days
backup_dir
capacity_warning_bytes
last_run_at
last_status
created_at
updated_at
updated_by
```

### 8.4 时间字段

延续当前系统既有方向，业务表时间字段使用 Unix 毫秒 `INTEGER`。API 返回给前端时转换为 RFC3339 字符串或前端统一格式化，避免 SQLite 时间函数、时区和排序不一致。

## 9. API 设计

所有正式备份恢复 API 需要认证和权限。未初始化环境下仅开放受限恢复入口。

### 9.1 已登录平台管理 API

```text
GET    /api/v1/platform/backups/overview
GET    /api/v1/platform/backups
POST   /api/v1/platform/backups
GET    /api/v1/platform/backups/{id}
GET    /api/v1/platform/backups/{id}/download
DELETE /api/v1/platform/backups/{id}

GET    /api/v1/platform/backup-policy
PATCH  /api/v1/platform/backup-policy

POST   /api/v1/platform/restore/upload
POST   /api/v1/platform/restore/validate
POST   /api/v1/platform/restore/dry-run
POST   /api/v1/platform/restore/execute
GET    /api/v1/platform/restore-jobs
GET    /api/v1/platform/restore-jobs/{id}
```

### 9.2 未初始化恢复入口

用于新主控机导入恢复：

```text
GET  /api/v1/install/restore/state
POST /api/v1/install/restore/upload
POST /api/v1/install/restore/validate
POST /api/v1/install/restore/execute
```

约束：

1. 仅在系统未初始化时开放。
2. 恢复完成后系统进入 initialized 状态。
3. 恢复完成后必须跳转登录页。
4. 恢复不自动登录。

## 10. 权限设计

新增权限点：

```text
backup:view
backup:create
backup:download
backup:delete
backup:restore
backup:policy:update
```

预置角色建议：

| 角色 | 权限 |
|---|---|
| admin | 全部备份恢复权限 |
| operator | `backup:view`、`backup:create` |
| viewer | 默认无备份恢复权限 |

说明：

1. `backup:restore` 属于高危权限，默认只给 admin。
2. `backup:download` 会导出敏感控制面数据，默认只给 admin。
3. `backup:delete` 只删除备份文件和记录，不允许删除操作审计。

## 11. 安全设计

备份包包含数据库和平台配置，可能包含密码 hash、refresh token、Agent token、节点接入信息和审计记录，因此必须按敏感文件处理。

第一版安全规则：

1. 备份目录只能由 Server 进程读写。
2. 下载备份必须具备 `backup:download`。
3. 恢复必须具备 `backup:restore`。
4. 备份包不在页面展示敏感字段明文。
5. 操作审计不得记录备份包内敏感内容。
6. 恢复成功后默认清理在线会话和 refresh token，要求用户重新登录。
7. 恢复到新主控时，如果 public base URL 变化，Agent token 可以保留，但节点在线状态必须等待心跳确认。
8. 上传备份包必须限制大小、扩展名和解包路径，防止 zip slip。
9. 解包只能写入受控临时目录，不能覆盖任意路径。
10. 校验失败的备份包不允许进入正式恢复。

可选增强：

1. 备份包密码。
2. 备份包 AES 加密。
3. 备份包签名。

这些增强可以作为后续安全强化，不阻塞第一版交付级闭环。

## 12. 恢复状态与运行态重算

恢复的是控制面数据，不等于恢复真实运行态。恢复完成后必须执行运行态重算：

1. 节点状态根据最新心跳重算。没有新心跳的节点显示为离线或待确认。
2. k3s 调度器状态重新探测。不可用时显示不可用，并给出原因。
3. 服务实例状态进入 `checking` 或 `unknown`，由后台刷新确认真实容器或 k3s workload 状态。
4. 任务状态保持历史记录，但运行中任务恢复后应标记为 `interrupted` 或 `needs_review`，避免误认为仍在执行。
5. 队列和资源预留重新计算，释放无法确认的运行中预留。
6. 告警中心生成一条恢复后状态检查摘要。

前端必须明确展示“控制面数据已恢复，运行态正在重新校验”，避免售后误判。

### 12.1 恢复一致性与维护锁

正式恢复必须进入维护状态，避免恢复过程中继续产生写入。

规则：

1. 同一时间只允许一个备份或恢复写任务运行。
2. 恢复开始前获取全局维护锁，拒绝新的服务部署、任务创建、调度策略修改、用户权限修改、节点删除等写操作。
3. 恢复开始前创建 `pre_restore_snapshot`，该快照必须独立于待恢复备份包保存。
4. 恢复数据库时使用临时目录解包和校验，校验通过后再进行数据库文件原子替换。
5. 恢复失败时不能删除原数据库和恢复前快照。
6. 恢复完成后释放维护锁，并触发平台预检、运行态重算、会话清理和审计补写。

SQLite 文件替换时需要明确处理 WAL/SHM 文件。恢复成功后应确保旧的 `db-wal`、`db-shm` 不会继续污染恢复后的数据库。

### 12.2 恢复任务记录与审计保留

当前控制台正式恢复会用备份中的数据库覆盖当前数据库，因此恢复动作本身不能只依赖“恢复前数据库里的记录”。否则恢复完成后，恢复任务记录和审计记录可能被旧备份覆盖掉。

处理规则：

1. 恢复任务开始、预检、失败原因和恢复后结果需要同时写入受控恢复报告文件。
2. 数据库替换完成后，系统必须向恢复后的数据库补写一条恢复成功审计记录。
3. 恢复失败且数据库未替换时，在当前数据库写入恢复失败审计记录。
4. 恢复失败但数据库状态不确定时，优先保留恢复报告文件，并提示使用恢复前快照或重新执行恢复。
5. 恢复后的在线会话和 refresh token 默认清理，避免旧备份恢复出历史会话。

恢复报告文件建议放入备份报告目录，例如：

```text
/data/restore-reports/restore_20260609_153000.json
```

该文件不替代操作审计，只作为数据库替换过程中的外部证据。

## 13. 前端页面设计

页面：`平台管理 / 备份恢复`

### 13.1 备份总览

展示：

1. 最近一次备份状态。
2. 最近一次恢复状态。
3. 定时备份策略。
4. 备份目录可用容量。
5. 最近一次失败原因。

操作：

1. 立即备份。
2. 上传备份包。
3. 刷新。

### 13.2 备份列表

列：

1. 备份时间。
2. 类型：手动、定时、恢复前快照。
3. 状态。
4. 大小。
5. 来源主控。
6. 系统版本。
7. schema 版本。
8. 备份范围。
9. 创建人。
10. 操作：详情、下载、校验、删除。

列表沿用当前平台表格规范：直角风格、固定操作列、列多时横向滚动、长文本省略并提供 tooltip。

### 13.3 备份策略

字段：

1. 是否启用定时备份。
2. 周期：每日、每周。
3. 执行时间。
4. 每周执行日。
5. 保留份数。
6. 保留天数。
7. 备份目录。
8. 容量预警阈值。

保存后记录操作审计。

### 13.4 恢复中心

流程：

```text
上传备份包
  -> 校验备份包
  -> 展示备份信息和环境差异
  -> 可选执行恢复演练
  -> 二次确认
  -> 正式恢复
  -> 展示恢复结果
  -> 重新登录
```

正式恢复确认文案必须明确：

```text
该操作会覆盖当前控制台数据。系统会先创建恢复前快照，但恢复过程中会暂停调度和部署操作。请输入备份文件名确认恢复。
```

## 14. 后端架构落点

建议放在：

```text
internal/server/platform/backup_*.go
```

原因：

1. 备份恢复管理的是控制面自身状态，归属平台管理。
2. 可复用平台安装、配置、预检能力。
3. 操作审计继续复用 `internal/server/observability`。
4. `cmd/workstation-server` 只做 route binding 和薄 adapter。

建议文件边界：

```text
internal/server/platform/backup_model.go
internal/server/platform/backup_store.go
internal/server/platform/backup_service.go
internal/server/platform/backup_package.go
internal/server/platform/backup_policy.go
internal/server/platform/restore_service.go
internal/server/platform/restore_precheck.go
internal/server/platform/backup_handlers.go
```

数据库访问：

1. migration 放在 `migrations/`。
2. sqlc query 放在 `internal/db/queries/`。
3. 不在 `cmd/workstation-server` 中新增直接 SQL。

## 15. 后台任务

需要一个轻量后台 worker：

1. 按策略触发定时备份。
2. 清理超过保留份数或保留天数的备份文件。
3. 扫描备份目录容量并产生告警摘要。
4. 恢复期间暂停定时备份。

第一版不需要复杂任务队列，可以复用 Server 进程内 goroutine 和显式状态锁。后续如果已有统一后台任务框架，再迁移到统一框架。

## 16. 操作审计

以下动作必须记录：

1. 创建备份。
2. 定时备份执行。
3. 下载备份。
4. 上传备份。
5. 校验备份。
6. 执行恢复演练。
7. 正式恢复。
8. 删除备份。
9. 修改备份策略。

审计模块建议：

```text
module: platform_config
object_type: backup / restore / backup_policy
action: create / download / delete / restore / validate / dry_run / update
```

如果后续希望更细，可以新增 `backup` 模块枚举。第一版为减少权限和菜单复杂度，可归入平台配置类。

## 17. 错误处理

| 场景 | 处理 |
|---|---|
| 备份目录不可写 | 备份失败，返回明确错误并记录审计 |
| SQLite 快照失败 | 不生成备份包，不允许直接复制主库 |
| 备份包 checksum 不匹配 | 阻止恢复 |
| schema 版本高于当前程序 | 阻止恢复，提示需要升级程序 |
| schema 版本低于当前程序 | 允许进入兼容检查，必要时恢复后运行 migration |
| public base URL 不一致 | 警告，不阻塞，但提示 Agent 可能需重新配置 |
| k3s 不可用 | 警告或阻塞取决于恢复模式；新主控初始化恢复建议阻塞 |
| 恢复中断 | 保留恢复任务失败记录，并提示使用恢复前快照或重新恢复 |
| 备份文件删除失败 | 保留记录，标记文件删除失败 |

恢复过程中不能吞掉错误，也不能在部分失败时提示成功。

## 18. 验收标准

### 18.1 手动备份

1. 管理员可以创建手动备份。
2. 成功后备份列表出现记录。
3. 可以查看 manifest、范围、大小和校验状态。
4. 可以下载备份包。
5. 操作审计生成记录。

### 18.2 定时备份

1. 管理员可以启用每日或每周备份。
2. 到达执行时间后自动生成备份。
3. 超过保留策略后自动清理旧备份。
4. 备份失败时总览和告警能看到失败原因。

### 18.3 恢复演练

1. 上传备份包后可以执行校验。
2. 校验失败不能进入正式恢复。
3. 演练报告展示版本、schema、范围、目录权限和环境差异。
4. 演练不改变当前数据。

### 18.4 当前控制台恢复

1. 正式恢复前自动创建恢复前快照。
2. 恢复时需要二次确认。
3. 恢复完成后要求重新登录。
4. 节点、服务、任务运行态重新校验，不误显示为全部正常。
5. 恢复动作进入操作审计。

### 18.5 新主控恢复

1. 未初始化环境可以从备份包恢复。
2. 恢复前执行环境预检。
3. 恢复完成后系统进入已初始化状态。
4. 管理员可以使用备份中的账号登录。
5. 节点状态等待 Agent 心跳重新确认。

## 19. 实施顺序建议

1. 新增备份恢复设计文档和 API 规格。
2. 新增 migration、sqlc query 和领域模型。
3. 实现备份包生成、manifest、checksum 和 SQLite 一致性快照。
4. 实现备份列表、详情、下载、删除。
5. 实现备份策略和定时 worker。
6. 实现上传、校验和恢复演练。
7. 实现当前控制台正式恢复。
8. 实现未初始化环境的新主控恢复入口。
9. 接入操作审计和权限。
10. 新增前端备份恢复页面。
11. 补充运维总览摘要。
12. 编写恢复演练和交付说明。

## 20. 风险与取舍

1. 备份包包含敏感数据。第一版必须依靠权限、目录权限、审计和下载控制保护，后续再增强加密和签名。
2. 恢复控制面数据不等于恢复 k3s 运行态。页面必须明确状态重算，避免误导。
3. 新主控恢复后，如果 IP 或域名变化，Agent 不会自动知道新地址，需要重新接入或提供后续 Agent server 地址更新能力。
4. SQLite 一致性备份不能简单复制文件，必须使用一致性快照能力。
5. 恢复动作高风险，必须二次确认，并在恢复前自动创建当前快照。
6. 第一版不做模型、镜像和 PVC 备份，会降低“完整灾备”能力，但能保持交付范围清晰、可快速验收。
