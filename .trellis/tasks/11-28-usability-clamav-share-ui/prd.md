# 修复 ClamAV 扫描、免密取件流程并全面优化页面视觉

## 1. 背景与已确认需求

用户在 **Docker Compose 生产部署 (`compose.production.yaml` / `pastebox-deploy.sh`)** 环境下反馈三个核心实用性问题，并已确认视觉方向：

1. **ClamAV 配置有效但上传文件一直显示「等待扫描」(`pending`)**
   - 部署模式：Docker Compose 生产部署（`api` + `worker` + `clamav` + 外部 PostgreSQL/Redis）。
2. **发文件未设密码时，取件仍进入输入密码界面，且上下两张粘土图重复**
   - 必须对无密码分享自动打开并直达内容/领取视图；仅当服务端要求密码或登录时展示聚焦的解锁/登录界面；彻底移除重复插画与多余的原始 token 输入框。
3. **全站页面视觉全面重构**
   - 已确认风格：**瑞士精密工具风**（纯白与冷灰层次、细边框、高可读排版、深石墨主色 + 钴蓝点缀，类似 Linear / Vercel 浅色质感），彻底移除所有 AI 粘土插画，覆盖首页、认证页、公开取件页、工作区、管理后台与公开辅助页。

## 2. 根因分析与设计方案

### 2.1 ClamAV 扫描链路与可观测性修复（后端 + 管理后台）
1. **`internal/scanner/scanner.go`**
   - 修复 `parseClamAVResponse` 未清理 `clamd` `zINSTREAM` 响应末尾 `\x00` 字节的缺陷（真实 `clamav/clamav-debian:1.4` 响应为 `stream: OK\x00` / `stream: <sig> FOUND\x00`）。
   - 流式写入遇 `clamd` 提前断开（如超出 `StreamMaxLength`）时尝试读取 `clamd` 错误文本而非仅报 `broken pipe`。
   - 新增 `PingClamAV(ctx, addr, timeout)`，通过 `zPING\x00` 验证 `PONG` 真实响应。
2. **`internal/app/cleanup.go`**
   - `RunAttachmentScanWithContext` 在 `s.objectStream`（或 legacy 读取）失败时，不再静默滞留 `scan_status = "pending"`，而是标记 `scan_status = "scan_failed"` (`risk = "object_storage_unavailable"`) 并更新父 paste 与 `scanFailures`，同时仍返回错误供 worker 退避重试；重试成功后自动转为 `clean`/`malicious` 并清理失败记录。
3. **`internal/worker/worker.go` 与 `cmd/pastebox/main.go`**
   - 将 worker 默认轮询间隔从 `30s` 缩短为 `3s`（保留 `--poll-interval` 标志与可配置性），新上传文件数秒内完成扫描。
   - 任务和邮件失败重试/最终失败时以 `Warn`/`Error` 级别记录完整结构化错误（`jobId`, `kind`, `targetId`, `attempts`, `error`），不再在默认 `INFO` 级别静默吞掉失败原因。
   - 优化 `RefreshRuntimeConfig`（[internal/app/runtime_control.go](file:///Users/v/Projects/Go/PasteBox/internal/app/runtime_control.go)）：
     - 配置和密钥未变更（`UpdatedAt` 相等且已应用）时跳过重复重建 S3/Mailer/Scanner 客户端。
     - `worker` 刷新配置钩子对 Mailer / Scanner / S3 分别记录生效状态与错误，避免单一非关联服务未配完阻断 Scanner/S3 热更新；同时保留现有 `TestRuntimeConfigApplyRollbackAndRefreshRecovery` 和 `AdminUpdateManagedConfig` 严格校验契约。
4. **管理后台 Scanner + Worker 实时诊断（跨层 API + 前端）**
   - `ProviderStatus` 增加 `scanner` 项，展示 ClamAV 地址/超时配置状态。
   - `AdminProviderTestWithContext` 支持 `scanner`（真实 `zPING\x00 -> PONG` 检测）和 `s3`（当配置了 `objectStore.Health` 时执行真实连通性检查），且修复单次测试覆盖清空其他服务 `lastTestStatus` 的 bug。
   - `app.Stores` 增加可选 `WorkerHeartbeats`（`cmd/pastebox/main.go` 注入 `postgres.NewWorkerHeartbeatStore(pool)`），在 `RuntimePanel` 返回 `worker` 在线状态（`status: ok|stale|missing|unknown`, `workerId`, `lastSeenAt`, `ageSeconds`, `maxAgeSeconds`）。
   - 管理后台 `服务配置` 与 `队列` 页面展示 Worker 健康状态、ClamAV 真实测试、待扫描队列（`scanJobs`）、扫描失败与失败任务错误详情（`lastError`），支持一键重试扫描。

### 2.2 免密取件自动打开 + 移除重复插画（前端）
- `App.tsx` 在进入 `/s/:token` 时自动发起一次 `client.accessShare(token, "")`（使用 ref 防 React StrictMode 双重触发导致 `maxVisits` 误扣）。
- 维护明确的 `publicShareGate` 状态机：`loading` | `open` | `password` | `login` | `error`：
  - 免密分享直接进入 `open` 内容/领取视图，不渲染原始 token 或密码输入框。
  - 返回 `invalid_share_password` 时进入 `password` 聚焦解锁视图（仅密码框 + 解锁按钮，首次自动探测失败不弹报错红字，手动输错才报错）。
  - 返回 `login_required` 时进入 `login` 引导登录视图。
  - 过期/撤销/阅后即焚已销毁等错误进入清晰的终态提示视图。
- 移除 `LandingPage`、`AuthScreen`、`PublicShareScreen`、`PublicPageScreen`、`PublicFooter` 中的全部 AI 粘土插画引用。

### 2.3 全站瑞士精密工具风视觉重构（前端 CSS + 必要布局整理）
- 重写并精简 `web/src/styles.css` 为统一的设计令牌体系：
  - 色彩：`#f7f8fa` 画布、`#ffffff` 卡片、`#f1f3f6` 次级面、`#e2e6ec` 细边框、`#111827` 深石墨主文字/按钮、`#525e70` 辅助文字、`#2563eb` 钴蓝聚焦/选中强调（同步赋值给 `--brand-teal` 以兼容既有契约测试）、清晰语义色（翡翠绿/琥珀黄/绯红）。
  - 严格保留全部既有布局与可访问性契约（`scripts/test-web-workspace-layout.cjs`、`scripts/test-web-admin.cjs`、`scripts/test-web-transfer-races.cjs`、`scripts/check-web-launch-surfaces.mjs`、`.trellis/spec/frontend/quality-guidelines.md`）。
- 同步静态资源（`make sync-static`）确保 Go 内嵌前端与 Docker 构建一致。

## 3. 验收标准

- [x] 后端测试通过：`internal/scanner`（含 NUL 字节响应、FOUND 签名解析、PING/PONG）、`internal/worker`（日志/扫描重试）、`internal/app`（`objectStream` 失败转 `scan_failed`、scanner/s3 真实测试、worker 心跳状态、配置刷新）、`internal/httpserver`、`cmd/pastebox`。
- [x] 前端测试通过：`make test-web`（新增免密/密码/登录/无重复插画的 `PublicShareScreen` 自动化测试 + 全量既有测试）及 `node scripts/check-web-launch-surfaces.mjs`。
- [x] 真实浏览器（桌面端与 375px 移动端）抽查首页、免密与加密取件页、工作区、管理后台视觉质量与零水平溢出。
- [x] 全量 `make test-api`、`make test-web`、`make sync-static`、`make build`、`go vet ./...` 通过。
