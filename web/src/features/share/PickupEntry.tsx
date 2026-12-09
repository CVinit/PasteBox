import { useState } from "react";
import { ArrowRight } from "lucide-react";
import { client, type ApiError } from "../../api";
import { transferCopyFor } from "../../i18n/transferCopy";
import type { Locale } from "../../types";
import {
  pickupCodeFromInput,
  shareTokenFromShareLink,
} from "../shared/transferHelpers";

export function PickupEntry({
  locale,
  autoFocus = false,
  highlighted = false,
}: {
  locale: Locale;
  autoFocus?: boolean;
  highlighted?: boolean;
}) {
  const labels = transferCopyFor(locale);
  const [value, setValue] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  // A pasted link already carries its token, so only a typed code needs a
  // lookup. Both end up on the same share page with the same password and
  // login rules.
  async function openEntry() {
    const token = shareTokenFromShareLink(value);
    if (token) {
      window.location.href = `/s/${encodeURIComponent(token)}`;
      return;
    }
    const code = pickupCodeFromInput(value);
    if (!code) {
      setMessage(labels.pickupInvalid);
      return;
    }
    setBusy(true);
    setMessage("");
    try {
      const resolved = await client.resolvePickupCode(code);
      window.location.href = `/s/${encodeURIComponent(resolved.token)}`;
    } catch (error) {
      const apiError = error as ApiError;
      setMessage(
        apiError.status === 429
          ? labels.pickupRateLimited
          : labels.pickupInvalid,
      );
    } finally {
      setBusy(false);
    }
  }

  return (
    <form
      className={
        highlighted ? "pickup-entry pickup-entry--highlighted" : "pickup-entry"
      }
      onSubmit={(event) => {
        event.preventDefault();
        void openEntry();
      }}
    >
      <div className="pickup-entry-heading">
        <strong>{labels.pickupTitle}</strong>
        <span>{labels.pickupHint}</span>
      </div>
      <div className="pickup-entry-row">
        <input
          aria-label={labels.pickupPlaceholder}
          autoCapitalize="characters"
          autoComplete="off"
          autoCorrect="off"
          autoFocus={autoFocus}
          className="pickup-code-field"
          placeholder={labels.pickupPlaceholder}
          spellCheck={false}
          value={value}
          onChange={(event) => {
            setValue(event.target.value);
            setMessage("");
          }}
        />
        <button
          className="primary-button"
          disabled={busy || !value.trim()}
          type="submit"
        >
          <span>{labels.pickupOpen}</span>
          <ArrowRight size={15} aria-hidden="true" />
        </button>
      </div>
      {message ? <p className="guest-status">{message}</p> : null}
    </form>
  );
}
