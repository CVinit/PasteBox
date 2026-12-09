import type { ScenarioSlug } from "../features/shared/routing";
import type { Locale, SendMode } from "../types";

export type ScenarioStep = {
  title: string;
  body: string;
};

export type ScenarioFAQ = {
  question: string;
  answer: string;
};

export type ScenarioPageSpec = {
  slug: ScenarioSlug;
  basePath: string;
  initialMode: SendMode;
  initialBurnAfterReading: boolean;
  focusPickup: boolean;
  showCliBuilder: boolean;
  cardTag: string;
  cardTitle: string;
  cardSummary: string;
  documentTitle: string;
  eyebrow: string;
  h1: string;
  lead: string;
  stepsHeading: string;
  steps: ScenarioStep[];
  faqHeading: string;
  faqs: ScenarioFAQ[];
};

export type NotFoundCopy = {
  documentTitle: string;
  eyebrow: string;
  h1: string;
  body: string;
  backHome: string;
  exploreTools: string;
};

export type CliBuilderCopy = {
  heading: string;
  subtitle: string;
  modeFile: string;
  modeStdin: string;
  targetLabel: string;
  burnLabel: string;
  passwordLabel: string;
  claimsLabel: string;
  copyCommand: string;
  copiedCommand: string;
  tokenNote: string;
};

const scenarioSlugsOrdered: ScenarioSlug[] = [
  "home",
  "send-files",
  "pickup",
  "clipboard",
  "image-share",
  "burn-after-reading",
  "cli",
];

const scenarioCatalogByLocale: Record<
  Locale,
  Record<ScenarioSlug, ScenarioPageSpec>
