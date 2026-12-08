# 中文文案去翻译腔与本土化重塑

## Goal

彻底消除 PasteBox 全站中文界面中直译自英文的生硬表达（翻译腔、欧化长句、生造词），并补齐 12 个公开说明页的地道简繁中文正文，统一采用“克制利落的现代效率工具风”，让中文用户获得自然、干脆、符合母语直觉的产品体验。

## Requirements

* **语调与用词规范（克制利落的现代工具风）**：
  * 短促直白、动宾清晰、少用被动句与“的”字堆叠，不使用“这份传输”“安全投放”“支持入口”“价格分”“已抑制”等英文直译词。
  * **核心高频术语对照（`zh-CN` / `zh-TW`）**：
    * `Inbox` + 发送模式标签：侧栏主视图统一为 `工作台`（替代“收件箱/收件匣”），内部类型切换标签保持中性名词 `文件 / 图片 / 文本`（`檔案 / 圖片 / 文字`），消除“在收件箱里发文件”及与“仅存为私密内容”的语义冲突
    * `Display name`：`昵称` / `暱稱`（替代“显示名/顯示名稱”）
    * `Create a secure drop.`：`发送文件或文本` / `傳送檔案或文字`（替代“创建安全投放。”）
    * `Claim this transfer` / `Claim files`：`提取内容`、`提取文件` / `提取內容`、`提取檔案`（替代“领取这份传输”）
    * `Paste text, notes, credentials, or transfer context here.`：`粘贴文本、备注或临时片段…` / `貼上文字、備註或臨時片段…`（替代“或传输上下文”）
    * `Extend paste`：`延长有效期` / `延長有效期`（替代“延长内容”）
    * `Delete request / Cancel delete / Delete now`：`申请注销账号`、`撤销注销`、`立即注销` / `申請註銷帳號`、`撤銷註銷`、`立即註銷`（替代“申请删除/取消删除/立即删除”）
    * `Support intake`：`联系客服` / `聯絡客服`（替代“支持入口”）
    * `Launch documents`：`服务与合规说明` / `服務與合規說明`（替代“上线文档”）
    * `Price cents`：`金额（分）` / `金額（分）`（替代“价格分”）
    * `Paid / Manual payment reason`（后台订单）：`手动入账`、`入账说明` / `手動入帳`、`入帳說明`（替代“标记支付/人工支付原因”）
    * `Run cleanup / Run billing reconcile`：`立即清理`、`立即对账` / `立即清理`、`立即對帳`（替代“运行清理/运行支付对账”）
    * `Suppressed`（告警状态）：`静默跳过` / `靜默略過`（替代“已抑制”）
  * **繁体中文（`zh-TW`）本土化**：使用地道港台习惯词汇（如 `信箱/電子郵件`、`資料夾/檔案`、`重新整理`、`方案`、`權杖/金鑰`、`背景程序`、`預設`、`透過`），避免机械逐字简转繁。
* **覆盖模块（全量）**：
  1. 公共首页与游客工作台（`web/src/i18n/landingCopy.ts`、`web/src/i18n/guestCopy.ts`）
  2. 登录、注册、邮箱验证码与密码找回（`web/src/i18n/baseCopy.ts`、`web/src/i18n/copy.ts`）
  3. 工作区收件箱、发送队列、发送设置、取件页与跨设备冲突提示（`web/src/i18n/transferCopy.ts`、`web/src/i18n/phase4Copy.ts`）
  4. 订单状态、病毒扫描状态提示（`web/src/i18n/statusCopy.ts`）
  5. 会员页、设置页与 API 令牌管理（`web/src/i18n/baseCopy.ts`、`web/src/i18n/phase4Copy.ts`）
  6. 管理后台全部 12 个子面板、状态标签与审计日志（`web/src/i18n/baseCopy.ts`、`web/src/AdminManagement.tsx`）
  7. 12 个公开法律、客服支持与状态说明页（`web/src/features/legal/legalPages.ts`、`web/src/features/legal/PublicPageScreen.tsx`）：在 `zh-CN` 与 `zh-TW` 下展示完整地道中文标题、导语、分节正文与要点列表；`en` 与 `es` 保持原有英文文档。

