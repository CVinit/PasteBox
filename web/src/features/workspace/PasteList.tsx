import React, { type ReactNode } from "react";
import {
  ClipboardCopy,
  Clock3,
  FileText,
  FileUp,
  Image as ImageIcon,
  Pin,
  Star,
  Tags,
  TimerReset,
  Trash2,
} from "lucide-react";
import {
  attachmentDownloadPath,
  formatBytes,
  formatDuration,
  type Paste,
} from "../../api";
import { copyFor } from "../../i18n/copy";
import { attachmentScanDetail } from "../../i18n/statusCopy";
import type { Locale } from "../../types";
import { AttachmentDownloadItem } from "../shared/Footers";
import { pasteFileSummary } from "../shared/transferHelpers";

export function PasteList({
  pastes,
  selectedId,
  onSelect,
  onCopy,
  onDelete,
  onExtend,
  onToggleFlag,
  onFilterTag,
  activeTag,
  locale,
  renderFooterActions,
}: {
  pastes: Paste[];
  selectedId: string;
  onSelect: (id: string) => void;
  onCopy: (text: string) => void;
  onDelete: (id: string) => void;
  onExtend: (paste: Paste, expiresInSeconds: number) => void;
  onToggleFlag: (paste: Paste, field: "pinned" | "favorite") => void;
  onFilterTag: (tag: string) => void;
  activeTag: string;
  locale: Locale;
  renderFooterActions?: (paste: Paste) => ReactNode;
}) {
  const t = copyFor(locale);
  const [copiedId, setCopiedId] = React.useState("");
  return (
    <section className="paste-list">
      <div className="section-heading">
        <h2>{t("recentPastes")}</h2>
        <span>
          {pastes.length} {t("active")}
        </span>
      </div>
      {pastes.map((paste) => {
        const hasText = Boolean(paste.text || paste.textPreview);
        const imagesOnly =
          paste.attachments.length > 0 &&
          paste.attachments.every((attachment) =>
            attachment.contentType.startsWith("image/"),
          );
        const ContentIcon = hasText
          ? FileText
          : imagesOnly
            ? ImageIcon
            : FileUp;
        const scan = attachmentScanDetail(paste, locale, "owner");
        return (
          <article
            className={`paste-card ${selectedId === paste.id ? "selected" : ""}`}
            key={paste.id}
          >
            <button
              className="paste-main"
              type="button"
              onClick={() => onSelect(paste.id)}
              aria-pressed={selectedId === paste.id}
            >
              <span className="paste-type-icon">
                <ContentIcon size={21} aria-hidden="true" />
              </span>
              <span className="paste-content">
                <strong className="paste-title">
                  {paste.title || t("untitledPaste")}
                </strong>
                <span className="paste-preview">
                  {paste.textPreview ||
                    paste.text ||
                    `${paste.attachments.length} ${t("attachmentsCount")}`}
                </span>
                {paste.attachments.length > 0 ? (
                  // One send stays one record; name the files grouped together.
                  <span className="paste-file-summary">
                    <FileUp size={13} aria-hidden="true" />
                    {pasteFileSummary(paste.attachments)}
                  </span>
                ) : null}
                <span className="paste-meta">
                  <span>{formatBytes(paste.sizeBytes)}</span>
                  <span className="paste-expiry">
                    <Clock3 size={13} aria-hidden="true" />
                    {formatDuration(paste.secondsToLive)}
                  </span>
                  <span
                    className={`paste-scan paste-scan--${scan.tone}`}
                    title={scan.description}
                  >
                    {scan.label}
                  </span>
                  {paste.shareCount ? (
                    <span className="share-chip">{t("shared")}</span>
                  ) : null}
                </span>
              </span>
            </button>
            <div className="card-actions">
              <button
                className={`icon-button small ${paste.pinned ? "active" : ""}`}
                type="button"
                onClick={() => onToggleFlag(paste, "pinned")}
                aria-pressed={paste.pinned}
                title={paste.pinned ? t("unpinPaste") : t("pinPaste")}
                aria-label={paste.pinned ? t("unpinPaste") : t("pinPaste")}
              >
                <Pin size={17} aria-hidden="true" />
                <span>{paste.pinned ? t("unpinPaste") : t("pinPaste")}</span>
              </button>
              <button
                className={`icon-button small ${paste.favorite ? "active" : ""}`}
                type="button"
                onClick={() => onToggleFlag(paste, "favorite")}
                aria-pressed={paste.favorite}
                title={
                  paste.favorite ? t("removeFavorite") : t("favoritePaste")
                }
                aria-label={
                  paste.favorite ? t("removeFavorite") : t("favoritePaste")
                }
              >
                <Star size={17} aria-hidden="true" />
                <span>
                  {paste.favorite ? t("removeFavorite") : t("favoritePaste")}
                </span>
              </button>
              <button
                className={`icon-button small${copiedId === paste.id ? " is-copied" : ""}`}
                type="button"
                onClick={() => {
                  onCopy(paste.text);
                  setCopiedId(paste.id);
                  if (typeof setTimeout === "function") {
                    setTimeout(() => {
                      setCopiedId((current) =>
                        current === paste.id ? "" : current,
                      );
                    }, 1800);
                  }
                }}
                aria-label={t("copyText")}
                title={t("copyText")}
              >
                <ClipboardCopy size={17} aria-hidden="true" />
                <span>
                  {copiedId === paste.id ? t("copiedShort") : t("copyText")}
                </span>
              </button>
              <button
                className="icon-button small"
                type="button"
                onClick={() => onExtend(paste, 7 * 24 * 60 * 60)}
                aria-label={t("extendPaste")}
                title={t("extendPaste")}
              >
                <TimerReset size={17} aria-hidden="true" />
                <span>{t("extendPaste")}</span>
              </button>
              <button
                className="icon-button small danger"
                type="button"
                onClick={() => onDelete(paste.id)}
                aria-label={t("deletePaste")}
                title={t("deletePaste")}
              >
                <Trash2 size={17} aria-hidden="true" />
                <span>{t("deletePaste")}</span>
              </button>
            </div>
            {paste.tags.length ? (
              <div className="paste-tags" aria-label={t("tags")}>
                {paste.tags.map((tag) => (
                  <button
                    className={`tag-chip ${activeTag === tag ? "active" : ""}`}
                    type="button"
                    key={tag}
                    aria-pressed={activeTag === tag}
                    onClick={() => onFilterTag(activeTag === tag ? "" : tag)}
                  >
                    <Tags size={13} aria-hidden="true" />
                    <span>{tag}</span>
                  </button>
                ))}
              </div>
            ) : null}
            {renderFooterActions ? renderFooterActions(paste) : null}
            {paste.attachments.map((attachment) => (
              <AttachmentDownloadItem
                attachment={attachment}
                context="owner"
                href={attachmentDownloadPath(attachment.id)}
                icon="file"
                key={attachment.id}
                locale={locale}
              />
            ))}
          </article>
        );
      })}
    </section>
  );
}
