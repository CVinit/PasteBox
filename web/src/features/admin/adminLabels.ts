import { adminCopy } from "../../AdminManagement";
import { formatBytes, type AlertEvent } from "../../api";
import { copyFor } from "../../i18n/copy";
import { localeFor } from "../../i18n/locale";
import type {
  AdminTab,
  Locale,
  SizeUnit,
  TimeUnit,
  Translate,
} from "../../types";

const adminSEOCopy: Record<Locale, Record<string, string>> = {
  en: {
    adminTabSEO: "SEO & traffic",
    adminSEODescription:
      "Cookie-less PV, UV, Google organic visits (GV), crawler activity, and webmaster tools.",
    seoAndAnalytics: "SEO & webmaster tools",
    seoWindowToday: "Today",
    seoWindow7d: "Last 7 days",
    seoWindow30d: "Last 30 days",
    seoMetricPV: "Page views (PV)",
    seoMetricUV: "Unique visitors (UV)",
    seoMetricGV: "Google organic (GV)",
    seoMetricOrganic: "All search & AI visits",
    seoMetricBots: "Search bot crawls",
    seoMetricIndexed: "Sitemap localized URLs",
    seoSourcesTitle: "Traffic channels (30d)",
    seoBotsTitle: "Search & AI crawler hits (30d)",
    seoTopPagesTitle: "Top landing pages (30d)",
    seoEndpointsTitle: "Live crawl & discovery endpoints",
    seoColPath: "Landing path",
    seoColVisits: "Visits",
    seoNoTrafficYet: "No public pageviews recorded in this window yet.",
    seoNoBotsYet: "No crawler hits recorded in this window yet.",
    googleSiteVerification: "Google Search Console verification token",
    bingSiteVerification: "Bing Webmaster verification token",
    indexNowKey: "IndexNow verification key (8–128 chars)",
    ga4MeasurementId: "Google Analytics 4 ID (optional, G-XXXX)",
    cloudflareBeaconToken: "Cloudflare Web Analytics token (optional)",
    seoConfigHint:
      "Leave GA4 and Cloudflare blank to keep zero third-party scripts and strict same-origin CSP.",
    seoSaveButton: "Save SEO & webmaster config",
    seoSource_google: "Google Search (GV)",
    seoSource_bing: "Bing Search",
    seoSource_baidu: "Baidu Search",
    seoSource_duckduckgo: "DuckDuckGo",
    seoSource_ai_search: "AI Search (ChatGPT / Perplexity / Claude)",
    seoSource_social: "Social & communities",
    seoSource_direct: "Direct / bookmark",
    seoSource_referral: "External referrals",
    seoSource_bot_google: "Googlebot",
    seoSource_bot_bing: "Bingbot",
    seoSource_bot_baidu: "Baiduspider",
    seoSource_bot_ai: "AI crawlers (GPTBot / ClaudeBot / Perplexity)",
    seoSource_bot_other: "Other crawlers & unfurlers",
  },
  "zh-CN": {
    adminTabSEO: "SEO 与流量",
    adminSEODescription:
      "无 Cookie 一方 PV、UV、Google 自然搜索访问（GV）、爬虫抓取活跃度与站长验证配置。",
    seoAndAnalytics: "SEO 与站长工具",
    seoWindowToday: "今日",
    seoWindow7d: "近 7 天",
    seoWindow30d: "近 30 天",
    seoMetricPV: "页面浏览量 (PV)",
    seoMetricUV: "独立访客数 (UV)",
    seoMetricGV: "Google 自然访问 (GV)",
    seoMetricOrganic: "全搜索与 AI 来源",
    seoMetricBots: "搜索引擎爬虫抓取",
    seoMetricIndexed: "站点地图多语言 URL",
    seoSourcesTitle: "近 30 天访问来源分布",
    seoBotsTitle: "近 30 天搜索引擎与 AI 爬虫抓取",
    seoTopPagesTitle: "近 30 天热门着陆页",
    seoEndpointsTitle: "收录与发现端点快捷核验",
    seoColPath: "着陆路径",
    seoColVisits: "访问次数",
    seoNoTrafficYet: "当前统计周期暂无公开页面浏览记录。",
    seoNoBotsYet: "当前统计周期暂无搜索引擎爬虫抓取记录。",
    googleSiteVerification: "Google Search Console 站长验证令牌",
    bingSiteVerification: "Bing Webmaster 站长验证令牌",
    indexNowKey: "IndexNow 推送验证密钥（8–128 位字母数字）",
    ga4MeasurementId: "Google Analytics 4 衡量 ID（可选，G-XXXX）",
    cloudflareBeaconToken: "Cloudflare Web Analytics 令牌（可选）",
    seoConfigHint:
      "GA4 与 Cloudflare 留空时默认零第三方外链脚本，保持最严格同源 CSP 防护。",
    seoSaveButton: "保存 SEO 与站长配置",
    seoSource_google: "Google 自然搜索 (GV)",
    seoSource_bing: "Bing 搜索",
    seoSource_baidu: "百度搜索",
    seoSource_duckduckgo: "DuckDuckGo 搜索",
    seoSource_ai_search: "AI 搜索 (ChatGPT / Perplexity / Claude)",
    seoSource_social: "社交媒体与技术社区",
    seoSource_direct: "直接访问 / 书签",
    seoSource_referral: "外部网站引荐",
    seoSource_bot_google: "Googlebot 谷歌爬虫",
    seoSource_bot_bing: "Bingbot 必应爬虫",
    seoSource_bot_baidu: "Baiduspider 百度爬虫",
    seoSource_bot_ai: "AI 索引爬虫 (GPTBot / ClaudeBot / Perplexity)",
    seoSource_bot_other: "其他爬虫与社交卡片预览",
  },
  "zh-TW": {
    adminTabSEO: "SEO 與流量",
    adminSEODescription:
      "免 Cookie 一方 PV、UV、Google 自然搜尋造訪（GV）、爬蟲抓取紀錄與站長驗證設定。",
    seoAndAnalytics: "SEO 與站長工具",
    seoWindowToday: "今日",
    seoWindow7d: "近 7 天",
    seoWindow30d: "近 30 天",
    seoMetricPV: "頁面瀏覽量 (PV)",
    seoMetricUV: "不重複訪客 (UV)",
    seoMetricGV: "Google 自然造訪 (GV)",
    seoMetricOrganic: "總搜尋與 AI 來源",
    seoMetricBots: "搜尋引擎爬蟲抓取",
    seoMetricIndexed: "Sitemap 多語系網址數",
    seoSourcesTitle: "近 30 天流量來源分佈",
    seoBotsTitle: "近 30 天搜尋與 AI 爬蟲抓取",
    seoTopPagesTitle: "近 30 天熱門到達頁面",
    seoEndpointsTitle: "搜尋收錄與探索端點",
    seoColPath: "到達路徑",
    seoColVisits: "造訪次數",
    seoNoTrafficYet: "目前統計區間尚無公開頁面瀏覽紀錄。",
    seoNoBotsYet: "目前統計區間尚無搜尋引擎爬蟲抓取紀錄。",
    googleSiteVerification: "Google Search Console 網站驗證權杖",
    bingSiteVerification: "Bing Webmaster 網站驗證權杖",
    indexNowKey: "IndexNow 索引金鑰（8–128 字元）",
    ga4MeasurementId: "Google Analytics 4 評估 ID（選填，G-XXXX）",
    cloudflareBeaconToken: "Cloudflare Web Analytics 權杖（選填）",
    seoConfigHint:
      "GA4 與 Cloudflare 留空時維持零第三方腳本與最嚴格同源 CSP 安全策略。",
    seoSaveButton: "儲存 SEO 與站長設定",
    seoSource_google: "Google 自然搜尋 (GV)",
    seoSource_bing: "Bing 搜尋",
    seoSource_baidu: "百度搜尋",
    seoSource_duckduckgo: "DuckDuckGo 搜尋",
    seoSource_ai_search: "AI 搜尋 (ChatGPT / Perplexity / Claude)",
    seoSource_social: "社群平台與技術論壇",
    seoSource_direct: "直接造訪 / 書籤",
    seoSource_referral: "外部網站推薦",
    seoSource_bot_google: "Googlebot 搜尋爬蟲",
    seoSource_bot_bing: "Bingbot 必應爬蟲",
    seoSource_bot_baidu: "Baiduspider 百度爬蟲",
    seoSource_bot_ai: "AI 搜尋爬蟲 (GPTBot / ClaudeBot / Perplexity)",
    seoSource_bot_other: "其他爬蟲與連結預覽",
  },
  es: {
    adminTabSEO: "SEO y tráfico",
    adminSEODescription:
      "PV, UV sin cookies, visitas orgánicas de Google (GV), rastreadores y verificación webmaster.",
    seoAndAnalytics: "SEO y herramientas webmaster",
    seoWindowToday: "Hoy",
    seoWindow7d: "Últimos 7 días",
    seoWindow30d: "Últimos 30 días",
    seoMetricPV: "Páginas vistas (PV)",
    seoMetricUV: "Visitantes únicos (UV)",
    seoMetricGV: "Google orgánico (GV)",
    seoMetricOrganic: "Búsqueda total e IA",
    seoMetricBots: "Rastreos de bots",
    seoMetricIndexed: "URLs localizadas en sitemap",
    seoSourcesTitle: "Canales de tráfico (30d)",
    seoBotsTitle: "Actividad de rastreadores e IA (30d)",
    seoTopPagesTitle: "Páginas de destino principales (30d)",
    seoEndpointsTitle: "Puntos de descubrimiento SEO",
    seoColPath: "Ruta de entrada",
    seoColVisits: "Visitas",
    seoNoTrafficYet: "Aún no hay páginas vistas públicas en este periodo.",
    seoNoBotsYet: "Aún no hay accesos de rastreadores en este periodo.",
    googleSiteVerification: "Token de verificación Google Search Console",
    bingSiteVerification: "Token de verificación Bing Webmaster",
    indexNowKey: "Clave IndexNow (8–128 caracteres)",
    ga4MeasurementId: "ID de Google Analytics 4 (opcional, G-XXXX)",
    cloudflareBeaconToken: "Token de Cloudflare Web Analytics (opcional)",
    seoConfigHint:
      "Deja GA4 y Cloudflare vacíos para mantener cero scripts externos y CSP estricta.",
    seoSaveButton: "Guardar configuración SEO",
    seoSource_google: "Búsqueda Google (GV)",
    seoSource_bing: "Búsqueda Bing",
    seoSource_baidu: "Búsqueda Baidu",
    seoSource_duckduckgo: "DuckDuckGo",
    seoSource_ai_search: "Búsqueda IA (ChatGPT / Perplexity / Claude)",
    seoSource_social: "Redes sociales y comunidades",
    seoSource_direct: "Tráfico directo",
    seoSource_referral: "Referencias externas",
    seoSource_bot_google: "Googlebot",
    seoSource_bot_bing: "Bingbot",
    seoSource_bot_baidu: "Baiduspider",
    seoSource_bot_ai: "Bots de IA (GPTBot / ClaudeBot / Perplexity)",
    seoSource_bot_other: "Otros rastreadores y vistas previas",
  },
};

