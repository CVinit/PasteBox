import { useId, useState, type KeyboardEvent, type ReactNode } from "react";
import {
  ChevronDown,
  Clock3,
  FileText,
  FileUp,
  Flame,
  Image as ImageIcon,
  KeyRound,
  SlidersHorizontal,
  Users,
} from "lucide-react";
import {
  formatBytes,
  shareStatusStreamPath,
  type TransferStatusSnapshot,
} from "../../api";
import { copyFor } from "../../i18n/copy";
import { fillCopy, type TransferCopy } from "../../i18n/transferCopy";
import { useStatusStream, type SyncConnection } from "../../statusSync";
import type {
  TransferQueueItem,
  TransferQueueShare,
} from "../../transferQueue";
import type { Locale, SendMode } from "../../types";
import { CopyFeedbackButton, ShareDeliveryExtras } from "./AppearanceControls";
import {
  claimProgressLine,
  clampClaimQuota,
  connectionLabel,
  sendModeLabel,
  sendModes,
  sendQueuePercent,
  sendQueueStateLabel,
  terminalSendState,
  transferStateLabel,
} from "./transferHelpers";

function sendModeIcon(mode: SendMode): ReactNode {
  if (mode === "image") return <ImageIcon size={16} />;
  if (mode === "text") return <FileText size={16} />;
  return <FileUp size={16} />;
}

export function SendModeTabs({
  ariaLabel,
  className,
  idPrefix,
  mode,
  onSelect,
  labels,
}: {
  ariaLabel: string;
  className: string;
  idPrefix: string;
  mode: SendMode;
  onSelect: (mode: SendMode) => void;
  labels: TransferCopy;
}) {
  function handleKeyDown(
    event: KeyboardEvent<HTMLButtonElement>,
    index: number,
  ) {
    let nextIndex = index;
    if (event.key === "ArrowRight" || event.key === "ArrowDown") {
      nextIndex = (index + 1) % sendModes.length;
    } else if (event.key === "ArrowLeft" || event.key === "ArrowUp") {
      nextIndex = (index - 1 + sendModes.length) % sendModes.length;
    } else if (event.key === "Home") {
      nextIndex = 0;
    } else if (event.key === "End") {
      nextIndex = sendModes.length - 1;
    } else {
      return;
    }
    event.preventDefault();
    const next = sendModes[nextIndex];
    onSelect(next);
    window.requestAnimationFrame(() => {
      document.getElementById(`${idPrefix}-tab-${next}`)?.focus();
    });
  }

  return (
    <div className={className} role="tablist" aria-label={ariaLabel}>
      {sendModes.map((item, index) => (
        <button
          aria-controls={`${idPrefix}-panel-${item}`}
          aria-selected={mode === item}
          className={mode === item ? "active" : ""}
          id={`${idPrefix}-tab-${item}`}
          key={item}
          onClick={() => onSelect(item)}
          onKeyDown={(event) => handleKeyDown(event, index)}
          role="tab"
          tabIndex={mode === item ? 0 : -1}
          type="button"
        >
          {sendModeIcon(item)}
          {sendModeLabel(item, labels)}
        </button>
      ))}
    </div>
  );
}

export function ConnectionBadge({
  connection,
  labels,
}: {
  connection: SyncConnection;
  labels: TransferCopy;
}) {
  const label = connectionLabel(connection, labels);
  if (!label) return null;
  return (
    <span className={`connection-badge connection-${connection}`} role="status">
      <span className="connection-dot" aria-hidden="true" />
      {label}
    </span>
  );
}

export function PickupCodeRow({
  code,
  copiedLabel,
  labelClassName,
  labels,
  onCopy,
}: {
  code: string;
  copiedLabel: string;
  labelClassName: string;
  labels: TransferCopy;
  onCopy: (code: string) => void;
}) {
  if (!code) return null;
  return (
    <div className="pickup-code-block">
      <span className={labelClassName}>{labels.pickupCodeLabel}</span>
      <div className="guest-share-result pickup-code-row">
        <input
          aria-label={labels.pickupCodeLabel}
          className="mono-code-input"
          readOnly
          value={code}
        />
        <CopyFeedbackButton
          copiedLabel={copiedLabel}
          label={labels.copyCode}
          onCopied={onCopy}
          value={code}
        />
      </div>
    </div>
  );
}

