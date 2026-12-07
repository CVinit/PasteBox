import { useCallback, useEffect, useState } from "react";
import { Check, ClipboardCopy, KeyRound, Plus, Trash2 } from "lucide-react";
import {
  client,
  type APITokenScope,
  type APITokenView,
  type ApiError,
} from "../../api";
import { copyFor } from "../../i18n/copy";
import type { Locale } from "../../types";

export function APITokensCard({ locale }: { locale: Locale }) {
  const t = copyFor(locale);
  const [tokens, setTokens] = useState<APITokenView[]>([]);
  const [name, setName] = useState("");
  const [scope, setScope] = useState<APITokenScope>("send");
  const [expiresInSeconds, setExpiresInSeconds] = useState(30 * 24 * 3600);
  const [createdToken, setCreatedToken] = useState("");
  const [copied, setCopied] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const loadTokens = useCallback(async () => {
    try {
      const response = await client.apiTokens();
      setTokens(response.tokens);
      setError("");
    } catch {
      // Non-fatal during offline dev preview.
    }
  }, []);

  useEffect(() => {
    void loadTokens();
  }, [loadTokens]);

  async function handleCreate() {
    if (!name.trim() || busy) return;
    setBusy(true);
    setError("");
    try {
      const created = await client.createAPIToken({
        name: name.trim(),
        scope,
        expiresInSeconds,
      });
      setCreatedToken(created.token);
      setName("");
      await loadTokens();
    } catch (err) {
      setError((err as ApiError).message || t("requestFailed"));
    } finally {
      setBusy(false);
    }
  }

  async function handleRevoke(id: string) {
    setBusy(true);
    setError("");
    try {
      await client.revokeAPIToken(id);
      await loadTokens();
    } catch (err) {
      setError((err as ApiError).message || t("requestFailed"));
    } finally {
      setBusy(false);
    }
  }

  async function copyToken(value: string) {
    try {
      await navigator.clipboard?.writeText(value);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      // Ignore clipboard failures.
    }
  }

  const origin =
    typeof window !== "undefined"
      ? window.location.origin
      : "https://pastebox.example";

  return (
    <section className="settings-section-card api-tokens-card">
      <div className="settings-card-head">
        <KeyRound aria-hidden="true" size={18} />
        <div className="notice-card-copy">
          <strong>{t("apiTokensTitle")}</strong>
          <p>{t("apiTokensSubtitle")}</p>
        </div>
      </div>
      <div className="api-tokens-body">
        <div className="api-token-create-bar">
          <input
            maxLength={80}
            onChange={(event) => setName(event.target.value)}
            placeholder={t("apiTokenNamePlaceholder")}
            value={name}
          />
          <select
            aria-label="Token scope"
            onChange={(event) => setScope(event.target.value as APITokenScope)}
            value={scope}
          >
            <option value="send">{t("apiTokenScopeSend")}</option>
            <option value="read">{t("apiTokenScopeRead")}</option>
            <option value="full">{t("apiTokenScopeFull")}</option>
          </select>
          <select
            aria-label="Token expiration"
            onChange={(event) =>
              setExpiresInSeconds(Number(event.target.value))
            }
            value={expiresInSeconds}
          >
            <option value={7 * 24 * 3600}>{t("duration7Days")}</option>
            <option value={30 * 24 * 3600}>{t("duration30Days")}</option>
            <option value={180 * 24 * 3600}>{t("duration180Days")}</option>
            <option value={0}>365d / ∞</option>
          </select>
          <button
            className="primary-button"
            disabled={busy || !name.trim()}
            onClick={() => void handleCreate()}
            type="button"
          >
            <Plus aria-hidden="true" size={16} />
            {t("apiTokenCreate")}
          </button>
        </div>

        {createdToken ? (
          <div className="api-token-reveal" role="status">
            <strong>{t("apiTokenCreatedNotice")}</strong>
            <div className="guest-share-result">
              <input readOnly value={createdToken} />
              <button
                onClick={() => void copyToken(createdToken)}
                type="button"
              >
                {copied ? (
                  <Check aria-hidden="true" size={16} />
                ) : (
                  <ClipboardCopy aria-hidden="true" size={16} />
                )}
                {copied ? t("copiedToast") : t("copy")}
              </button>
            </div>
            <small className="api-token-cli">
              {t("apiTokenCliHint")}{" "}
              <code>{`pastebox send --url ${origin} --token ${createdToken} ./archive.tar.gz`}</code>
            </small>
          </div>
        ) : null}

        {error ? (
          <p className="status-line" role="alert">
            {error}
          </p>
        ) : null}

        {tokens.length === 0 ? (
          <span className="api-token-empty">{t("apiTokenEmpty")}</span>
        ) : (
          <div className="api-token-list">
            {tokens.map((item) => (
              <article className="list-card" key={item.id}>
                <div>
                  <strong>
                    {item.name} <code>{item.tokenPrefix}…</code>
                  </strong>
                  <span>
                    {item.scope === "full"
                      ? t("apiTokenScopeFull")
                      : item.scope === "read"
                        ? t("apiTokenScopeRead")
                        : t("apiTokenScopeSend")}
                    {" · "}
                    {item.lastUsedAt
                      ? `${t("apiTokenLastUsed")} ${new Date(item.lastUsedAt).toLocaleString()}`
                      : t("apiTokenNeverUsed")}
                  </span>
                </div>
                <button
                  disabled={busy}
                  onClick={() => void handleRevoke(item.id)}
                  type="button"
                >
                  <Trash2 aria-hidden="true" size={15} />
                  {t("apiTokenRevoke")}
                </button>
              </article>
            ))}
          </div>
        )}
      </div>
    </section>
  );
}