export function adminCopyFor(language?: string): Translate {
  const locale = localeFor(language);
  const base = copyFor(locale);
  return (key: string) =>
    adminSEOCopy[locale]?.[key] ?? adminCopy[locale][key] ?? base(key);
}

export function seoSourceLabel(source: string, t: Translate): string {
  const key = `seoSource_${source}`;
  const translated = t(key);
  return translated !== key ? translated : humanizeIdentifier(source);
}

export const adminTabOptions: Array<{
  value: AdminTab;
  labelKey: string;
  descriptionKey: string;
}> = [
  {
    value: "overview",
    labelKey: "adminTabOverview",
    descriptionKey: "adminOverviewDescription",
  },
  {
    value: "seo",
    labelKey: "adminTabSEO",
    descriptionKey: "adminSEODescription",
  },
  {
    value: "users",
    labelKey: "adminTabUsers",
    descriptionKey: "adminUsersDescription",
  },
  {
    value: "files",
    labelKey: "adminTabFiles",
    descriptionKey: "adminFilesDescription",
  },
  {
    value: "shares",
    labelKey: "adminTabShares",
    descriptionKey: "adminSharesDescription",
  },
  {
    value: "orders",
    labelKey: "adminTabOrders",
    descriptionKey: "adminOrdersDescription",
  },
  {
    value: "plans",
    labelKey: "adminTabPlans",
    descriptionKey: "adminPlansDescription",
  },
  {
    value: "guest",
    labelKey: "adminTabGuest",
    descriptionKey: "adminGuestDescription",
  },
  {
    value: "security",
    labelKey: "adminTabSecurity",
    descriptionKey: "adminSecurityDescription",
  },
  {
    value: "configuration",
    labelKey: "adminTabConfiguration",
    descriptionKey: "adminConfigurationDescription",
  },
  {
    value: "services",
    labelKey: "adminTabServices",
    descriptionKey: "adminServicesDescription",
  },
  {
    value: "queues",
    labelKey: "adminTabQueues",
    descriptionKey: "adminQueuesDescription",
  },
  {
    value: "audit",
    labelKey: "adminTabAudit",
    descriptionKey: "adminAuditDescription",
  },
];

