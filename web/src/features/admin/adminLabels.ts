import { adminCopy } from "../../AdminManagement";
import { formatBytes, type AlertEvent } from "../../api";
import { copyFor } from "../../i18n/copy";
import { localeFor } from "../../i18n/locale";
import type { AdminTab, SizeUnit, TimeUnit, Translate } from "../../types";

export function adminCopyFor(language?: string): Translate {
  const locale = localeFor(language);
  const base = copyFor(locale);
  return (key: string) => adminCopy[locale][key] ?? base(key);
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
