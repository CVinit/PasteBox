import { useEffect, useState, type ReactNode } from "react";
import {
  Ban,
  ClipboardCopy,
  Clock3,
  Download,
  FileText,
  Image as ImageIcon,
  KeyRound,
  Link2,
  LockKeyhole,
} from "lucide-react";
import {
  formatBytes,
  formatDuration,
  sharedArchiveDownloadPath,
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
import {
  AppearanceControls,
  ShareDeliveryExtras,
  type ThemeMode,
} from "../shared/AppearanceControls";
import { AttachmentDownloadItem, PublicFooter } from "../shared/Footers";
import { ImageLightbox, RichContentView } from "../shared/RichContentView";
import { ConnectionBadge } from "../shared/TransferControls";
import {
  terminalSendState,
  transferStateLabel,
} from "../shared/transferHelpers";
import { TransferClaimPanel } from "./TransferClaimPanel";

export type PublicShareScreenProps = {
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
  headerControls?: ReactNode;
  shareActions?: ReactNode;
  archiveDownloadNode?: ReactNode;
  renderTextBody?: (text: string, title: string) => ReactNode;
  onZoomImage?: (src: string, alt: string) => void;
};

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
  headerControls,
  shareActions,
  archiveDownloadNode,
  renderTextBody,
  onZoomImage,
}: PublicShareScreenProps) {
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
  const [copiedText, setCopiedText] = useState(false);
  const shareToken = access?.share.token ?? "";
  useEffect(() => {
    setPreviewID("");
    setCopiedText(false);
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
          <div className="public-share-nav-right">
            {headerControls}
            <a className="ghost-button public-share-home" href="/">
              {t("backToPickup")}
            </a>
          </div>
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
              <button
                className="primary-button"
                type="submit"
                disabled={busy || !password.trim()}
              >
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
                  className={`primary-button${copiedText ? " is-copied" : ""}`}
                  type="button"
                  onClick={() => {
                    void navigator.clipboard?.writeText(access.paste.text);
                    setCopiedText(true);
                    if (typeof setTimeout === "function") {
                      setTimeout(() => setCopiedText(false), 1800);
                    }
                  }}
                >
                  <ClipboardCopy size={16} aria-hidden="true" />
                  {copiedText ? t("copiedShort") : t("copy")}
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
              renderTextBody ? (
                renderTextBody(access.paste.text, access.paste.title)
              ) : (
                <pre>{access.paste.text}</pre>
              )
            ) : null}
            <div className="share-preview">
              {!endedState && archiveDownloadNode ? archiveDownloadNode : null}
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
                          onClick={() =>
                            onZoomImage?.(href, attachment.fileName)
                          }
                          src={href}
                        />
                      ) : null}
                    </div>
                  );
                })
              )}
            </div>
            {shareActions ? (
              <div className="share-footer-actions">{shareActions}</div>
            ) : null}
            {message ? <p className="status-line">{message}</p> : null}
          </section>
        ) : null}
      </section>
      <PublicFooter compact locale={locale} />
    </main>
  );
}

export default function PublicShareRoute({
  onLocaleChange,
  theme = "system",
  onThemeChange,
  ...props
}: PublicShareScreenProps & {
  onLocaleChange?: (locale: Locale) => void;
  theme?: ThemeMode;
  onThemeChange?: (mode: ThemeMode) => void;
}) {
  const t = copyFor(props.locale);
  const [lightbox, setLightbox] = useState<{ src: string; alt: string } | null>(
    null,
  );
  const access = props.access;
  const cleanCount =
    access?.paste.attachments.filter((item) => item.scanStatus === "clean")
      .length ?? 0;
  const canDownloadBatch =
    Boolean(access) &&
    (!access?.transfer || access.transfer.claimed) &&
    cleanCount >= 2;

  return (
    <>
      <PublicShareScreen
        {...props}
        archiveDownloadNode={
          canDownloadBatch && access ? (
            <a
              className="attachment-link archive-download-link"
              href={sharedArchiveDownloadPath(access.share.token)}
            >
              <span className="attachment-link-main">
                <Download aria-hidden="true" size={14} />
                <span>{t("downloadZip")}</span>
              </span>
            </a>
          ) : null
        }
        headerControls={
          onThemeChange ? (
            <AppearanceControls
              locale={props.locale}
              onLocaleChange={onLocaleChange}
              onThemeChange={onThemeChange}
              theme={theme}
            />
          ) : null
        }
        onZoomImage={(src, alt) => setLightbox({ src, alt })}
        renderTextBody={(text, title) => (
          <RichContentView locale={props.locale} text={text} title={title} />
        )}
        shareActions={
          access ? (
            <ShareDeliveryExtras
              locale={props.locale}
              title={access.paste.title}
              url={`/s/${encodeURIComponent(access.share.token)}`}
            />
          ) : null
        }
      />
      {lightbox ? (
        <ImageLightbox
          alt={lightbox.alt}
          locale={props.locale}
          onClose={() => setLightbox(null)}
          src={lightbox.src}
        />
      ) : null}
    </>
  );
}
