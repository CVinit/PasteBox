import type { Locale, PublicPage } from "../../types";

export const publicPages: PublicPage[] = [
  {
    path: "/legal",
    eyebrow: "Legal center",
    title: "PasteBox Legal And Support Hub",
    summary:
      "Public entry point for PasteBox terms, privacy, refunds, abuse handling, account rights, subprocessors, and status updates.",
    updated: "2026-05-26",
    sections: [
      {
        heading: "How to use this hub",
        body: [
          "Use these pages to understand the rules for public beta use, how PasteBox handles uploaded content, and how to contact support for account, billing, privacy, or abuse requests.",
        ],
        items: [
          "Terms and Privacy explain the baseline service contract and data handling.",
          "Refund, Abuse/DMCA, Account Deletion, and Data Export explain user request paths.",
          "Data Retention and Subprocessors describe the production architecture commitments.",
        ],
      },
    ],
  },
  {
    path: "/legal/terms",
    eyebrow: "Terms",
    title: "Terms Of Service",
    summary:
      "The baseline service rules for using PasteBox during public beta with free and paid plans.",
    updated: "2026-05-26",
    sections: [
      {
        heading: "Service scope",
        body: [
          "PasteBox provides private paste, temporary file transfer, sharing, billing, export, and account-management features. You are responsible for the content you upload and share.",
          "Paid plan access depends on successful provider confirmation through Stripe or Epusdt. PasteBox may suspend or revoke access for abuse, payment failure, security risk, or policy violations.",
        ],
      },
      {
        heading: "User responsibilities",
        body: [
          "Do not upload or share illegal, abusive, malicious, infringing, or harmful content. Do not attempt to bypass scan gates, quota limits, authentication, billing, rate limits, or administrative controls.",
        ],
        items: [
          "Keep account credentials secure.",
          "Use share links only for content you have the right to distribute.",
          "Report abuse or payment issues through the support and abuse paths listed in this hub.",
        ],
      },
      {
        heading: "Operational changes",
        body: [
          "During beta, PasteBox may change plan limits, provider integrations, retention rules, or safety gates when needed for security, reliability, compliance, or product operation.",
        ],
      },
    ],
  },
  {
    path: "/legal/privacy",
    eyebrow: "Privacy",
    title: "Privacy Policy",
    summary:
      "How PasteBox handles account data, uploaded content metadata, billing records, support requests, and operational logs.",
    updated: "2026-05-26",
    sections: [
      {
        heading: "Data collected",
        body: [
          "PasteBox stores account profile data, authentication state, paste metadata, attachment metadata, private object keys, share settings, quota usage, orders, webhook events, audit logs, reports, support records, and export/deletion request state.",
          "Attachment bytes are stored in private S3-compatible object storage. PostgreSQL stores metadata and lifecycle state. Redis-compatible services are not the source of truth.",
        ],
      },
      {
        heading: "How data is used",
        body: [
          "Data is used to operate the service, enforce quotas and scan policy, process billing, deliver account and security emails, respond to support and abuse requests, generate exports, delete accounts, and investigate security or abuse events.",
        ],
      },
      {
        heading: "Request paths",
        body: [
          "Use the in-app export and deletion controls in Settings for normal account requests. Use the Support page for GDPR/data-subject requests, DPA requests, billing disputes, and privacy escalations.",
        ],
      },
    ],
  },
  {
    path: "/legal/refund",
    eyebrow: "Billing",
    title: "Refund Policy",
    summary:
      "How refund and payment-support requests are handled for Stripe and Epusdt payments.",
    updated: "2026-05-26",
    sections: [
      {
        heading: "Eligible requests",
        body: [
          "Refund requests are reviewed for duplicate charges, provider processing errors, accidental purchases, service unavailability, and plan-access disputes. Refund approval depends on provider evidence, account history, and whether paid benefits were consumed.",
        ],
      },
      {
        heading: "Provider handling",
        body: [
          "Stripe refunds and cancellations are reconciled through signed provider webhooks. Epusdt fixed-duration orders are reviewed against transaction evidence, order expiry, and any manual correction audit trail.",
        ],
      },
      {
        heading: "How to request help",
        body: [
          "Open the Support page and include your account email, order ID, payment provider, payment time, and a concise description. Do not send card numbers, private keys, seed phrases, or raw secrets.",
        ],
      },
    ],
  },
  {
    path: "/legal/abuse",
    eyebrow: "Abuse and DMCA",
    title: "Abuse And DMCA Policy",
    summary:
      "How PasteBox receives and triages abuse, malware, copyright, and takedown reports.",
    updated: "2026-05-26",
    sections: [
      {
        heading: "Reportable content",
        body: [
          "Reports may cover malware, phishing, illegal content, harassment, copyright infringement, exposed secrets, spam, or share links that violate PasteBox terms.",
        ],
      },
      {
        heading: "Triage actions",
        body: [
          "PasteBox may revoke share links, freeze attachments, block malicious files, preserve audit evidence, request more information, or suspend accounts. Known malicious files are blocked globally for owner downloads, public access, previews, exports, and future shares.",
        ],
      },
      {
        heading: "Required report details",
        body: [
          "Use the in-app report form or Support page. Include the PasteBox URL or target ID, reason, evidence, contact email, and whether the request is urgent. DMCA notices should identify the copyrighted work and the allegedly infringing content.",
        ],
      },
    ],
  },
  {
    path: "/legal/cookies",
    eyebrow: "Cookies",
    title: "Cookie Notice",
    summary:
      "PasteBox uses essential cookies for authentication, CSRF protection, and OAuth state.",
    updated: "2026-05-26",
    sections: [
      {
        heading: "Current cookie use",
        body: [
          "PasteBox currently uses essential cookies only: the session cookie, CSRF double-submit cookie, and Google OAuth state cookie. These cookies are required for secure browser operation.",
        ],
      },
      {
        heading: "Non-essential cookies",
        body: [
          "PasteBox does not currently use non-essential analytics or advertising cookies. If non-essential cookies are added later, the product must add a consent control before enabling them.",
        ],
      },
    ],
  },
  {
    path: "/status",
    eyebrow: "Status",
    title: "Status And Announcements",
    summary:
      "Public status baseline for public beta launch readiness and incident communication.",
    updated: "2026-05-26",
    sections: [
      {
        heading: "Current beta gate",
        body: [
          "PasteBox is still gated by the production launch roadmap. Public beta requires durable persistence, object storage, auth/email/OAuth, scan policy, billing readiness, operations evidence, and legal/support surfaces to pass their launch gates.",
        ],
      },
      {
        heading: "Incident updates",
        body: [
          "During production operation, this page is the public entry point for availability notices, maintenance windows, degraded provider status, and post-incident summaries.",
        ],
      },
    ],
  },
  {
    path: "/support",
    eyebrow: "Support",
    title: "Support Contact",
    summary:
      "How users request help for accounts, billing, abuse, data rights, and operational issues.",
    updated: "2026-05-26",
    sections: [
      {
        heading: "Support intake",
        body: [
          "Use the in-app report form for abuse tied to a paste, share, or attachment. For account, billing, privacy, DPA, or data-subject requests, contact support with your account email and the relevant target ID.",
        ],
        items: [
          "Billing and refunds: include order ID, provider, amount, and timestamp.",
          "Abuse/DMCA: include target URL or ID, evidence, and requested action.",
          "GDPR/data-subject or DPA: include account email, request type, and verification contact.",
        ],
      },
      {
        heading: "Response records",
        body: [
          "Support/admin actions must be tracked through reports, audit logs, order records, and account lifecycle records so requests can be reviewed without direct database access.",
        ],
      },
    ],
  },
  {
    path: "/legal/account-deletion",
    eyebrow: "Account rights",
    title: "Account Deletion Instructions",
    summary:
      "How users request, cancel, and execute account deletion in PasteBox.",
    updated: "2026-05-26",
    sections: [
      {
        heading: "In-app deletion path",
        body: [
          "Sign in, open Settings, select Delete request, and review the scheduled deletion state. You can cancel the request before execution or execute deletion when the account is eligible.",
        ],
      },
      {
        heading: "Support deletion path",
        body: [
          "If you cannot access the account, contact Support with the account email and verification details. Support will verify ownership before acting on deletion requests.",
        ],
      },
    ],
  },
  {
    path: "/legal/data-export",
    eyebrow: "Account rights",
    title: "Data Export Instructions",
    summary:
      "How users export account, paste, share, order, and audit-visible data.",
    updated: "2026-05-26",
    sections: [
      {
        heading: "In-app export path",
        body: [
          "Sign in, open Settings, and select Export. The browser downloads a JSON export for the current account through the authenticated `/api/v1/me/export` endpoint.",
        ],
      },
      {
        heading: "Support export path",
        body: [
          "For data-subject requests that require additional review, use Support and include the account email, jurisdiction or request type, and verification contact.",
        ],
      },
    ],
  },
  {
    path: "/legal/data-retention",
    eyebrow: "Retention",
    title: "Data Retention Matrix",
    summary:
      "Retention commitments aligned with the production architecture and public beta launch target.",
    updated: "2026-05-26",
    sections: [
      {
        heading: "Runtime data",
        body: [
          "Pastes, attachments, shares, orders, reports, jobs, mails, and audit logs are retained according to account state, paste expiry, cleanup jobs, billing obligations, abuse evidence needs, and backup retention.",
        ],
        items: [
          "Backups: 30-day retention with daily logical backups plus WAL/PITR evidence.",
          "Expired/deleted content: removed by cleanup jobs and object lifecycle cleanup.",
          "Audit and billing records: retained as needed for security, disputes, abuse, and compliance.",
        ],
      },
    ],
  },
  {
    path: "/legal/subprocessors",
    eyebrow: "Subprocessors",
    title: "Subprocessors",
    summary:
      "Provider categories used by the confirmed single-VPS public beta architecture.",
    updated: "2026-05-26",
    sections: [
      {
        heading: "Provider categories",
        body: [
          "The launch architecture uses a US single-region VPS/cloud host, managed S3-compatible object storage, existing SMTP/enterprise email, Stripe, Epusdt, Google OAuth, and off-host S3-compatible backup storage.",
        ],
      },
      {
        heading: "Change handling",
        body: [
          "Subprocessor changes must update this page, the data-retention matrix when relevant, and the production runbooks before the new provider is used for public beta data.",
        ],
      },
    ],
  },
];

