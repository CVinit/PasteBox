# Phase 1: P0 止血修复与工程清理

## Goal

在不推倒现有架构的前提下，以高内聚、低风险补丁一次性消除 PasteBox 当前阻塞商业化支付安全、后台资源自动回收、核心前后端可用性断路以及静态构建产物膨胀的 P0 级缺陷，并按确认策略融合工作区搜索筛选改动、清理历史冗余构建产物与已完结 Trellis 任务（全程本地 Trellis 管理，不创建远端 GitHub Issue）。

## Requirements

1. **R1 账单回调安全与续费顺延**
   * 修正 `epusdtEventType` 状态码映射：`status == "2"`（及语义等价词）映射为 `epusdt.payment.succeeded`；`status == "1"` / `"pending"` / `"waiting"` 映射为 `epusdt.payment.pending`（仅记录事件，绝不开通会员，且幂等键隔离不阻塞后续 `status == "2"` 回调）；`status == "3"` 映射为 `epusdt.payment.expired`。
   * 强化回调校验：Stripe 支付成功回调校验 `payment_status`（若存在须为 `"paid"` / `"no_payment_required"`）、币种一致性及实付金额不低于订单 `AmountCents`（生产环境强制要求金额与币种字段存在）；Epusdt 支付成功回调校验 `actual_amount`（USDT 实付金额）大于 0 且在 USD/USDT 计价下不低于订单应收金额（预留微小精度容差以兼容尾数调整），不满足时拒绝自动开通并留存异常审计/事件记录。
   * 修复付费续费时间计算：`BuildBillingTransaction` 在用户当前处于相同付费等级且 `PlanExpiresAt > now` 时，从原 `PlanExpiresAt` 顺延订阅天数，不再覆盖截断剩余时长。

2. **R2 Worker 周期性维护调度与 S3 孤儿对象回收**
   * 在 `pastebox worker` 循环中增加可配置间隔（默认 5 分钟）的周期性维护调度，自动执行过期 Paste / 废弃草稿清理（`RunCleanupWithContext`）、超时订单关闭（`RunBillingReconciliationWithContext`）以及 **7 天冷静期到期账号的自动物理注销**（通过数据库清理锁保证多实例安全）。
   * 修复 `ExecuteAccountDeletionWithContext`：注销账号时同步将该用户活跃附件标记为 `pending_delete` 并入队 `cleanup` 任务，确保 `cleanupPasteLocked` 正常扣减对象引用计数并物理删除 S3 文件。
   * 修复 `worker.go` 错误分类与心跳保活：`context.DeadlineExceeded` 按正常重试计数退避重试直至 `MaxAttempts`（不再第 1 次超时即永久失败）；`context.Canceled`（如 `SIGTERM` 优雅停机）释放或延后任务而不消耗永久失败状态；在批量扫描/发信逐条循环之间按需刷新 Worker 心跳，避免大文件扫描期间 `/readyz` 误判 `503`。

3. **R3 领取名额保护、Pro 文本限额与安全响应加固**
   * 扫描未就绪时不消耗领取名额：当传输批次中存在 `scanStatus == "pending"` 的附件时，`POST /api/v1/shares/{token}/claims` 返回可重试的 `409 scan_pending` 错误且**不扣减 `claimed_count`**；存在恶意/封禁附件时返回 `403` 且不扣减名额。
   * 放宽内容 JSON 请求体上限：将 Paste 创建/更新接口的请求体上限提升至可容纳 Pro 套餐 `10 MiB` `SingleTextBytes`（含 JSON 编码开销，如 `12 MiB`），其余普通接口维持安全上限。
   * 补齐安全与协议细节：为 6 位注册邮箱验证码和分享密码校验增加连续错误次数限流锁定；允许管理员将注册邮箱 `AllowedDomains` 清空以表示“不限制邮箱域名”；生产环境 HTTPS 响应补齐 `Strict-Transport-Security`（HSTS），嵌入式静态构建资源补齐 `Cache-Control` 头，附件下载 `Content-Disposition` 补齐 RFC 5987 UTF-8 文件名编码。

4. **R4 前端断路修复与全视图搜索体验融合**
   * **融合工作区搜索与筛选**：保留当前未提交改动中 `sends`（发送记录）和 `shared`（已分享）的前端即时搜索、清空按钮与无结果提示；同时**恢复 `inbox`（收件箱 / 我的内容）视图下的关键词搜索与内容类型筛选下拉框**（全部/文本/图片/文件/即将过期/已分享/收藏），让三个内容管理视图均具备一致检索能力。
   * **修复上传队列进度条不可见**：更新 `web/src/styles.css` 中 `.send-queue-bar > span, .send-queue-bar > div` 样式（`display: block`），使逐文件上传进度条正常填充。
   * **补齐游客 Turnstile 验证闭环**：当公开配置 `guestUploads.requireTurnstile` 开启时，在 `GuestWorkbench` 中渲染 `<TurnstileWidget>` 并将 `turnstileToken` 传入游客发送接口。
   * **补齐会员兑换码入口与 GitHub 解绑**：在工作区 `Billing`（套餐与账单）页面新增兑换码输入框与兑换按钮（调用 `client.redeemCode` 成功后刷新用户与配额状态）；修复 `Settings -> Linked Accounts` 中 GitHub 的展示名称并开放 `Unlink` 解绑操作。