> = {
  en: {
    home: {
      slug: "home",
      basePath: "/",
      initialMode: "file",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "All-in-One",
      cardTitle: "Transfer Workspace",
      cardSummary: "Send files, images, and text with pickup code & QR.",
      documentTitle:
        "PasteBox — Send Files & Text Online Across Devices with Pickup Code",
      eyebrow: "Cross-device file & text transfer",
      h1: "Send a file here, pick it up anywhere.",
      lead: "Drop files, paste screenshots, or share text snippets directly in your browser. Every transfer creates a revocable link, scannable QR code, and 6-digit pickup code with virus scanning.",
      stepsHeading: "How cross-device transfer works",
      steps: [
        {
          title: "1. Stage files, images, or text",
          body: "Drop multiple files, press Ctrl+V to paste a screenshot, or switch to Text mode for code and Markdown.",
        },
        {
          title: "2. Get link, QR & 6-digit code",
          body: "Set optional password, expiry, or burn-after-reading. Once uploaded, your share link, QR code, and 6-digit pickup code appear.",
        },
        {
          title: "3. Pick up on any device",
          body: "Scan the QR code or enter the 6-digit code on another phone or PC to preview and download individual files or a ZIP archive.",
        },
      ],
      faqHeading: "Frequently asked questions",
      faqs: [
        {
          question: "Do I need an account to transfer files on PasteBox?",
          answer:
            "No. Guest mode lets you upload files, paste images, or share text immediately and receive a share link, QR code, and 6-digit pickup code. Signing in unlocks transfer history and higher storage quotas.",
        },
        {
          question: "How does the 6-digit pickup code work?",
          answer:
            "Every published transfer generates a case-insensitive 6-character pickup code alongside its URL. Enter that code on any phone, tablet, or desktop at PasteBox to open the transfer without typing a long URL.",
        },
        {
          question: "Are uploaded files scanned for malware?",
          answer:
            "Yes. Uploaded attachments are scanned automatically, and public share downloads only unlock clean-scanned files so recipients see clear safety status before downloading.",
        },
      ],
    },
    "send-files": {
      slug: "send-files",
      basePath: "/send-files",
      initialMode: "file",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "Multi-File & ZIP",
      cardTitle: "Send Files Online",
      cardSummary:
        "Batch upload with per-file progress, malware scan, and streaming ZIP.",
      documentTitle:
        "Send Files Online Free — Fast Cross-Device File Transfer & ZIP | PasteBox",
      eyebrow: "Online multi-file transfer",
      h1: "Send files online with link, QR, and pickup code.",
      lead: "Stage one or multiple files in a single batch transfer. Recipients inspect clean scan badges and download individual files or a streaming ZIP archive on any device.",
      stepsHeading: "Send multiple files in three steps",
      steps: [
        {
          title: "1. Drop one or multiple files",
          body: "Queue documents, archives, or media files together with live per-file byte progress.",
        },
        {
          title: "2. Set expiry & access rules",
          body: "Choose retention duration, add an optional password, or cap recipient claim slots.",
        },
        {
          title: "3. Download individually or as ZIP",
          body: "Recipients verify clean scan badges and grab single files or a one-click streaming ZIP.",
        },
      ],
      faqHeading: "File transfer FAQ",
      faqs: [
        {
          question: "Can I send multiple files in one link?",
          answer:
            "Yes. Drop multiple files into the transfer queue and PasteBox groups them under one share link and 6-digit pickup code, with both individual downloads and a streaming ZIP archive.",
        },
        {
          question: "What happens if one file fails during upload?",
          answer:
            "PasteBox tracks per-file progress and lets you retry only the failed file. The share link is published only after every staged file finishes uploading cleanly.",
        },
        {
          question: "Can I revoke a file transfer after sending it?",
          answer:
            "Signed-in senders can revoke any active share link or pickup code in one click from the Workspace.",
        },
      ],
    },
    pickup: {
      slug: "pickup",
      basePath: "/pickup",
      initialMode: "file",
      initialBurnAfterReading: false,
      focusPickup: true,
      showCliBuilder: false,
      cardTag: "6-Digit Code",
      cardTitle: "Pick Up with Code",
      cardSummary:
        "Receive files or text on kiosks, meeting PCs, or phones using a 6-digit key.",
      documentTitle:
        "Pick Up File with 6-Digit Code — Instant File & Text Pickup | PasteBox",
      eyebrow: "6-digit pickup code receiver",
      h1: "Enter your 6-digit pickup code to receive files.",
      lead: "No chat login or long URL typing needed on public kiosks, meeting room PCs, or a second phone. Type the 6-character code below to unlock your transfer right away.",
      stepsHeading: "How pickup codes work",
      steps: [
        {
          title: "1. Send from your first device",
          body: "Upload files or text on PasteBox to generate a 6-character alphanumeric pickup code.",
        },
        {
          title: "2. Type the 6-digit code here",
          body: "Enter the code (case-insensitive) on any browser—no personal chat login needed.",
        },
        {
          title: "3. Unlock & claim securely",
          body: "Enter the sender's password if protected, then view or download your files immediately.",
        },
      ],
      faqHeading: "Pickup code FAQ",
      faqs: [
        {
          question: "Are PasteBox pickup codes case-sensitive?",
          answer:
            "No. You can type lowercase or uppercase letters—PasteBox normalizes the 6-character code automatically.",
        },
        {
          question: "How do I create a 6-digit pickup code for my own files?",
          answer:
            "Upload any file, image, or text on PasteBox using the workbench on this page. As soon as your upload finishes, PasteBox displays a fresh 6-digit pickup code alongside your share link and QR code.",
        },
        {
          question: "Why does a pickup code say expired or unavailable?",
          answer:
            "Pickup codes share the exact lifetime, claim quota, and revocation state of the transfer. Once the expiry passes or all burn-after-reading claims finish, the code is permanently retired.",
        },
      ],
    },
    clipboard: {
      slug: "clipboard",
      basePath: "/clipboard",
      initialMode: "text",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "Code & Markdown",
      cardTitle: "Online Clipboard",
      cardSummary:
        "Paste notes, logs, code snippets, and Markdown with syntax highlighting.",
      documentTitle:
        "Online Clipboard & Cloud Pastebin — Share Text, Code & Markdown | PasteBox",
      eyebrow: "Private online cloud clipboard",
      h1: "Online clipboard for text, code snippets, and Markdown.",
      lead: "Paste notes, terminal logs, JSON payloads, or Markdown docs on one device and copy them cleanly on another with syntax highlighting, raw copy, and .txt export.",
      stepsHeading: "Move text & code across devices",
      steps: [
        {
          title: "1. Paste text, code, or Markdown",
          body: "The workbench opens directly in Text mode—paste logs, configs, or formatted Markdown.",
        },
        {
          title: "2. Choose privacy & expiration",
          body: "Every snippet stays unlisted and noindex; add a password or burn-after-reading if sensitive.",
        },
        {
          title: "3. Copy with syntax highlighting",
          body: "Open via QR or 6-digit code to toggle highlighted code, rendered Markdown, or one-click raw copy.",
        },
      ],
      faqHeading: "Online clipboard FAQ",
      faqs: [
        {
          question: "Are pastes on PasteBox public like a community pastebin?",
          answer:
            "No. PasteBox has no public discovery feed—every snippet is private or accessible only to people holding your share link or 6-digit pickup code.",
        },
        {
          question:
            "Does the online clipboard support code highlighting and Markdown?",
          answer:
            "Yes. Recipient and workspace previews auto-detect source code and Markdown, offering syntax highlighting with line numbers, safe rendered Markdown, raw view, one-click copy, and .txt download.",
        },
        {
          question: "Can I auto-expire sensitive config or log snippets?",
          answer:
            "Yes. Every paste has a mandatory expiry window, and you can enable burn-after-reading or add a password so logs disappear right after review.",
        },
      ],
    },
    "image-share": {
      slug: "image-share",
      basePath: "/image-share",
      initialMode: "image",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "Ctrl+V Screenshot",
      cardTitle: "Paste & Share Images",
      cardSummary:
        "Press Ctrl+V to share uncompressed screenshots via instant link & QR.",
      documentTitle:
        "Paste Image & Screenshot Online — Instant Share Link & QR Code | PasteBox",
      eyebrow: "Clipboard screenshot & image transfer",
      h1: "Paste a screenshot, share an instant image link.",
      lead: "No need to save screenshots to Desktop first. Press Ctrl+V / Cmd+V anywhere on the page or drop uncompressed images to share full-resolution visuals across devices.",
      stepsHeading: "Share screenshots without temp files",
      steps: [
        {
          title: "1. Capture & press Ctrl+V / Cmd+V",
          body: "Take a screenshot to your clipboard and paste directly onto this page—or drop an image file.",
        },
        {
          title: "2. Preserve 100% original quality",
          body: "Images are stored byte-for-byte without chat-app recompression or resolution loss.",
        },
        {
          title: "3. Preview or download on phone/PC",
          body: "Scan the QR code to view in a zoomable lightbox or save the original image.",
        },
      ],
      faqHeading: "Image & screenshot sharing FAQ",
      faqs: [
        {
          question:
            "Can I paste a screenshot directly from my clipboard without saving a file?",
          answer:
            "Yes. Take a screenshot to your system clipboard and press Ctrl+V (Windows/Linux) or Cmd+V (macOS) right on this page to stage and send it immediately.",
        },
        {
          question:
            "Does PasteBox compress or strip quality from shared images?",
          answer:
            "No. PasteBox stores and delivers the exact original image bytes you uploaded, avoiding the heavy compression common in messaging apps.",
        },
        {
          question:
            "Can I share sensitive screenshots that self-destruct after viewing?",
          answer:
            "Yes. Toggle Burn After Reading or add a password before sending so sensitive screenshots vanish after the recipient claims them.",
        },
      ],
    },
    "burn-after-reading": {
      slug: "burn-after-reading",
      basePath: "/burn-after-reading",
      initialMode: "file",
      initialBurnAfterReading: true,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "Self-Destruct",
      cardTitle: "Burn After Reading",
      cardSummary:
        "One-time or N-claim self-destructing file & text transfers with password lock.",
      documentTitle:
        "Burn After Reading File & Text Share — Self-Destructing Links | PasteBox",
      eyebrow: "Self-destructing file & text delivery",
      h1: "Self-destructing links that vanish after pickup.",
      lead: "Share credentials, .env configs, contracts, or one-time files without leaving forgotten copies in email threads or chat history. Burn-after-reading is pre-enabled in the workbench.",
      stepsHeading: "How recipient-safe burn works",
      steps: [
        {
          title: "1. Set 1 or N claim slots",
          body: "Burn-after-reading is pre-selected. Keep 1 slot for a single recipient or set N slots for a small team.",
        },
        {
          title: "2. Safe against chat link previews",
          body: "Messaging bots unfurling the link never burn a slot—only an explicit recipient claim action counts.",
        },
        {
          title: "3. Automatic lockdown & wipe",
          body: "Once all claimed sessions complete (or expire), access closes immediately and storage objects are wiped.",
        },
      ],
      faqHeading: "Burn-after-reading FAQ",
      faqs: [
        {
          question:
            "Does a chat app link preview accidentally trigger Burn After Reading?",
          answer:
            "No. PasteBox separates page preview from an explicit recipient claim action—unfurling bots or opening the gate never consumes a claim slot prematurely.",
        },
        {
          question:
            "What if the recipient's download drops halfway on a burn-after-reading file?",
          answer:
            "Each claimed slot grants a bounded recipient claim session (up to 30 minutes within expiry) allowing multi-file downloads and retries until they click Complete or the session ends.",
        },
        {
          question:
            "Can I allow exactly 3 teammates to receive a burn-after-reading transfer?",
          answer:
            "Yes. Set the recipient claim quota to N (for example 3). Each teammate claims one slot, and once all slots complete their sessions, the source content and attachments are destroyed.",
        },
      ],
    },
    cli: {
      slug: "cli",
      basePath: "/cli",
      initialMode: "text",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: true,
      cardTag: "Terminal & API",
      cardTitle: "CLI & Developer API",
      cardSummary:
        "Upload server artifacts or pipe stdout logs with `pastebox send`.",
      documentTitle:
        "CLI File Upload & Terminal Pastebin — `pastebox send` & API | PasteBox",
      eyebrow: "Terminal CLI & scoped pbx_ API tokens",
      h1: "Send files and stdin pipes straight from your terminal.",
      lead: "Pipe command output or stream multi-file artifacts from Linux, macOS, or CI servers with `pastebox send` and least-privilege `pbx_` personal API tokens.",
      stepsHeading: "Three steps to send from any SSH session",
      steps: [
        {
          title: "1. Create a `send`-scoped API token",
          body: "In Workspace > Settings, generate a `pbx_...` token restricted to `send` scope so servers cannot read old history.",
        },
        {
          title: "2. Run `pastebox send` or pipe stdin",
          body: "Stream local build archives or pipe `docker logs app | pastebox send --burn` with zero temp files.",
        },
        {
          title: "3. Grab via URL or 6-digit code",
          body: "The CLI prints both the share URL and 6-digit pickup code right in your terminal.",
        },
      ],
      faqHeading: "CLI & API Token FAQ",
      faqs: [
        {
          question:
            "How do I upload a file or pipe stdout from the command line?",
          answer:
            "Create a `send`-scoped personal API token in Workspace > Settings, export PASTEBOX_API_URL=https://www.pastebox.org and PASTEBOX_API_TOKEN=pbx_..., then run `pastebox send ./build.tar.gz` or `kubectl logs pod | pastebox send --burn`.",
        },
        {
          question: "What scopes do PasteBox API tokens support?",
          answer:
            "Personal API tokens (`pbx_...`) support three least-privilege scopes: `send` (upload/publish only, ideal for CI and headless servers), `read` (read-only access), and `full` (content management without billing or account deletion).",
        },
        {
          question: "Does `pastebox send` return a 6-digit pickup code too?",
          answer:
            "Yes. Every CLI transfer uses the same `/api/v1/transfers` streaming pipeline and prints both the share URL and the 6-digit pickup code to stdout.",
        },
      ],
    },
  },
  "zh-CN": {
    home: {
      slug: "home",
      basePath: "/",
      initialMode: "file",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "全能工作台",
      cardTitle: "跨设备快传首页",
      cardSummary:
        "一站式发送文件、图片与文本，生成链接、二维码与 6 位取件码。",
      documentTitle:
        "PasteBox — 跨设备文件快传与在线剪贴板 | 6位取件码免安装传文件",
      eyebrow: "跨设备文件与文本快传",
      h1: "传文件、贴文本，换台设备直接取。",
      lead: "打开网页就能传：拖入文件或粘贴文本，自动生成分享链接、二维码与 6 位取件码，对方输入取件码或打开链接即可提取。登录后自动保存历史记录并享有更高额度。",
      stepsHeading: "三步完成跨设备传输",
      steps: [
        {
          title: "1. 放入文件、截图或文本",
          body: "拖入单个或多个文件，直接按 Ctrl+V 粘贴截图，或切换到文本模式粘贴代码与 Markdown。",
        },
        {
          title: "2. 生成链接、二维码与 6 位取件码",
          body: "可按需设置有效期、提取密码与阅后即焚，上传完成后立即获得三合一取件凭据。",
        },
        {
          title: "3. 任意设备扫码或输码提取",
          body: "在手机或另一台电脑扫码或输入 6 位取件码，即可预览内容、逐个下载或一键打包下载 ZIP。",
        },
      ],
      faqHeading: "常见问题",
      faqs: [
        {
          question: "使用 PasteBox 传文件需要注册登录吗？",
          answer:
            "不需要。游客模式可直接上传文件、粘贴截图或发送文本，立即获得 6 位取件码与分享链接；注册登录后可保存云端历史记录并解锁更大文件额度。",
        },
        {
          question: "6 位取件码怎么跨设备取文件？",
          answer:
            "发送完成后系统会自动生成不区分大小写的 6 位取件码。在另一台电脑或手机打开 PasteBox 首页输入取件码，即可直接查看或打包下载，免去跨设备输长链接的麻烦。",
        },
        {
          question: "文件过期或开启阅后即焚后还会保留吗？",
          answer:
            "不会。到期或全部领取名额完成会话后，分享立即禁止访问并由后台自动清理物理对象存储，保障隐私安全。",
        },
      ],
    },
    "send-files": {
      slug: "send-files",
      basePath: "/send-files",
      initialMode: "file",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "多文件 + ZIP",
      cardTitle: "在线传文件",
      cardSummary: "多文件批次上传、逐文件进度、病毒扫描与一键流式 ZIP 下载。",
      documentTitle:
        "在线传文件 — 免登录跨设备多文件快传与流式 ZIP 打包下载 | PasteBox",
      eyebrow: "免安装多文件在线快传",
      h1: "打开网页传文件，多文件一键打包带走。",
      lead: "把一个或多个文件拖进上传区，全部上传完成后自动生成同一条链接与 6 位取件码。对方无需登录，支持逐个下载或一键流式下载 ZIP 压缩包。",
      stepsHeading: "多文件快传流程",
      steps: [
        {
          title: "1. 拖入单个或多个文件",
          body: "支持批量选择文件入队，实时展示逐文件上传进度，单文件网络波动可独立重试。",
        },
        {
          title: "2. 设置时效与访问权限",
          body: "自由选择保留时长、提取密码或领取次数，所有文件自动完成安全病毒扫描。",
        },
        {
          title: "3. 单文件或 ZIP 一键提取",
          body: "接收方通过取件码、二维码或短链打开文件清单，支持单文件下载或流式 ZIP 打包下载。",
        },
      ],
      faqHeading: "在线传文件常见问题",
      faqs: [
        {
          question: "一次可以同时传多个文件吗？",
          answer:
            "可以。拖入多个文件会自动归为同一份传输，共用一个分享链接和 6 位取件码，接收方可逐个下载或一键下载 ZIP 压缩包。",
        },
        {
          question: "手机和电脑之间怎么最快传文件？",
          answer:
            "在发送端网页上传文件后，直接用手机扫描屏幕上的二维码，或在接收端输入 6 位取件码即可立即下载，无需登录微信或安装传输软件。",
        },
        {
          question: "发错文件后能撤回分享链接吗？",
          answer:
            "登录工作区发送的文件可随时在“外链管理”或“发送记录”中一键停用链接，停用后链接与取件码同时失效。",
        },
      ],
    },
    pickup: {
      slug: "pickup",
      basePath: "/pickup",
      initialMode: "file",
      initialBurnAfterReading: false,
      focusPickup: true,
      showCliBuilder: false,
      cardTag: "6 位取件码",
      cardTitle: "取件码取文件",
      cardSummary: "在会议室电脑、打印店或新手机免登录直接输 6 位取件码提取。",
      documentTitle:
        "取件码取文件 — 输入 6 位取件码跨设备提取文件与文本 | PasteBox",
      eyebrow: "6 位取件码极速接收通道",
      h1: "输入 6 位取件码，立即提取文件或文本。",
      lead: "遇到不方便登录个人账号的公共电脑、会议室大屏或跨系统设备？输入发送端生成的 6 位字母数字取件码，秒开对应文件清单与文本内容。",
      stepsHeading: "取件码跨设备提取步骤",
      steps: [
        {
          title: "1. 发送端上传获取 6 位码",
          body: "在任意设备通过 PasteBox 发送文件或文本，系统自动分配 6 位字母数字取件码。",
        },
        {
          title: "2. 接收端输入取件码",
          body: "在当前页面输入框填入 6 位取件码（不区分大小写），免登私人社交账号。",
        },
        {
          title: "3. 安全校验并提取内容",
          body: "如有密码则验证提取密码，随后即可在线复制文本、预览图片或打包下载文件。",
        },
      ],
      faqHeading: "取件码常见问题",
      faqs: [
        {
          question: "输入 6 位取件码需要区分大小写吗？",
          answer:
            "不需要，输入小写字母会自动转换为标准大写格式并精准匹配对应传输。",
        },
        {
          question: "怎么生成自己的 6 位取件码？",
          answer:
            "直接在当前页面的发送工作台上传文件、粘贴截图或输入文本，发布成功后系统会自动分配一个 6 位取件码、分享短链与二维码。",
        },
        {
          question: "在公共电脑上用取件码取完文件后怎么防止别人再打开？",
          answer:
            "发送时开启“阅后即焚”（默认 1 个领取名额），在公共电脑下载完成后点击“完成领取”，该取件码与源内容就会立即销毁。",
        },
      ],
    },
    clipboard: {
      slug: "clipboard",
      basePath: "/clipboard",
      initialMode: "text",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "代码 & Markdown",
      cardTitle: "在线剪贴板",
      cardSummary: "跨设备复制粘贴文本、报错日志、代码片段与 Markdown 预览。",
      documentTitle:
        "在线剪贴板 — 跨设备复制粘贴文本、代码片段与 Markdown 分享 | PasteBox",
      eyebrow: "私密跨设备在线云剪贴板",
      h1: "干净私密的跨设备在线剪贴板。",
      lead: "在一台设备粘贴文本、配置命令、报错日志或 Markdown 笔记，通过 6 位取件码或扫码在另一台设备一键复制，默认私密无公开广场泄露风险。",
      stepsHeading: "在线剪贴板使用流程",
      steps: [
        {
          title: "1. 直接粘贴文本或代码",
          body: "工作台已默认切至“文本”模式，粘贴长文本、JSON、终端命令或 Markdown 笔记。",
        },
        {
          title: "2. 设定有效期或加密",
          body: "所有分享默认禁止搜索引擎收录（noindex），敏感配置可加设提取密码与阅后即焚。",
        },
        {
          title: "3. 高亮预览与一键复制",
          body: "接收端自动识别代码行号高亮与 Markdown 排版，支持一键复制原文或下载 .txt。",
        },
      ],
      faqHeading: "在线剪贴板常见问题",
      faqs: [
        {
          question: "粘贴在 PasteBox 上的文本会被路人搜到吗？",
          answer:
            "不会。PasteBox 不设任何公开内容广场，且对所有分享页强制禁止搜索引擎收录（noindex），只有持有链接或 6 位取件码的人才能查看。",
        },
        {
          question: "支持代码语法高亮和 Markdown 预览吗？",
          answer:
            "支持。系统会自动识别常见编程语言与 Markdown 格式，提供代码高亮带行号、Markdown 排版预览、纯文本切换及导出 .txt 文件。",
        },
        {
          question: "怎么把电脑上的一段长命令或链接最快发到手机？",
          answer:
            "粘贴文本点击发送后，直接拿手机扫屏幕上的二维码即可打开并一键复制全文。",
        },
      ],
    },
    "image-share": {
      slug: "image-share",
      basePath: "/image-share",
      initialMode: "image",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "Ctrl+V 直粘",
      cardTitle: "粘贴截图分享",
      cardSummary: "系统截屏后直接 Ctrl+V 粘贴，原图无损生成分享链接与二维码。",
      documentTitle:
        "在线粘贴图片与截图分享 — Ctrl+V 秒变外链、二维码与取件码 | PasteBox",
      eyebrow: "剪贴板截图与原图无损快传",
      h1: "截图直接 Ctrl+V 粘贴，原图跨设备秒传。",
      lead: "省去“截图 → 另存为桌面 → 打开软件找文件”的繁琐步骤：在页面直接按下 Ctrl+V / Cmd+V 或拖入图片，保留 100% 原始画质生成分享链接与取件码。",
      stepsHeading: "免存本地直接传截图",
      steps: [
        {
          title: "1. 截屏后按 Ctrl+V / Cmd+V",
          body: "使用系统截屏快捷键后直接在本页粘贴，或点击上传框选择高清原图。",
        },
        {
          title: "2. 100% 原始分辨率直传",
          body: "不对图片做二次有损压缩，设计稿、UI 走查图、长截图与票据细节清晰锐利。",
        },
        {
          title: "3. 灯箱预览或扫码存手机",
          body: "手机扫码即可在线放大查看或保存原图到相册，到期后自动清理不留痕迹。",
        },
      ],
      faqHeading: "图片与截图分享常见问题",
      faqs: [
        {
          question: "截图后不用保存成文件就能直接上传吗？",
          answer:
            "是的。使用系统快捷键截屏到剪贴板后，在本页直接按 Ctrl+V（Mac 按 Cmd+V）即可自动识别并入队上传。",
        },
        {
          question: "通过 PasteBox 传图片会被压缩画质吗？",
          answer:
            "不会。PasteBox 按原始字节存储与传输图片，接收方下载到的就是 100% 原分辨率无损文件。",
        },
        {
          question: "多张图片可以一起发吗？",
          answer:
            "可以。连续粘贴或拖入多张图片会归入同一批次，接收页既能逐张预览下载，也能一键打包下载 ZIP。",
        },
      ],
    },
    "burn-after-reading": {
      slug: "burn-after-reading",
      basePath: "/burn-after-reading",
      initialMode: "file",
      initialBurnAfterReading: true,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "领完即毁",
      cardTitle: "阅后即焚分享",
      cardSummary: "支持 1 或 N 个领取名额与密码锁，防预览误焚，领完彻底销毁。",
      documentTitle: "阅后即焚传文件与文本 — 一次性自毁加密分享链接 | PasteBox",
      eyebrow: "一次性自毁加密传输",
      h1: "阅后即焚：领完即毁的一次性加密分享。",
      lead: "发送临时密钥、配置文件、私密文档或一次性安装包时，不再担心聊天记录里留下永久有效的外链。本页工作台已默认开启阅后即焚模式。",
      stepsHeading: "防误焚的阅后即焚机制",
      steps: [
        {
          title: "1. 默认开启并设定名额",
          body: "工作台已预开阅后即焚，默认 1 人领取即毁，也可设为 N 个名额供小组定量领取。",
        },
        {
          title: "2. 聊天软件预览不误扣名额",
          body: "打开链接外壳或聊天卡片抓取不消耗名额，接收方主动点击领取/查看才正式计次。",
        },
        {
          title: "3. 完成会话立即封锁清理",
          body: "提供最长 30 分钟下载重试保护，点击完成领取或名额耗尽后立即封锁并物理清理文件。",
        },
      ],
      faqHeading: "阅后即焚常见问题",
      faqs: [
        {
          question:
            "把阅后即焚链接发到微信/Telegram 会因为链接预览被提前销毁吗？",
          answer:
            "不会。PasteBox 采用显式领取机制，爬虫或打开页面外壳不会消耗名额，必须由接收人主动点击“查看内容”或“领取文件”才会占用名额。",
        },
        {
          question: "阅后即焚传大文件时如果下载中断怎么办？",
          answer:
            "不用担心。同一领取会话在有效期内最长保留 30 分钟，期间可多次重试下载或打包 ZIP；接收方点击“完成领取”或会话结束后才会彻底销毁。",
        },
        {
          question: "可以设置让 3 位同事各领一次后自动销毁吗？",
          answer:
            "可以。将可领取次数设为 3，三位同事各自领取并完成下载后，源内容与附件就会自动进入销毁清理流程。",
        },
      ],
    },
    cli: {
      slug: "cli",
      basePath: "/cli",
      initialMode: "text",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: true,
      cardTag: "终端 & API",
      cardTitle: "命令行 CLI 传文件",
      cardSummary:
        "通过 `pastebox send` 与 `pbx_` Token 在 SSH 服务器一键传文件与日志。",
      documentTitle:
        "命令行传文件与终端日志分享 — `pastebox send` CLI 与 API | PasteBox",
      eyebrow: "开发者命令行与 pbx_ API Token",
      h1: "在终端一行命令传文件、推管道日志。",
      lead: "无需在远端服务器配置 SCP/SFTP 或中转跳板机：使用 `pastebox send` 子命令与仅限发送权限的 `pbx_` 个人 API Token，把日志或压缩包直接推成链接与 6 位取件码。",
      stepsHeading: "三步打通服务器终端快传",
      steps: [
        {
          title: "1. 创建最小权限 `send` Token",
          body: "登录工作区“设置”生成 `pbx_...` Token，勾选 `send` 作用域，仅允许发送不暴露历史内容。",
        },
        {
          title: "2. 执行 `pastebox send` 或管道输入",
          body: "直接上传本地构建包，或执行 `docker logs app | pastebox send --burn` 免落地推日志。",
        },
        {
          title: "3. 终端直出链接与 6 位取件码",
          body: "命令完成后立即输出分享链接与 6 位取件码，回到本地浏览器输码即可提取。",
        },
      ],
      faqHeading: "CLI 与 API 常见问题",
      faqs: [
        {
          question: "怎么在远程 Linux 服务器上用命令行把文件传回本地电脑？",
          answer:
            "在工作区“设置”创建 `send` 作用域的 `pbx_` Token，在服务器配置 PASTEBOX_API_URL=https://www.pastebox.org 与 PASTEBOX_API_TOKEN，执行 `pastebox send ./dump.sql.gz` 即可输出 6 位取件码，回本地网页输入取件码即可下载。",
        },
        {
          question: "在服务器配置 API Token 安全吗？会泄露账号里的旧文件吗？",
          answer:
            "非常安全。选择 `send` 最小权限作用域的 Token 仅允许发起新传输，无法读取您账号已有的历史文件，也无法修改账单或账号设置，且随时可在网页一键吊销。",
        },
        {
          question: "可以直接把终端报错日志通过管道发送并设为阅后即焚吗？",
          answer:
            "可以，例如执行 `journalctl -u nginx -n 200 | pastebox send --title nginx-log --burn`，无需生成临时文件即可一键生成阅后即焚分享。",
        },
      ],
    },
  },
  "zh-TW": {
    home: {
      slug: "home",
      basePath: "/",
      initialMode: "file",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "全能工作台",
      cardTitle: "跨裝置快傳首頁",
      cardSummary:
        "一站式傳送檔案、圖片與文字，產生分享連結、QR Code 與 6 位數取件碼。",
      documentTitle:
        "PasteBox — 跨裝置檔案快傳與線上剪貼簿 | 6位取件碼免安裝傳檔案",
      eyebrow: "跨裝置檔案與文字快傳",
      h1: "傳檔案、貼文字，換台裝置直接取。",
      lead: "打開網頁就能傳：拖入檔案或貼上文字，自動產生分享連結與 6 位數取件碼，對方輸入取件碼或開啟連結即可提取。登入後自動保留歷史紀錄並享有更高額度。",
      stepsHeading: "三步完成跨裝置傳輸",
      steps: [
        {
          title: "1. 放入檔案、截圖或文字",
          body: "拖入單個或多個檔案、按 Ctrl+V 直接貼上截圖，或切換至文字模式分享程式碼與 Markdown。",
        },
        {
          title: "2. 取得連結、QR Code 與取件碼",
          body: "可設定有效期限、提取密碼與閱後即焚，上傳完成後立即取得 6 位數取件碼與 QR Code。",
        },
        {
          title: "3. 跨裝置掃碼或輸碼領取",
          body: "在另一台手機或電腦輸入取件碼或掃碼，即可檢視內容、單檔下載或一鍵下載 ZIP。",
        },
      ],
      faqHeading: "常見問題",
      faqs: [
        {
          question: "在 PasteBox 傳送檔案需要註冊帳號嗎？",
          answer:
            "不需要。訪客模式可直接在首頁傳送檔案、圖片或文字並取得 6 位數取件碼；登入帳號後可保留歷史紀錄並享有更高容量額度。",
        },
        {
          question: "如何使用 6 位數取件碼在不同裝置領取檔案？",
          answer:
            "上傳完成後會顯示一組不分大小寫的 6 位數取件碼，在另一台手機或電腦打開 PasteBox 輸入該取件碼即可直接提取檔案。",
        },
        {
          question: "上傳的檔案安全嗎？",
          answer:
            "所有附件在公開下載前皆會經過自動安全掃描，並支援提取密碼、到期自動清理與一鍵停用連結。",
        },
      ],
    },
    "send-files": {
      slug: "send-files",
      basePath: "/send-files",
      initialMode: "file",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "多檔 + ZIP",
      cardTitle: "線上傳檔案",
      cardSummary:
        "多檔案批次佇列、逐檔進度、病毒掃描與流式 ZIP 一鍵打包下載。",
      documentTitle:
        "線上傳檔案 — 免登入跨裝置多檔快傳與 ZIP 一鍵打包下載 | PasteBox",
      eyebrow: "免安裝多檔案線上快傳",
      h1: "開啟網頁傳檔案，多檔一鍵打包下載。",
      lead: "拖入單個或多個檔案歸為同一份傳輸，全部上傳完成後自動產生分享連結、QR Code 與 6 位數取件碼，接收端支援逐檔或 ZIP 打包下載。",
      stepsHeading: "多檔案快傳步驟",
      steps: [
        {
          title: "1. 拖入單個或多個檔案",
          body: "批次選取檔案加入佇列，即時顯示逐檔進度並支援失敗項目單獨重試。",
        },
        {
          title: "2. 設定效期與保護密碼",
          body: "自訂保留時間、提取密碼或領取次數，所有附件自動執行惡意軟體掃描。",
        },
        {
          title: "3. 單檔或 ZIP 打包提取",
          body: "接收方透過取件碼或連結檢視清單，可逐一下載或一鍵打包成 ZIP 壓縮檔。",
        },
      ],
      faqHeading: "線上傳檔案常見問題",
      faqs: [
        {
          question: "可以一次傳送多個檔案給對方嗎？",
          answer:
            "可以。選取或拖入多個檔案後會合併為同一筆傳輸，共用一組連結與 6 位數取件碼，並支援一鍵下載 ZIP 壓縮檔。",
        },
        {
          question: "手機與電腦互傳檔案最推薦哪種方式？",
          answer:
            "電腦傳手機可直接掃描上傳成功頁的 QR Code；手機傳電腦可在電腦端輸入 6 位數取件碼直接領取。",
        },
        {
          question: "發送後可以提前關閉下載連結嗎？",
          answer:
            "登入帳號發送的傳輸可隨時在工作區一鍵停用分享連結，連結與取件碼會立即同步失效。",
        },
      ],
    },
    pickup: {
      slug: "pickup",
      basePath: "/pickup",
      initialMode: "file",
      initialBurnAfterReading: false,
      focusPickup: true,
      showCliBuilder: false,
      cardTag: "6 位取件碼",
      cardTitle: "取件碼取檔案",
      cardSummary:
        "在會議室電腦、影印店或備用手機免登入直接輸入 6 位數取件碼領取。",
      documentTitle:
        "取件碼取檔案 — 輸入 6 位數取件碼跨裝置提取檔案與文字 | PasteBox",
      eyebrow: "6 位數取件碼快速提取",
      h1: "輸入 6 位數取件碼，立即提取檔案或文字。",
      lead: "在不適合登入個人通訊軟體的公用電腦或跨平台裝置上，只要輸入發送端產生的 6 位數取件碼，即可直接開啟並下載檔案。",
      stepsHeading: "取件碼提取流程",
      steps: [
        {
          title: "1. 發送端取得 6 位數取件碼",
          body: "於任一裝置上傳檔案或文字，完成後自動顯示 6 位英數取件碼。",
        },
        {
          title: "2. 接收端輸入取件碼",
          body: "於下方取件框輸入 6 位數取件碼（不分大小寫），免登入私人帳號。",
        },
        {
          title: "3. 安全驗證並下載",
          body: "若設有提取密碼則輸入驗證，即可立即檢視文字或下載檔案。",
        },
      ],
      faqHeading: "取件碼常見問題",
      faqs: [
        {
          question: "輸入 6 位數取件碼時要區分大小寫嗎？",
          answer: "不用，系統會自動將小寫英文字母轉為大寫進行比對。",
        },
        {
          question: "如何取得一組新的 6 位數取件碼？",
          answer:
            "在下方傳送工作台放入檔案或貼上文字並發送，完成後畫面即會顯示專屬的 6 位數取件碼與 QR Code。",
        },
        {
          question: "在公用電腦領取後如何確保檔案不被下一個人看到？",
          answer:
            "發送時開啟「閱後即焚」（1 次領取名額），下載完畢點擊完成領取後，取件碼與檔案即會自動銷毀。",
        },
      ],
    },
    clipboard: {
      slug: "clipboard",
      basePath: "/clipboard",
      initialMode: "text",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "程式碼 & Markdown",
      cardTitle: "線上剪貼簿",
      cardSummary:
        "跨裝置貼上文字、程式碼片段、除錯 Log 與 Markdown 語法預覽。",
      documentTitle:
        "線上剪貼簿 — 跨裝置複製貼上文字、程式碼片段與 Markdown 分享 | PasteBox",
      eyebrow: "私密跨裝置雲端剪貼簿",
      h1: "乾淨私密的跨裝置線上剪貼簿。",
      lead: "在電腦貼上文字、指令、程式碼或 Markdown 內容，透過 QR Code 或 6 位數取件碼在手機端一鍵複製，預設私密不公開。",
      stepsHeading: "線上剪貼簿使用步驟",
      steps: [
        {
          title: "1. 貼上文字、程式碼或 Markdown",
          body: "工作台已預設開啟文字模式，可直接貼上長文字、指令或 Markdown 筆記。",
        },
        {
          title: "2. 設定到期時間與密碼",
          body: "所有分享皆禁止搜尋引擎收錄（noindex），敏感片段可加設提取密碼或閱後即焚。",
        },
        {
          title: "3. 語法突顯與一鍵複製",
          body: "接收端自動提供程式碼行號高亮與 Markdown 預覽，並支援一鍵複製或下載 .txt。",
        },
      ],
      faqHeading: "線上剪貼簿常見問題",
      faqs: [
        {
          question: "貼在線上剪貼簿的文字會被搜尋引擎收錄嗎？",
          answer:
            "不會。所有分享連結皆設定 noindex 防抓取標頭且無公開列表，只有擁有連結或取件碼的人能開啟。",
        },
        {
          question: "是否支援程式碼高亮與 Markdown 排版？",
          answer:
            "支援。預覽區會自動偵測程式碼與 Markdown，可自由切換語法突顯、渲染預覽或原始純文字。",
        },
        {
          question: "如何快速把電腦上的文字傳到手機剪貼簿？",
          answer:
            "貼上文字送出後會立即產生 QR Code，手機相機一掃即可開啟網頁並一鍵複製。",
        },
      ],
    },
    "image-share": {
      slug: "image-share",
      basePath: "/image-share",
      initialMode: "image",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "Ctrl+V 貼截圖",
      cardTitle: "貼上截圖分享",
      cardSummary:
        "截圖後免存檔直接按 Ctrl+V 貼上，保留 100% 原圖畫質產生連結。",
      documentTitle:
        "線上貼上圖片與截圖分享 — Ctrl+V 產生原圖連結與取件碼 | PasteBox",
      eyebrow: "剪貼簿截圖與原圖無損快傳",
      h1: "截圖直接貼上，原圖畫質跨裝置秒傳。",
      lead: "不必先把截圖存到桌面再找檔案：在頁面直接按 Ctrl+V / Cmd+V 或拖入圖片，完整保留原圖解析度並產生分享連結與 6 位數取件碼。",
      stepsHeading: "免存檔直接傳送截圖",
      steps: [
        {
          title: "1. 截圖後直接按 Ctrl+V / Cmd+V",
          body: "系統截圖後直接在本頁貼上，或拖入高解析度圖片檔。",
        },
        {
          title: "2. 100% 原始畫質不壓縮",
          body: "原位元組直傳，不經過通訊軟體縮圖，設計稿與細節文字依然清晰。",
        },
        {
          title: "3. 燈箱放大預覽或掃碼下載",
          body: "手機掃描 QR Code 即可放大檢視或儲存原圖，到期自動清除。",
        },
      ],
      faqHeading: "圖片與截圖分享常見問題",
      faqs: [
        {
          question: "截圖後可以直接貼上不用先存檔嗎？",
          answer:
            "可以。將畫面截圖至系統剪貼簿後，直接在本頁按 Ctrl+V（macOS 按 Cmd+V）即可自動帶入並傳送。",
        },
        {
          question: "傳送照片或設計圖會被壓縮嗎？",
          answer:
            "不會，PasteBox 原檔直傳，接收方下載到的檔案與您上傳的原始位元組完全一致。",
        },
        {
          question: "可以一次傳送多張圖片嗎？",
          answer:
            "可以，多張圖片可合併在同一筆傳輸中，並支援一鍵打包成 ZIP 下載。",
        },
      ],
    },
    "burn-after-reading": {
      slug: "burn-after-reading",
      basePath: "/burn-after-reading",
      initialMode: "file",
      initialBurnAfterReading: true,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "領完即毀",
      cardTitle: "閱後即焚分享",
      cardSummary:
        "支援 1 或 N 個領取名額與密碼保護，防預覽誤觸，領取後自動銷毀。",
      documentTitle: "閱後即焚傳檔案與文字 — 一次性自毀加密分享連結 | PasteBox",
      eyebrow: "一次性自毀安全傳輸",
      h1: "閱後即焚：領取完畢即刻自毀的安全分享。",
      lead: "傳送臨時密碼、環境設定檔或私密文件時，避免在對話紀錄留下永久有效連結。本頁工作台已預設開啟閱後即焚保護。",
      stepsHeading: "防誤觸的閱後即焚機制",
      steps: [
        {
          title: "1. 預設開啟並指定名額",
          body: "已預設啟用閱後即焚，可設 1 人獨享或 N 個領取名額供團隊定量提取。",
        },
        {
          title: "2. 通訊軟體預覽不扣名額",
          body: "聊天軟體產生連結卡片或僅打開網頁不會消耗名額，需點擊主動領取才計次。",
        },
        {
          title: "3. 完成領取後封鎖與清理",
          body: "享有最長 30 分鐘下載重試保護，完成領取後立即關閉存取並於背景清除檔案。",
        },
      ],
      faqHeading: "閱後即焚常見問題",
      faqs: [
        {
          question: "把閱後即焚連結貼到通訊軟體會被預覽機器人誤觸銷毀嗎？",
          answer:
            "不會。僅載入網頁或預覽卡片不會消耗名額，必須點擊主動領取動作才會佔用名額。",
        },
        {
          question: "下載閱後即焚檔案時網路中斷怎麼辦？",
          answer:
            "同一筆領取會話在 30 分鐘內（且未超過原到期時間）皆可重試下載；點擊完成領取或會話結束後才會正式銷毀。",
        },
        {
          question: "可以指定讓多位成員各領一次後自動銷毀嗎？",
          answer:
            "可以，可自由設定 N 個領取名額，待所有名額皆領取並結束會話後即自動銷毀源內容。",
        },
      ],
    },
    cli: {
      slug: "cli",
      basePath: "/cli",
      initialMode: "text",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: true,
      cardTag: "終端機 & API",
      cardTitle: "命令列 CLI 傳檔",
      cardSummary:
        "使用 `pastebox send` 與 `pbx_` Token 從 SSH 伺服器直接上傳檔案與 Log。",
      documentTitle:
        "命令列傳檔案與終端機 Log 分享 — `pastebox send` CLI 與 API | PasteBox",
      eyebrow: "終端機 CLI 與 pbx_ API Token",
      h1: "在終端機一行指令傳送檔案與管線 Log。",
      lead: "遠端伺服器免開 SFTP 或搬運跳板機：使用 `pastebox send` 與 `send` 最小權限 `pbx_` API Token，直接將建置產物或標準輸入轉為分享連結與 6 位數取件碼。",
      stepsHeading: "三步完成終端機快傳",
      steps: [
        {
          title: "1. 建立 `send` 最小權限 Token",
          body: "於工作區「設定」新增 `pbx_...` API Token，選擇 `send` 權限確保伺服器無法讀取舊紀錄。",
        },
        {
          title: "2. 執行 `pastebox send` 或管線輸入",
          body: "直接上傳打包檔，或用 `kubectl logs pod | pastebox send --burn` 傳送即時輸出。",
        },
        {
          title: "3. 取得連結與 6 位數取件碼",
          body: "指令完成後直接輸出分享網址與 6 位數取件碼，回到本地瀏覽器即可提取。",
        },
      ],
      faqHeading: "CLI 與 API 常見問題",
      faqs: [
        {
          question: "如何從遠端 Linux 主機快速把檔案傳回自己的電腦？",
          answer:
            "於工作區「設定」建立 `send` 權限的 API Token，在主機執行 `pastebox send ./backup.tar.gz`，再於本地瀏覽器輸入印出的 6 位數取件碼即可下載。",
        },
        {
          question: "`send` 權限的 Token 放在伺服器上會洩露帳號歷史內容嗎？",
          answer:
            "不會。`send` 作用域僅允許發送新內容，無法讀取歷史紀錄、修改帳號或操作帳單，且可隨時一鍵撤銷。",
        },
        {
          question: "可以直接透過管線（Pipe）傳送指令輸出嗎？",
          answer:
            "可以，直接將指令 `| pastebox send --burn` 即可把標準輸出建立為閱後即焚文字分享。",
        },
      ],
    },
  },
  es: {
    home: {
      slug: "home",
      basePath: "/",
      initialMode: "file",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "Todo en Uno",
      cardTitle: "Inicio PasteBox",
      cardSummary:
        "Envía archivos, imágenes y texto con enlace, QR y código de 6 dígitos.",
      documentTitle:
        "PasteBox — Transferencia de Archivos y Portapapeles Online entre Dispositivos",
      eyebrow: "Transferencia de archivos y texto entre dispositivos",
      h1: "Envía un archivo y recógelo en otro dispositivo.",
      lead: "Arrastra archivos, pega imágenes o comparte fragmentos de código desde el navegador. Obtén al instante un enlace revocable, código QR y código de recogida de 6 dígitos con escaneo antivirus.",
      stepsHeading: "Cómo funciona en tres pasos",
      steps: [
        {
          title: "1. Sube archivos, imágenes o texto",
          body: "Arrastra varios archivos, pulsa Ctrl+V para pegar una captura o cambia al modo Texto.",
        },
        {
          title: "2. Obtén enlace, QR y código de 6 dígitos",
          body: "Configura contraseña, caducidad o autodestrucción opcionales y recibe tus credenciales al instante.",
        },
        {
          title: "3. Recoge en cualquier dispositivo",
          body: "Escanea el QR o escribe el código de 6 dígitos en otro móvil o PC para descargar archivos o un ZIP.",
        },
      ],
      faqHeading: "Preguntas frecuentes",
      faqs: [
        {
          question:
            "¿Necesito crear una cuenta para enviar archivos en PasteBox?",
          answer:
            "No. El modo invitado permite subir archivos, imágenes o texto al instante con enlace y código de 6 dígitos. Registrarse añade historial guardado y límites más amplios.",
        },
        {
          question: "¿Cómo funciona el código de recogida de 6 dígitos?",
          answer:
            "Cada envío genera un código de 6 caracteres sin distinción entre mayúsculas y minúsculas. Introdúcelo en PasteBox desde otro móvil u ordenador para recibir los archivos al instante.",
        },
        {
          question: "¿Se analizan los archivos contra virus?",
          answer:
            "Sí. Todos los archivos adjuntos pasan por un escaneo automático de seguridad antes de habilitar su descarga pública.",
        },
      ],
    },
    "send-files": {
      slug: "send-files",
      basePath: "/send-files",
      initialMode: "file",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "Multifichero & ZIP",
      cardTitle: "Enviar Archivos",
      cardSummary:
        "Subida por lotes con progreso por archivo, antivirus y descarga ZIP.",
      documentTitle:
        "Enviar Archivos Online Gratis — Transferencia Rápida y Descarga ZIP | PasteBox",
      eyebrow: "Transferencia multifichero online",
      h1: "Envía archivos online con enlace, QR y descarga ZIP.",
      lead: "Agrupa uno o varios archivos en una sola entrega controlada. El destinatario verifica el estado del escaneo antivirus y descarga cada archivo o todo el lote en ZIP.",
      stepsHeading: "Envía varios archivos fácilmente",
      steps: [
        {
          title: "1. Arrastra uno o varios archivos",
          body: "Sigue el progreso individual de subida con reintento aislado si falla un elemento.",
        },
        {
          title: "2. Ajusta caducidad y contraseña",
          body: "Define el tiempo de retención, contraseña opcional o cupo de destinatarios.",
        },
        {
          title: "3. Descarga suelta o en ZIP",
          body: "El receptor descarga archivos individuales o todo el paquete en un ZIP continuo.",
        },
      ],
      faqHeading: "Preguntas sobre envío de archivos",
      faqs: [
        {
          question: "¿Puedo enviar varios archivos en un mismo enlace?",
          answer:
            "Sí. Arrastra varios archivos y PasteBox creará un único enlace y código de 6 dígitos con descarga individual o comprimida en ZIP.",
        },
        {
          question: "¿Cómo pasar archivos del móvil al PC rápidamente?",
          answer:
            "Sube el archivo desde el móvil y escribe el código de 6 dígitos en el navegador del PC, o escanea el código QR si envías del PC al móvil.",
        },
        {
          question: "¿Puedo desactivar un enlace después de enviarlo?",
          answer:
            "Sí, desde tu espacio de trabajo puedes revocar cualquier enlace activo con un solo clic.",
        },
      ],
    },
    pickup: {
      slug: "pickup",
      basePath: "/pickup",
      initialMode: "file",
      initialBurnAfterReading: false,
      focusPickup: true,
      showCliBuilder: false,
      cardTag: "Clave 6 Dígitos",
      cardTitle: "Recoger con Código",
      cardSummary:
        "Recibe archivos o texto en ordenadores públicos o móviles con 6 caracteres.",
      documentTitle:
        "Recibir Archivos con Código de 6 Dígitos — Recogida Instantánea | PasteBox",
      eyebrow: "Recogida rápida por código de 6 dígitos",
      h1: "Introduce el código de 6 dígitos para recoger tu envío.",
      lead: "Ideal para ordenadores públicos, salas de reuniones o cambio rápido de móvil a PC. Escribe la clave de 6 caracteres sin copiar enlaces largos.",
      stepsHeading: "Cómo usar el código de recogida",
      steps: [
        {
          title: "1. Envía desde el primer dispositivo",
          body: "Sube tus archivos o texto en PasteBox para obtener una clave alfanumérica de 6 caracteres.",
        },
        {
          title: "2. Escribe aquí el código",
          body: "Introduce los 6 caracteres (sin importar mayúsculas) sin iniciar sesión en chats personales.",
        },
        {
          title: "3. Desbloquea y descarga",
          body: "Valida la contraseña si el remitente la configuró y descarga tus archivos al momento.",
        },
      ],
      faqHeading: "Preguntas sobre códigos de recogida",
      faqs: [
        {
          question:
            "¿El código de 6 dígitos distingue mayúsculas y minúsculas?",
          answer:
            "No, puedes escribirlo en minúsculas o mayúsculas indistintamente.",
        },
        {
          question:
            "¿Cómo genero un código de 6 dígitos para enviar un archivo?",
          answer:
            "Sube tu archivo o texto en el panel de esta página; al terminar la subida verás el código de 6 dígitos junto al enlace y el QR.",
        },
        {
          question: "¿Qué pasa cuando caduca el código?",
          answer:
            "El código comparte la misma caducidad y límite de entregas que el enlace; una vez vencido o consumido, deja de funcionar.",
        },
      ],
    },
    clipboard: {
      slug: "clipboard",
      basePath: "/clipboard",
      initialMode: "text",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "Código & Markdown",
      cardTitle: "Portapapeles Online",
      cardSummary:
        "Comparte notas, fragmentos de código, logs y Markdown entre dispositivos.",
      documentTitle:
        "Portapapeles Online en la Nube — Compartir Texto, Código y Markdown | PasteBox",
      eyebrow: "Portapapeles privado en la nube",
      h1: "Portapapeles online privado para texto, código y Markdown.",
      lead: "Pega notas, comandos, logs o documentos Markdown en un dispositivo y cópialos en otro en segundos mediante código QR o código de 6 dígitos.",
      stepsHeading: "Comparte texto y código en segundos",
      steps: [
        {
          title: "1. Pega texto, código o Markdown",
          body: "El panel se abre directamente en modo Texto listo para pegar comandos, JSON o notas.",
        },
        {
          title: "2. Privado y con caducidad",
          body: "Sin muro público y bloqueado ante indexación; añade contraseña o autodestrucción si es sensible.",
        },
        {
          title: "3. Resaltado de sintaxis y copia",
          body: "Alterna entre código con números de línea, vista Markdown o copia directa en un clic.",
        },
      ],
      faqHeading: "Preguntas sobre el portapapeles online",
      faqs: [
        {
          question: "¿Mis textos pegados son públicos?",
          answer:
            "No. PasteBox no tiene muro público y bloquea los enlaces compartidos frente a buscadores; solo quien tenga tu enlace o código puede abrirlo.",
        },
        {
          question: "¿Admite resaltado de código y Markdown?",
          answer:
            "Sí, detecta automáticamente bloques de código y Markdown con vista previa formateada, texto sin formato y descarga en .txt.",
        },
        {
          question: "¿Cómo pasar un texto largo del ordenador al móvil?",
          answer:
            "Pega el texto, pulsa enviar y escanea el código QR resultante con la cámara del móvil para copiarlo con un toque.",
        },
      ],
    },
    "image-share": {
      slug: "image-share",
      basePath: "/image-share",
      initialMode: "image",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "Ctrl+V Capturas",
      cardTitle: "Compartir Imágenes",
      cardSummary:
        "Pega capturas con Ctrl+V y compártelas sin perder calidad con enlace y QR.",
      documentTitle:
        "Pegar Imagen y Captura Online — Enlace Rápido y Código QR | PasteBox",
      eyebrow: "Capturas de pantalla e imágenes sin compresión",
      h1: "Pega una captura con Ctrl+V y compártela en calidad original.",
      lead: "Sin guardar archivos temporales en el escritorio: pega directamente desde el portapapeles o arrastra fotos para enviarlas sin compresión entre dispositivos.",
      stepsHeading: "Comparte capturas al instante",
      steps: [
        {
          title: "1. Haz la captura y pulsa Ctrl+V",
          body: "Pega directamente desde el portapapeles del sistema o selecciona una imagen.",
        },
        {
          title: "2. Calidad original 100% intacta",
          body: "Transferencia byte a byte sin la compresión habitual de las apps de mensajería.",
        },
        {
          title: "3. Amplía o descarga mediante QR",
          body: "Escanea el QR para abrir la imagen a pantalla completa o descargar el archivo original.",
        },
      ],
      faqHeading: "Preguntas sobre envío de imágenes",
      faqs: [
        {
          question: "¿Puedo pegar una captura de pantalla sin guardarla antes?",
          answer:
            "Sí. Haz la captura y pulsa Ctrl+V (o Cmd+V en Mac) directamente en esta página para subirla al instante.",
        },
        {
          question: "¿PasteBox reduce la calidad de las fotos?",
          answer:
            "No. Las imágenes se transfieren byte a byte con su resolución y formato originales.",
        },
        {
          question: "¿Puedo enviar varias imágenes juntas?",
          answer:
            "Sí, puedes agrupar varias imágenes en un solo enlace con opción de descarga en ZIP.",
        },
      ],
    },
    "burn-after-reading": {
      slug: "burn-after-reading",
      basePath: "/burn-after-reading",
      initialMode: "file",
      initialBurnAfterReading: true,
      focusPickup: false,
      showCliBuilder: false,
      cardTag: "Un Solo Uso",
      cardTitle: "Autodestrucción",
      cardSummary:
        "Enlaces que se destruyen tras 1 o N entregas con protección por contraseña.",
      documentTitle:
        "Autodestrucción de Archivos y Texto — Enlaces de Un Solo Uso | PasteBox",
      eyebrow: "Entregas autodestructivas de archivos y texto",
      h1: "Enlaces autodestructivos que desaparecen tras la recogida.",
      lead: "Comparte credenciales, configuraciones .env o documentos privados sin dejar enlaces permanentes en chats o correos. El modo autodestrucción ya está activado.",
      stepsHeading: "Cómo funciona la autodestrucción segura",
      steps: [
        {
          title: "1. Elige 1 o N entregas",
          body: "La autodestrucción viene activada por defecto; define 1 destinatario o N plazas.",
        },
        {
          title: "2. Inmune a vistas previas de chat",
          body: "Los bots de vista previa no consumen cupo; requiere acción explícita del receptor.",
        },
        {
          title: "3. Bloqueo y borrado físico",
          body: "Al completarse las entregas, el acceso se cierra al instante y el archivo se elimina del almacenamiento.",
        },
      ],
      faqHeading: "Preguntas sobre autodestrucción",
      faqs: [
        {
          question:
            "¿La vista previa de WhatsApp, Slack o Telegram destruye el enlace antes de abrirlo?",
          answer:
            "No. Abrir la portada o generar vistas previas no consume cupo; solo se descuenta cuando el receptor pulsa explícitamente para reclamar el contenido.",
        },
        {
          question: "¿Qué ocurre si se corta Internet a mitad de descarga?",
          answer:
            "Tu sesión de recogida permanece abierta hasta 30 minutos para reintentar la descarga hasta que pulses finalizar.",
        },
        {
          question:
            "¿Puedo permitir que exactamente 3 personas descarguen el archivo antes de destruirse?",
          answer:
            "Sí, configura el cupo de recogidas en 3 y el contenido se destruirá cuando concluyan las 3 entregas.",
        },
      ],
    },
    cli: {
      slug: "cli",
      basePath: "/cli",
      initialMode: "text",
      initialBurnAfterReading: false,
      focusPickup: false,
      showCliBuilder: true,
      cardTag: "Terminal & API",
      cardTitle: "CLI y API",
      cardSummary:
        "Sube compilaciones o salidas `stdin` desde SSH con `pastebox send`.",
      documentTitle:
        "Subir Archivos desde Terminal CLI y API — `pastebox send` | PasteBox",
      eyebrow: "CLI de terminal y tokens API pbx_",
      h1: "Envía archivos y tuberías stdin directo desde tu terminal.",
      lead: "Transfiere artefactos de servidores SSH o pipelines CI sin configurar SCP: usa `pastebox send` con tokens `pbx_` de mínimo privilegio y obtén enlace + código de 6 dígitos.",
      stepsHeading: "Envía desde cualquier servidor en 3 pasos",
      steps: [
        {
          title: "1. Crea un token `pbx_` con ámbito `send`",
          body: "Genera un token en Ajustes limitado a `send` para no exponer tu historial en servidores remotos.",
        },
        {
          title: "2. Ejecuta `pastebox send` o usa pipe",
          body: "Sube paquetes locales o ejecuta `docker logs app | pastebox send --burn`.",
        },
        {
          title: "3. Recibe URL y código de 6 dígitos",
          body: "La consola imprime al instante el enlace compartible y el código de recogida.",
        },
      ],
      faqHeading: "Preguntas sobre CLI y API",
      faqs: [
        {
          question:
            "¿Cómo envío un archivo desde un servidor SSH a mi ordenador?",
          answer:
            "Crea un token `pbx_` con alcance `send` en Ajustes, ejecuta `pastebox send ./archivo.tar.gz` en el servidor e introduce el código de 6 dígitos en tu navegador.",
        },
        {
          question: "¿Es seguro usar un token en servidores compartidos o CI?",
          answer:
            "Sí. Un token con ámbito `send` solo puede publicar nuevos envíos; no puede leer tu historial ni tocar ajustes de cuenta o facturación.",
        },
        {
          question: "¿Puedo enviar la salida de un comando directamente?",
          answer:
            "Sí, encadena cualquier comando con `| pastebox send --burn` sin crear archivos temporales.",
        },
      ],
    },
  },
};

