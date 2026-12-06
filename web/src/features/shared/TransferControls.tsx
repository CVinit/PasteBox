import { useId, type KeyboardEvent, type ReactNode } from "react";
import {
  ClipboardCopy,
  Clock3,
  FileText,
  FileUp,
  Image as ImageIcon,
  KeyRound,
  Users,
} from "lucide-react";
import {
  formatBytes,
  shareStatusStreamPath,
  type TransferStatusSnapshot,
} from "../../api";
import { fillCopy, type TransferCopy } from "../../i18n/transferCopy";
import { useStatusStream, type SyncConnection } from "../../statusSync";
import type {
  TransferQueueItem,
  TransferQueueShare,
} from "../../transferQueue";
import type { Locale, SendMode } from "../../types";
import { ShareDeliveryExtras } from "./AppearanceControls";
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
  labelClassName,
  labels,
  onCopy,
}: {
  code: string;
  labelClassName: string;
  labels: TransferCopy;
  onCopy: (code: string) => void;
}) {
  if (!code) return null;
  return (
    <>
      <p className={labelClassName}>{labels.pickupCodeLabel}</p>
      <div className="guest-share-result">
        <input aria-label={labels.pickupCodeLabel} readOnly value={code} />
        <button type="button" onClick={() => onCopy(code)}>
          <ClipboardCopy size={16} aria-hidden="true" />
          {labels.copyCode}
        </button>
      </div>
    </>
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
        <input readOnly value={share.url} />
        <button type="button" onClick={() => onCopy(share.url)}>
          <ClipboardCopy size={16} aria-hidden="true" />
          {copyLabel}
        </button>
      </div>
      <PickupCodeRow
        code={share.pickupCode ?? ""}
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
  return (
    <div className="send-settings-group">
      {/* The group is named on screen, so a password typed here cannot be
          mistaken for a setting of the record the composer also creates. */}
      <span className="send-settings-label" id={labelId}>
        {labels.settingsLabel}
      </span>
      <div aria-labelledby={labelId} className="send-settings" role="group">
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
        {/* The count is never empty — clampClaimQuota keeps it at one or more —
            so a placeholder here would never be painted. The icon, the
            accessible name and the hint below are what label this field. */}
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
      {/* The count is anonymous slots, not a recipient list, so the wording
          says so instead of implying verified people. */}
      <small className="send-settings-hint" id={hintId}>
        {labels.claimQuotaHint}
      </small>
      {/* The destructive scope is stated before the switch can be turned on, so
          nobody has to enable it to find out what it destroys. */}
      {onBurnAfterReading ? (
        <small className="send-settings-hint">{labels.burnHint}</small>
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
