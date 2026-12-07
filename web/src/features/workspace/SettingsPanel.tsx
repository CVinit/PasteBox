import {
  Download,
  FileText,
  LogOut,
  Send,
  ShieldCheck,
  Trash2,
  UserCog,
} from "lucide-react";
import type { User } from "../../api";
import { copyFor } from "../../i18n/copy";
import { localeFor } from "../../i18n/locale";
import { supportedLocales, type Locale } from "../../types";
import { Panel } from "../shared/Footers";
import { APITokensCard } from "./APITokensCard";

export function SettingsPanel({
  user,
  locale,
  busy,
  profileDraft,
  reportDraft,
  onProfileDraft,
  onUpdateProfile,
  onUnlinkOAuth,
  onLogoutAll,
  onExportData,
  onRequestDelete,
  onCancelDelete,
  onExecuteDelete,
  onReportDraft,
  onSubmitReport,
}: {
  user: User;
  locale: Locale;
  busy: boolean;
  profileDraft: { displayName: string; language: Locale };
  reportDraft: { target: string; reason: string };
  onProfileDraft: (draft: { displayName: string; language: Locale }) => void;
  onUpdateProfile: () => void;
  onUnlinkOAuth: (provider: string) => void;
  onLogoutAll: () => void;
  onExportData: () => void;
  onRequestDelete: () => void;
  onCancelDelete: () => void;
  onExecuteDelete: () => void;
  onReportDraft: (draft: { target: string; reason: string }) => void;
  onSubmitReport: () => void;
}) {
  const t = copyFor(locale);
  const linkedOAuthProviders = user.oauthProviders ?? [];
  return (
    <Panel
      title={t("settings")}
      meta={
        user.deleteScheduledAt ? t("deletionScheduled") : t("accountActive")
      }
    >
      <section className="settings-section-card">
        <div className="settings-card-head">
          <UserCog size={18} aria-hidden="true" />
          <strong>{t("profileSectionTitle")}</strong>
        </div>
        <div className="form-grid">
          <label className="field-row">
            <span>{t("displayName")}</span>
            <input
              value={profileDraft.displayName}
              onChange={(event) =>
                onProfileDraft({
                  ...profileDraft,
                  displayName: event.target.value,
                })
              }
              placeholder={t("displayName")}
            />
          </label>
          <label className="field-row">
            <span>{t("switchLanguage")}</span>
            <select
              value={profileDraft.language}
              onChange={(event) =>
                onProfileDraft({
                  ...profileDraft,
                  language: localeFor(event.target.value),
                })
              }
            >
              {supportedLocales.map((option) => (
                <option value={option.value} key={option.value}>
                  {option.label}
                </option>
              ))}
            </select>
          </label>
        </div>
        <div className="settings-card-actions">
          <button
            className="primary-button"
            type="button"
            onClick={onUpdateProfile}
            disabled={busy}
          >
            {t("saveProfile")}
          </button>
        </div>
      </section>

      <section className="notice-card notice-card--split">
        <div className="notice-card-lead">
          <ShieldCheck size={18} aria-hidden="true" />
          <div className="notice-card-copy">
            <strong>{t("linkedAccounts")}</strong>
            <p>
              {linkedOAuthProviders.length > 0
                ? linkedOAuthProviders
                    .map((provider) =>
                      provider === "google"
                        ? t("google")
                        : provider === "github"
                          ? t("github")
                          : provider,
                    )
                    .join(", ")
                : t("noLinkedAccounts")}
            </p>
          </div>
        </div>
        {linkedOAuthProviders.length > 0 ? (
          <div className="button-row compact">
            {linkedOAuthProviders.map((provider) => (
              <button
                key={provider}
                type="button"
                onClick={() => onUnlinkOAuth(provider)}
                disabled={busy}
              >
                {provider === "google"
                  ? t("unlinkGoogle")
                  : provider === "github"
                    ? t("unlinkGithub")
                    : `${t("revoke")} ${provider}`}
              </button>
            ))}
          </div>
        ) : null}
      </section>

      <section className="notice-card notice-card--split">
        <div className="notice-card-lead">
          <LogOut size={18} aria-hidden="true" />
          <div className="notice-card-copy">
            <strong>{t("logoutAllDevices")}</strong>
            <p>{t("logoutAllDevicesDescription")}</p>
          </div>
        </div>
        <button type="button" onClick={onLogoutAll} disabled={busy}>
          <LogOut size={16} aria-hidden="true" />
          {t("logoutAllDevices")}
        </button>
      </section>

      <APITokensCard locale={locale} />

      <section className="settings-section-card">
        <div className="settings-card-head">
          <Send size={18} aria-hidden="true" />
          <strong>{t("reportSectionTitle")}</strong>
        </div>
        <div className="form-grid">
          <label className="field-row">
            <span>{t("reportTarget")}</span>
            <input
              value={reportDraft.target}
              onChange={(event) =>
                onReportDraft({
                  ...reportDraft,
                  target: event.target.value,
                })
              }
              placeholder={t("reportTarget")}
            />
          </label>
          <label className="field-row">
            <span>{t("reportReason")}</span>
            <input
              value={reportDraft.reason}
              onChange={(event) =>
                onReportDraft({
                  ...reportDraft,
                  reason: event.target.value,
                })
              }
              placeholder={t("reportReason")}
            />
          </label>
        </div>
        <div className="settings-card-actions">
          <button
            type="button"
            onClick={() => onSubmitReport()}
            disabled={!reportDraft.target}
          >
            <Send size={16} aria-hidden="true" />
            {t("report")}
          </button>
        </div>
      </section>

      <section className="settings-section-card settings-section-card--danger">
        <div className="settings-card-head">
          <FileText size={18} aria-hidden="true" />
          <strong>{t("dangerZoneTitle")}</strong>
        </div>
        <div className="notice-card-copy">
          <p>
            <strong>{t("accountRights")}:</strong> {t("accountRightsBody")}
          </p>
          <div className="policy-inline-links">
            <a href="/legal/data-export">{t("dataExport")}</a>
            <a href="/legal/account-deletion">{t("accountDeletion")}</a>
            <a href="/legal/privacy">{t("privacy")}</a>
            <a href="/support">{t("supportIntake")}</a>
          </div>
        </div>
        <div className="button-row">
          <button type="button" onClick={onExportData}>
            <Download size={16} aria-hidden="true" />
            {t("export")}
          </button>
          <button
            className="danger-ghost-button"
            type="button"
            onClick={onRequestDelete}
          >
            <Trash2 size={16} aria-hidden="true" />
            {t("deleteRequest")}
          </button>
          <button
            type="button"
            onClick={onCancelDelete}
            disabled={!user.deleteScheduledAt}
          >
            {t("cancelDelete")}
          </button>
          <button
            className="danger-button"
            type="button"
            onClick={onExecuteDelete}
            disabled={!user.deleteScheduledAt}
          >
            {t("deleteNow")}
          </button>
        </div>
      </section>
    </Panel>
  );
}

export default SettingsPanel;
