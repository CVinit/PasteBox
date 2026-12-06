import { Clock3, RotateCcw } from "lucide-react";
import type { Paste } from "../../api";
import { copyFor } from "../../i18n/copy";
import { transferCopyFor } from "../../i18n/transferCopy";
import type { Locale } from "../../types";
import { Panel } from "../shared/Footers";
import { parseTagInput } from "../shared/transferHelpers";

export function PasteEditor({
  paste,
  draft,
  onDraft,
  onSave,
  tagLimit,
  canEditTags,
  tagsReadOnly,
  remoteNotice,
  onReloadRemote,
  onKeepRemote,
  locale,
}: {
  paste?: Paste;
  draft: { id: string; title: string; text: string; tags: string };
  onDraft: (value: {
    id: string;
    title: string;
    text: string;
    tags: string;
  }) => void;
  onSave: () => void;
  tagLimit: number;
  canEditTags: boolean;
  tagsReadOnly: boolean;
  remoteNotice: boolean;
  onReloadRemote: () => void;
  onKeepRemote: () => void;
  locale: Locale;
}) {
  const t = copyFor(locale);
  const transferLabels = transferCopyFor(locale);
  const tagCount = parseTagInput(draft.tags).length;
  const tagNote = canEditTags
    ? `${tagCount}/${tagLimit}`
    : tagsReadOnly
      ? t("tagReadOnly")
      : t("upgradeForTags");
  return (
    <Panel
      title={t("edit")}
      meta={paste ? paste.title || paste.id : t("noPasteSelected")}
    >
      <div className="form-grid single">
        <input
          value={draft.title}
          onChange={(event) => onDraft({ ...draft, title: event.target.value })}
          placeholder={t("title")}
          disabled={!paste}
        />
        <textarea
          value={draft.text}
          onChange={(event) => onDraft({ ...draft, text: event.target.value })}
          placeholder={t("text")}
          disabled={!paste}
        />
        <input
          value={draft.tags}
          onChange={(event) => onDraft({ ...draft, tags: event.target.value })}
          placeholder={t("tags")}
          disabled={!paste || !canEditTags}
        />
        <small className="tag-field-note">{tagNote}</small>
      </div>
      {remoteNotice ? (
        // A remote edit arrived while this draft holds unsaved changes. The
        // draft is kept and the user decides, because losing an edit is not
        // something a page may decide on its own.
        <div className="remote-draft-notice" role="status">
          <Clock3 size={16} aria-hidden="true" />
          <span>{transferLabels.remoteUpdated}</span>
          <button type="button" onClick={onReloadRemote}>
            <RotateCcw size={16} aria-hidden="true" />
            {transferLabels.remoteReload}
          </button>
          <button type="button" onClick={onKeepRemote}>
            {transferLabels.remoteKeep}
          </button>
        </div>
      ) : null}
      <button type="button" onClick={onSave} disabled={!paste}>
        {t("save")}
      </button>
    </Panel>
  );
}
