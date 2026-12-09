import { useState } from "react";
import { ShieldCheck } from "lucide-react";
import { AdminSelect } from "../../AdminSelect";
import type {
  ManagedConfig,
  ManagedConfigView,
  ManagedSecretPatch,
} from "../../api";
import type { SaveResult, Translate } from "../../types";
import {
  AdminNumberField,
  ManagedSecretField,
  ManagedTextField,
  SaveFeedback,
} from "./AdminFields";

export const managedGroups: Array<{
  id: string;
  label: string;
  fields: (keyof ManagedConfig)[];
  secrets: (keyof ManagedSecretPatch)[];
}> = [
  {
    id: "site",
    label: "siteSettings",
    fields: ["site", "workerHeartbeatMaxAgeSeconds"],
    secrets: [],
  },
  {
    id: "storage",
    label: "objectStorage",
    fields: ["s3"],
    secrets: ["s3AccessKey", "s3SecretKey"],
  },
  {
    id: "mail",
    label: "mailService",
    fields: ["mailerProvider", "smtp", "devAuthTokens"],
    secrets: ["smtpPassword"],
  },
  {
    id: "auth",
    label: "oauthAndCaptcha",
    fields: ["googleOAuth", "githubOAuth", "turnstile"],
    secrets: ["googleClientSecret", "githubClientSecret", "turnstileSecretKey"],
  },
  {
    id: "scanner",
    label: "scannerAndNotifications",
    fields: ["scanner", "telegram"],
    secrets: ["telegramBotToken"],
  },
  {
    id: "payments",
    label: "paymentProviders",
    fields: ["stripeEnabled", "stripe", "epusdtEnabled", "epusdt"],
    secrets: ["stripeSecretKey", "stripeWebhookSecret", "epusdtSecretKey"],
  },
  {
    id: "seo",
    label: "seoAndAnalytics",
    fields: ["seo"],
    secrets: [],
  },
];