export function scenarioSpecFor(
  locale: Locale,
  slug: ScenarioSlug,
): ScenarioPageSpec {
  const byLocale =
    scenarioCatalogByLocale[locale] ?? scenarioCatalogByLocale.en;
  return byLocale[slug] ?? byLocale.home;
}

export function allScenarioSpecsFor(locale: Locale): ScenarioPageSpec[] {
  const byLocale =
    scenarioCatalogByLocale[locale] ?? scenarioCatalogByLocale.en;
  return scenarioSlugsOrdered.map((slug) => byLocale[slug]);
}

export function exploreWorkflowHeadingFor(locale: Locale): string {
  switch (locale) {
    case "zh-CN":
      return "按场景直达快传工具";
    case "zh-TW":
      return "依場景開啟快傳工具";
    case "es":
      return "Herramientas por flujo de trabajo";
    default:
      return "Explore transfer workflows";
  }
}

export function notFoundCopyFor(locale: Locale): NotFoundCopy {
  switch (locale) {
    case "zh-CN":
      return {
        documentTitle: "页面不存在 (404) — PasteBox",
        eyebrow: "404 未找到页面",
        h1: "该页面不存在或地址已变更。",
        body: "如果您持有 6 位取件码或分享链接，可直接在下方输入提取；或选择常用快传工具继续操作。",
        backHome: "返回 PasteBox 首页",
        exploreTools: "常用快传入口",
      };
    case "zh-TW":
      return {
        documentTitle: "找不到頁面 (404) — PasteBox",
        eyebrow: "404 找不到頁面",
        h1: "此頁面不存在或網址輸入有誤。",
        body: "若您持有 6 位數取件碼或分享連結，可直接於下方輸入提取，或返回首頁重新傳送。",
        backHome: "返回 PasteBox 首頁",
        exploreTools: "常用快傳工具",
      };
    case "es":
      return {
        documentTitle: "Página no encontrada (404) — PasteBox",
        eyebrow: "Error 404",
        h1: "La página solicitada no existe.",
        body: "Si tienes un código de recogida de 6 dígitos o un enlace compartido, introdúcelo abajo o vuelve al panel principal.",
        backHome: "Volver al inicio de PasteBox",
        exploreTools: "Herramientas disponibles",
      };
    default:
      return {
        documentTitle: "Page Not Found (404) — PasteBox",
        eyebrow: "404 Not Found",
        h1: "This page could not be found.",
        body: "Have a 6-digit pickup code or share URL? Enter it below, or jump straight to a PasteBox transfer tool.",
        backHome: "Back to PasteBox Home",
        exploreTools: "Available transfer tools",
      };
  }
}

