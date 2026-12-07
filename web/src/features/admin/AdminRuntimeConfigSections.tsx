import { ShieldCheck } from "lucide-react";
import { AdminSelect } from "../../AdminSelect";
import type {
  LogLevel,
  ManagedConfig,
  ManagedSecretPatch,
  RuntimeConfig,
} from "../../api";
import {
  logLevelOptions,
  type AdminData,
  type AdminTab,
  type SaveResult,
  type SizeUnit,
  type TimeUnit,
  type Translate,
} from "../../types";
import { domainListText, parseDomainList } from "../shared/transferHelpers";
import {
  AdminNumberField,
  AdminSizeField,
  AdminTimeField,
  ManagedSecretField,
  ManagedTextField,
  SaveFeedback,
} from "./AdminFields";

export function AdminRuntimeConfigSections({
  adminData,
  adminTab,
  busy,
  managedSecretDraft,
  saveResults,
  t,
  adminSizeUnitFor,
  adminTimeUnitFor,
  setAdminSizeUnit,
  setAdminTimeUnit,
  toggleGuestUploads,
  toggleRuntimeAlerts,
  updateRuntimeGuestConfig,
  updateRuntimeLogLevel,
  updateRuntimeAlertConfig,
  updateRuntimeRegistrationConfig,
  updateRuntimeRateLimitConfig,
  updateManagedTurnstile,
  updateManagedSecret,
  saveRuntimeConfig,
}: {
  adminData: AdminData;
  adminTab: AdminTab;
  busy: boolean;
  managedSecretDraft: ManagedSecretPatch;
  saveResults: Record<string, SaveResult>;
  t: Translate;
  adminSizeUnitFor: (key: string, valueBytes: number) => SizeUnit;
  adminTimeUnitFor: (key: string, valueSeconds: number) => TimeUnit;
  setAdminSizeUnit: (key: string, unit: SizeUnit) => void;
  setAdminTimeUnit: (key: string, unit: TimeUnit) => void;
  toggleGuestUploads: () => Promise<void>;
  toggleRuntimeAlerts: () => Promise<void>;
  updateRuntimeGuestConfig: (
    patch: Partial<RuntimeConfig["guestUploads"]>,
  ) => void;
  updateRuntimeLogLevel: (level: LogLevel) => void;
  updateRuntimeAlertConfig: (patch: Partial<RuntimeConfig["alerts"]>) => void;
  updateRuntimeRegistrationConfig: (
    patch: Partial<RuntimeConfig["registration"]>,
  ) => void;
  updateRuntimeRateLimitConfig: (
    patch: Partial<RuntimeConfig["rateLimits"]>,
  ) => void;
  updateManagedTurnstile: (patch: Partial<ManagedConfig["turnstile"]>) => void;
  updateManagedSecret: (
    name: keyof ManagedSecretPatch,
    value: string | undefined,
  ) => void;
  saveRuntimeConfig: () => Promise<void>;
}) {
  return (
    <>
      {adminTab === "guest" ? (
        <section className="admin-section admin-section--wide">
          <div className="admin-card-head">
            <h3>{t("guestUploads")}</h3>
            <div className="admin-toggle-bar">
              <label className="admin-toggle-pill">
                <input
                  checked={
                    adminData.runtimeConfig?.guestUploads.enabled ?? false
                  }
                  type="checkbox"
                  onChange={() => void toggleGuestUploads()}
                />
                <span>{t("enabled")}</span>
              </label>
              <label className="admin-toggle-pill">
                <input
                  checked={
                    adminData.runtimeConfig?.guestUploads.requireTurnstile ??
                    false
                  }
                  type="checkbox"
                  onChange={(event) =>
                    updateRuntimeGuestConfig({
                      requireTurnstile: event.target.checked,
                    })
                  }
                />
                <span>{t("requireTurnstile")}</span>
              </label>
            </div>
          </div>
          <div className="form-grid">
            <AdminTimeField
              label={t("retentionSeconds")}
              minSeconds={1}
              t={t}
              unit={adminTimeUnitFor(
                "guest.retentionSeconds",
                adminData.runtimeConfig?.guestUploads.retentionSeconds ?? 0,
              )}
              valueSeconds={
                adminData.runtimeConfig?.guestUploads.retentionSeconds ?? 0
              }
              onChangeSeconds={(value) =>
                updateRuntimeGuestConfig({
                  retentionSeconds: value,
                })
              }
              onUnitChange={(unit) =>
                setAdminTimeUnit("guest.retentionSeconds", unit)
              }
            />
            <AdminNumberField
              label={t("activePasteLimitShort")}
              min={1}
              unitLabel={t("unitItems")}
              value={
                adminData.runtimeConfig?.guestUploads.activePasteLimit ?? 0
              }
              onChange={(value) =>
                updateRuntimeGuestConfig({
                  activePasteLimit: value,
                })
              }
            />
            <AdminSizeField
              label={t("activeStorageLimit")}
              minBytes={1}
              t={t}
              unit={adminSizeUnitFor(
                "guest.activeStorageBytes",
                adminData.runtimeConfig?.guestUploads.activeStorageBytes ?? 0,
              )}
              valueBytes={
                adminData.runtimeConfig?.guestUploads.activeStorageBytes ?? 0
              }
              onChangeBytes={(value) =>
                updateRuntimeGuestConfig({
                  activeStorageBytes: value,
                })
              }
              onUnitChange={(unit) =>
                setAdminSizeUnit("guest.activeStorageBytes", unit)
              }
            />
            <AdminSizeField
              label={t("singleTextLimit")}
              minBytes={1}
              t={t}
              unit={adminSizeUnitFor(
                "guest.singleTextBytes",
                adminData.runtimeConfig?.guestUploads.singleTextBytes ?? 0,
              )}
              valueBytes={
                adminData.runtimeConfig?.guestUploads.singleTextBytes ?? 0
              }
              onChangeBytes={(value) =>
                updateRuntimeGuestConfig({
                  singleTextBytes: value,
                })
              }
              onUnitChange={(unit) =>
                setAdminSizeUnit("guest.singleTextBytes", unit)
              }
            />
            <AdminSizeField
              label={t("singleFileLimit")}
              minBytes={1}
              t={t}
              unit={adminSizeUnitFor(
                "guest.singleFileBytes",
                adminData.runtimeConfig?.guestUploads.singleFileBytes ?? 0,
              )}
              valueBytes={
                adminData.runtimeConfig?.guestUploads.singleFileBytes ?? 0
              }
              onChangeBytes={(value) =>
                updateRuntimeGuestConfig({
                  singleFileBytes: value,
                })
              }
              onUnitChange={(unit) =>
                setAdminSizeUnit("guest.singleFileBytes", unit)
              }
            />
            <AdminSizeField
              label={t("singlePasteLimit")}
              minBytes={1}
              t={t}
              unit={adminSizeUnitFor(
                "guest.singlePasteBytes",
                adminData.runtimeConfig?.guestUploads.singlePasteBytes ?? 0,
              )}
              valueBytes={
                adminData.runtimeConfig?.guestUploads.singlePasteBytes ?? 0
              }
              onChangeBytes={(value) =>
                updateRuntimeGuestConfig({
                  singlePasteBytes: value,
                })
              }
              onUnitChange={(unit) =>
                setAdminSizeUnit("guest.singlePasteBytes", unit)
              }
            />
            <AdminNumberField
              label={t("attachmentsPerPaste")}
              min={1}
              unitLabel={t("unitFiles")}
              value={
                adminData.runtimeConfig?.guestUploads
                  .attachmentsPerPasteLimit ?? 0
              }
              onChange={(value) =>
                updateRuntimeGuestConfig({
                  attachmentsPerPasteLimit: value,
                })
              }
            />
            <AdminSizeField
              label={t("dailyUploadLimit")}
              minBytes={1}
              t={t}
              unit={adminSizeUnitFor(
                "guest.dailyUploadBytes",
                adminData.runtimeConfig?.guestUploads.dailyUploadBytes ?? 0,
              )}
              valueBytes={
                adminData.runtimeConfig?.guestUploads.dailyUploadBytes ?? 0
              }
              onChangeBytes={(value) =>
                updateRuntimeGuestConfig({
                  dailyUploadBytes: value,
                })
              }
              onUnitChange={(unit) =>
                setAdminSizeUnit("guest.dailyUploadBytes", unit)
              }
            />
            <AdminSizeField
              label={t("dailyShareDownloadLimit")}
              minBytes={0}
              t={t}
              unit={adminSizeUnitFor(
                "guest.dailyShareDownloadBytes",
                adminData.runtimeConfig?.guestUploads.dailyShareDownloadBytes ??
                  0,
              )}
              valueBytes={
                adminData.runtimeConfig?.guestUploads.dailyShareDownloadBytes ??
                0
              }
              onChangeBytes={(value) =>
                updateRuntimeGuestConfig({
                  dailyShareDownloadBytes: value,
                })
              }
              onUnitChange={(unit) =>
                setAdminSizeUnit("guest.dailyShareDownloadBytes", unit)
              }
            />
          </div>
          <div className="admin-save-bar">
            <button
              className="primary-button"
              type="button"
              disabled={busy}
              onClick={() => void saveRuntimeConfig()}
            >
              <ShieldCheck size={16} aria-hidden="true" />
              {t("saveRuntimeConfig")}
            </button>
            <SaveFeedback result={saveResults[`runtime-${adminTab}`]} />
          </div>
        </section>
      ) : null}
      {adminTab === "services" ? (
        <section className="admin-section admin-section--wide">
          <h3>{t("runtimeConfig")}</h3>
          <article className="admin-subcard">
            <div className="admin-card-head">
              <strong>{t("processLogs")}</strong>
            </div>
            <div className="admin-single-field">
              <label className="field-row">
                <span>{t("logLevel")}</span>
                <AdminSelect
                  label={t("logLevel")}
                  value={adminData.runtimeConfig?.logLevel ?? "info"}
                  onChange={updateRuntimeLogLevel}
                  options={logLevelOptions.map((level) => ({
                    value: level,
                    label: t(
                      `logLevel${level.charAt(0).toUpperCase() + level.slice(1)}`,
                    ),
                  }))}
                />
              </label>
            </div>
          </article>
          <article className="admin-subcard">
            <div className="admin-card-head">
              <strong>{t("telegramAlerts")}</strong>
              <div className="admin-toggle-bar">
                <label className="admin-toggle-pill">
                  <input
                    checked={adminData.runtimeConfig?.alerts.enabled ?? false}
                    type="checkbox"
                    onChange={() => void toggleRuntimeAlerts()}
                  />
                  <span>{t("enabled")}</span>
                </label>
                <label className="admin-toggle-pill">
                  <input
                    checked={
                      adminData.runtimeConfig?.alerts.telegramEnabled ?? false
                    }
                    type="checkbox"
                    onChange={(event) =>
                      updateRuntimeAlertConfig({
                        telegramEnabled: event.target.checked,
                      })
                    }
                  />
                  <span>{t("telegramDelivery")}</span>
                </label>
                <label className="admin-toggle-pill">
                  <input
                    checked={adminData.runtimeConfig?.alerts.silent ?? false}
                    type="checkbox"
                    onChange={(event) =>
                      updateRuntimeAlertConfig({
                        silent: event.target.checked,
                      })
                    }
                  />
                  <span>{t("silentAlert")}</span>
                </label>
              </div>
            </div>
            <div className="form-grid">
              <AdminTimeField
                label={t("cooldownSeconds")}
                minSeconds={1}
                t={t}
                unit={adminTimeUnitFor(
                  "alerts.cooldownSeconds",
                  adminData.runtimeConfig?.alerts.cooldownSeconds ?? 0,
                )}
                valueSeconds={
                  adminData.runtimeConfig?.alerts.cooldownSeconds ?? 0
                }
                onChangeSeconds={(value) =>
                  updateRuntimeAlertConfig({
                    cooldownSeconds: value,
                  })
                }
                onUnitChange={(unit) =>
                  setAdminTimeUnit("alerts.cooldownSeconds", unit)
                }
              />
              <AdminNumberField
                label={t("cpuThreshold")}
                min={1}
                step={0.1}
                unitLabel={t("unitPercent")}
                value={adminData.runtimeConfig?.alerts.cpuPercentThreshold ?? 0}
                onChange={(value) =>
                  updateRuntimeAlertConfig({
                    cpuPercentThreshold: value,
                  })
                }
              />
              <AdminNumberField
                label={t("memoryThreshold")}
                min={1}
                step={0.1}
                unitLabel={t("unitPercent")}
                value={
                  adminData.runtimeConfig?.alerts.memoryPercentThreshold ?? 0
                }
                onChange={(value) =>
                  updateRuntimeAlertConfig({
                    memoryPercentThreshold: value,
                  })
                }
              />
              <AdminNumberField
                label={t("diskThreshold")}
                min={1}
                step={0.1}
                unitLabel={t("unitPercent")}
                value={
                  adminData.runtimeConfig?.alerts.diskPercentThreshold ?? 0
                }
                onChange={(value) =>
                  updateRuntimeAlertConfig({
                    diskPercentThreshold: value,
                  })
                }
              />
              <AdminSizeField
                label={t("objectStorageThreshold")}
                minBytes={0}
                t={t}
                unit={adminSizeUnitFor(
                  "alerts.objectStorageBytesThreshold",
                  adminData.runtimeConfig?.alerts.objectStorageBytesThreshold ??
                    0,
                )}
                valueBytes={
                  adminData.runtimeConfig?.alerts.objectStorageBytesThreshold ??
                  0
                }
                onChangeBytes={(value) =>
                  updateRuntimeAlertConfig({
                    objectStorageBytesThreshold: value,
                  })
                }
                onUnitChange={(unit) =>
                  setAdminSizeUnit("alerts.objectStorageBytesThreshold", unit)
                }
              />
              <AdminNumberField
                label={t("scanFailureThreshold")}
                min={0}
                unitLabel={t("unitItems")}
                value={
                  adminData.runtimeConfig?.alerts.scanFailureDepthThreshold ?? 0
                }
                onChange={(value) =>
                  updateRuntimeAlertConfig({
                    scanFailureDepthThreshold: value,
                  })
                }
              />
              <AdminNumberField
                label={t("failedJobThreshold")}
                min={0}
                unitLabel={t("unitItems")}
                value={
                  adminData.runtimeConfig?.alerts.failedJobDepthThreshold ?? 0
                }
                onChange={(value) =>
                  updateRuntimeAlertConfig({
                    failedJobDepthThreshold: value,
                  })
                }
              />
              <AdminNumberField
                label={t("failedMailThreshold")}
                min={0}
                unitLabel={t("unitItems")}
                value={
                  adminData.runtimeConfig?.alerts.mailFailedDepthThreshold ?? 0
                }
                onChange={(value) =>
                  updateRuntimeAlertConfig({
                    mailFailedDepthThreshold: value,
                  })
                }
              />
              <AdminNumberField
                label={t("openReportThreshold")}
                min={0}
                unitLabel={t("unitItems")}
                value={
                  adminData.runtimeConfig?.alerts.reportsOpenThreshold ?? 0
                }
                onChange={(value) =>
                  updateRuntimeAlertConfig({
                    reportsOpenThreshold: value,
                  })
                }
              />
            </div>
          </article>
          <div className="admin-save-bar">
            <button
              className="primary-button"
              type="button"
              disabled={busy}
              onClick={() => void saveRuntimeConfig()}
            >
              <ShieldCheck size={16} aria-hidden="true" />
              {t("saveRuntimeConfig")}
            </button>
            <SaveFeedback result={saveResults[`runtime-${adminTab}`]} />
          </div>
        </section>
      ) : null}
      {adminTab === "security" ? (
        <section className="admin-section admin-section--wide">
          <article className="admin-subcard">
            <div className="admin-card-head">
              <h3>{t("registrationSecurity")}</h3>
              <div className="admin-toggle-bar">
                <label className="admin-toggle-pill">
                  <input
                    checked={
                      adminData.runtimeConfig?.registration
                        .requireEmailVerification ?? false
                    }
                    type="checkbox"
                    onChange={(event) =>
                      updateRuntimeRegistrationConfig({
                        requireEmailVerification: event.target.checked,
                      })
                    }
                  />
                  <span>{t("requireEmailVerification")}</span>
                </label>
                <label className="admin-toggle-pill">
                  <input
                    checked={
                      adminData.runtimeConfig?.registration.requireTurnstile ??
                      false
                    }
                    type="checkbox"
                    onChange={(event) =>
                      updateRuntimeRegistrationConfig({
                        requireTurnstile: event.target.checked,
                      })
                    }
                  />
                  <span>{t("requireTurnstile")}</span>
                </label>
              </div>
            </div>
            <div className="form-grid">
              <label className="field-row field-row--wide">
                <span>{t("allowedEmailDomains")}</span>
                <textarea
                  placeholder={t("allowedEmailDomainsPlaceholder")}
                  value={domainListText(
                    adminData.runtimeConfig?.registration.allowedDomains ?? [],
                  )}
                  onChange={(event) =>
                    updateRuntimeRegistrationConfig({
                      allowedDomains: parseDomainList(event.target.value),
                    })
                  }
                />
              </label>
              {adminData.managedConfig ? (
                <>
                  <ManagedTextField
                    label={t("turnstileSiteKey")}
                    value={adminData.managedConfig.config.turnstile.siteKey}
                    onChange={(siteKey) => updateManagedTurnstile({ siteKey })}
                  />
                  <ManagedSecretField
                    label={t("turnstileSecretKey")}
                    name="turnstileSecretKey"
                    configured={
                      adminData.managedConfig.secrets.turnstileSecretKey
                    }
                    draft={managedSecretDraft}
                    t={t}
                    onChange={updateManagedSecret}
                  />
                </>
              ) : null}
            </div>
          </article>
          <article className="admin-subcard">
            <div className="admin-card-head">
              <strong>{t("rateLimits")}</strong>
              <div className="admin-toggle-bar">
                <label className="admin-toggle-pill">
                  <input
                    checked={
                      adminData.runtimeConfig?.rateLimits.enabled ?? false
                    }
                    type="checkbox"
                    onChange={(event) =>
                      updateRuntimeRateLimitConfig({
                        enabled: event.target.checked,
                      })
                    }
                  />
                  <span>{t("enabled")}</span>
                </label>
              </div>
            </div>
            <div className="form-grid">
              <AdminTimeField
                label={t("rateLimitWindow")}
                minSeconds={1}
                t={t}
                unit={adminTimeUnitFor(
                  "rate.windowSeconds",
                  adminData.runtimeConfig?.rateLimits.windowSeconds ?? 0,
                )}
                valueSeconds={
                  adminData.runtimeConfig?.rateLimits.windowSeconds ?? 0
                }
                onChangeSeconds={(value) =>
                  updateRuntimeRateLimitConfig({
                    windowSeconds: value,
                  })
                }
                onUnitChange={(unit) =>
                  setAdminTimeUnit("rate.windowSeconds", unit)
                }
              />
              <AdminNumberField
                label={t("emailVerificationLimit")}
                min={1}
                unitLabel={t("unitRequests")}
                value={
                  adminData.runtimeConfig?.rateLimits.emailVerificationLimit ??
                  0
                }
                onChange={(value) =>
                  updateRuntimeRateLimitConfig({
                    emailVerificationLimit: value,
                  })
                }
              />
              <AdminNumberField
                label={t("registerLimit")}
                min={1}
                unitLabel={t("unitRequests")}
                value={adminData.runtimeConfig?.rateLimits.registerLimit ?? 0}
                onChange={(value) =>
                  updateRuntimeRateLimitConfig({
                    registerLimit: value,
                  })
                }
              />
              <AdminNumberField
                label={t("loginLimit")}
                min={1}
                unitLabel={t("unitRequests")}
                value={adminData.runtimeConfig?.rateLimits.loginLimit ?? 0}
                onChange={(value) =>
                  updateRuntimeRateLimitConfig({
                    loginLimit: value,
                  })
                }
              />
              <AdminNumberField
                label={t("writeLimit")}
                min={1}
                unitLabel={t("unitRequests")}
                value={adminData.runtimeConfig?.rateLimits.writeLimit ?? 0}
                onChange={(value) =>
                  updateRuntimeRateLimitConfig({
                    writeLimit: value,
                  })
                }
              />
              <AdminNumberField
                label={t("uploadLimit")}
                min={1}
                unitLabel={t("unitRequests")}
                value={adminData.runtimeConfig?.rateLimits.uploadLimit ?? 0}
                onChange={(value) =>
                  updateRuntimeRateLimitConfig({
                    uploadLimit: value,
                  })
                }
              />
              <AdminNumberField
                label={t("shareCreateLimit")}
                min={1}
                unitLabel={t("unitRequests")}
                value={
                  adminData.runtimeConfig?.rateLimits.shareCreateLimit ?? 0
                }
                onChange={(value) =>
                  updateRuntimeRateLimitConfig({
                    shareCreateLimit: value,
                  })
                }
              />
              <AdminNumberField
                label={t("shareAccessLimit")}
                min={1}
                unitLabel={t("unitRequests")}
                value={
                  adminData.runtimeConfig?.rateLimits.shareAccessLimit ?? 0
                }
                onChange={(value) =>
                  updateRuntimeRateLimitConfig({
                    shareAccessLimit: value,
                  })
                }
              />
              <AdminNumberField
                label={t("downloadLimit")}
                min={1}
                unitLabel={t("unitRequests")}
                value={adminData.runtimeConfig?.rateLimits.downloadLimit ?? 0}
                onChange={(value) =>
                  updateRuntimeRateLimitConfig({
                    downloadLimit: value,
                  })
                }
              />
              <AdminNumberField
                label={t("webhookLimit")}
                min={1}
                unitLabel={t("unitRequests")}
                value={adminData.runtimeConfig?.rateLimits.webhookLimit ?? 0}
                onChange={(value) =>
                  updateRuntimeRateLimitConfig({
                    webhookLimit: value,
                  })
                }
              />
            </div>
          </article>
          <div className="admin-save-bar">
            <button
              className="primary-button"
              type="button"
              disabled={busy}
              onClick={() => void saveRuntimeConfig()}
            >
              <ShieldCheck size={16} aria-hidden="true" />
              {t("saveRuntimeConfig")}
            </button>
            <SaveFeedback result={saveResults[`runtime-${adminTab}`]} />
          </div>
        </section>
      ) : null}
    </>
  );
}
