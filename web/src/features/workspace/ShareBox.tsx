import { Download, Link2 } from "lucide-react";
import {
  sharedArchiveDownloadPath,
  sharedAttachmentDownloadPath,
  type Paste,
  type Share,
} from "../../api";
import { copyFor } from "../../i18n/copy";
import type { Locale, ShareDraft } from "../../types";
import {
  ShareDeliveryExtras,
  resolveShareUrl,
} from "../shared/AppearanceControls";
import { AttachmentDownloadItem, Panel } from "../shared/Footers";

export function ShareBox({
  paste,
  draft,
  token,
  access,
  onDraft,
  onCreate,
  onOpen,
  locale,
}: {
  paste?: Paste;
  draft: ShareDraft;
  token: string;
  access: { paste: Paste; share: Share } | null;
  onDraft: (value: ShareDraft) => void;
  onCreate: () => void;
  onOpen: () => void;
  locale: Locale;
}) {
  const t = copyFor(locale);
  const sharePath = token ? `/s/${encodeURIComponent(token)}` : "";
  const fullShareUrl = sharePath ? resolveShareUrl(sharePath) : "";
  return (
    <Panel
      title={t("share")}
      meta={paste ? paste.title || paste.id : t("noPasteSelected")}
    >
      <div className="form-grid single share-box-fields">
        <label className="share-field-label">
          <span>{t("password")}</span>
          <input
            type="password"
            autoComplete="new-password"
            value={draft.password}
            onChange={(event) =>
              onDraft({ ...draft, password: event.target.value })
            }
            placeholder={t("password")}
          />
        </label>
        <label className="share-field-label">
          <span>{t("expires")}</span>
          <select
            value={draft.expiresInSeconds}
            onChange={(event) =>
              onDraft({
                ...draft,
                expiresInSeconds: Number(event.target.value),
              })
            }
          >
            <option value={24 * 60 * 60}>{t("duration24Hours")}</option>
            <option value={7 * 24 * 60 * 60}>{t("duration7Days")}</option>
            <option value={30 * 24 * 60 * 60}>{t("duration30Days")}</option>
          </select>
        </label>
        <div className="share-limits-pair">
          <label className="share-field-label">
            <span>
              {t("maxVisits")} <small>({t("unlimitedZeroHint")})</small>
            </span>
            <input
              value={draft.maxVisits}
              min={0}
              type="number"
              onChange={(event) =>
                onDraft({ ...draft, maxVisits: Number(event.target.value) })
              }
            />
          </label>
          <label className="share-field-label">
            <span>
              {t("maxDownloads")} <small>({t("unlimitedZeroHint")})</small>
            </span>
            <input
              value={draft.maxDownloads}
              min={0}
              type="number"
              onChange={(event) =>
                onDraft({ ...draft, maxDownloads: Number(event.target.value) })
              }
            />
          </label>
        </div>
        <label className="check-row">
          <input
            type="checkbox"
            checked={draft.loginRequired}
            onChange={(event) =>
              onDraft({ ...draft, loginRequired: event.target.checked })
            }
          />
          {t("loginRequired")}
        </label>
      </div>
      <div className="button-row">
        <button
          className="primary-button"
          type="button"
          onClick={onCreate}
          disabled={!paste}
        >
          <Link2 size={16} aria-hidden="true" />
          {t("create")}
        </button>
        {token ? (
          <button type="button" onClick={onOpen}>
            {t("open")}
          </button>
        ) : null}
      </div>
      {token ? (
        <div className="share-box-result">
          <input
            aria-label={t("shareLinkLabel")}
            className="mono-url-input"
            readOnly
            value={fullShareUrl}
          />
          <ShareDeliveryExtras
            locale={locale}
            title={paste?.title}
            url={sharePath}
          />
        </div>
      ) : null}
      {access ? (
        <div className="share-preview">
          <article className="list-card">
            <div>
              <strong>{access.paste.title || t("sharedPaste")}</strong>
              <span>
                {access.share.visitCount} {t("visits")} ·{" "}
                {access.share.downloadCount} {t("downloads")}
              </span>
              <span>
                {access.paste.textPreview ||
                  `${access.paste.attachments.length} ${t("attachmentsCount")}`}
              </span>
            </div>
          </article>
          {access.paste.attachments.filter(
            (item) => item.scanStatus === "clean",
          ).length >= 2 ? (
            <a
              className="attachment-link archive-download-link"
              href={sharedArchiveDownloadPath(access.share.token)}
            >
              <span className="attachment-link-main">
                <Download aria-hidden="true" size={14} />
                <span>{t("downloadZip")}</span>
              </span>
            </a>
          ) : null}
          {access.paste.attachments.map((attachment) => (
            <AttachmentDownloadItem
              attachment={attachment}
              context="public"
              href={sharedAttachmentDownloadPath(
                access.share.token,
                attachment.id,
              )}
              icon="download"
              key={attachment.id}
              locale={locale}
            />
          ))}
        </div>
      ) : null}
    </Panel>
  );
}