export function cliBuilderCopyFor(locale: Locale): CliBuilderCopy {
  switch (locale) {
    case "zh-CN":
      return {
        heading: "`pastebox send` 命令生成器",
        subtitle:
          "勾选参数自动生成可在 Linux / macOS / SSH 终端直接执行的上传命令。",
        modeFile: "发送本地文件",
        modeStdin: "发送管道输出 (stdin)",
        targetLabel: "文件路径或前置命令",
        burnLabel: "阅后即焚 (--burn)",
        passwordLabel: "密码保护 (--password)",
        claimsLabel: "领取次数 (--claims)",
        copyCommand: "复制终端命令",
        copiedCommand: "已复制命令",
        tokenNote:
          "提示：登录工作区 → 设置 → API Token 即可生成 `send` 最小权限令牌。",
      };
    case "zh-TW":
      return {
        heading: "`pastebox send` 指令產生器",
        subtitle:
          "勾選參數即可產生可在 Linux / macOS / SSH 終端機直接執行的傳送指令。",
        modeFile: "傳送本地檔案",
        modeStdin: "傳送管線輸出 (stdin)",
        targetLabel: "檔案路徑或前置指令",
        burnLabel: "閱後即焚 (--burn)",
        passwordLabel: "密碼保護 (--password)",
        claimsLabel: "領取次數 (--claims)",
        copyCommand: "複製終端機指令",
        copiedCommand: "已複製指令",
        tokenNote:
          "提示：登入工作區 → 設定 → API Token 即可建立 `send` 最小權限權杖。",
      };
    case "es":
      return {
        heading: "Generador de comandos `pastebox send`",
        subtitle:
          "Personaliza las opciones y copia el comando listo para Linux, macOS o SSH.",
        modeFile: "Subir archivo local",
        modeStdin: "Tubería stdin",
        targetLabel: "Ruta de archivo o comando origen",
        burnLabel: "Autodestrucción (--burn)",
        passwordLabel: "Con contraseña (--password)",
        claimsLabel: "Cupo de entregas (--claims)",
        copyCommand: "Copiar comando",
        copiedCommand: "Comando copiado",
        tokenNote:
          "Consejo: crea un token `pbx_` con ámbito `send` en Espacio de trabajo → Ajustes.",
      };
    default:
      return {
        heading: "`pastebox send` Command Builder",
        subtitle:
          "Toggle flags to build a ready-to-run command for Linux, macOS, CI, or SSH terminals.",
        modeFile: "Upload local file",
        modeStdin: "Pipe stdin logs",
        targetLabel: "File path or source command",
        burnLabel: "Burn after reading (--burn)",
        passwordLabel: "Password lock (--password)",
        claimsLabel: "Claim slots (--claims)",
        copyCommand: "Copy CLI command",
        copiedCommand: "Command copied",
        tokenNote:
          "Tip: generate a `send`-scoped `pbx_` token in Workspace > Settings > API Tokens.",
      };
  }
}
