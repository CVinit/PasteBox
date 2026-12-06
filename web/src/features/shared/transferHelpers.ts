import { formatDuration, type Attachment, type Transfer } from "../../api";
import { fillCopy, type TransferCopy } from "../../i18n/transferCopy";
import type { SyncConnection } from "../../statusSync";
import type {
  TextSendPhase,
  TransferQueue,
  TransferQueueItem,
  TransferQueuePhase,
  TransferQueueShare,
} from "../../transferQueue";
import type {
  SendLimitViolation,
  SendLimits,
  SendMode,
  Translate,
  View,
} from "../../types";

export function splitEmailForRegistration(
  email: string,
  domains: string[],
): { local: string; domain: string } {
  const [localPart = "", domainPart = ""] = email.split("@");
  const fallbackDomain = domains[0] ?? "";
  const domain = domains.includes(domainPart) ? domainPart : fallbackDomain;
  return { local: localPart, domain };
}

export function buildRegistrationEmail(local: string, domain: string): string {
  const cleanLocal = local.trim().replace(/@/g, "");
  return domain ? `${cleanLocal}@${domain}` : cleanLocal;
}

export function domainListText(domains: string[]): string {
  return domains.join(", ");
}

export function parseDomainList(value: string): string[] {
  return Array.from(
    new Set(
      value
        .split(/[\s,;]+/)
        .map((item) => item.trim().toLowerCase().replace(/^@+/, ""))
        .filter(Boolean),
    ),
  );
}

export function sendQueuePercent(item: TransferQueueItem): number {
  if (item.status === "uploaded") return 100;
  if (item.total <= 0) return item.status === "uploading" ? 100 : 0;
  return Math.min(100, Math.round((item.loaded / item.total) * 100));
}

export function sendQueueStateLabel(
  item: TransferQueueItem,
  labels: TransferCopy,
): string {
  switch (item.status) {
    case "uploading":
      return `${labels.uploading} ${sendQueuePercent(item)}%`;
    case "uploaded":
      return labels.uploaded;
    case "failed":
      return labels.uploadFailed;
    default:
      return labels.queued;
  }
}

export function checkSendLimits(
  staged: TransferQueueItem[],
  files: File[],
  limits: SendLimits,
): SendLimitViolation | "" {
  if (files.length === 0) return "";
  if (
    limits.singleFileBytes > 0 &&
    files.some((file) => file.size > limits.singleFileBytes)
  ) {
    return "file";
  }
  const nextTotal =
    staged.reduce((sum, item) => sum + item.file.size, 0) +
    files.reduce((sum, file) => sum + file.size, 0);
  if (limits.singlePasteBytes > 0 && nextTotal > limits.singlePasteBytes) {
    return "total";
  }
  if (
    limits.attachmentsPerPasteLimit > 0 &&
    staged.length + files.length > limits.attachmentsPerPasteLimit
  ) {
    return "count";
  }
  return "";
}

export function sendLimitCopy(
  violation: SendLimitViolation,
  labels: TransferCopy,
): string {
  switch (violation) {
    case "file":
      return labels.overFileLimit;
    case "total":
      return labels.overTotalLimit;
    default:
      return labels.overCountLimit;
  }
}

export function pasteFileSummary(attachments: Attachment[]): string {
  const names = attachments
    .slice(0, 3)
    .map((attachment) => attachment.fileName);
  const hidden = attachments.length - names.length;
  return hidden > 0 ? `${names.join(" · ")} +${hidden}` : names.join(" · ");
}

export function sendQueueStatus(
  phase: TransferQueuePhase,
  counts: { uploaded: number; total: number; failed: number },
  error: string,
  labels: TransferCopy,
): string {
  switch (phase) {
    case "uploading":
      return `${labels.uploading} ${counts.uploaded}/${counts.total}`;
    case "publishing":
      return labels.publishing;
    case "failed":
      return counts.failed > 0 ? labels.partialFailed : error || labels.failed;
    default:
      return "";
  }
}

export function sendZoneLabel(
  phase: TransferQueuePhase,
  labels: TransferCopy,
): string {
  return phase === "published" ? labels.sendLocked : labels.manifestFrozen;
}

export type ImageStageResult =
  | { kind: "staged" }
  | { kind: "none" }
  | { kind: "error"; message: string }
  | { kind: "limit"; message: string };

export async function stageOneImage(
  queue: TransferQueue,
  file: File | undefined,
  limits: SendLimits,
  labels: TransferCopy,
): Promise<ImageStageResult> {
  if (!file) return { kind: "none" };
  if (!file.type.startsWith("image/")) {
    return { kind: "error", message: labels.imageTypeError };
  }
  if (queue.phase === "uploading" || queue.phase === "publishing") {
    return { kind: "error", message: labels.manifestFrozen };
  }
  if (queue.phase === "failed") {
    await queue.cancel();
  }
  const replacing = queue.items.length > 0;
  if (replacing) queue.reset();
  const staged = replacing ? [] : queue.items;
  const violation = checkSendLimits(staged, [file], limits);
  if (violation) {
    return { kind: "limit", message: sendLimitCopy(violation, labels) };
  }
  if (!queue.addFiles([file])) {
    return { kind: "error", message: labels.manifestFrozen };
  }
  return { kind: "staged" };
}

export const sendModes: SendMode[] = ["file", "image", "text"];

export function sendModeLabel(mode: SendMode, labels: TransferCopy): string {
  if (mode === "image") return labels.modeImage;
  if (mode === "text") return labels.modeText;
  return labels.modeFile;
}

const sendStates: Record<
  string,
  { label: keyof TransferCopy; terminal: boolean }
