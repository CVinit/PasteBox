import {
  Download,
  FileText,
  LogOut,
  Send,
  ShieldCheck,
  Trash2,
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
      <section className="notice-card">
        <FileText size={18} aria-hidden="true" />
        <div>
          <strong>{t("accountRights")}</strong>
          <span>
            {t("accountRightsBody")}{" "}
            <a href="/legal/data-export">{t("dataExport")}</a>{" "}
            <a href="/legal/account-deletion">{t("accountDeletion")}</a>{" "}
            <a href="/legal/privacy">{t("privacy")}</a>{" "}
            <a href="/support">{t("supportIntake")}</a>
          </span>
        </div>
      </section>
      <section className="notice-card">
        <ShieldCheck size={18} aria-hidden="true" />
        <div>
          <strong>{t("linkedAccounts")}</strong>
          {linkedOAuthProviders.length > 0 ? (
            <span>
              {linkedOAuthProviders
                .map((provider) =>
                  provider === "google"
                    ? t("google")
                    : provider === "github"
                      ? t("github")
                      : provider,
                )
                .join(", ")}
            </span>
          ) : (
            <span>{t("noLinkedAccounts")}</span>
          )}
          {linkedOAuthProviders.length > 0 ? (
            <div className="button-row">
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
        </div>
      </section>
      <div className="form-grid">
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
        <button type="button" onClick={onUpdateProfile} disabled={busy}>
          {t("saveProfile")}
        </button>
      </div>
      <APITokensCard locale={locale} />
      <section className="notice-card session-card">
        <LogOut size={18} aria-hidden="true" />
        <div>
          <strong>{t("logoutAllDevices")}</strong>
          <span>{t("logoutAllDevicesDescription")}</span>
          <button type="button" onClick={onLogoutAll} disabled={busy}>
            <LogOut size={16} aria-hidden="true" />
            {t("logoutAllDevices")}
          </button>
        </div>
      </section>
      <div className="button-row">
        <button type="button" onClick={onExportData}>
          <Download size={16} aria-hidden="true" />
          {t("export")}
        </button>
        <button type="button" onClick={onRequestDelete}>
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
          type="button"
          onClick={onExecuteDelete}
          disabled={!user.deleteScheduledAt}
        >
          {t("deleteNow")}
        </button>
      </div>
      <div className="form-grid">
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
        <button
          type="button"
          onClick={() => onSubmitReport()}
          disabled={!reportDraft.target}
        >
          <Send size={16} aria-hidden="true" />
          {t("report")}
        </button>
      </div>
    </Panel>
  );
}

export default SettingsPanel;
