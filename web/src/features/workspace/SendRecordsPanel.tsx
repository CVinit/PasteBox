import { ClipboardCopy } from "lucide-react";
import type { TransferRecord } from "../../api";
import { copyFor } from "../../i18n/copy";
import { fillCopy, type TransferCopy } from "../../i18n/transferCopy";
import type { SyncConnection } from "../../statusSync";
import type { Locale } from "../../types";
import { Panel } from "../shared/Footers";
import { ConnectionBadge } from "../shared/TransferControls";
import {
  claimProgressLine,
  transferStateLabel,
} from "../shared/transferHelpers";

export function SendRecordsPanel({
  connection,
  labels,
  locale,
  onCopy,
  records,
  emptyMessage,
  canPrevious,
  canNext,
  onPrevious,
  onNext,
}: {
  connection: SyncConnection;
  labels: TransferCopy;
  locale: Locale;
  onCopy: (value: string) => void;
  records: TransferRecord[];
  emptyMessage?: string;
  canPrevious: boolean;
  canNext: boolean;
  onPrevious: () => void;
  onNext: () => void;
}) {
  const t = copyFor(locale);
  return (
    <Panel title={labels.recordsTitle} meta={`${records.length}`}>
      <div className="panel-toolbar">
        <ConnectionBadge connection={connection} labels={labels} />
        <button type="button" disabled={!canPrevious} onClick={onPrevious}>
          {labels.recordsPrevious}
        </button>
        <button type="button" disabled={!canNext} onClick={onNext}>
          {labels.recordsNext}
        </button>
      </div>
      {records.length === 0 ? (
        <p className="status-line">{emptyMessage || labels.recordsEmpty}</p>
      ) : (
        records.map((record) => (
          <article className="list-card" key={record.transferId}>
            <div>
              <strong>{record.title || labels.recordsText}</strong>
              <span>
                {record.itemCount > 0
                  ? fillCopy(labels.recordsFiles, { count: record.itemCount })
                  : labels.recordsText}
                {" · "}
                {claimProgressLine(
                  record.claimedCount,
                  record.claimQuota,
                  record.claimsRemaining,
                  labels,
                )}
              </span>
              <span>
                {transferStateLabel(record.state, labels)}
                {" · "}
                {t("expires")} {new Date(record.expiresAt).toLocaleString()}
              </span>
              {record.pickupCode ? (
                <span>
                  {labels.pickupCodeLabel} {record.pickupCode}
                </span>
              ) : null}
            </div>
            <button
              type="button"
              onClick={() => onCopy(record.shareUrl ?? "")}
              disabled={!record.shareUrl}
            >
              <ClipboardCopy size={16} aria-hidden="true" />
              {t("copy")}
            </button>
          </article>
        ))
      )}
    </Panel>
  );
}
