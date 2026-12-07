import { Archive, Ban, ShieldCheck, Undo2 } from "lucide-react";
import { AdminSelect } from "../../AdminSelect";
import type { PlanCatalog, Price, RedemptionBatch } from "../../api";
import type {
  AdminData,
  RedemptionDraft,
  SaveResult,
  SizeUnit,
  TimeUnit,
  Translate,
} from "../../types";
import {
  AdminNumberField,
  AdminSizeField,
  AdminTimeField,
  SaveFeedback,
} from "./AdminFields";

export function AdminCatalogSection({
  adminData,
  busy,
  catalog,
  catalogPlanId,
  catalogPriceId,
  catalogSection,
  redemptionDraft,
  saveResults,
  t,
  adminSizeUnitFor,
  adminTimeUnitFor,
  setAdminSizeUnit,
  setAdminTimeUnit,
  setCatalogPlanId,
  setCatalogPriceId,
  setCatalogSection,
  setRedemptionDraft,
  savePricingVisibility,
  updateCatalogPlan,
  updateCatalogPrice,
  saveAdminCatalog,
  createRedemptionBatch,
  toggleRedemptionBatch,
}: {
  adminData: AdminData;
  busy: boolean;
  catalog: PlanCatalog | null;
  catalogPlanId: string;
  catalogPriceId: string;
  catalogSection: "plans" | "prices" | "redemptions";
  redemptionDraft: RedemptionDraft;
  saveResults: Record<string, SaveResult>;
  t: Translate;
  adminSizeUnitFor: (key: string, valueBytes: number) => SizeUnit;
  adminTimeUnitFor: (key: string, valueSeconds: number) => TimeUnit;
  setAdminSizeUnit: (key: string, unit: SizeUnit) => void;
  setAdminTimeUnit: (key: string, unit: TimeUnit) => void;
  setCatalogPlanId: (id: string) => void;
  setCatalogPriceId: (id: string) => void;
  setCatalogSection: (section: "plans" | "prices" | "redemptions") => void;
  setRedemptionDraft: (
    updater: (previous: RedemptionDraft) => RedemptionDraft,
  ) => void;
  savePricingVisibility: (visible: boolean) => Promise<void>;
  updateCatalogPlan: (
    planId: string,
    patch: Partial<PlanCatalog["plans"][number]>,
  ) => void;
  updateCatalogPrice: (priceId: string, patch: Partial<Price>) => void;
  saveAdminCatalog: (kind: "plans" | "prices", id: string) => Promise<void>;
  createRedemptionBatch: () => Promise<void>;
  toggleRedemptionBatch: (batch: RedemptionBatch) => Promise<void>;
}) {
  return (
    <>
      <section className="admin-section admin-pricing-visibility">
        <div>
          <h3>{t("pricingVisibility")}</h3>
          <p>{t("pricingVisibilityDescription")}</p>
        </div>
        <label className="admin-switch">
          <input
            type="checkbox"
            role="switch"
            aria-label={t("pricingVisibility")}
            checked={
              !(
                adminData.runtimeConfig?.pricingHidden ??
                catalog?.pricingVisible === false
              )
            }
            disabled={busy || !adminData.runtimeConfig}
            onChange={(event) => {
              void savePricingVisibility(event.target.checked);
            }}
          />
          <span>
            {t(adminData.runtimeConfig?.pricingHidden ? "disabled" : "enabled")}
          </span>
        </label>
        <SaveFeedback result={saveResults["pricing-visibility"]} />
      </section>
      <section className="admin-section admin-section--wide">
        <h3>{t("planCatalog")}</h3>
        <div
          className="catalog-tabs"
          role="tablist"
          aria-label={t("planCatalog")}
        >
          {(["plans", "prices", "redemptions"] as const).map((section) => (
            <button
              type="button"
              role="tab"
              key={section}
              aria-selected={catalogSection === section}
              className={catalogSection === section ? "active" : ""}
              onClick={() => setCatalogSection(section)}
            >
              {t(
                section === "plans"
                  ? "planLimits"
                  : section === "prices"
                    ? "priceSettings"
                    : "redemptionCodes",
              )}
            </button>
          ))}
        </div>
        {catalogSection === "plans" ? (
          <label className="field-row config-section-select">
            <span>{t("choosePlan")}</span>
            <AdminSelect
              label={t("choosePlan")}
              value={catalogPlanId}
              onChange={setCatalogPlanId}
              options={(catalog?.plans ?? []).map((plan) => ({
                value: plan.id,
                label: plan.name,
              }))}
            />
          </label>
        ) : null}
        {catalogSection === "plans"
          ? (catalog?.plans ?? [])
              .filter((plan) => plan.id === catalogPlanId)
              .map((plan) => (
                <article className="admin-subcard" key={plan.id}>
                  <div className="admin-card-head">
                    <strong>{plan.name || plan.id}</strong>
                  </div>
                  <div className="form-grid">
                    <label className="field-row">
                      <span>{t("title")}</span>
                      <input
                        value={plan.name}
                        onChange={(event) =>
                          updateCatalogPlan(plan.id, {
                            name: event.target.value,
                          })
                        }
                      />
                    </label>
                    <AdminNumberField
                      label={t("activePasteLimitShort")}
                      min={0}
                      unitLabel={t("unitItems")}
                      value={plan.activePasteLimit}
                      onChange={(value) =>
                        updateCatalogPlan(plan.id, {
                          activePasteLimit: value,
                        })
                      }
                    />
                    <AdminSizeField
                      label={t("activeStorageLimit")}
                      minBytes={0}
                      t={t}
                      unit={adminSizeUnitFor(
                        `plan.${plan.id}.activeStorageBytes`,
                        plan.activeStorageBytes,
                      )}
                      valueBytes={plan.activeStorageBytes}
                      onChangeBytes={(value) =>
                        updateCatalogPlan(plan.id, {
                          activeStorageBytes: value,
                        })
                      }
                      onUnitChange={(unit) =>
                        setAdminSizeUnit(
                          `plan.${plan.id}.activeStorageBytes`,
                          unit,
                        )
                      }
                    />
                    <AdminSizeField
                      label={t("singleTextLimit")}
                      minBytes={0}
                      t={t}
                      unit={adminSizeUnitFor(
                        `plan.${plan.id}.singleTextBytes`,
                        plan.singleTextBytes,
                      )}
                      valueBytes={plan.singleTextBytes}
                      onChangeBytes={(value) =>
                        updateCatalogPlan(plan.id, {
                          singleTextBytes: value,
                        })
                      }
                      onUnitChange={(unit) =>
                        setAdminSizeUnit(
                          `plan.${plan.id}.singleTextBytes`,
                          unit,
                        )
                      }
                    />
                    <AdminSizeField
                      label={t("singleFileLimit")}
                      minBytes={0}
                      t={t}
                      unit={adminSizeUnitFor(
                        `plan.${plan.id}.singleFileBytes`,
                        plan.singleFileBytes,
                      )}
                      valueBytes={plan.singleFileBytes}
                      onChangeBytes={(value) =>
                        updateCatalogPlan(plan.id, {
                          singleFileBytes: value,
                        })
                      }
                      onUnitChange={(unit) =>
                        setAdminSizeUnit(
                          `plan.${plan.id}.singleFileBytes`,
                          unit,
                        )
                      }
                    />
                    <AdminSizeField
                      label={t("singlePasteLimit")}
                      minBytes={0}
                      t={t}
                      unit={adminSizeUnitFor(
                        `plan.${plan.id}.singlePasteBytes`,
                        plan.singlePasteBytes,
                      )}
                      valueBytes={plan.singlePasteBytes}
                      onChangeBytes={(value) =>
                        updateCatalogPlan(plan.id, {
                          singlePasteBytes: value,
                        })
                      }
                      onUnitChange={(unit) =>
                        setAdminSizeUnit(
                          `plan.${plan.id}.singlePasteBytes`,
                          unit,
                        )
                      }
                    />
                    <AdminNumberField
                      label={t("attachmentsPerPaste")}
                      min={0}
                      unitLabel={t("unitFiles")}
                      value={plan.attachmentsPerPasteLimit}
                      onChange={(value) =>
                        updateCatalogPlan(plan.id, {
                          attachmentsPerPasteLimit: value,
                        })
                      }
                    />
                    <AdminNumberField
                      label={t("tagsPerPaste")}
                      min={0}
                      unitLabel={t("tags")}
                      value={plan.tagsPerPasteLimit}
                      onChange={(value) =>
                        updateCatalogPlan(plan.id, {
                          tagsPerPasteLimit: value,
                        })
                      }
                    />
                    <AdminTimeField
                      label={t("retentionSeconds")}
                      minSeconds={1}
                      t={t}
                      unit={adminTimeUnitFor(
                        `plan.${plan.id}.maxRetentionSeconds`,
                        plan.maxRetentionSeconds,
                      )}
                      valueSeconds={plan.maxRetentionSeconds}
                      onChangeSeconds={(value) =>
                        updateCatalogPlan(plan.id, {
                          maxRetentionSeconds: value,
                        })
                      }
                      onUnitChange={(unit) =>
                        setAdminTimeUnit(
                          `plan.${plan.id}.maxRetentionSeconds`,
                          unit,
                        )
                      }
                    />
                    <AdminSizeField
                      label={t("dailyUploadLimit")}
                      minBytes={0}
                      t={t}
                      unit={adminSizeUnitFor(
                        `plan.${plan.id}.dailyUploadBytes`,
                        plan.dailyUploadBytes,
                      )}
                      valueBytes={plan.dailyUploadBytes}
                      onChangeBytes={(value) =>
                        updateCatalogPlan(plan.id, {
                          dailyUploadBytes: value,
                        })
                      }
                      onUnitChange={(unit) =>
                        setAdminSizeUnit(
                          `plan.${plan.id}.dailyUploadBytes`,
                          unit,
                        )
                      }
                    />
                    <AdminSizeField
                      label={t("dailyShareDownloadLimit")}
                      minBytes={0}
                      t={t}
                      unit={adminSizeUnitFor(
                        `plan.${plan.id}.dailyShareDownloadBytes`,
                        plan.dailyShareDownloadBytes,
                      )}
                      valueBytes={plan.dailyShareDownloadBytes}
                      onChangeBytes={(value) =>
                        updateCatalogPlan(plan.id, {
                          dailyShareDownloadBytes: value,
                        })
                      }
                      onUnitChange={(unit) =>
                        setAdminSizeUnit(
                          `plan.${plan.id}.dailyShareDownloadBytes`,
                          unit,
                        )
                      }
                    />
                  </div>
                  <div className="admin-save-bar">
                    <button
                      className="primary-button"
                      type="button"
                      disabled={busy}
                      onClick={() => void saveAdminCatalog("plans", plan.id)}
                    >
                      <ShieldCheck size={16} aria-hidden="true" />
                      {t("savePlan")}
                    </button>
                    <SaveFeedback result={saveResults[`plans-${plan.id}`]} />
                  </div>
                </article>
              ))
          : null}
        {catalogSection === "prices" ? (
          <label className="field-row config-section-select">
            <span>{t("choosePrice")}</span>
            <AdminSelect
              label={t("choosePrice")}
              value={catalogPriceId || catalog?.prices[0]?.id || ""}
              onChange={setCatalogPriceId}
              options={(catalog?.prices ?? []).map((price) => ({
                value: price.id,
                label: `${price.planId} · ${t(price.period === "monthly" ? "periodMonthly" : price.period === "yearly" ? "periodYearly" : price.period)}`,
              }))}
            />
          </label>
        ) : null}
        {catalogSection === "prices"
          ? (catalog?.prices ?? [])
              .filter(
                (price) =>
                  price.id === (catalogPriceId || catalog?.prices[0]?.id),
              )
              .map((price) => (
                <article className="admin-subcard" key={price.id}>
                  <div className="admin-card-head">
                    <strong>
                      {price.planId} /{" "}
                      {price.period === "monthly"
                        ? t("periodMonthly")
                        : price.period === "yearly"
                          ? t("periodYearly")
                          : price.period}
                    </strong>
                    <div className="admin-toggle-bar">
                      <label className="admin-toggle-pill">
                        <input
                          checked={price.visible}
                          type="checkbox"
                          onChange={(event) =>
                            updateCatalogPrice(price.id, {
                              visible: event.target.checked,
                            })
                          }
                        />
                        <span>{t("adminPriceVisible")}</span>
                      </label>
                      <label className="admin-toggle-pill">
                        <input
                          checked={price.purchaseEnabled}
                          type="checkbox"
                          onChange={(event) =>
                            updateCatalogPrice(price.id, {
                              purchaseEnabled: event.target.checked,
                            })
                          }
                        />
                        <span>{t("purchase")}</span>
                      </label>
                    </div>
                  </div>
                  <div className="form-grid">
                    <label className="field-row">
                      <span>{t("period")}</span>
                      <input
                        value={price.period}
                        onChange={(event) =>
                          updateCatalogPrice(price.id, {
                            period: event.target.value,
                          })
                        }
                      />
                    </label>
                    <label className="field-row">
                      <span>{t("priceCents")}</span>
                      <input
                        min={0}
                        type="number"
                        value={price.amountCents}
                        onChange={(event) =>
                          updateCatalogPrice(price.id, {
                            amountCents: Number(event.target.value),
                          })
                        }
                      />
                    </label>
                    <label className="field-row">
                      <span>{t("currency")}</span>
                      <input
                        maxLength={8}
                        value={price.currency}
                        onChange={(event) =>
                          updateCatalogPrice(price.id, {
                            currency: event.target.value,
                          })
                        }
                      />
                    </label>
                  </div>
                  <div className="admin-save-bar">
                    <button
                      className="primary-button"
                      type="button"
                      disabled={busy}
                      onClick={() => void saveAdminCatalog("prices", price.id)}
                    >
                      <ShieldCheck size={16} aria-hidden="true" />
                      {t("savePrice")}
                    </button>
                    <SaveFeedback result={saveResults[`prices-${price.id}`]} />
                  </div>
                </article>
              ))
          : null}
      </section>
      {catalogSection === "redemptions" ? (
        <section className="admin-section admin-section--wide">
          <h3>{t("redemptionCodes")}</h3>
          <div className="form-grid">
            <label className="field-row">
              <span>{t("choosePlan")}</span>
              <AdminSelect
                label={t("currentPlan")}
                value={redemptionDraft.planId}
                onChange={(planId) =>
                  setRedemptionDraft((previous) => ({
                    ...previous,
                    planId,
                  }))
                }
                options={(catalog?.plans ?? []).map((plan) => ({
                  value: plan.id,
                  label: plan.name,
                }))}
              />
            </label>
            <label className="field-row">
              <span>{t("durationDays")}</span>
              <input
                aria-label={t("durationDays")}
                min={1}
                type="number"
                value={redemptionDraft.durationDays}
                onChange={(event) =>
                  setRedemptionDraft((previous) => ({
                    ...previous,
                    durationDays: Number(event.target.value),
                  }))
                }
              />
            </label>
            <label className="field-row">
              <span>{t("quantity")}</span>
              <input
                aria-label={t("quantity")}
                min={1}
                type="number"
                value={redemptionDraft.quantity}
                onChange={(event) =>
                  setRedemptionDraft((previous) => ({
                    ...previous,
                    quantity: Number(event.target.value),
                  }))
                }
              />
            </label>
            <label className="field-row">
              <span>{t("note")}</span>
              <input
                aria-label={t("note")}
                maxLength={200}
                placeholder={t("note")}
                value={redemptionDraft.note}
                onChange={(event) =>
                  setRedemptionDraft((previous) => ({
                    ...previous,
                    note: event.target.value,
                  }))
                }
              />
            </label>
          </div>
          <div className="admin-save-bar">
            <button
              className="primary-button"
              type="button"
              onClick={() => void createRedemptionBatch()}
            >
              <Archive size={16} aria-hidden="true" />
              {t("createRedemptionBatch")}
            </button>
            <SaveFeedback result={saveResults["redemption-create"]} />
          </div>
          {adminData.redemptionBatches.slice(0, 5).map((batch) => (
            <article className="list-card" key={batch.id}>
              <div>
                <strong>
                  {batch.planId} · {batch.quantity}
                </strong>
                <span>
                  {batch.redeemedCount}/{batch.maxTotalRedemptions} ·{" "}
                  {batch.disabled ? t("disabled") : t("enabled")}
                </span>
                {batch.codes?.[0]?.code ? (
                  <code>{batch.codes.map((code) => code.code).join(", ")}</code>
                ) : null}
              </div>
              <button
                type="button"
                onClick={() => void toggleRedemptionBatch(batch)}
              >
                {batch.disabled ? (
                  <Undo2 size={16} aria-hidden="true" />
                ) : (
                  <Ban size={16} aria-hidden="true" />
                )}
                {batch.disabled ? t("enabled") : t("disabled")}
              </button>
              <SaveFeedback result={saveResults[`redemption-${batch.id}`]} />
            </article>
          ))}
        </section>
      ) : null}
    </>
  );
}