export const publicPagesZhCN: PublicPage[] = [
  {
    path: "/legal",
    eyebrow: "条款与说明",
    title: "PasteBox 服务条款与支持中心",
    summary:
      "集中查看 PasteBox 服务规则、隐私保护、退款说明、违规举报、数据导出、账号注销及运行状态。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "文档索引指南",
        body: [
          "你可以通过左侧导航快速查阅平台使用规范、上传内容的处理机制，以及账号、账单、隐私或违规举报的处理渠道。",
        ],
        items: [
          "《服务条款》与《隐私政策》说明基础服务边界与个人数据保护方式。",
          "《退款说明》《违规与侵权举报》《账号注销》《数据导出》提供具体的自助操作与人工受理路径。",
          "《数据保留周期》与《第三方服务商》公开生产环境的存储生命周期与基础设施依赖。",
        ],
      },
    ],
  },
  {
    path: "/legal/terms",
    eyebrow: "服务条款",
    title: "服务条款",
    summary:
      "使用 PasteBox 免费版及付费套餐（公开测试阶段）须遵守的基础服务规则。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "服务范围",
        body: [
          "PasteBox 提供私密内容暂存、跨设备文件传输、受控外链分享、套餐订阅、数据导出与账号管理功能。你需对自行上传和分享的内容承担全部法律责任。",
          "付费套餐权益在 Stripe 或 Epusdt 确认入账后生效。若出现恶意滥用、扣款失败、安全威胁或违反平台规则的行为，PasteBox 有权暂停或收回相关访问权限。",
        ],
      },
      {
        heading: "用户使用规范",
        body: [
          "严禁上传或传播违法、恶意程序、侵权或危害他人的内容；不得尝试绕过安全扫描、配额上限、身份认证、计费校验、接口限流或后台管理限制。",
        ],
        items: [
          "妥善保管账号密码与个人访问令牌。",
          "仅对拥有合法授权的内容生成公开分享链接。",
          "发现违规外链或账单异常时，请通过站内举报或“联系支持”页面及时反馈。",
        ],
      },
      {
        heading: "服务调整说明",
        body: [
          "公开测试期间，为保障系统安全、稳定性与合规要求，PasteBox 可能适时调整套餐配额、支付渠道、保留策略或安全拦截规则。",
        ],
      },
    ],
  },
  {
    path: "/legal/privacy",
    eyebrow: "隐私保护",
    title: "隐私政策",
    summary:
      "说明 PasteBox 如何收集、存储与使用账号资料、传输元数据、账单流水及运维审计日志。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "我们存储的数据",
        body: [
          "PasteBox 仅存储提供服务所必需的数据：账号基本资料、登录会话状态、内容与附件元数据、私有对象存储键名、分享权限配置、配额用量、订单及回调记录、审计日志、举报工单及数据导出/注销进度。",
          "上传的附件原文件保存在私有 S3 兼容对象存储中；PostgreSQL 负责存储元数据与生命周期状态；Redis 仅用于缓存与实时通知，不作为主数据存储。",
        ],
      },
      {
        heading: "数据用途",
        body: [
          "上述数据仅用于保障文件收发、执行配额与病毒扫描策略、处理套餐计费、发送验证码与安全通知邮件、响应客服与侵权举报、生成个人数据导出包，以及排查安全事件。",
        ],
      },
      {
        heading: "自助管理与联系渠道",
        body: [
          "常规的数据导出与账号注销可直接在“账号设置”页自助完成；如需提交个人信息主体权利请求、数据处理协议（DPA）咨询或账单异议，请前往“联系支持”页面。",
        ],
      },
    ],
  },
  {
    path: "/legal/refund",
    eyebrow: "账单与退款",
    title: "退款说明",
    summary: "针对 Stripe 与 Epusdt（USDT）订单的退款规则及异常处理流程。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "可申请退款的情形",
        body: [
          "如遇重复扣款、渠道入账异常、误购且尚未使用付费额度，或因平台故障导致服务无法正常使用，均可提交退款核查。客服将结合支付凭证、账号使用记录及额度消耗情况综合审核。",
        ],
      },
      {
        heading: "不同支付渠道的处理方式",
        body: [
          "Stripe 订单的退款与订阅取消通过官方签名回调自动对账同步；Epusdt 固定周期订单则依据链上交易哈希、订单有效窗口及后台人工核实记录进行核对处理。",
        ],
      },
      {
        heading: "如何提交申请",
        body: [
          "请打开“联系支持”页面，发送邮件并附上注册邮箱、订单号、支付方式、付款时间及问题简述。请勿在邮件中发送银行卡号、钱包私钥、助记词或账号密码。",
        ],
      },
    ],
  },
  {
    path: "/legal/abuse",
    eyebrow: "安全与合规",
    title: "违规与侵权举报（DMCA）",
    summary:
      "说明 PasteBox 对恶意文件、钓鱼链接、侵权内容及违规外链的受理与处置机制。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "受理范围",
        body: [
          "你可以举报恶意软件、钓鱼欺诈、违法违规信息、骚扰内容、版权侵权（DMCA）、泄露的密钥凭据、垃圾信息或其他违反服务条款的分享链接。",
        ],
      },
      {
        heading: "平台处置措施",
        body: [
          "经核实或自动检测命中后，PasteBox 可立即停用分享链接、冻结或拦截附件、留存审计证据，并对严重违规账号采取封禁措施。命中高危特征的恶意文件将在全站范围内禁止下载、预览、导出及再次分享。",
        ],
      },
      {
        heading: "举报所需信息",
        body: [
          "请通过站内“违规与侵权举报”表单或“联系支持”页面中的投诉邮箱提交，并注明分享链接或内容 ID、违规原因、相关证据及联系邮箱；版权投诉请同时提供权利证明与侵权内容定位信息。",
        ],
      },
    ],
  },
  {
    path: "/legal/cookies",
    eyebrow: "Cookie 说明",
    title: "Cookie 使用说明",
    summary: "PasteBox 仅使用保障登录安全与防跨站攻击所必需的 Cookie。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "必要型 Cookie",
        body: [
          "平台当前仅设置三类必要 Cookie：登录会话 Cookie、CSRF 防护校验 Cookie，以及第三方 OAuth 登录状态校验 Cookie。禁用它们将导致无法正常登录或提交表单。",
        ],
      },
      {
        heading: "非必要型 Cookie",
        body: [
          "PasteBox 目前不植入任何广告追踪或第三方营销统计 Cookie。未来若引入非必要统计功能，将在启用前提供明确的授权开关。",
        ],
      },
    ],
  },
  {
    path: "/status",
    eyebrow: "服务状态",
    title: "服务运行状态与公告",
    summary: "公开测试阶段的架构就绪基线、计划维护窗口及故障通告入口。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "上线运行基线",
        body: [
          "PasteBox 生产环境围绕持久化数据库、私有对象存储、邮箱与第三方登录认证、附件病毒扫描、计费对账及监控告警构建，确保文件收发与权限控制稳定可靠。",
        ],
      },
      {
        heading: "维护与故障通告",
        body: [
          "如遇计划内停机维护、外部服务（如发信、存储或支付网关）波动及故障复盘说明，均将在此页面集中公示。",
        ],
      },
    ],
  },
  {
    path: "/support",
    eyebrow: "帮助与支持",
    title: "联系支持",
    summary: "获取账号协助、账单核查、数据权利支持，或提交违规与紧急下架请求。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "受理渠道说明",
        body: [
          "针对具体分享链接或附件的违规举报，可直接在站内举报表单提交；涉及账号找回、账单退款、隐私合规或数据导出问题，请使用注册邮箱发送邮件至上方客服邮箱。",
        ],
        items: [
          "账单与退款：请提供订单号、支付渠道、支付金额与大致付款时间。",
          "违规与侵权下架：请附上分享链接或目标 ID、违规证据及诉求。",
          "数据权利与合规咨询：请注明账号邮箱、请求类型及核验联系方式。",
        ],
      },
      {
        heading: "工单留痕与审计",
        body: [
          "客服与管理员执行的入账修正、内容下架、账号冻结及注销操作均通过后台工单、订单流水与审计日志全程留痕，保障处理过程透明可追溯。",
        ],
      },
    ],
  },
  {
    path: "/legal/account-deletion",
    eyebrow: "账号与数据权利",
    title: "账号注销说明",
    summary: "了解如何在 PasteBox 自助申请、撤回或立即执行账号永久注销。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "站内自助注销流程",
        body: [
          "登录账号后进入“账号设置 -> 数据导出与账号注销”，点击“申请注销账号”即可进入注销冷静期。在正式执行前，你可以随时点击“撤销注销申请”，或在满足条件时点击“立即注销账号”永久清理账号数据。",
        ],
      },
      {
        heading: "无法登录时的人工协助",
        body: [
          "若因邮箱停用等原因无法登录账号，请前往“联系支持”页面发送申请并提供归属证明，客服核实身份后将协助完成注销。",
        ],
      },
    ],
  },
  {
    path: "/legal/data-export",
    eyebrow: "账号与数据权利",
    title: "数据导出说明",
    summary: "了解如何一键导出你在 PasteBox 中的账号资料、内容记录与订单摘要。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "站内一键导出",
        body: [
          "登录账号后进入“账号设置 -> 数据导出与账号注销”，点击“导出个人数据”，浏览器将通过受鉴权接口（`/api/v1/me/export`）直接下载当前账号的 JSON 数据包。",
        ],
      },
      {
        heading: "人工合规导出协助",
        body: [
          "如有特殊合规核查或补充数据权利诉求，请通过“联系支持”页面发送邮件并注明注册邮箱与请求说明。",
        ],
      },
    ],
  },
  {
    path: "/legal/data-retention",
    eyebrow: "安全与合规",
    title: "数据保留周期说明",
    summary: "各类业务内容、备份快照与合规审计记录的保留与清理规则。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "分类保留与自动清理",
        body: [
          "文本内容、上传附件、分享链接、订单记录、举报工单及审计日志均严格按照到期时间、阅后即焚状态、后台清理任务与财务合规要求分级管理。",
        ],
        items: [
          "到期或已销毁内容：链接立即失效，底层文件与记录由后台定时清理任务及对象存储生命周期规则彻底移除。",
          "数据库容灾备份：生产环境保留最长 30 天滚动备份与增量恢复日志，仅用于故障恢复。",
          "账单与安全审计记录：在防范欺诈、处理支付争议及满足法律法规要求的必要期限内予以保留。",
        ],
      },
    ],
  },
  {
    path: "/legal/subprocessors",
    eyebrow: "安全与合规",
    title: "第三方服务商说明",
    summary: "PasteBox 线上运行所接入的基础设施与外部服务类别。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "接入服务类别",
        body: [
          "当前线上架构依赖以下类别的受信任基础设施：云主机计算节点、托管式 S3 兼容私有对象存储、企业级 SMTP 邮件发送服务、Stripe 与 Epusdt 支付网关、Google / GitHub OAuth 登录认证，以及异地加密备份存储。",
        ],
      },
      {
        heading: "变更公示机制",
        body: [
          "在引入新的数据处理服务商或调整存储架构前，我们将同步更新本页面、数据保留周期说明及运维手册。",
        ],
      },
    ],
  },
];

