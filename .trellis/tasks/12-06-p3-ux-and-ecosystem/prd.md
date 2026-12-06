# Phase 4: 核心产品体验跃升与商业生态扩展

## Goal

围绕“最快跨设备传文件与片段”打磨 PasteBox 差异化产品体验并闭环商业化与开发者生态：补齐零外部依赖 SVG 二维码与移动端系统分享、后端流式 ZIP 批量下载、轻量代码高亮与 Markdown/图片灯箱预览、全站匿名语言切换与 Relume 暖调深色模式、SEO/防抓取基线，以及真实 Stripe/Epusdt 下单 API 与个人 API Token / CLI（`pastebox send`）工具链。

## Requirements

1. **R1 后端流式 ZIP 打包下载（零临时文件 O(1) 内存）**
   * 新增公开分享多附件流式归档接口 `GET /api/v1/shares/{token}/attachments/archive.zip` 与所有者归档接口 `GET /api/v1/pastes/{pasteID}/attachments/archive.zip`。
   * 公开分享归档严格校验分享访问/领取会话凭证，且**所有附件必须为 `scanStatus == "clean"`**（否则拒绝并返回明确扫描错误码，绝不混入待扫/可疑文件）；按归档内附件总字节数一次性核算每日分享下载流量配额并计入一次分享下载计数。
   * 基于 Go 标准库 `archive/zip` 与 `objectStore.OpenObject` 流式写入响应体：对已压缩媒体/归档格式（`.zip`、`.gz`、`.png`、`.jpg`、`.webp`、`.mp4`、`.pdf`）自动采用 `zip.Store` 零重复压缩 CPU 开销，其余文本/二进制文件采用 `zip.Deflate`，并对重名附件自动去重命名。

2. **R2 真实 Stripe / Epusdt 下单 API（向后兼容静态模板回退）**
   * 扩展 `StripeConfig`（新增可选 `SecretKey`、`APIBaseURL`，同步接入环境变量与后台 `ManagedConfig` 加密密钥管理）与 `EpusdtConfig`（新增可选 `APIBaseURL`）。
   * 下单时不在持有 `s.mu` 锁期间发起外部网络请求：
     * 当配置 `Stripe.SecretKey` 时，调用 Stripe `POST /v1/checkout/sessions`（携带 `client_reference_id = orderID`、`metadata[order_id]`、精确 `unit_amount` 与 `currency`）动态获取真实 `url`；未配置 `SecretKey` 时无缝回退至原有 `CheckoutURLTemplate`。
     * 当配置 `Epusdt.APIBaseURL` 与 `SecretKey` 时，按 Epusdt 协议（排序参数 + MD5 签名）调用 `POST /api/v1/order/create-transaction` 动态获取真实 `payment_url`、收款钱包地址 `token` 与实付 USDT 金额；未配置 `APIBaseURL` 时回退至原有模板模式。

3. **R3 个人 API Token 与 `pastebox send` 命令行工具**
   * 新增 PostgreSQL 迁移 `000015_api_tokens.sql`（存储 Token ID、用户 ID、名称、前缀、SHA-256 哈希、作用域 `send` / `read` / `full`、可选过期时间、最近使用时间与吊销时间，明文 `pbx_...` 仅在创建时返回一次）。
   * 鉴权层支持 `Authorization: Bearer pbx_...`（自动跳过基于 Cookie 的 CSRF 校验并校验接口所需作用域，限流按对应 `userID` 生效），开放 `GET / POST / DELETE /api/v1/me/tokens` 管理接口并在工作区设置页提供创建、作用域/有效期选择、一次性复制与吊销界面。
   * 在 `cmd/pastebox` 新增 `pastebox send` 子命令：支持传入本地文件或标准输入文本（`--url`、`--token` 或环境变量 `PASTEBOX_API_URL` / `PASTEBOX_API_TOKEN`、可选 `--title`、`--password`、`--burn`、`--claims`、`--expires`），自动走 `/api/v1/transfers` 完整创建 -> 流式上传 -> 发布闭环，输出分享链接与 6 位取件码。

