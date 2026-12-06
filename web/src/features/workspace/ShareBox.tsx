import { Download, Link2 } from "lucide-react";
import {
  sharedArchiveDownloadPath,
  sharedAttachmentDownloadPath,
  type Paste,
  type Share,
} from "../../api";
import { copyFor } from "../../i18n/copy";
import type { Locale, ShareDraft } from "../../types";
import { ShareDeliveryExtras } from "../shared/AppearanceControls";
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
  return (
    <Panel
      title={t("share")}
      meta={paste ? paste.title || paste.id : t("noPasteSelected")}
    >
      <div className="form-grid single">
        <input
          value={draft.password}
          onChange={(event) =>
            onDraft({ ...draft, password: event.target.value })
          }
          placeholder={t("password")}
        />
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
        <input
          value={draft.maxVisits}
          min={0}
          type="number"
          onChange={(event) =>
            onDraft({ ...draft, maxVisits: Number(event.target.value) })
          }
          placeholder={t("maxVisits")}
        />
        <input
          value={draft.maxDownloads}
          min={0}
          type="number"
          onChange={(event) =>
            onDraft({ ...draft, maxDownloads: Number(event.target.value) })
          }
          placeholder={t("maxDownloads")}
        />
        <select
          value={draft.expiresInSeconds}
          onChange={(event) =>
            onDraft({ ...draft, expiresInSeconds: Number(event.target.value) })
          }
        >
          <option value={24 * 60 * 60}>{t("duration24Hours")}</option>
          <option value={7 * 24 * 60 * 60}>{t("duration7Days")}</option>
          <option value={30 * 24 * 60 * 60}>{t("duration30Days")}</option>
        </select>
      </div>
      <div className="button-row">
        <button type="button" onClick={onCreate} disabled={!paste}>
          <Link2 size={16} aria-hidden="true" />
          {t("create")}
        </button>
        <button type="button" onClick={onOpen} disabled={!token}>
          {t("open")}
        </button>
      </div>
      {token ? (
        <>
          <code>{token}</code>
          <ShareDeliveryExtras
            locale={locale}
            title={paste?.title}
            url={`/s/${encodeURIComponent(token)}`}
          />
        </>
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