export const publicPagesZhTW: PublicPage[] = [
  {
    path: "/legal",
    eyebrow: "條款與說明",
    title: "PasteBox 服務條款與支援中心",
    summary:
      "集中檢視 PasteBox 服務規範、隱私權保護、退款說明、違規檢舉、資料匯出、帳號註銷及運作狀態。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "文件索引指南",
        body: [
          "你可以透過左側導覽快速查閱平台使用規範、上傳內容的處理機制，以及帳號、帳單、隱私或違規檢舉的聯絡管道。",
        ],
        items: [
          "《服務條款》與《隱私權政策》說明基礎服務邊界與個人資料保護方式。",
          "《退款說明》《違規與侵權檢舉》《帳號註銷》《資料匯出》提供具體的自助操作與客服受理路徑。",
          "《資料保留週期》與《第三方服務商》公開正式環境的儲存生命週期與基礎設施依賴。",
        ],
      },
    ],
  },
  {
    path: "/legal/terms",
    eyebrow: "服務條款",
    title: "服務條款",
    summary:
      "使用 PasteBox 免費版及付費方案（公開測試階段）須遵守的基礎服務規範。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "服務範圍",
        body: [
          "PasteBox 提供私密內容暫存、跨裝置檔案傳輸、受控外鏈分享、方案訂閱、資料匯出與帳號管理功能。你須對自行上傳與分享的內容承擔完整法律責任。",
          "付費方案權益於 Stripe 或 Epusdt 確認入帳後生效。若發生惡意濫用、扣款失敗、資安風險或違反平台規範之行為，PasteBox 有權暫停或收回相關存取權限。",
        ],
      },
      {
        heading: "使用者規範",
        body: [
          "嚴禁上傳或散播違法、惡意程式、侵權或危害他人之內容；不得嘗試繞過安全掃描、配額上限、身分驗證、計費校驗、API 限流或後台管理限制。",
        ],
        items: [
          "妥善保管帳號密碼與個人存取權杖。",
          "僅對擁有合法授權的內容產生公開分享連結。",
          "發現違規外鏈或帳單異常時，請透過站內檢舉或「聯絡支援」頁面及時回報。",
        ],
      },
      {
        heading: "服務調整說明",
        body: [
          "公開測試期間，為確保系統安全、穩定性與合規要求，PasteBox 可能適時調整方案配額、付款管道、保留策略或安全攔截規則。",
        ],
      },
    ],
  },
  {
    path: "/legal/privacy",
    eyebrow: "隱私權保護",
    title: "隱私權政策",
    summary:
      "說明 PasteBox 如何蒐集、儲存與使用帳號資料、傳輸中繼資料、帳單紀錄及維運稽核日誌。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "我們儲存的資料",
        body: [
          "PasteBox 僅儲存提供服務所必需的資料：帳號基本資料、登入狀態、內容與附件中繼資料、私有物件儲存鍵名、分享權限設定、配額用量、訂單及回呼紀錄、稽核日誌、檢舉工單及資料匯出/註銷進度。",
          "上傳的附件原始檔案保存於私有 S3 相容物件儲存；PostgreSQL 負責儲存中繼資料與生命週期狀態；Redis 僅用於快取與即時通知，不作為主要資料來源。",
        ],
      },
      {
        heading: "資料用途",
        body: [
          "上述資料僅用於維持檔案收發、執行配額與病毒掃描策略、處理方案計費、寄送驗證碼與資安通知信、回應客服與侵權檢舉、產生個人資料匯出檔，以及調查資安事件。",
        ],
      },
      {
        heading: "自助管理與聯絡管道",
        body: [
          "一般的資料匯出與帳號註銷可直接於「帳號設定」頁面自助完成；若需提出個人資料權利請求、資料處理協議（DPA）諮詢或帳單爭議，請前往「聯絡支援」頁面。",
        ],
      },
    ],
  },
  {
    path: "/legal/refund",
    eyebrow: "帳單與退款",
    title: "退款說明",
    summary: "針對 Stripe 與 Epusdt（USDT）訂單的退款規範及異常處理流程。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "可申請退款的情形",
        body: [
          "若遇到重複扣款、金流入帳異常、誤購且尚未使用付費額度，或因平台故障導致服務無法正常使用，皆可提出退款審查。客服將依據付款憑證、帳號使用紀錄及額度消耗情況綜合審核。",
        ],
      },
      {
        heading: "不同付款管道的處理方式",
        body: [
          "Stripe 訂單的退款與訂閱取消透過官方簽章回呼自動對帳同步；Epusdt 固定週期訂單則依據鏈上交易雜湊值、訂單有效視窗及後台人工核實紀錄進行核對處理。",
        ],
      },
      {
        heading: "如何提出申請",
        body: [
          "請開啟「聯絡支援」頁面，寄信並附上註冊信箱、訂單編號、付款方式、付款時間及問題簡述。請勿在信件中提供信用卡號、錢包私鑰、助記詞或帳號密碼。",
        ],
      },
    ],
  },
  {
    path: "/legal/abuse",
    eyebrow: "安全與合規",
    title: "違規與侵權檢舉（DMCA）",
    summary:
      "說明 PasteBox 對惡意檔案、釣魚連結、侵權內容及違規外鏈的受理與處置機制。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "受理範圍",
        body: [
          "你可以檢舉惡意軟體、釣魚詐騙、違法資訊、騷擾內容、著作權侵權（DMCA）、外洩的金鑰憑證、垃圾訊息或其他違反服務條款的分享連結。",
        ],
      },
      {
        heading: "平台處置措施",
        body: [
          "經查證或自動偵測命中後，PasteBox 可立即停用分享連結、凍結或攔截附件、留存稽核證據，並對嚴重違規帳號採取停權措施。命中高風險特徵的惡意檔案將於全站範圍內禁止下載、預覽、匯出及再次分享。",
        ],
      },
      {
        heading: "檢舉所需資訊",
        body: [
          "請透過站內「違規與侵權檢舉」表單或「聯絡支援」頁面中的投訴信箱送出，並註明分享連結或內容 ID、違規原因、相關證據及聯絡信箱；著作權投訴請一併提供權利證明與侵權內容位置。",
        ],
      },
    ],
  },
  {
    path: "/legal/cookies",
    eyebrow: "Cookie 說明",
    title: "Cookie 使用說明",
    summary: "PasteBox 僅使用維持登入安全與防範跨站攻擊所必需的 Cookie。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "必要型 Cookie",
        body: [
          "平台目前僅設定三類必要 Cookie：登入工作階段 Cookie、CSRF 防護驗證 Cookie，以及第三方 OAuth 登入狀態驗證 Cookie。停用這些項目將導致無法正常登入或送出表單。",
        ],
      },
      {
        heading: "非必要型 Cookie",
        body: [
          "PasteBox 目前未植入任何廣告追蹤或第三方行銷分析 Cookie。未來若導入非必要分析功能，將於啟用前提供明確的同意開關。",
        ],
      },
    ],
  },
  {
    path: "/status",
    eyebrow: "服務狀態",
    title: "服務運作狀態與公告",
    summary: "公開測試階段的架構就緒基準、排程維護視窗及異常公告入口。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "線上運作基準",
        body: [
          "PasteBox 正式環境圍繞持久化資料庫、私有物件儲存、信箱與第三方登入驗證、附件病毒掃描、計費對帳及監控告警建構，確保檔案收發與權限控制穩定可靠。",
        ],
      },
      {
        heading: "維護與事件公告",
        body: [
          "若遇排程停機維護、外部服務（如寄信、儲存或付款閘道）波動及事件檢討報告，皆會於本頁面集中公告。",
        ],
      },
    ],
  },
  {
    path: "/support",
    eyebrow: "幫助與支援",
    title: "聯絡支援",
    summary: "取得帳號協助、帳單核查、資料權利支援，或提交違規與緊急下架請求。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "受理管道說明",
        body: [
          "針對特定分享連結或附件的違規檢舉，可直接於站內檢舉表單送出；涉及帳號找回、帳單退款、隱私合規或資料匯出問題，請使用註冊信箱寄信至上方客服信箱。",
        ],
        items: [
          "帳單與退款：請提供訂單編號、付款管道、付款金額與約略付款時間。",
          "違規與侵權下架：請附上分享連結或目標 ID、違規證據及處理訴求。",
          "資料權利與合規諮詢：請註明帳號信箱、請求類型及驗證聯絡方式。",
        ],
      },
      {
        heading: "工單留痕與稽核",
        body: [
          "客服與管理員執行的入帳修正、內容下架、帳號凍結及註銷操作皆透過後台工單、訂單紀錄與稽核日誌全程留痕，確保處理過程透明可追溯。",
        ],
      },
    ],
  },
  {
    path: "/legal/account-deletion",
    eyebrow: "帳號與資料權利",
    title: "帳號註銷說明",
    summary: "了解如何在 PasteBox 自助申請、撤回或立即執行帳號永久註銷。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "站內自助註銷流程",
        body: [
          "登入帳號後進入「帳號設定 -> 資料匯出與帳號註銷」，點擊「申請註銷帳號」即可進入註銷冷靜期。在正式執行前，你可以隨時點擊「撤銷註銷申請」，或於符合條件時點擊「立即註銷帳號」永久清除帳號資料。",
        ],
      },
      {
        heading: "無法登入時的人工協助",
        body: [
          "若因信箱停用等原因無法登入帳號，請前往「聯絡支援」頁面寄送申請並提供歸屬證明，客服核實身分後將協助完成註銷。",
        ],
      },
    ],
  },
  {
    path: "/legal/data-export",
    eyebrow: "帳號與資料權利",
    title: "資料匯出說明",
    summary: "了解如何一鍵匯出你在 PasteBox 中的帳號資料、內容紀錄與訂單摘要。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "站內一鍵匯出",
        body: [
          "登入帳號後進入「帳號設定 -> 資料匯出與帳號註銷」，點擊「匯出個人資料」，瀏覽器將透過受驗證端點（`/api/v1/me/export`）直接下載目前帳號的 JSON 資料包。",
        ],
      },
      {
        heading: "人工合規匯出協助",
        body: [
          "若有特殊合規審查或補充資料權利訴求，請透過「聯絡支援」頁面寄信並註明註冊信箱與請求說明。",
        ],
      },
    ],
  },
  {
    path: "/legal/data-retention",
    eyebrow: "安全與合規",
    title: "資料保留週期說明",
    summary: "各類業務內容、備份快照與合規稽核紀錄的保留與清理規範。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "分類保留與自動清理",
        body: [
          "文字內容、上傳附件、分享連結、訂單紀錄、檢舉工單及稽核日誌皆嚴格依照到期時間、閱後即焚狀態、背景清理工作與財務合規要求分級管理。",
        ],
        items: [
          "到期或已銷毀內容：連結立即失效，底層檔案與紀錄由背景排程清理工作及物件儲存生命週期規則徹底移除。",
          "資料庫備援快照：正式環境保留最長 30 天滾動備份與增量還原日誌，僅供災難復原使用。",
          "帳單與資安稽核紀錄：於防範詐騙、處理付款爭議及符合法規要求的必要期限內予以保留。",
        ],
      },
    ],
  },
  {
    path: "/legal/subprocessors",
    eyebrow: "安全與合規",
    title: "第三方服務商說明",
    summary: "PasteBox 線上運作所介接的基礎設施與外部服務類別。",
    updated: "2026-05-26",
    sections: [
      {
        heading: "介接服務類別",
        body: [
          "目前線上架構依賴以下類別的受信任基礎設施：雲端主機運算節點、託管式 S3 相容私有物件儲存、企業級 SMTP 郵件寄送服務、Stripe 與 Epusdt 付款閘道、Google / GitHub OAuth 登入驗證，以及異地加密備份儲存。",
        ],
      },
      {
        heading: "變更公告機制",
        body: [
          "在導入新的資料處理服務商或調整儲存架構前，我們將同步更新本頁面、資料保留週期說明及維運手冊。",
        ],
      },
    ],
  },
];

