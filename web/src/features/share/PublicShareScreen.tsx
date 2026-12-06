import { useEffect, useState } from "react";
import {
  Ban,
  ClipboardCopy,
  Clock3,
  FileText,
  Image as ImageIcon,
  KeyRound,
  Link2,
  LockKeyhole,
} from "lucide-react";
import {
  formatBytes,
  formatDuration,
  sharedAttachmentDownloadPath,
  type Paste,
  type Share,
  type TransferAccess,
  type TransferStatusSnapshot,
} from "../../api";
import { copyFor } from "../../i18n/copy";
import { attachmentScanDetail } from "../../i18n/statusCopy";
import { transferCopyFor } from "../../i18n/transferCopy";
import type { SyncConnection } from "../../statusSync";
import type { Locale, PublicShareGate } from "../../types";
import { AttachmentDownloadItem, PublicFooter } from "../shared/Footers";
import { ConnectionBadge } from "../shared/TransferControls";
import {
  terminalSendState,
  transferStateLabel,
} from "../shared/transferHelpers";
import { TransferClaimPanel } from "./TransferClaimPanel";

export function PublicShareScreen({
  gate,
  password,
  access,
  message,
  busy,
  claimBusy,
  onPassword,
  onOpen,
  onClaim,
  onCompleteClaim,
  live,
  liveConnection,
  locale,
}: {
  gate: PublicShareGate;
  password: string;
  access: {
    paste: Paste;
    share: Share;
    transfer?: TransferAccess;
  } | null;
  message: string;
  busy: boolean;
  claimBusy: boolean;
  onPassword: (value: string) => void;
  onOpen: () => void;
  onClaim: () => void;
  onCompleteClaim: () => void;
  live: TransferStatusSnapshot | null;
  liveConnection: SyncConnection;
  locale: Locale;
}) {
  const t = copyFor(locale);
  const transferLabels = transferCopyFor(locale);
  // The channel is the authority on what can still be claimed. The page's own
  // claim stays what the access call reported, because the channel carries the
  // credential it was opened with and cannot see a claim made after that.
  const liveTransfer = access?.transfer
    ? live
      ? {
          ...access.transfer,
          claimQuota: live.claimQuota,
          claimedCount: live.claimedCount,
          claimsRemaining: live.claimsRemaining,
          claimExpiresAt: live.claimExpiresAt ?? access.transfer.claimExpiresAt,
        }
      : access.transfer
    : undefined;
  const endedState = live && terminalSendState(live.state) ? live.state : "";
  // An image is fetched only when the recipient asks for it: a page that loaded
  // every image on sight would spend a download on shares that limit downloads,
  // and the reading page must not consume the sender's allowance by itself.
  const [previewID, setPreviewID] = useState("");
  const shareToken = access?.share.token ?? "";
  useEffect(() => {
    setPreviewID("");
  }, [shareToken]);
  return (
    <main className="auth-screen public-share-screen">
      <section className="auth-panel public-share-panel">
        <div className="public-share-header">
          <a className="brand-mark" href="/">
            <div className="brand-icon">
              <Link2 size={20} aria-hidden="true" />
            </div>
            <div>
              <strong>PasteBox</strong>
              <span>{t("sharedPaste")}</span>
            </div>
          </a>
          <a className="ghost-button public-share-home" href="/">
            {t("backToPickup")}
          </a>
        </div>

        {!access && gate === "loading" ? (
          <section className="share-gate-card" role="status">
            <div className="share-gate-icon">
              <Clock3 size={22} aria-hidden="true" />
            </div>
            <h1>{t("shareLoading")}</h1>
          </section>
        ) : null}

        {!access && gate === "password" ? (
          <form
            className="share-gate-card"
            onSubmit={(event) => {
              event.preventDefault();
              if (!busy && password.trim()) onOpen();
            }}
          >
            <div className="share-gate-icon">
              <LockKeyhole size={22} aria-hidden="true" />
            </div>
            <h1>{t("sharePasswordTitle")}</h1>
            <p className="share-gate-subtitle">{t("sharePasswordSubtitle")}</p>
            <div className="share-password-row">
              <input
                aria-label={t("password")}
                autoComplete="current-password"
                autoFocus
                onChange={(event) => onPassword(event.target.value)}
                placeholder={t("password")}
                type="password"
                value={password}
              />
              <button type="submit" disabled={busy || !password.trim()}>
                {t("shareUnlock")}
              </button>
            </div>
            {message ? (
              <p className="status-line status-line--error" role="alert">
                {message}
              </p>
            ) : null}
          </form>
        ) : null}

        {!access && gate === "login" ? (
          <section className="share-gate-card">
            <div className="share-gate-icon">
              <KeyRound size={22} aria-hidden="true" />
            </div>
            <h1>{t("shareLoginTitle")}</h1>
            <p className="share-gate-subtitle">{t("shareLoginSubtitle")}</p>
            <div className="button-row">
              <a className="landing-primary-button" href="/login">
                {t("login")}
              </a>
              <button type="button" onClick={onOpen} disabled={busy}>
                {t("open")}
              </button>
            </div>
          </section>
        ) : null}

        {!access && gate === "error" ? (
          <section className="share-gate-card">
            <div className="share-gate-icon share-gate-icon--danger">
              <Ban size={22} aria-hidden="true" />
            </div>
            <h1>{t("shareUnavailableTitle")}</h1>
            {message ? (
              <p className="status-line" role="alert">
                {message}
              </p>
            ) : null}
            <div className="button-row">
              <a className="landing-primary-button" href="/">
                {t("backToPickup")}
              </a>
            </div>
          </section>
        ) : null}

        {access ? (
          <section className="shared-document">
            <div className="section-heading">
              <div>
                <h1>{access.paste.title || t("sharedPaste")}</h1>
                <div className="share-meta-row">
                  <span>
                    {access.share.visitCount}/{access.share.maxVisits || "∞"}{" "}
                    {t("visits")}
                  </span>
                  <span>{formatDuration(access.paste.secondsToLive)}</span>
                  {live ? (
                    <span className="share-live-state">
                      {transferStateLabel(live.state, transferLabels)}
                    </span>
                  ) : null}
                  <ConnectionBadge
                    connection={liveConnection}
                    labels={transferLabels}
                  />
                </div>
              </div>
              {access.paste.text ? (
                <button
                  type="button"
                  onClick={() =>
                    void navigator.clipboard?.writeText(access.paste.text)
                  }
                >
                  <ClipboardCopy size={16} aria-hidden="true" />
                  {t("copy")}
                </button>
              ) : null}
            </div>
            {access.transfer && !endedState ? (
              <TransferClaimPanel
                busy={claimBusy}
                labels={transferLabels}
                onClaim={onClaim}
                onComplete={onCompleteClaim}
                transfer={liveTransfer ?? access.transfer}
              />
            ) : null}
            {endedState ? (
              // The send ended while the page was open, so the page says what
              // happened instead of keeping a stale offer on screen.
              <p className="status-line">
                {transferStateLabel(endedState, transferLabels)}
              </p>
            ) : null}
            {!endedState && access.paste.text ? (
              <pre>{access.paste.text}</pre>
            ) : null}
            <div className="share-preview">
              {endedState ? null : access.transfer &&
                !access.transfer.claimed ? (
                // Until the recipient claims, the batch is listed but not
                // downloadable, so the page cannot spend a slot by itself.
                <ul className="transfer-file-list">
                  {access.paste.attachments.map((attachment) => (
                    <li key={attachment.id}>
                      <FileText size={14} aria-hidden="true" />
                      <span>{attachment.fileName}</span>
                      <span>{formatBytes(attachment.size)}</span>
                    </li>
                  ))}
                </ul>
              ) : (
                access.paste.attachments.map((attachment) => {
                  const href = sharedAttachmentDownloadPath(
                    access.share.token,
                    attachment.id,
                  );
                  const scan = attachmentScanDetail(
                    attachment,
                    locale,
                    "public",
                  );
                  const isImage = attachment.contentType.startsWith("image/");
                  // Anything that is not a servable image keeps the plain
                  // download row, so the reading page never promises a preview it
                  // cannot show.
                  if (!isImage || !scan.canDownload) {
                    return (
                      <AttachmentDownloadItem
                        attachment={attachment}
                        context="public"
                        href={href}
                        icon="download"
                        key={attachment.id}
                        locale={locale}
                      />
                    );
                  }
                  const open = previewID === attachment.id;
                  return (
                    <div className="shared-image-item" key={attachment.id}>
                      <AttachmentDownloadItem
                        attachment={attachment}
                        context="public"
                        href={href}
                        icon="download"
                        locale={locale}
                      />
                      <button
                        type="button"
                        onClick={() => setPreviewID(open ? "" : attachment.id)}
                      >
                        <ImageIcon size={16} aria-hidden="true" />
                        {open ? t("hideImage") : t("showImage")}
                      </button>
                      {open ? (
                        <img
                          alt={attachment.fileName}
                          className="shared-image"
                          src={href}
                        />
                      ) : null}
                    </div>
                  );
                })
              )}
            </div>
            {message ? <p className="status-line">{message}</p> : null}
          </section>
        ) : null}
      </section>
      <PublicFooter compact locale={locale} />
    </main>
  );
}

export default PublicShareScreen;