4. **R4 跨设备交付、内容预览、多语言切换、深色模式与 SEO 基线（零外部 npm 依赖）**
   * **跨设备交互**：纯 TypeScript 实现标准 QR Code（Reed-Solomon GF(256) + Byte 模式 SVG 渲染），在发送成功面板、分享面板与 Epusdt 待支付订单卡片展示可扫码 SVG 二维码；支持移动端 `navigator.share` 一键唤起系统分享、复制成功微反馈、全局 `Cmd/Ctrl+V` 剪贴板文件/截图智能入队，以及取件码输入框移动端防纠错属性（`autoCapitalize="characters"`、`autoCorrect="off"`、`spellCheck={false}`）。
   * **内容预览与批量取件**：多附件分享页与工作区卡片提供“一键下载 ZIP”入口；文本内容支持零依赖轻量代码语法高亮与行号、安全 AST 级 Markdown 渲染预览切换（不使用 `dangerouslySetInnerHTML`）及 `.txt` 文件下载；工作区图片附件支持按需缩略预览与灯箱放大查看。
   * **匿名语言切换、深色模式与 SEO**：为首页、认证页、公开取件页与法务页提供 4 语言切换器（持久化至 `localStorage["pastebox.locale"]` 并同步注册语言）；新增 Relume 暖调深色模式（`light` / `dark` / `system` 切换，通过 `[data-theme="dark"]` CSS 变量保障表单边界与可读对比度）；补齐各路由动态 `document.title`、`web/index.html` OpenGraph 元标签与 `web/public/robots.txt`（`Disallow: /s/`、`/app/`、`/api/`）。

## Acceptance Criteria

* [x] 公开分享与所有者多附件流式 `.zip` 下载端到端可用，未通过扫描的公开附件被严格拦截，下载配额与次数准确更新。
* [x] Stripe Checkout Session 与 Epusdt `create-transaction` 真实 API 下单链路（含 `httptest` 契约测试、签名校验、超时保护与模板回退）全部验证通过，后台加密配置可管理新增字段。
* [x] 个人 API Token（`000015_api_tokens.sql`、作用域鉴权、设置页管理 UI）与 `pastebox send` CLI 子命令端到端跑通并通过竞态测试。
* [x] 纯 TS SVG 二维码、系统分享、全局粘贴、代码高亮/Markdown/图片灯箱预览、匿名 4 语言切换、Relume 深色模式、动态标题与 `robots.txt` 全部落地，零新增外部依赖，且通过新增前端单测与构建预检。

## Definition of Done

* `make fmt`、`make test-web`、`make build`、`node scripts/check-web-launch-surfaces.mjs`、`sh scripts/check-production-preflight.sh`、`go vet ./...`、`go test -race ./...` 全部零告警通过
* PostgreSQL 迁移排序、校验和与接口测试通过
* `.trellis/spec/{backend,frontend}/` 规范文档同步更新

## Technical Approach

分四个内聚批次推进：
1. **Batch 1（后端流式 ZIP 下载 + 真实 Stripe/Epusdt 下单 API）**：实现 `OpenPasteArchive` / `OpenSharedArchive` 流式归档与路由；扩展 `StripeConfig` / `EpusdtConfig`、`ManagedConfig` 及无锁外部 HTTP 下单客户端（保留模板回退）并补齐 `httptest` 测试。
2. **Batch 2（个人 API Token 迁移/鉴权 + `pastebox send` CLI）**：新增 `000015_api_tokens.sql` 与存储接口，实现 `Bearer pbx_...` 作用域鉴权与 `/api/v1/me/tokens` CRUD，实现 `cmd/pastebox` `send` 子命令与端到端测试。
3. **Batch 3（跨设备二维码/ZIP/智能粘贴 + 代码高亮/Markdown/灯箱预览）**：实现纯 TS SVG QR 生成器、安全代码高亮与 Markdown 预览组件、图片灯箱、ZIP 下载按钮、Web Share API、全局粘贴及工作区设置页 API Token 管理面板。
4. **Batch 4（匿名多语言切换 + Relume 暖调深色模式 + SEO/robots.txt + 全量测试与规范闭环）**：落地全站主题与匿名语言切换器、动态页面标题、OpenGraph 与 `robots.txt`，编写离线自动化测试套件，同步重编嵌入静态资源并更新 Trellis 规范。

## Decision (ADR-lite)

* **Context**：项目要求离线零新增外部 npm 包，且生产已有模板结账配置与严格 CSP/XSS 防护要求。
* **Decision**：1) 前端二维码、代码高亮与 Markdown 预览均采用自研零依赖纯 TypeScript/React 节点渲染（零 `innerHTML` 注入风险）；2) 后端 ZIP 采用标准库 `archive/zip` 流式直传（免 `/tmp` 落盘）；3) Stripe/Epusdt 真实 API 采用“配置密钥/API 地址时启用真实下单，否则平滑回退 `CheckoutURLTemplate`”策略；4) API Token 采用 `pbx_` 前缀 + 数据库仅存 SHA-256 摘要 + `send/read/full` 三级最小权限作用域。
* **Consequences**：零第三方供应链膨胀、100% 向后兼容已有部署环境变量，且具备完整商业化与 CLI 自动化能力。

## Out of Scope

* 新增外部 npm 包或第三方前端 UI 库
* 原生 iOS / Android 客户端 App 工程