> = {
  draft: { label: "stateDraft", terminal: false },
  canceled: { label: "stateCanceled", terminal: true },
  claimable: { label: "stateClaimable", terminal: false },
  claimed: { label: "stateClaimed", terminal: false },
  exhausted: { label: "stateExhausted", terminal: false },
  expired: { label: "stateExpired", terminal: true },
  revoked: { label: "stateRevoked", terminal: true },
  destroyed: { label: "stateDestroyed", terminal: true },
};

export function transferStateLabel(
  state: string,
  labels: TransferCopy,
): string {
  const entry = sendStates[state];
  return entry ? labels[entry.label] : state;
}

export function terminalSendState(state?: string): boolean {
  return Boolean(state && sendStates[state]?.terminal);
}

export function claimProgressLine(
  claimed: number,
  quota: number,
  remaining: number,
  labels: TransferCopy,
): string {
  const progress = fillCopy(labels.claimProgress, { claimed, quota });
  const left =
    remaining > 0
      ? fillCopy(labels.claimRemaining, { count: remaining })
      : labels.claimExhausted;
  return `${progress} · ${left}`;
}

export function connectionLabel(
  connection: SyncConnection,
  labels: TransferCopy,
): string {
  switch (connection) {
    case "connecting":
      return labels.liveConnecting;
    case "connected":
      return labels.liveConnected;
    case "reconnecting":
      return labels.liveReconnecting;
    case "disconnected":
      return labels.liveDisconnected;
    case "limited":
      return labels.liveStreamLimit;
    case "ended":
      return labels.liveEnded;
    default:
      return "";
  }
}

export function textSendStatus(
  phase: TextSendPhase,
  error: string,
  labels: TransferCopy,
): string {
  if (phase === "sending") return labels.sendingText;
  if (phase === "failed") return error || labels.failed;
  return "";
}

export function shareTokenFromShareLink(value: string): string {
  const trimmed = value.trim();
  if (!trimmed) return "";
  try {
    const url = new URL(trimmed, window.location.origin);
    const match = url.pathname.match(/^\/s\/([^/?#]+)/);
    if (match) return decodeURIComponent(match[1]);
  } catch {
    // Fall through to the path/token heuristics below.
  }
  const pathMatch = trimmed.match(/(?:^|\/)s\/([^/?#\s]+)/);
  if (pathMatch) return pathMatch[1];
  if (/^[A-Za-z0-9_-]{16,}$/.test(trimmed)) return trimmed;
  return "";
}

export function pickupCodeFromInput(value: string): string {
  const code = value
    .trim()
    .replace(/[\s_-]+/g, "")
    .toUpperCase();
  return /^[A-Z0-9]{6}$/.test(code) ? code : "";
}

export function newClaimOperationId(): string {
  return (
    globalThis.crypto?.randomUUID?.() ??
    `${Date.now()}-${Math.random().toString(16).slice(2)}`
  );
}

const expiryChoices: Array<{ seconds: number; labelKey?: string }> = [
  { seconds: 60 * 60, labelKey: "duration1Hour" },
  { seconds: 6 * 60 * 60, labelKey: "duration6Hours" },
  { seconds: 24 * 60 * 60, labelKey: "duration24Hours" },
  { seconds: 7 * 24 * 60 * 60, labelKey: "duration7Days" },
  { seconds: 30 * 24 * 60 * 60, labelKey: "duration30Days" },
  { seconds: 180 * 24 * 60 * 60, labelKey: "duration180Days" },
];

export function expiryOptionsFor(
  maxSeconds: number,
  currentSeconds: number,
  t: Translate,
): Array<{ seconds: number; label: string }> {
  if (maxSeconds <= 0) {
    return [{ seconds: currentSeconds, label: formatDuration(currentSeconds) }];
  }
  const allowed = expiryChoices.filter(
    (choice) => choice.seconds <= maxSeconds,
  );
  if (!allowed.some((choice) => choice.seconds === maxSeconds)) {
    allowed.push({ seconds: maxSeconds });
  }
  return allowed.map((choice) => ({
    seconds: choice.seconds,
    label: choice.labelKey
      ? t(choice.labelKey)
      : formatDuration(choice.seconds),
  }));
}

export function clampExpirySeconds(
  seconds: number,
  maxSeconds: number,
): number {
  if (maxSeconds <= 0) return seconds;
  if (seconds <= 0 || seconds > maxSeconds) return maxSeconds;
  return seconds;
}

export function clampClaimQuota(value: number, max: number): number {
  if (!Number.isFinite(value) || value < 1) return 1;
  const rounded = Math.floor(value);
  return max > 0 ? Math.min(rounded, max) : rounded;
}

export function shareFromTransfer(transfer: Transfer): TransferQueueShare {
  return {
    url: transfer.share?.url ?? "",
    expiresAt: transfer.share?.expiresAt ?? transfer.expiresAt,
    pickupCode: transfer.pickupCode,
    pasteId: transfer.pasteId,
    shareToken: transfer.share?.token,
    claimQuota: transfer.claimQuota,
    burnAfterReading: transfer.burnAfterReading,
  };
}

export function navClass(current: View, view: View): string {
  return current === view ? "nav-item active" : "nav-item";
}

export function parseTagInput(value: string): string[] {
  const seen = new Set<string>();
  const tags: string[] = [];
  for (const raw of value.split(",")) {
    const tag = raw.trim().toLowerCase();
    if (tag && !seen.has(tag)) {
      seen.add(tag);
      tags.push(tag);
    }
  }
  return tags.sort();
}

export function searchParams(
  query: string,
  filter: string,
  tag: string,
): URLSearchParams {
  const params = new URLSearchParams();
  if (query) params.set("query", query);
  if (filter) params.set("filter", filter);
  if (tag) params.set("tag", tag);
  return params;
}
