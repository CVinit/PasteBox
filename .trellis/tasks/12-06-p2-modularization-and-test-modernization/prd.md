# Phase 3: 前后端模块化重构与测试体系现代化

## Goal

终结万行单文件（`web/src/App.tsx` 12,511 行、`internal/httpserver/server.go` 3,695 行、`internal/app/runtime_control.go` 2,575 行）维护困境，通过前端路由与模块级按需加载（Code Splitting）大幅降低首屏与取件页（`/s/<token>`）JS 体积，消除管理端 11 接口并发瀑布流，并将绑定单文件 AST 的脚本升级为支持模块化源码图与真实组件/状态行为验证的离线可运行测试套件。

## Requirements

1. **R1 前端模块化拆分与路由级按需加载（Code Splitting）**
   * 将 `web/src/App.tsx`（12,511 行）按领域职责拆分为清晰模块：
     * `web/src/i18n/`：多语言词典（`en`、`zh-CN`、`zh-TW`、`es`）、传输与落地页文案、翻译辅助函数
     * `web/src/features/shared/`：通用面板、页脚、Turnstile 组件、扫描与订单状态展示、传输限额与队列辅助函数
     * `web/src/features/share/`：公开取件页 `PublicShareScreen`、`TransferClaimPanel`、`PickupEntry`（按路由懒加载）
     * `web/src/features/landing/`：首页 `LandingPage` 与游客工作台 `GuestWorkbench`（按路由懒加载）
     * `web/src/features/auth/`：认证页 `AuthScreen` 与邮箱验证/重置口令解析（按路由懒加载）
     * `web/src/features/legal/`：法务、支持与状态公开页 `PublicPageScreen`（按路由懒加载）
     * `web/src/features/admin/`：管理后台 `AdminConsole`、`ManagedConfigEditor` 与表单控件（仅管理员进入后台时懒加载）
     * `web/src/features/workspace/`：工作区视图组件（`PasteList`、`PasteEditor`、`ShareBox`、`SendRecordsPanel`）及工作区子路径 URL 同步（`/app/inbox`、`/app/sends`、`/app/shared`、`/app/billing`、`/app/settings`、`/app/admin`，兼容 `/app` 默认路由与浏览器前进/后退 `popstate`）
   * `web/src/App.tsx` 收敛为精简的顶层路由、会话与状态协调入口，Vite 构建产出多按需分包 chunk，显著降低取件页首屏加载体积。

2. **R2 管理端按激活标签页按需加载数据（消除 11 接口瀑布流）**
   * 重构管理端数据加载策略：进入后台或点击刷新时仅请求当前激活 `AdminTab` 所需的后端 API（并对已加载静态配置按需复用或手动刷新），切换标签页时按需拉取对应数据，彻底消除每次打开后台同时并发请求 11 个管理接口的瀑布流。

3. **R3 前端测试套件解耦单文件 AST 并补齐行为与分包门禁**
   * 基于项目现有离线零外部依赖运行时（Node `node:test` + `typescript` + `react` + `react-dom/server` + `postcss`），升级 `scripts/check-web-launch-surfaces.mjs` 与 `scripts/test-web-workspace-layout.cjs` 支持跨 `web/src/**/*.{ts,tsx}` 模块图与多 chunk 构建产物校验，解除对单文件 `App.tsx` 的硬编码耦合。
   * 新增行为级测试脚本 `scripts/test-web-modular-routes-and-admin.cjs`（纳入 `npm test` / `make test-web`）：测试工作区子路由解析与 `popstate` 同步、公开取件页/落地页真实组件渲染、管理后台按激活 Tab 按需请求行为，以及 Vite 构建分包（Code Splitting）产物断言。

4. **R4 后端超长文件职责拆分（零行为与接口回归）**
   * 将 `internal/httpserver/server.go`（3,695 行）按职责拆分为同包内聚文件：
     * `server.go`（核心结构、构造器、路由注册、生命周期）
     * `observability.go`（健康探活、`/readyz` 缓存、Prometheus `/metrics`、脱敏访问日志）
     * `middleware_security.go`（安全响应头、CORS、CSRF、请求级会话缓存、Redis/本地限流、可信代理 IP）
     * `oauth.go`（Google/GitHub OAuth 跳转、状态签名与令牌/身份校验）
     * `webhooks.go`（Stripe 与 Epusdt 签名校验及回调处理）
     * `handlers_auth.go`、`handlers_content.go`、`handlers_billing_support.go`、`handlers_admin.go`
   * 将 `internal/app/runtime_control.go`（2,575 行）按职责拆分为同包内聚文件：
     * `runtime_control.go`（运行配置模型、加载/刷新/持久化、公开配置读取）
     * `managed_config.go`（受管配置更新、密钥重绑校验、生产环境域名/协议安全校验）
     * `provider_probes_alerts.go`（Turnstile 校验器、Telegram 告警器、组件连通性测试、运行面板与告警评估）
     * `guest_uploads.go`（游客创建 Paste/附件/分享与访客账号映射）

## Acceptance Criteria

* [x] `web/src/App.tsx` 拆分为 `i18n` 与 `features/{shared,share,landing,auth,legal,admin,workspace}` 模块，`vite build` 产出按路由拆分的独立异步 chunk，取件页不再捆绑管理后台与法务长文案。
* [x] 工作区支持 `/app/<view>` 子路径同步与浏览器前进/后退导航（兼容 `/app`）；管理后台仅按当前激活 Tab 拉取对应接口数据，不再一次并发触发全部 11 个管理接口。
* [x] `make test-web`（含原有 3 套测试升级 + 新增模块化路由/按需加载/分包门禁测试）与 `node scripts/check-web-launch-surfaces.mjs` 全部通过。
* [x] `internal/httpserver/server.go` 与 `internal/app/runtime_control.go` 完成职责拆分，单文件体量清晰可控，`go vet ./...`、`go test -race ./...`、`make build` 与生产预检全部零回归通过。

## Technical Approach

分四个内聚批次推进：
1. **Batch 1（后端大文件职责拆分）**：先行拆分 `internal/httpserver/server.go` 与 `internal/app/runtime_control.go`，保持 Go 包签名与行为 100% 不变并验证 `go test -race`。
2. **Batch 2（前端 i18n 与公共/独立页面模块抽离 + React.lazy 按需分包）**：抽离 `web/src/i18n/`、`features/shared/`、`features/legal/`、`features/auth/`、`features/share/`、`features/landing/`。
3. **Batch 3（工作区子路由同步与管理后台按 Tab 懒加载重构）**：抽离 `features/admin/`（按激活 Tab 拉取接口）与 `features/workspace/`（支持 `/app/<view>` 路由同步），收敛 `App.tsx` 顶层壳。
4. **Batch 4（前端模块化测试套件升级、全量构建瘦身验证与 Trellis 规范更新）**：升级 `check-web-launch-surfaces.mjs`、`test-web-workspace-layout.cjs`，新增 `test-web-modular-routes-and-admin.cjs`，重编内嵌静态资源并更新 `.trellis/spec/{backend,frontend}/` 文档。

## Out of Scope

* 新增外部 npm 测试框架依赖（保持离线可构建零新增外部包）
* 二维码生成、ZIP 打包下载、代码高亮、深色模式与真实支付下单 API（Phase 4）