const adminMetricCopyKeys: Record<string, string> = {
  activePastes: "activePastesLabel",
  activeStorageBytes: "activeStorageUsage",
  cleanupQueueDepth: "cleanupJobs",
  failedJobQueueDepth: "failedJobs",
  orders: "orders",
  reportsOpen: "openReports",
  scanFailureQueueDepth: "scanFailures",
  scanQueueDepth: "scanQueue",
  users: "users",
  webhookEvents: "webhooks",
};

const providerCopyKeys: Record<string, string> = {
  mailer: "mailService",
  log: "logMailer",
  google: "google",
  github: "github",
  cloudflare_turnstile: "turnstileChallenge",
  turnstile: "turnstileChallenge",
  s3: "objectStorage",
  scanner: "scannerService",
  heuristic: "scannerHeuristic",
};

const providerBrandLabels: Record<string, string> = {
  smtp: "SMTP",
  clamav: "ClamAV",
  telegram: "Telegram",
  stripe: "Stripe",
  epusdt: "Epusdt",
};

const providerFieldCopyKeys: Record<string, string> = {
  "mailer.provider": "provider",
  "scanner.provider": "scannerProvider",
  "scanner.clamav_addr": "clamavAddress",
  "smtp.host": "smtpHost",
  "smtp.from_email": "fromEmail",
  "smtp.password": "password",
  "google.client_id": "clientId",
  "google.client_secret": "clientSecret",
  "google.redirect_url": "redirectUrl",
  "github.client_id": "clientId",
  "github.client_secret": "clientSecret",
  "github.redirect_url": "redirectUrl",
  "turnstile.site_key": "turnstileSiteKey",
  "turnstile.secret_key": "turnstileSecretKey",
  "telegram.bot_token": "telegramBotToken",
  "telegram.chat_id": "telegramChatId",
  "s3.endpoint": "endpoint",
  "s3.bucket": "bucket",
  "s3.access_key": "accessKey",
  "s3.secret_key": "secretKey",
  "stripe.enabled": "enabled",
  "stripe.webhook_secret": "webhookSecret",
  "stripe.checkout_url_template": "checkoutUrl",
  "epusdt.enabled": "enabled",
  "epusdt.pid": "merchantId",
  "epusdt.secret_key": "secretKey",
  "epusdt.checkout_url_template": "checkoutUrl",
  "epusdt.address": "paymentAddress",
};