export function ManagedConfigEditor({
  view,
  secretDraft,
  t,
  onChange,
  onSecretChange,
  onSave,
  saveResults,
  busy,
}: {
  view: ManagedConfigView;
  secretDraft: ManagedSecretPatch;
  t: (key: string) => string;
  onChange: (config: ManagedConfig) => void;
  onSecretChange: (
    name: keyof ManagedSecretPatch,
    value: string | undefined,
  ) => void;
  onSave: (group: (typeof managedGroups)[number]) => void;
  saveResults: Record<string, SaveResult>;
  busy: boolean;
}) {
  const cfg = view.config;
  const [section, setSection] = useState("site");
  const group =
    managedGroups.find((entry) => entry.id === section) ?? managedGroups[0];
  const patch = (value: Partial<ManagedConfig>) =>
    onChange({ ...cfg, ...value });
  const secret = (label: string, name: keyof ManagedSecretPatch) => (
    <ManagedSecretField
      configured={Boolean(view.secrets[name])}
      draft={secretDraft}
      label={label}
      name={name}
      t={t}
      onChange={onSecretChange}
    />
  );

  return (
    <section className="admin-section admin-section--wide managed-config-editor">
      <h3>{t("applicationConfig")}</h3>
      <label className="field-row config-section-select">
        <span>{t("configSection")}</span>
        <AdminSelect
          label={t("configSection")}
          value={section}
          onChange={setSection}
          options={managedGroups.map((entry) => ({
            value: entry.id,
            label: t(entry.label),
          }))}
        />
      </label>
      <div className="managed-config-grid">
        <article className="admin-subcard" hidden={section !== "site"}>
          <div className="admin-card-head">
            <strong>{t("siteSettings")}</strong>
          </div>
          <div className="form-grid">
            <ManagedTextField
              label={t("applicationName")}
              value={cfg.site.appName}
              onChange={(appName) => patch({ site: { ...cfg.site, appName } })}
            />
            <ManagedTextField
              label={t("publicUrl")}
              type="url"
              value={cfg.site.publicUrl}
              onChange={(publicUrl) =>
                patch({ site: { ...cfg.site, publicUrl } })
              }
            />
            <ManagedTextField
              label={t("supportEmail")}
              type="email"
              value={cfg.site.supportEmail}
              onChange={(supportEmail) =>
                patch({ site: { ...cfg.site, supportEmail } })
              }
            />
            <ManagedTextField
              label={t("abuseEmail")}
              type="email"
              value={cfg.site.abuseEmail}
              onChange={(abuseEmail) =>
                patch({ site: { ...cfg.site, abuseEmail } })
              }
            />
            <label className="field-row field-row--wide">
              <span>{t("corsOrigins")}</span>
              <textarea
                value={cfg.site.corsAllowedOrigins.join("\n")}
                onChange={(event) =>
                  patch({
                    site: {
                      ...cfg.site,
                      corsAllowedOrigins: event.target.value
                        .split(/[\n,]+/)
                        .map((value) => value.trim())
                        .filter(Boolean),
                    },
                  })
                }
              />
            </label>
            <AdminNumberField
              label={t("workerHeartbeatMaxAge")}
              min={1}
              unitLabel={t("unitseconds")}
              value={cfg.workerHeartbeatMaxAgeSeconds}
              onChange={(workerHeartbeatMaxAgeSeconds) =>
                patch({ workerHeartbeatMaxAgeSeconds })
              }
            />
          </div>
        </article>

        <article className="admin-subcard" hidden={section !== "storage"}>
          <div className="admin-card-head">
            <strong>{t("objectStorage")}</strong>
            <div className="admin-toggle-bar">
              <label className="admin-toggle-pill">
                <input
                  checked={cfg.s3.usePathStyle}
                  type="checkbox"
                  onChange={(event) =>
                    patch({
                      s3: { ...cfg.s3, usePathStyle: event.target.checked },
                    })
                  }
                />
                <span>{t("pathStyle")}</span>
              </label>
            </div>
          </div>
          <div className="form-grid">
            <ManagedTextField
              label={t("endpoint")}
              type="url"
              value={cfg.s3.endpoint}
              onChange={(endpoint) => patch({ s3: { ...cfg.s3, endpoint } })}
            />
            <ManagedTextField
              label={t("bucket")}
              value={cfg.s3.bucket}
              onChange={(bucket) => patch({ s3: { ...cfg.s3, bucket } })}
            />
            <ManagedTextField
              label={t("region")}
              value={cfg.s3.region}
              onChange={(region) => patch({ s3: { ...cfg.s3, region } })}
            />
            {secret(t("accessKey"), "s3AccessKey")}
            {secret(t("secretKey"), "s3SecretKey")}
          </div>
        </article>

        <article className="admin-subcard" hidden={section !== "mail"}>
          <div className="admin-card-head">
            <strong>{t("mailService")}</strong>
          </div>
          <div className="form-grid">
            <label className="field-row">
              <span>{t("provider")}</span>
              <AdminSelect
                label={t("provider")}
                value={cfg.mailerProvider}
                onChange={(mailerProvider) => patch({ mailerProvider })}
                options={[
                  { value: "log", label: t("logMailer") },
                  { value: "smtp", label: "SMTP" },
                ]}
              />
            </label>
            <ManagedTextField
              label={t("smtpHost")}
              value={cfg.smtp.host}
              onChange={(host) => patch({ smtp: { ...cfg.smtp, host } })}
            />
            <AdminNumberField
              label={t("smtpPort")}
              min={1}
              unitLabel={t("port")}
              value={cfg.smtp.port}
              onChange={(port) => patch({ smtp: { ...cfg.smtp, port } })}
            />
            <ManagedTextField
              label={t("username")}
              value={cfg.smtp.username}
              onChange={(username) =>
                patch({ smtp: { ...cfg.smtp, username } })
              }
            />
            {secret(t("password"), "smtpPassword")}
            <ManagedTextField
              label={t("fromEmail")}
              type="email"
              value={cfg.smtp.fromEmail}
              onChange={(fromEmail) =>
                patch({ smtp: { ...cfg.smtp, fromEmail } })
              }
            />
            <ManagedTextField
              label={t("fromName")}
              value={cfg.smtp.fromName}
              onChange={(fromName) =>
                patch({ smtp: { ...cfg.smtp, fromName } })
              }
            />
            <label className="field-row">
              <span>{t("tlsMode")}</span>
              <AdminSelect
                label={t("tlsMode")}
                value={cfg.smtp.tlsMode}
                onChange={(tlsMode) =>
                  patch({ smtp: { ...cfg.smtp, tlsMode } })
                }
                options={[
                  { value: "none", label: t("disabled") },
                  { value: "starttls", label: "STARTTLS" },
                  { value: "tls", label: "TLS" },
                ]}
              />
            </label>
          </div>
        </article>

        <article className="admin-subcard" hidden={section !== "auth"}>
          <div className="admin-card-head">
            <strong>{t("oauthAndCaptcha")}</strong>
          </div>
          <div className="form-grid">
            <ManagedTextField
              label={`${t("google")} ${t("clientId")}`}
              value={cfg.googleOAuth.clientId}
              onChange={(clientId) =>
                patch({ googleOAuth: { ...cfg.googleOAuth, clientId } })
              }
            />
            {secret(
              `${t("google")} ${t("clientSecret")}`,
              "googleClientSecret",
            )}
            <ManagedTextField
              label={`${t("google")} ${t("redirectUrl")}`}
              type="url"
              value={cfg.googleOAuth.redirectUrl}
              onChange={(redirectUrl) =>
                patch({ googleOAuth: { ...cfg.googleOAuth, redirectUrl } })
              }
            />
            <ManagedTextField
              label={`${t("github")} ${t("clientId")}`}
              value={cfg.githubOAuth.clientId}
              onChange={(clientId) =>
                patch({ githubOAuth: { ...cfg.githubOAuth, clientId } })
              }
            />
            {secret(
              `${t("github")} ${t("clientSecret")}`,
              "githubClientSecret",
            )}
            <ManagedTextField
              label={`${t("github")} ${t("redirectUrl")}`}
              type="url"
              value={cfg.githubOAuth.redirectUrl}
              onChange={(redirectUrl) =>
                patch({ githubOAuth: { ...cfg.githubOAuth, redirectUrl } })
              }
            />
            <ManagedTextField
              label={t("turnstileSiteKey")}
              value={cfg.turnstile.siteKey}
              onChange={(siteKey) =>
                patch({ turnstile: { ...cfg.turnstile, siteKey } })
              }
            />
            {secret(t("turnstileSecretKey"), "turnstileSecretKey")}
            <ManagedTextField
              label={t("verifyUrl")}
              type="url"
              value={cfg.turnstile.verifyUrl}
              onChange={(verifyUrl) =>
                patch({ turnstile: { ...cfg.turnstile, verifyUrl } })
              }
            />
          </div>
        </article>

        <article className="admin-subcard" hidden={section !== "scanner"}>
          <div className="admin-card-head">
            <strong>{t("scannerAndNotifications")}</strong>
          </div>
          <div className="form-grid">
            <label className="field-row">
              <span>{t("scannerProvider")}</span>
              <AdminSelect
                label={t("scannerProvider")}
                value={cfg.scanner.provider}
                onChange={(provider) =>
                  patch({ scanner: { ...cfg.scanner, provider } })
                }
                options={[
                  { value: "heuristic", label: t("scannerHeuristic") },
                  { value: "clamav", label: "ClamAV" },
                ]}
              />
            </label>
            <ManagedTextField
              label={t("clamavAddress")}
              value={cfg.scanner.clamav.addr}
              onChange={(addr) =>
                patch({
                  scanner: {
                    ...cfg.scanner,
                    clamav: { ...cfg.scanner.clamav, addr },
                  },
                })
              }
            />
            <AdminNumberField
              label={t("scannerTimeout")}
              min={1}
              unitLabel={t("unitseconds")}
              value={cfg.scanner.clamav.timeout}
              onChange={(timeout) =>
                patch({
                  scanner: {
                    ...cfg.scanner,
                    clamav: { ...cfg.scanner.clamav, timeout },
                  },
                })
              }
            />
            <ManagedTextField
              label={t("telegramChatId")}
              value={cfg.telegram.chatId}
              onChange={(chatId) =>
                patch({ telegram: { ...cfg.telegram, chatId } })
              }
            />
            {secret(t("telegramBotToken"), "telegramBotToken")}
            <ManagedTextField
              label={t("apiBaseUrl")}
              type="url"
              value={cfg.telegram.apiBaseUrl}
              onChange={(apiBaseUrl) =>
                patch({ telegram: { ...cfg.telegram, apiBaseUrl } })
              }
            />
          </div>
        </article>

        <div className="managed-payments-stack" hidden={section !== "payments"}>
          <article className="admin-subcard">
            <div className="admin-card-head">
              <strong>Stripe</strong>
              <div className="admin-toggle-bar">
                <label className="admin-toggle-pill">
                  <input
                    checked={cfg.stripeEnabled}
                    type="checkbox"
                    onChange={(event) =>
                      patch({ stripeEnabled: event.target.checked })
                    }
                  />
                  <span>{t("enabled")}</span>
                </label>
              </div>
            </div>
            <div className="form-grid">
              {secret(`Stripe ${t("secretKey")}`, "stripeSecretKey")}
              {secret(`Stripe ${t("webhookSecret")}`, "stripeWebhookSecret")}
              <ManagedTextField
                label={`Stripe ${t("apiBaseUrl")}`}
                type="url"
                value={cfg.stripe.apiBaseUrl ?? ""}
                onChange={(apiBaseUrl) =>
                  patch({ stripe: { ...cfg.stripe, apiBaseUrl } })
                }
              />
              <label className="field-row field-row--wide">
                <span>Stripe {t("checkoutUrl")}</span>
                <textarea
                  value={cfg.stripe.checkoutUrlTemplate}
                  onChange={(event) =>
                    patch({
                      stripe: {
                        ...cfg.stripe,
                        checkoutUrlTemplate: event.target.value,
                      },
                    })
                  }
                />
              </label>
            </div>
          </article>
          <article className="admin-subcard">
            <div className="admin-card-head">
              <strong>Epusdt (USDT)</strong>
              <div className="admin-toggle-bar">
                <label className="admin-toggle-pill">
                  <input
                    checked={cfg.epusdtEnabled}
                    type="checkbox"
                    onChange={(event) =>
                      patch({ epusdtEnabled: event.target.checked })
                    }
                  />
                  <span>{t("enabled")}</span>
                </label>
              </div>
            </div>
            <div className="form-grid">
              <ManagedTextField
                label={`Epusdt ${t("merchantId")}`}
                value={cfg.epusdt.pid}
                onChange={(pid) => patch({ epusdt: { ...cfg.epusdt, pid } })}
              />
              {secret(`Epusdt ${t("secretKey")}`, "epusdtSecretKey")}
              <ManagedTextField
                label={`Epusdt ${t("apiBaseUrl")}`}
                type="url"
                value={cfg.epusdt.apiBaseUrl ?? ""}
                onChange={(apiBaseUrl) =>
                  patch({ epusdt: { ...cfg.epusdt, apiBaseUrl } })
                }
              />
              <ManagedTextField
                label={t("paymentAddress")}
                value={cfg.epusdt.address}
                onChange={(address) =>
                  patch({ epusdt: { ...cfg.epusdt, address } })
                }
              />
              <ManagedTextField
                label={t("chain")}
                value={cfg.epusdt.chain}
                onChange={(chain) =>
                  patch({ epusdt: { ...cfg.epusdt, chain } })
                }
              />
              <label className="field-row field-row--wide">
                <span>Epusdt {t("checkoutUrl")}</span>
                <textarea
                  value={cfg.epusdt.checkoutUrlTemplate}
                  onChange={(event) =>
                    patch({
                      epusdt: {
                        ...cfg.epusdt,
                        checkoutUrlTemplate: event.target.value,
                      },
                    })
                  }
                />
              </label>
            </div>
          </article>
        </div>

        <article className="admin-subcard" hidden={section !== "seo"}>
          <div className="admin-card-head">
            <strong>{t("seoAndAnalytics")}</strong>
          </div>
          <div className="form-grid">
            <ManagedTextField
              label={t("googleSiteVerification")}
              value={cfg.seo?.googleSiteVerification ?? ""}
              onChange={(googleSiteVerification) =>
                patch({ seo: { ...(cfg.seo ?? {}), googleSiteVerification } })
              }
            />
            <ManagedTextField
              label={t("bingSiteVerification")}
              value={cfg.seo?.bingSiteVerification ?? ""}
              onChange={(bingSiteVerification) =>
                patch({ seo: { ...(cfg.seo ?? {}), bingSiteVerification } })
              }
            />
            <ManagedTextField
              label={t("indexNowKey")}
              value={cfg.seo?.indexNowKey ?? ""}
              onChange={(indexNowKey) =>
                patch({ seo: { ...(cfg.seo ?? {}), indexNowKey } })
              }
            />
            <ManagedTextField
              label={t("ga4MeasurementId")}
              value={cfg.seo?.ga4MeasurementId ?? ""}
              onChange={(ga4MeasurementId) =>
                patch({ seo: { ...(cfg.seo ?? {}), ga4MeasurementId } })
              }
            />
            <ManagedTextField
              label={t("cloudflareBeaconToken")}
              value={cfg.seo?.cloudflareBeaconToken ?? ""}
              onChange={(cloudflareBeaconToken) =>
                patch({ seo: { ...(cfg.seo ?? {}), cloudflareBeaconToken } })
              }
            />
          </div>
        </article>
      </div>
      <div className="admin-save-bar">
        <button
          className="primary-button"
          type="button"
          onClick={() => onSave(group)}
          disabled={busy}
        >
          <ShieldCheck size={16} aria-hidden="true" />
          {t("saveApplicationConfig")}
        </button>
        <SaveFeedback result={saveResults[`managed-${group.id}`]} />
      </div>
    </section>
  );
}