5. **R5 静态产物瘦身与本地工程清理**
   * 修改 `Makefile` 的 `sync-static` 目标，在拷贝 `web/dist/.` 前先清空 `internal/httpserver/static`；删除已废弃的 `web/public/assets/clay-hero-ai.png` 与 `clay-footer-ai.png`（清理约 11 MB 历史旧哈希包与无用大图），以及根目录临时调试截图 `pastebox-admin-security.png`、`pastebox-register-security.png`。
   * 保持 `.claude/`、`.spec-workflow/`、`AGENTS.md`、`docs/` 等本地工具与调研文档完好；将已完成代码合入 `main` 的历史 Trellis 任务（`09-29-file-transfer-first`、`10-12-mobile-empty-state-ui`、`11-29-relume-style-redesign`）整理归档。

## Acceptance Criteria

* [x] Epusdt `status="1"` 仅记录待支付且不阻塞同 `trade_id` 后续 `status="2"` 开通；`status="2"` 正常开通会员；Stripe/Epusdt 欠额支付或状态未付回调均被拒绝开通。
* [x] 已处于有效付费套餐的用户同级续费时，`PlanExpiresAt` 在原到期时间基础上顺延。
* [x] `worker` 按周期自动执行过期清理、超时订单对账及到期注销账号执行；账号注销后关联附件变为 `pending_delete` 并被物理清理。
* [x] 任务/邮件遇 `DeadlineExceeded` 正常退避重试，遇 `Canceled` 不被标为首次永久失败；逐条处理期间心跳持续更新。
* [x] 附件 `scanStatus == "pending"` 时请求领取返回 `409 scan_pending` 且名额不变；Pro 用户可成功创建和更新 `10 MiB` 文本。
* [x] 登录工作区 `inbox`（支持搜索 + 类型筛选 + 标签筛选）、`sends`（支持即时搜索）、`shared`（支持即时搜索）均正常工作。
* [x] 上传队列进度条可见；开启游客 Turnstile 时游客工作台展示验证并可正常发送；套餐页可兑换兑换码；设置页可显示并解绑 GitHub。
* [x] `make build` 后 `internal/httpserver/static/assets/` 仅保留当次构建产物且无 `clay-*.png`；根目录临时截图已清理；Go 单元测试、前端脚本测试与类型检查全部通过。

## Definition of Done

* 后端新增/更新单元与集成测试（覆盖 Epusdt 状态码与金额校验、续费顺延、Worker 周期清理与超时重试、注销附件清理、扫描中防扣名额、大文本上限、验证码/分享密码限流）
* 前端新增/更新自动化测试（覆盖三视图搜索筛选、进度条样式、游客 Turnstile、兑换码入口与 GitHub 解绑）
* `npm --prefix web test`、`npm --prefix web run typecheck`、`make build` 及后端测试全部通过
* 更新 `.trellis/spec/` 相关规范说明

## Technical Approach

按职责拆分为四个低耦合实施批次依次推进并逐批验证：
1. **Batch 1（账单安全与配额/协议加固）**：修复 `server.go` / `billing.go` / `business_transactions.go` / `claims.go` / `auth.go` / `runtime_control.go` 中的回调校验、续费顺延、扫描中领取保护、10 MiB 文本请求体上限、验证码/分享密码防爆破、空域名白名单支持与 HTTP 安全/缓存/下载响应头。
2. **Batch 2（Worker 周期调度与注销清理修复）**：在 `worker.go` 与 `accounts.go` / `cleanup.go` 中补齐周期维护调度、7 天到期注销自动执行、注销附件 `pending_delete` 标记、超时重试与停机恢复语义及循环内燃尽心跳刷新。
3. **Batch 3（前端交互修复与搜索融合）**：在 `web/src/App.tsx`、`web/src/styles.css` 及前端测试脚本中融合三视图搜索与类型筛选，修复上传进度条、游客 Turnstile、兑换码兑换框与 GitHub 解绑。
4. **Batch 4（构建瘦身、全量验证与任务整理）**：修复 `Makefile` `sync-static`，删除废弃粘土插画与临时截图，重编同步静态资源，跑通全套前后端测试并归档已完结历史 Trellis 任务。

## Decision (ADR-lite)

* **Context**：工作区存在将搜索框限制在 `sends`/`shared` 的未提交改动，同时线上存在多处 P0 支付、清理与前端断路缺陷。
* **Decision**：保留 `sends`/`shared` 即时搜索改进，同时恢复 `inbox` 的关键词搜索与类型筛选；所有修复采用增量最小补丁并在本地 Trellis 单任务内分 4 个批次闭环。
* **Consequences**：零数据模型破坏性变更，兼顾新老视图检索体验，为后续 Phase 2（S3 直传 + Redis）和 Phase 3（组件拆分）扫清线上隐患与仓库噪音。

## Out of Scope

* S3 预签名分片直传（Multipart Upload）与 Redis 事件总线接入（Phase 2）
* `web/src/App.tsx` 与 `internal/httpserver/server.go` 目录级大拆分与按需加载（Phase 3）
* 分享二维码、多文件 ZIP 打包下载、深色模式与真实 Stripe/Epusdt 下单 API（Phase 4）
* 远端 GitHub Issue 发布或未授权的 `git push` / 生产部署

## Technical Notes

* Epusdt 现有测试 `TestEpusdtWebhookSignatureAndPlainOKResponse`（`internal/httpserver/server_test.go:1848-1882`）断言支付成功幂等键为 `trade_id` 本身；因此仅对 `epusdt.payment.pending`（`status="1"`）附加 `:pending` 幂等后缀，既避免阻塞后续 `status="2"`，又保持已支付事件的幂等键契约兼容。
* `.claude/`、`.spec-workflow/`、`AGENTS.md` 与 `docs/` 保留原状不动。