export function SendShareResult({
  copyLabel,
  lineClassName,
  locale = "en",
  onCopy,
  onCopyCode,
  onReset,
  resetLabel,
  share,
  showReadyLine = true,
  wrapperClassName,
  labels,
}: {
  copyLabel: string;
  lineClassName: string;
  locale?: Locale;
  onCopy: (value: string) => void;
  onCopyCode?: (value: string) => void;
  onReset?: () => void;
  resetLabel?: string;
  share: TransferQueueShare;
  showReadyLine?: boolean;
  wrapperClassName: string;
  labels: TransferCopy;
}) {
  const t = copyFor(locale);
  // The success page watches its own send over the share's status channel: the
  // same channel a recipient uses, authorized by the page grant publishing
  // handed the sender. The static quota the sender chose is replaced by the
  // count the server reports, so the page cannot promise a claim that is gone.
  const live = useStatusStream<TransferStatusSnapshot>(
    share.shareToken ? shareStatusStreamPath(share.shareToken) : null,
  );
  const liveSend = live.snapshot;
  return (
    <div className={wrapperClassName}>
      {showReadyLine ? (
        <p className={lineClassName}>{labels.linkReady}</p>
      ) : null}
      <div className="guest-share-result">
        <input className="mono-url-input" readOnly value={share.url} />
        <CopyFeedbackButton
          className="primary-button"
          copiedLabel={t("copiedShort")}
          label={copyLabel}
          onCopied={onCopy}
          value={share.url}
        />
      </div>
      <PickupCodeRow
        code={share.pickupCode ?? ""}
        copiedLabel={t("copiedShort")}
        labelClassName={lineClassName}
        labels={labels}
        onCopy={onCopyCode ?? onCopy}
      />
      <ShareDeliveryExtras
        defaultShowQr
        locale={locale}
        showCopy={false}
        url={share.url}
      />
      <p className={lineClassName}>
        {labels.validUntil} {new Date(share.expiresAt).toLocaleString()}
      </p>
      {liveSend ? (
        <p className={lineClassName}>
          {claimProgressLine(
            liveSend.claimedCount,
            liveSend.claimQuota,
            liveSend.claimsRemaining,
            labels,
          )}
        </p>
      ) : share.claimQuota ? (
        <p className={lineClassName}>
          {labels.claimQuotaSummary.replace(
            "{count}",
            String(share.claimQuota),
          )}
        </p>
      ) : null}
      {liveSend && terminalSendState(liveSend.state) ? (
        <p className={lineClassName}>
          {transferStateLabel(liveSend.state, labels)}
        </p>
      ) : null}
      <ConnectionBadge connection={live.connection} labels={labels} />
      {/* The destructive promise is stated where the link is handed over, not
          only in the settings the sender has already left. */}
      {share.burnAfterReading ? (
        <p className={lineClassName}>{labels.burnSummary}</p>
      ) : null}
      {onReset && resetLabel ? (
        <button type="button" onClick={onReset}>
          {resetLabel}
        </button>
      ) : null}
    </div>
  );
}