export const publicLinks = [
  { href: "/legal/terms", labelKey: "terms" },
  { href: "/legal/privacy", labelKey: "privacy" },
  { href: "/legal/refund", labelKey: "refund" },
  { href: "/legal/abuse", labelKey: "abuseDmca" },
  { href: "/legal/cookies", labelKey: "cookies" },
  { href: "/status", labelKey: "status" },
  { href: "/support", labelKey: "support" },
  { href: "/legal/account-deletion", labelKey: "deletion" },
  { href: "/legal/data-export", labelKey: "export" },
  { href: "/legal/data-retention", labelKey: "retention" },
  { href: "/legal/subprocessors", labelKey: "subprocessors" },
];

export function publicPageForPath(
  pathname: string,
  locale: Locale = "en",
): PublicPage | null {
  const normalized = pathname.replace(/\/+$/, "") || "/";
  if (locale === "zh-TW") {
    return (
      publicPagesZhTW.find((page) => page.path === normalized) ??
      publicPagesZhCN.find((page) => page.path === normalized) ??
      publicPages.find((page) => page.path === normalized) ??
      null
    );
  }
  if (locale === "zh-CN") {
    return (
      publicPagesZhCN.find((page) => page.path === normalized) ??
      publicPages.find((page) => page.path === normalized) ??
      null
    );
  }
  return publicPages.find((page) => page.path === normalized) ?? null;
}