const adminStatusCopyKeys: Record<string, string> = {
  queued: "statusQueued",
  pending: "statusPending",
  failed: "statusFailed",
  open: "statusOpen",
  sent: "statusSent",
  suppressed: "statusSuppressed",
  resolved: "statusResolved",
  dismissed: "statusDismissed",
  frozen: "frozen",
  active: "active",
};

const manualWorkKindCopyKeys: Record<string, string> = {
  malicious_attachment: "maliciousAttachment",
  failed_job: "failedJobs",
  scan_failure: "scanFailures",
  failed_mail: "failedMails",
  open_report: "openReports",
};

const runtimeAlertCopyKeys: Record<string, string> = {
  cpu_high: "alertCpuHigh",
  memory_high: "alertMemoryHigh",
  disk_high: "alertDiskHigh",
  object_storage_high: "alertObjectStorageHigh",
  scan_failures_high: "alertScanFailuresHigh",
  failed_jobs_high: "alertFailedJobsHigh",
  failed_mails_high: "alertFailedMailsHigh",
  reports_open_high: "alertOpenReportsHigh",
};

export function humanizeIdentifier(value: string): string {
  const normalized = value
    .replace(/([a-z0-9])([A-Z])/g, "$1 $2")
    .replace(/[._-]+/g, " ")
    .trim();
  return normalized
    ? normalized.charAt(0).toUpperCase() + normalized.slice(1)
    : value;
}