## Acceptance Criteria

* [ ] 全站 `zh-CN` 与 `zh-TW` 词条完成系统性去翻译腔改写，无生硬欧化句式或生造直译词。
* [ ] 12 个公开说明页（`/legal`、`/legal/terms`、`/legal/privacy`、`/legal/refund`、`/legal/abuse`、`/legal/cookies`、`/legal/account-deletion`、`/legal/data-export`、`/legal/data-retention`、`/legal/subprocessors`、`/support`、`/status`）在 `zh-CN` 和 `zh-TW` 下均渲染对应简繁中文完整内容，在 `en` 下仍输出英文原文。
* [ ] 保留并对齐自动化测试契约（如 `contentRules` `"禁止上传违法、恶意或侵权内容。"`、`recentPastes` `"我的内容"` / `"我的內容"`、`clean` `"扫描通过"` / `"掃描通過"`、`riskPrefix` `"风险"` / `"風險"`），并同步更新 `scripts/test-web-modular-routes-and-admin.cjs` 中 `/support` 页面在英文与中文 locale 下的标题断言。
* [ ] `make test-web`（全部 5 个测试套件 + TypeScript 严格检查 + Vite 生产打包）、`node scripts/check-web-launch-surfaces.mjs` 与 `make sync-static` 全部通过。

## Definition of Done

* 全部受影响前端文案与测试断言更新完毕并格式化（Prettier）
* `make test-web` 与 `node scripts/check-web-launch-surfaces.mjs` 全部绿灯
* `make sync-static` 同步更新 `internal/httpserver/static/`
* 按需沉淀中文产品文案规范至 `.trellis/spec/frontend/quality-guidelines.md`

## Technical Approach

* 在 `web/src/i18n/` 各模块与 `web/src/AdminManagement.tsx` 中逐条审校并重写 `zh-CN` 与 `zh-TW` 字典，保持所有键值（TypeScript key 签名）100% 不变，零侵入业务逻辑。
* 在 `web/src/features/legal/legalPages.ts` 中新增按 `Locale` 解析文档的 `publicPageForPath(pathname, locale)`（保留默认 `publicPages` 英文数组不删改，确保 `scripts/check-web-launch-surfaces.mjs` 英文合规词条扫描与路由分包体积完全兼容），并在 `PublicPageScreen.tsx` 中传入当前 `locale`。

## Decision (ADR-lite)

* **Context**：原有中文词条大多由英文逐词直译生成，且 12 个公开法律与支持页面未做中文化，导致中文用户体验割裂、生硬。
* **Decision**：采用“克制利落的现代效率工具风”全量重写 `zh-CN` 与 `zh-TW` UI 文案，并为 12 个公开说明页提供简繁中文双版本。
* **Consequences**：大幅提升母语自然度与专业感；`PublicPageScreen` 异步 chunk 体积仅增加约十余 KB（仅在访问 `/legal/*`、`/support`、`/status` 时按需加载，不影响首页与取件页首屏体积）。

## Out of Scope

* 后端 Go API 协议与 JSON 字段名称
* 英文（`en`）与西班牙语（`es`）文案改写

## Technical Notes

* 核心修改文件：
  * `web/src/i18n/baseCopy.ts`
  * `web/src/i18n/copy.ts`
  * `web/src/i18n/transferCopy.ts`
  * `web/src/i18n/statusCopy.ts`
  * `web/src/i18n/landingCopy.ts`
  * `web/src/i18n/guestCopy.ts`
  * `web/src/i18n/phase4Copy.ts`
  * `web/src/AdminManagement.tsx`
  * `web/src/features/legal/legalPages.ts`
  * `web/src/features/legal/PublicPageScreen.tsx`
  * `scripts/test-web-modular-routes-and-admin.cjs`