export function SendSettingsFields({
  burnAfterReading = false,
  claimQuota,
  expiresInSeconds,
  expiryOptions,
  labels,
  loginRequired = false,
  maxClaimQuota,
  onBurnAfterReading,
  onClaimQuota,
  onExpiry,
  onLoginRequired,
  onPassword,
  password,
}: {
  // burnAfterReading is the destructive switch. It is only rendered where the
  // surface can honour it, which is both send flows.
  burnAfterReading?: boolean;
  claimQuota: number;
  expiresInSeconds: number;
  expiryOptions: Array<{ seconds: number; label: string }>;
  labels: TransferCopy;
  loginRequired?: boolean;
  // maxClaimQuota is the published server bound; 0 means it is not known yet.
  maxClaimQuota: number;
  onBurnAfterReading?: (value: boolean) => void;
  onClaimQuota: (value: number) => void;
  onExpiry: (seconds: number) => void;
  onLoginRequired?: (value: boolean) => void;
  onPassword: (value: string) => void;
  password: string;
}) {
  const labelId = useId();
  const hintId = useId();
  const bodyId = useId();
  const [expanded, setExpanded] = useState(false);
  const activeExpiryLabel =
    expiryOptions.find((option) => option.seconds === expiresInSeconds)
      ?.label ??
    expiryOptions[0]?.label ??
    "";
  const hasPassword = password.trim().length > 0;

  return (
    <div
      className={`send-settings-group${expanded ? " send-settings-group--open" : ""}`}
    >
      <div className="send-settings-summary">
        <div className="send-settings-summary-main">
          <SlidersHorizontal size={14} aria-hidden="true" />
          <span className="send-settings-label" id={labelId}>
            {labels.settingsLabel}
          </span>
          <div className="send-settings-pills">
            {activeExpiryLabel ? (
              <span className="settings-summary-pill">
                <Clock3 size={12} aria-hidden="true" />
                {activeExpiryLabel}
              </span>
            ) : null}
            <span className="settings-summary-pill">
              <Users size={12} aria-hidden="true" />
              {fillCopy(labels.settingsSlots, { count: claimQuota })}
            </span>
            {hasPassword ? (
              <span className="settings-summary-pill settings-summary-pill--active">
                <KeyRound size={12} aria-hidden="true" />
                {labels.settingsProtected}
              </span>
            ) : null}
            {loginRequired ? (
              <span className="settings-summary-pill settings-summary-pill--active">
                {labels.loginRequired}
              </span>
            ) : null}
            {burnAfterReading ? (
              <span className="settings-summary-pill settings-summary-pill--active">
                <Flame size={12} aria-hidden="true" />
                {labels.burnLabel}
              </span>
            ) : null}
          </div>
        </div>
        <button
          aria-controls={bodyId}
          aria-expanded={expanded}
          className="ghost-button send-settings-disclosure"
          onClick={() => setExpanded((open) => !open)}
          type="button"
        >
          <span>
            {expanded ? labels.settingsToggleHide : labels.settingsToggleShow}
          </span>
          <ChevronDown
            aria-hidden="true"
            className={expanded ? "chevron-open" : ""}
            size={15}
          />
        </button>
      </div>
      {expanded ? (
        <div
          aria-labelledby={labelId}
          className="send-settings-body"
          id={bodyId}
          role="group"
        >
          <div className="send-settings">
            <label>
              <Clock3 size={16} aria-hidden="true" />
              <select
                aria-label={labels.expiryLabel}
                disabled={expiryOptions.length < 2}
                value={expiresInSeconds}
                onChange={(event) => onExpiry(Number(event.target.value))}
              >
                {expiryOptions.map((option) => (
                  <option key={option.seconds} value={option.seconds}>
                    {option.label}
                  </option>
                ))}
              </select>
            </label>
            <label>
              <KeyRound size={16} aria-hidden="true" />
              <input
                aria-label={labels.passwordLabel}
                autoComplete="new-password"
                onChange={(event) => onPassword(event.target.value)}
                placeholder={labels.passwordPlaceholder}
                type="password"
                value={password}
              />
            </label>
            <label>
              <Users size={16} aria-hidden="true" />
              <input
                aria-describedby={hintId}
                aria-label={labels.claimQuotaLabel}
                max={maxClaimQuota > 0 ? maxClaimQuota : undefined}
                min={1}
                onChange={(event) =>
                  onClaimQuota(
                    clampClaimQuota(Number(event.target.value), maxClaimQuota),
                  )
                }
                type="number"
                value={claimQuota}
              />
            </label>
            {onLoginRequired ? (
              <label className="send-settings-toggle">
                <input
                  checked={loginRequired}
                  onChange={(event) => onLoginRequired(event.target.checked)}
                  type="checkbox"
                />
                <span>{labels.loginRequired}</span>
              </label>
            ) : null}
            {onBurnAfterReading ? (
              <label className="send-settings-toggle">
                <input
                  checked={burnAfterReading}
                  onChange={(event) => onBurnAfterReading(event.target.checked)}
                  type="checkbox"
                />
                <span>{labels.burnLabel}</span>
              </label>
            ) : null}
          </div>
          <div className="send-settings-hints">
            <small className="send-settings-hint" id={hintId}>
              {labels.claimQuotaHint}
            </small>
            {onBurnAfterReading ? (
              <small className="send-settings-hint">{labels.burnHint}</small>
            ) : null}
          </div>
        </div>
      ) : null}
    </div>
  );
}

export function SendQueueList({
  items,
  labels,
  canRemove,
  onRemove,
}: {
  items: TransferQueueItem[];
  labels: TransferCopy;
  canRemove: boolean;
  onRemove: (id: string) => void;
}) {
  if (items.length === 0) return null;
  return (
    <div className="send-queue">
      <div className="send-queue-head">
        <strong>{fillCopy(labels.filesStaged, { count: items.length })}</strong>
        <span>
          {labels.totalSize}{" "}
          {formatBytes(items.reduce((sum, item) => sum + item.file.size, 0))}
        </span>
      </div>
      <ul className="send-queue-list">
        {items.map((item) => (
          <li
            className={`send-queue-item send-queue-item--${item.status}`}
            key={item.id}
          >
            <div className="send-queue-main">
              <FileUp size={15} aria-hidden="true" />
              <span className="send-queue-name">{item.file.name}</span>
              <span className="send-queue-size">
                {formatBytes(item.file.size)}
              </span>
            </div>
            <div
              aria-valuemax={100}
              aria-valuemin={0}
              aria-valuenow={sendQueuePercent(item)}
              className="send-queue-bar"
              role="progressbar"
            >
              <span style={{ width: `${sendQueuePercent(item)}%` }} />
            </div>
            <span className="send-queue-state">
              {sendQueueStateLabel(item, labels)}
            </span>
            {item.status === "failed" && item.message ? (
              <span className="send-queue-error">{item.message}</span>
            ) : null}
            {canRemove ? (
              <button
                className="send-queue-remove"
                type="button"
                onClick={() => onRemove(item.id)}
              >
                {labels.removeFile}
              </button>
            ) : null}
          </li>
        ))}
      </ul>
    </div>
  );
}