function translatedIdentifier(
  value: string,
  keys: Record<string, string>,
  t: Translate,
): string {
  const key = keys[value] ?? keys[value.toLowerCase()];
  return key ? t(key) : humanizeIdentifier(value);
}

export function adminMetricLabel(metric: string, t: Translate): string {
  return translatedIdentifier(metric, adminMetricCopyKeys, t);
}

export function adminMetricValue(metric: string, value: unknown): string {
  if (metric === "activeStorageBytes" && typeof value === "number") {
    return formatBytes(value);
  }
  return String(value);
}

export function providerLabel(provider: string, t: Translate): string {
  const brand = providerBrandLabels[provider.toLowerCase()];
  if (brand) return brand;
  return translatedIdentifier(provider, providerCopyKeys, t);
}

export function providerFieldLabel(field: string, t: Translate): string {
  return translatedIdentifier(field, providerFieldCopyKeys, t);
}

export function providerTestStatusLabel(status: string, t: Translate): string {
  if (status === "ok") return t("providerTestOk");
  if (status === "send_failed") return t("providerTestSendFailed");
  if (status === "clamav_unreachable") {
    return t("providerTestClamavUnreachable");
  }
  if (status === "s3_unreachable") return t("providerTestS3Unreachable");
  if (status.startsWith("missing_")) return t("providerTestMissingConfig");
  return humanizeIdentifier(status);
}

export function adminStatusLabel(status: string, t: Translate): string {
  return translatedIdentifier(status, adminStatusCopyKeys, t);
}

export function manualWorkKindLabel(kind: string, t: Translate): string {
  return translatedIdentifier(kind, manualWorkKindCopyKeys, t);
}

export function runtimeAlertMessage(alert: AlertEvent, t: Translate): string {
  const key = runtimeAlertCopyKeys[alert.fingerprint];
  if (!key) return alert.message;
  const separator = alert.message.indexOf(":");
  const value = separator >= 0 ? alert.message.slice(separator + 1).trim() : "";
  return value ? `${t(key)}: ${value}` : t(key);
}

export const sizeUnits: SizeUnit[] = ["KB", "MB", "GB"];
export const timeUnits: TimeUnit[] = ["seconds", "minutes", "hours", "days"];

export function sizeUnitFactor(unit: SizeUnit): number {
  switch (unit) {
    case "GB":
      return 1024 * 1024 * 1024;
    case "MB":
      return 1024 * 1024;
    case "KB":
    default:
      return 1024;
  }
}

export function timeUnitFactor(unit: TimeUnit): number {
  switch (unit) {
    case "days":
      return 24 * 60 * 60;
    case "hours":
      return 60 * 60;
    case "minutes":
      return 60;
    case "seconds":
    default:
      return 1;
  }
}

export function preferredSizeUnit(bytes: number): SizeUnit {
  const gb = sizeUnitFactor("GB");
  const mb = sizeUnitFactor("MB");
  if (bytes >= gb && bytes % gb === 0) return "GB";
  if (bytes >= mb && bytes % mb === 0) return "MB";
  return "KB";
}

export function preferredTimeUnit(seconds: number): TimeUnit {
  const day = timeUnitFactor("days");
  const hour = timeUnitFactor("hours");
  const minute = timeUnitFactor("minutes");
  if (seconds >= day && seconds % day === 0) return "days";
  if (seconds >= hour && seconds % hour === 0) return "hours";
  if (seconds >= minute && seconds % minute === 0) return "minutes";
  return "seconds";
}

export function formatUnitValue(value: number, factor: number): string {
  const converted = value / factor;
  if (Number.isInteger(converted)) return String(converted);
  return converted.toFixed(2).replace(/\.?0+$/, "");
}
