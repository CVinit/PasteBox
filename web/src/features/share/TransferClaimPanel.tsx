import { CheckCircle2, Download, Users } from "lucide-react";
import type { TransferAccess } from "../../api";
import type { TransferCopy } from "../../i18n/transferCopy";

export function TransferClaimPanel({
  busy,
  labels,
  onClaim,
  onComplete,
  transfer,
}: {
  busy: boolean;
  labels: TransferCopy;
  onClaim: () => void;
  onComplete: () => void;
  transfer: TransferAccess;
}) {
  const isText = transfer.kind === "text";
  const remaining = labels.claimRemaining.replace(
    "{count}",
    String(transfer.claimsRemaining),
  );
  return (
    <div className="transfer-claim-panel">
      <div className="transfer-claim-head">
        <Users size={16} aria-hidden="true" />
        <strong>{labels.claimTitle}</strong>
        <span>{remaining}</span>
      </div>
      {transfer.claimed ? (
        <>
          {!isText && transfer.claimExpiresAt ? (
            <p className="status-line">
              {labels.claimSessionUntil}{" "}
              {new Date(transfer.claimExpiresAt).toLocaleString()}
            </p>
          ) : null}
          {!isText ? (
            <button type="button" onClick={onComplete} disabled={busy}>
              <CheckCircle2 size={16} aria-hidden="true" />
              {labels.claimComplete}
            </button>
          ) : null}
        </>
      ) : transfer.claimsRemaining > 0 ? (
        <button type="button" onClick={onClaim} disabled={busy}>
          <Download size={16} aria-hidden="true" />
          {busy
            ? labels.claiming
            : isText
              ? labels.claimText
              : labels.claimFiles}
        </button>
      ) : (
        <p className="status-line">{labels.claimExhausted}</p>
      )}
    </div>
  );
}
