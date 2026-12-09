import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type Dispatch,
  type SetStateAction,
} from "react";
import {
  CheckCircle2,
  CreditCard,
  Files,
  Globe,
  Layers,
  LayoutDashboard,
  ListTodo,
  Menu,
  Receipt,
  RotateCcw,
  ScrollText,
  Send,
  Server,
  Share2,
  Shield,
  SlidersHorizontal,
  UserCheck,
  Users,
} from "lucide-react";
import {
  AdminAuditLog,
  AdminFileManager,
  AdminShareManager,
  AdminUserManager,
} from "../../AdminManagement";
import {
  client,
  formatBytes,
  type AuditLog,
  type LogLevel,
  type ManagedConfig,
  type ManagedSecretPatch,
  type PlanCatalog,
  type Price,
  type RedemptionBatch,
  type Report,
  type RuntimeConfig,
  type User,
} from "../../api";
import { attachmentScanDetail, orderStatusDetail } from "../../i18n/statusCopy";
import {
  defaultRedemptionDraft,
  emptyAdminData,
  type AdminData,
  type AdminTab,
  type Locale,
  type RedemptionDraft,
  type SaveResult,
  type SizeUnit,
  type TimeUnit,
} from "../../types";
import { Panel } from "../shared/Footers";
import { AdminCatalogSection } from "./AdminCatalogSection";
import { AdminQueuesSection } from "./AdminQueuesSection";
import { AdminRuntimeConfigSections } from "./AdminRuntimeConfigSections";
import { AdminSEOSection } from "./AdminSEOSection";
import { ManagedConfigEditor, managedGroups } from "./ManagedConfigEditor";
import { fetchAdminTabSlice } from "./adminDataLoader";
import {
  adminCopyFor,
  adminMetricLabel,
  adminMetricValue,
  adminStatusLabel,
  adminTabOptions,
  humanizeIdentifier,
  manualWorkKindLabel,
  preferredSizeUnit,
  preferredTimeUnit,
  providerFieldLabel,
  providerLabel,
  providerTestStatusLabel,
  runtimeAlertMessage,
} from "./adminLabels";

const ADMIN_TAB_ICONS: Record<AdminTab, typeof LayoutDashboard> = {
  overview: LayoutDashboard,
  seo: Globe,
  users: Users,
  files: Files,
  shares: Share2,
  orders: Receipt,
  plans: Layers,
  guest: UserCheck,
  security: Shield,
  configuration: SlidersHorizontal,
  services: Server,
  queues: ListTodo,
  audit: ScrollText,
};

const ADMIN_GROUP_START_TABS = new Set<AdminTab>(["orders", "security"]);

export function AdminConsole({
  user,
  catalog,
  locale,
  busy,
  saveResults,
  refreshSignal = 0,
  run,
  onMessage,
  onRefreshAuthed,
  onUpdateCatalog,
}: {
  user: User;
  catalog: PlanCatalog | null;
  locale: Locale;
  busy: boolean;
  saveResults: Record<string, SaveResult>;
  refreshSignal?: number;
  run: <T>(
    action: () => Promise<T>,
    success: string,
    saveKey?: string,
  ) => Promise<T | null>;
  onMessage: (message: string) => void;
  onRefreshAuthed: () => Promise<void>;
  onUpdateCatalog: Dispatch<SetStateAction<PlanCatalog | null>>;
}) {
  const t = useMemo(() => adminCopyFor(locale), [locale]);
  const [adminTab, setAdminTab] = useState<AdminTab>("overview");
  const [adminMenuOpen, setAdminMenuOpen] = useState(false);
  const [adminStats, setAdminStats] = useState<Record<string, unknown> | null>(
    null,
  );
  const [adminData, setAdminData] = useState<AdminData>(emptyAdminData);
  const [auditLogs, setAuditLogs] = useState<AuditLog[]>([]);
  const [adminPaymentReasons, setAdminPaymentReasons] = useState<
    Record<string, string>
  >({});
  const [redemptionDraft, setRedemptionDraft] = useState<RedemptionDraft>(
    defaultRedemptionDraft,
  );
  const [catalogSection, setCatalogSection] = useState<
    "plans" | "prices" | "redemptions"
  >("plans");
  const [catalogPlanId, setCatalogPlanId] = useState("free");
  const [catalogPriceId, setCatalogPriceId] = useState("");
  const [adminSizeUnits, setAdminSizeUnits] = useState<
    Record<string, SizeUnit>
  >({});
  const [adminTimeUnits, setAdminTimeUnits] = useState<
    Record<string, TimeUnit>
  >({});
  const [managedSecretDraft, setManagedSecretDraft] =
    useState<ManagedSecretPatch>({});
  const [alertTestMessage, setAlertTestMessage] = useState(
    "PasteBox alert test",
  );

  const loadedTabsRef = useRef<Set<AdminTab>>(new Set());
  const configPresenceRef = useRef({
    hasRuntimeConfig: false,
    hasManagedConfig: false,
  });
  configPresenceRef.current = {
    hasRuntimeConfig: adminData.runtimeConfig !== null,
    hasManagedConfig: adminData.managedConfig !== null,
  };

  const loadTab = useCallback(
    async (tab: AdminTab, force = false) => {
      if (user.role !== "admin") return;
      if (!force && loadedTabsRef.current.has(tab)) return;
      loadedTabsRef.current.add(tab);
      const patch = await fetchAdminTabSlice(client, tab, {
        hasRuntimeConfig: configPresenceRef.current.hasRuntimeConfig,
        hasManagedConfig: configPresenceRef.current.hasManagedConfig,
        force,
      });
      if (patch.stats !== undefined) {
        setAdminStats(patch.stats);
      }
      if (patch.data && Object.keys(patch.data).length > 0) {
        setAdminData((previous) => ({ ...previous, ...patch.data }));
      }
      if (patch.auditLogs !== undefined) {
        setAuditLogs(patch.auditLogs);
      }
    },
    [user.role],
  );

  const refreshActiveTab = useCallback(
    async (force = true) => {
      for (const staleTab of ["overview", "audit"] as AdminTab[]) {
        if (staleTab !== adminTab) {
          loadedTabsRef.current.delete(staleTab);
        }
      }
      await loadTab(adminTab, force);
    },
    [adminTab, loadTab],
  );

  const invalidateOverviewAndAudit = useCallback(() => {
    loadedTabsRef.current.delete("overview");
    loadedTabsRef.current.delete("audit");
  }, []);

  useEffect(() => {
    void loadTab(adminTab, false);
  }, [adminTab, loadTab]);

  useEffect(() => {
    if (refreshSignal === 0) return;
    loadedTabsRef.current.delete("overview");
    loadedTabsRef.current.delete("queues");
    if (adminTab === "overview" || adminTab === "queues") {
      void loadTab(adminTab, true);
    }
  }, [adminTab, loadTab, refreshSignal]);

  const currentAdminTab =
    adminTabOptions.find((tab) => tab.value === adminTab) ?? adminTabOptions[0];

  async function runCleanup() {
    await run(() => client.runCleanup(), t("cleanupCompleted"));
    await onRefreshAuthed();
    await refreshActiveTab(true);
  }

  async function runBillingReconciliation() {
    await run(() => client.adminReconcileBilling(), t("billingReconciled"));
    await onRefreshAuthed();
    await refreshActiveTab(true);
  }

  async function adminMarkOrderPaid(orderId: string) {
    const reason = (adminPaymentReasons[orderId] ?? "").trim();
    if (!reason) {
      onMessage(t("manualPaymentReasonRequired"));
      return;
    }
    const updatedOrder = await run(
      () => client.adminMarkOrderPaid(orderId, `manual-${Date.now()}`, reason),
      t("orderMarkedPaid"),
    );
    if (!updatedOrder) return;
    setAdminPaymentReasons((previous) => {
      const next = { ...previous };
      delete next[orderId];
      return next;
    });
    await refreshActiveTab(true);
  }

  async function adminReplayWebhook(eventId: string) {
    await run(
      () => client.adminReplayWebhookEvent(eventId),
      t("webhookReplayed"),
    );
    await refreshActiveTab(true);
  }

  async function adminResolveReport(
    report: Report,
    status: "resolved" | "dismissed",
  ) {
    await run(
      () => client.adminResolveReport(report.id, status),
      t("reportUpdated"),
    );
    await refreshActiveTab(true);
  }

  function updateCatalogPlan(
    planId: string,
    patch: Partial<PlanCatalog["plans"][number]>,
  ) {
    onUpdateCatalog((previous) => {
      if (!previous) return previous;
      return {
        ...previous,
        plans: previous.plans.map((plan) =>
          plan.id === planId ? { ...plan, ...patch } : plan,
        ),
      };
    });
  }

  function updateCatalogPrice(priceId: string, patch: Partial<Price>) {
    onUpdateCatalog((previous) => {
      if (!previous) return previous;
      return {
        ...previous,
        prices: previous.prices.map((price) =>
          price.id === priceId ? { ...price, ...patch } : price,
        ),
      };
    });
  }

  function updateRuntimeGuestConfig(
    patch: Partial<RuntimeConfig["guestUploads"]>,
  ) {
    setAdminData((previous) => {
      if (!previous.runtimeConfig) return previous;
      return {
        ...previous,
        runtimeConfig: {
          ...previous.runtimeConfig,
          guestUploads: {
            ...previous.runtimeConfig.guestUploads,
            ...patch,
          },
        },
      };
    });
  }

  function updateRuntimeRegistrationConfig(
    patch: Partial<RuntimeConfig["registration"]>,
  ) {
    setAdminData((previous) => {
      if (!previous.runtimeConfig) return previous;
      return {
        ...previous,
        runtimeConfig: {
          ...previous.runtimeConfig,
          registration: {
            ...previous.runtimeConfig.registration,
            ...patch,
          },
        },
      };
    });
  }

  function updateRuntimeRateLimitConfig(
    patch: Partial<RuntimeConfig["rateLimits"]>,
  ) {
    setAdminData((previous) => {
      if (!previous.runtimeConfig) return previous;
      return {
        ...previous,
        runtimeConfig: {
          ...previous.runtimeConfig,
          rateLimits: {
            ...previous.runtimeConfig.rateLimits,
            ...patch,
          },
        },
      };
    });
  }

  function updateRuntimeAlertConfig(patch: Partial<RuntimeConfig["alerts"]>) {
    setAdminData((previous) => {
      if (!previous.runtimeConfig) return previous;
      return {
        ...previous,
        runtimeConfig: {
          ...previous.runtimeConfig,
          alerts: {
            ...previous.runtimeConfig.alerts,
            ...patch,
          },
        },
      };
    });
  }

  function updateRuntimeLogLevel(logLevel: LogLevel) {
    setAdminData((previous) => {
      if (!previous.runtimeConfig) return previous;
      return {
        ...previous,
        runtimeConfig: {
          ...previous.runtimeConfig,
          logLevel,
        },
      };
    });
  }

  function updateManagedConfig(config: ManagedConfig) {
    setAdminData((previous) =>
      previous.managedConfig
        ? {
            ...previous,
            managedConfig: { ...previous.managedConfig, config },
          }
        : previous,
    );
  }

  function updateManagedTurnstile(patch: Partial<ManagedConfig["turnstile"]>) {
    setAdminData((previous) =>
      previous.managedConfig
        ? {
            ...previous,
            managedConfig: {
              ...previous.managedConfig,
              config: {
                ...previous.managedConfig.config,
                turnstile: {
                  ...previous.managedConfig.config.turnstile,
                  ...patch,
                },
              },
            },
          }
        : previous,
    );
  }

  function updateManagedSecret(
    name: keyof ManagedSecretPatch,
    value: string | undefined,
  ) {
    setManagedSecretDraft((previous) => ({ ...previous, [name]: value }));
  }

  function adminSizeUnitFor(key: string, valueBytes: number): SizeUnit {
    return adminSizeUnits[key] ?? preferredSizeUnit(valueBytes);
  }

  function setAdminSizeUnit(key: string, unit: SizeUnit) {
    setAdminSizeUnits((previous) => ({ ...previous, [key]: unit }));
  }

  function adminTimeUnitFor(key: string, valueSeconds: number): TimeUnit {
    return adminTimeUnits[key] ?? preferredTimeUnit(valueSeconds);
  }

  function setAdminTimeUnit(key: string, unit: TimeUnit) {
    setAdminTimeUnits((previous) => ({ ...previous, [key]: unit }));
  }

  async function savePricingVisibility(visible: boolean) {
    const updated = await run(
      () => client.adminUpdateRuntimeConfig({ pricingHidden: !visible }),
      t("pricingVisibilitySaved"),
      "pricing-visibility",
    );
    if (!updated) return;
    setAdminData((previous) => ({
      ...previous,
      runtimeConfig: previous.runtimeConfig
        ? { ...previous.runtimeConfig, pricingHidden: updated.pricingHidden }
        : updated,
    }));
    onUpdateCatalog((previous) =>
      previous
        ? { ...previous, pricingVisible: !updated.pricingHidden }
        : previous,
    );
  }

  async function saveAdminCatalog(kind: "plans" | "prices", id: string) {
    if (!catalog) return;
    const body =
      kind === "plans"
        ? { plans: catalog.plans.filter((plan) => plan.id === id) }
        : {
            prices: catalog.prices
              .filter((price) => price.id === id)
              .map(
                ({
                  id,
                  planId,
                  period,
                  amountCents,
                  currency,
                  visible,
                  purchaseEnabled,
                }) => ({
                  id,
                  planId,
                  period,
                  amountCents,
                  currency,
                  visible,
                  purchaseEnabled,
                }),
              ),
          };
    const updated = await run(
      () => client.adminUpdateCatalogEntries(body),
      t("catalogSaved"),
      `${kind}-${id}`,
    );
    if (updated) {
      onUpdateCatalog((previous) =>
        previous
          ? {
              ...previous,
              plans: previous.plans.map((entry) =>
                kind === "plans" && entry.id === id
                  ? (updated.plans.find((item) => item.id === id) ?? entry)
                  : entry,
              ),
              prices: previous.prices.map((entry) =>
                kind === "prices" && entry.id === id
                  ? (updated.prices.find((item) => item.id === id) ?? entry)
                  : entry,
              ),
            }
          : updated,
      );
      await onRefreshAuthed();
    }
  }

  async function saveRuntimeConfig() {
    const cfg = adminData.runtimeConfig;
    if (!cfg) return;
    const managed = adminData.managedConfig;
    const security = adminTab === "security";
    const updated = await run(
      async () => {
        if (security && managed) {
          const saved = await client.adminUpdateManagedConfig({
            fields: ["turnstile"],
            config: { turnstile: managed.config.turnstile },
            secrets: {
              turnstileSecretKey: managedSecretDraft.turnstileSecretKey,
            },
          });
          setAdminData((previous) => ({
            ...previous,
            managedConfig: previous.managedConfig
              ? {
                  ...previous.managedConfig,
                  secrets: {
                    ...previous.managedConfig.secrets,
                    turnstileSecretKey: saved.secrets.turnstileSecretKey,
                  },
                }
              : saved,
          }));
        }
        return client.adminUpdateRuntimeConfig(
          security
            ? { registration: cfg.registration, rateLimits: cfg.rateLimits }
            : adminTab === "guest"
              ? { guestUploads: cfg.guestUploads }
              : { logLevel: cfg.logLevel, alerts: cfg.alerts },
        );
      },
      t("runtimeConfigSaved"),
      `runtime-${adminTab}`,
    );
    if (updated) {
      setAdminData((previous) => ({
        ...previous,
        runtimeConfig: previous.runtimeConfig
          ? {
              ...previous.runtimeConfig,
              ...(security
                ? {
                    registration: updated.registration,
                    rateLimits: updated.rateLimits,
                  }
                : adminTab === "guest"
                  ? { guestUploads: updated.guestUploads }
                  : { logLevel: updated.logLevel, alerts: updated.alerts }),
            }
          : updated,
        runtimePanel: previous.runtimePanel
          ? { ...previous.runtimePanel, config: updated }
          : null,
      }));
      if (security) {
        setManagedSecretDraft((previous) => ({
          ...previous,
          turnstileSecretKey: undefined,
        }));
      }
    }
  }

  async function saveManagedConfig(group: (typeof managedGroups)[number]) {
    const managed = adminData.managedConfig;
    if (!managed) return;
    const config = group.fields.reduce<Partial<ManagedConfig>>(
      (selected, key) => ({ ...selected, [key]: managed.config[key] }),
      {},
    );
    const secrets = group.secrets.reduce<ManagedSecretPatch>(
      (selected, key) => ({ ...selected, [key]: managedSecretDraft[key] }),
      {},
    );
    const updated = await run(
      () =>
        client.adminUpdateManagedConfig({
          config,
          fields: group.fields,
          secrets,
        }),
      t("managedConfigSaved"),
      `managed-${group.id}`,
    );
    if (updated) {
      setAdminData((previous) => ({
        ...previous,
        managedConfig: previous.managedConfig
          ? {
              ...previous.managedConfig,
              secrets: updated.secrets,
              config: group.fields.reduce(
                (current, key) => ({ ...current, [key]: updated.config[key] }),
                previous.managedConfig.config,
              ),
            }
          : updated,
      }));
      setManagedSecretDraft((previous) => {
        const next = { ...previous };
        for (const key of group.secrets) delete next[key];
        return next;
      });
    }
  }

  async function toggleGuestUploads() {
    const cfg = adminData.runtimeConfig?.guestUploads;
    if (!cfg) return;
    updateRuntimeGuestConfig({ enabled: !cfg.enabled });
  }

  async function toggleRuntimeAlerts() {
    const cfg = adminData.runtimeConfig?.alerts;
    if (!cfg) return;
    updateRuntimeAlertConfig({ enabled: !cfg.enabled });
  }

  async function adminProviderTest(provider: string) {
    await run(() => client.adminProviderTest(provider), t("providerTested"));
    await refreshActiveTab(true);
  }

  async function adminRetryScan(attachmentId: string) {
    await run(() => client.adminRetryScan(attachmentId), t("retryScanNow"));
    await refreshActiveTab(true);
  }

  async function createRedemptionBatch() {
    const created = await run(
      () =>
        client.adminCreateRedemptionBatch({
          planId: redemptionDraft.planId,
          durationDays: redemptionDraft.durationDays,
          quantity: redemptionDraft.quantity,
          note: redemptionDraft.note,
        }),
      t("redemptionBatchCreated"),
      "redemption-create",
    );
    if (created) {
      setRedemptionDraft((previous) => ({
        ...defaultRedemptionDraft,
        planId: previous.planId,
      }));
      await refreshActiveTab(true);
    }
  }

  async function toggleRedemptionBatch(batch: RedemptionBatch) {
    await run(
      () =>
        client.adminUpdateRedemptionBatch(batch.id, {
          disabled: !batch.disabled,
          note: batch.note ?? "",
        }),
      t("redemptionBatchUpdated"),
      `redemption-${batch.id}`,
    );
    await refreshActiveTab(true);
  }

  async function sendAdminTestAlert() {
    await run(
      () => client.adminSendTestAlert(alertTestMessage),
      t("alertSent"),
    );
    await refreshActiveTab(true);
  }

  return (
    <Panel
      className="admin-panel"
      title={t("admin")}
      meta={t("auditQueuesCleanup")}
    >
      <div
        className={`admin-console${adminMenuOpen ? " admin-console--menu-open" : ""}`}
      >
        <button
          className="admin-nav-toggle"
          type="button"
          aria-expanded={adminMenuOpen}
          aria-controls="admin-navigation"
          onClick={() => setAdminMenuOpen((open) => !open)}
        >
          <Menu size={18} aria-hidden="true" />
          {t("adminMenu")} · {t(currentAdminTab.labelKey)}
        </button>
        <nav
          className="admin-tabs"
          id="admin-navigation"
          aria-label={t("adminMenu")}
        >
          {adminTabOptions.map((tab) => {
            const TabIcon = ADMIN_TAB_ICONS[tab.value] ?? LayoutDashboard;
            return (
              <button
                key={tab.value}
                type="button"
                aria-current={adminTab === tab.value ? "page" : undefined}
                className={adminTab === tab.value ? "active" : ""}
                data-divider={
                  ADMIN_GROUP_START_TABS.has(tab.value) ? "true" : undefined
                }
                onClick={() => {
                  setAdminTab(tab.value);
                  setAdminMenuOpen(false);
                }}
              >
                <TabIcon size={16} aria-hidden="true" />
                <span>{t(tab.labelKey)}</span>
              </button>
            );
          })}
        </nav>
        <header className="admin-page-heading">
          <h3>{t(currentAdminTab.labelKey)}</h3>
          <p>{t(currentAdminTab.descriptionKey)}</p>
        </header>
        <div className={`admin-grid admin-grid--${adminTab}`}>
          {adminTab === "overview" ? (
            <>
              <div className="button-row admin-command-row">
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => void refreshActiveTab(true)}
                >
                  <RotateCcw size={16} aria-hidden="true" />
                  {t("adminRefresh")}
                </button>
              </div>
              <div className="metric-grid admin-metric-grid">
                {Object.entries(adminStats ?? {}).map(([key, value]) => (
                  <div className="metric" key={key}>
                    <span>{adminMetricLabel(key, t)}</span>
                    <strong>{adminMetricValue(key, value)}</strong>
                  </div>
                ))}
              </div>
            </>
          ) : null}
          {adminTab === "seo" ? (
            <AdminSEOSection
              summary={adminData.seoTraffic}
              managedView={adminData.managedConfig}
              busy={busy}
              saveResult={saveResults["managed-seo"]}
              t={t}
              onRefresh={() => void refreshActiveTab(true)}
              onChangeManaged={(nextConfig) =>
                setAdminData((previous) =>
                  previous.managedConfig
                    ? {
                        ...previous,
                        managedConfig: {
                          ...previous.managedConfig,
                          config: nextConfig,
                        },
                      }
                    : previous,
                )
              }
              onSaveSEO={() => {
                const seoGroup = managedGroups.find((g) => g.id === "seo");
                if (seoGroup) void saveManagedConfig(seoGroup);
              }}
            />
          ) : null}
          {adminTab === "orders" ? (
            <div className="button-row admin-command-row">
              <button
                type="button"
                disabled={busy}
                onClick={() => void runBillingReconciliation()}
              >
                <CreditCard size={16} aria-hidden="true" />
                {t("runBillingReconcile")}
              </button>
              <button
                type="button"
                disabled={busy}
                onClick={() => void refreshActiveTab(true)}
              >
                <RotateCcw size={16} aria-hidden="true" />
                {t("adminRefresh")}
              </button>
            </div>
          ) : null}
          {adminTab === "users" ? (
            <AdminUserManager
              plans={catalog?.plans ?? []}
              currentUserId={user.id}
              locale={locale}
              t={t}
              onChanged={() => {
                invalidateOverviewAndAudit();
                void onRefreshAuthed();
              }}
            />
          ) : null}
          {adminTab === "files" ? (
            <AdminFileManager
              locale={locale}
              t={t}
              scanDetail={(file) => attachmentScanDetail(file, locale, "owner")}
              statusLabel={(status) => adminStatusLabel(status, t)}
              onChanged={() => {
                invalidateOverviewAndAudit();
                void onRefreshAuthed();
              }}
            />
          ) : null}
          {adminTab === "shares" ? (
            <AdminShareManager
              locale={locale}
              t={t}
              onChanged={() => {
                invalidateOverviewAndAudit();
                void onRefreshAuthed();
              }}
            />
          ) : null}
          {adminTab === "audit" ? (
            <>
              <div className="button-row admin-command-row">
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => void refreshActiveTab(true)}
                >
                  <RotateCcw size={16} aria-hidden="true" />
                  {t("adminRefresh")}
                </button>
              </div>
              <AdminAuditLog
                logs={auditLogs}
                locale={locale}
                t={t}
                fallbackLabel={humanizeIdentifier}
              />
            </>
          ) : null}
          {adminTab === "plans" ? (
            <AdminCatalogSection
              adminData={adminData}
              busy={busy}
              catalog={catalog}
              catalogPlanId={catalogPlanId}
              catalogPriceId={catalogPriceId}
              catalogSection={catalogSection}
              redemptionDraft={redemptionDraft}
              saveResults={saveResults}
              t={t}
              adminSizeUnitFor={adminSizeUnitFor}
              adminTimeUnitFor={adminTimeUnitFor}
              setAdminSizeUnit={setAdminSizeUnit}
              setAdminTimeUnit={setAdminTimeUnit}
              setCatalogPlanId={setCatalogPlanId}
              setCatalogPriceId={setCatalogPriceId}
              setCatalogSection={setCatalogSection}
              setRedemptionDraft={setRedemptionDraft}
              savePricingVisibility={savePricingVisibility}
              updateCatalogPlan={updateCatalogPlan}
              updateCatalogPrice={updateCatalogPrice}
              saveAdminCatalog={saveAdminCatalog}
              createRedemptionBatch={createRedemptionBatch}
              toggleRedemptionBatch={toggleRedemptionBatch}
            />
          ) : null}
          {adminTab === "configuration" && adminData.managedConfig ? (
            <ManagedConfigEditor
              busy={busy}
              saveResults={saveResults}
              secretDraft={managedSecretDraft}
              t={t}
              view={adminData.managedConfig}
              onChange={updateManagedConfig}
              onSave={(group) => void saveManagedConfig(group)}
              onSecretChange={updateManagedSecret}
            />
          ) : null}
          {adminTab === "guest" ||
          adminTab === "services" ||
          adminTab === "security" ? (
            <AdminRuntimeConfigSections
              adminData={adminData}
              adminTab={adminTab}
              busy={busy}
              managedSecretDraft={managedSecretDraft}
              saveResults={saveResults}
              t={t}
              adminSizeUnitFor={adminSizeUnitFor}
              adminTimeUnitFor={adminTimeUnitFor}
              setAdminSizeUnit={setAdminSizeUnit}
              setAdminTimeUnit={setAdminTimeUnit}
              toggleGuestUploads={toggleGuestUploads}
              toggleRuntimeAlerts={toggleRuntimeAlerts}
              updateRuntimeGuestConfig={updateRuntimeGuestConfig}
              updateRuntimeLogLevel={updateRuntimeLogLevel}
              updateRuntimeAlertConfig={updateRuntimeAlertConfig}
              updateRuntimeRegistrationConfig={updateRuntimeRegistrationConfig}
              updateRuntimeRateLimitConfig={updateRuntimeRateLimitConfig}
              updateManagedTurnstile={updateManagedTurnstile}
              updateManagedSecret={updateManagedSecret}
              saveRuntimeConfig={saveRuntimeConfig}
            />
          ) : null}
          {adminTab === "overview" || adminTab === "services" ? (
            <section className="admin-section admin-section--tiles">
              <h3>{t("resourcePanel")}</h3>
              <article className="list-card">
                <strong>{t("cpu")}</strong>
                <span>
                  {adminData.runtimePanel?.resources.cpuPercent ?? 0}%
                </span>
              </article>
              <article className="list-card">
                <strong>{t("memory")}</strong>
                <span>
                  {formatBytes(
                    adminData.runtimePanel?.resources.memoryUsedBytes ?? 0,
                  )}{" "}
                  /{" "}
                  {formatBytes(
                    adminData.runtimePanel?.resources.memoryTotalBytes ?? 0,
                  )}{" "}
                  · {adminData.runtimePanel?.resources.memoryPercent ?? 0}%
                </span>
              </article>
              <article className="list-card">
                <strong>{t("disk")}</strong>
                <span>
                  {formatBytes(
                    adminData.runtimePanel?.resources.diskUsedBytes ?? 0,
                  )}{" "}
                  /{" "}
                  {formatBytes(
                    adminData.runtimePanel?.resources.diskTotalBytes ?? 0,
                  )}{" "}
                  · {adminData.runtimePanel?.resources.diskPercent ?? 0}%
                </span>
              </article>
              <article className="list-card">
                <strong>{t("objectStorage")}</strong>
                <span>
                  {formatBytes(
                    adminData.runtimePanel?.resources.objectStorageBytes ?? 0,
                  )}{" "}
                  ·{" "}
                  {adminData.runtimePanel?.resources.objectStorageObjectCount ??
                    0}{" "}
                  {t("files")}
                </span>
              </article>
              <article
                className={`list-card ${
                  adminData.runtimePanel?.worker?.status === "missing" ||
                  adminData.runtimePanel?.worker?.status === "stale"
                    ? "list-card--alert"
                    : ""
                }`}
              >
                <strong>{t("workerStatus")}</strong>
                <span>
                  {adminData.runtimePanel?.worker?.status === "ok"
                    ? `${t("workerOnline")} (${adminData.runtimePanel.worker.workerId || "worker"}, ${adminData.runtimePanel.worker.ageSeconds}s)`
                    : adminData.runtimePanel?.worker?.status === "stale"
                      ? t("workerOffline")
                      : adminData.runtimePanel?.worker?.status === "missing"
                        ? t("workerMissing")
                        : t("workerUnknown")}
                </span>
              </article>
            </section>
          ) : null}
          {adminTab === "services" ? (
            <section className="admin-section admin-section--tiles">
              <h3>{t("providerStatus")}</h3>
              {Object.entries(
                adminData.runtimeConfig?.providerStatus ?? {},
              ).map(([provider, status]) => (
                <article className="list-card" key={provider}>
                  <div>
                    <strong>{providerLabel(provider, t)}</strong>
                    <span>
                      {status.configured
                        ? t("configurationReady")
                        : t("configurationIncomplete")}
                      {status.configured
                        ? ` · ${providerLabel(status.provider || provider, t)}`
                        : ` · ${t("missingConfiguration")}: ${(
                            status.missingEnv ?? []
                          )
                            .map((field) => providerFieldLabel(field, t))
                            .join(", ")}`}
                    </span>
                    {status.lastTestStatus ? (
                      <span>
                        {providerTestStatusLabel(status.lastTestStatus, t)}
                      </span>
                    ) : null}
                  </div>
                  <button
                    type="button"
                    onClick={() => void adminProviderTest(provider)}
                  >
                    <CheckCircle2 size={16} aria-hidden="true" />
                    {t("verify")}
                  </button>
                </article>
              ))}
            </section>
          ) : null}
          {adminTab === "overview" ? (
            <section className="admin-section admin-section--tiles">
              <h3>{t("manualReview")}</h3>
              {adminData.manualWorkItems.length === 0 ? (
                <article className="list-card">
                  <span>{t("noManualWorkItems")}</span>
                </article>
              ) : null}
              {adminData.manualWorkItems.slice(0, 6).map((item) => (
                <article className="list-card" key={`${item.kind}-${item.id}`}>
                  <strong>{manualWorkKindLabel(item.kind, t)}</strong>
                  <span>
                    {adminStatusLabel(item.status, t)} · {item.summary}
                  </span>
                  {item.risk ? <span>{item.risk}</span> : null}
                </article>
              ))}
            </section>
          ) : null}
          {adminTab === "services" ? (
            <section className="admin-section admin-section--wide">
              <h3>{t("alertHistory")}</h3>
              <div className="admin-inline-bar">
                <input
                  aria-label={t("sendTestAlert")}
                  maxLength={240}
                  value={alertTestMessage}
                  onChange={(event) => setAlertTestMessage(event.target.value)}
                />
                <button
                  className="primary-button"
                  type="button"
                  onClick={() => void sendAdminTestAlert()}
                >
                  <Send size={16} aria-hidden="true" />
                  {t("sendTestAlert")}
                </button>
              </div>
              {adminData.alerts.length === 0 ? (
                <article className="list-card">
                  <span>{t("noRecentAlerts")}</span>
                </article>
              ) : null}
              {adminData.alerts.slice(0, 5).map((alert) => (
                <article className="list-card" key={alert.id}>
                  <div>
                    <strong>{adminStatusLabel(alert.status, t)}</strong>
                    <span>{runtimeAlertMessage(alert, t)}</span>
                    {alert.lastError ? <span>{alert.lastError}</span> : null}
                  </div>
                </article>
              ))}
            </section>
          ) : null}
          {adminTab === "orders" ? (
            <section className="admin-section">
              <h3>{t("orders")}</h3>
              {adminData.orders.slice(0, 5).map((order) => {
                const status = orderStatusDetail(order.status, locale);
                return (
                  <article className="list-card" key={order.id}>
                    <div>
                      <strong>{order.planId}</strong>
                      <span>
                        {providerLabel(order.provider, t)} ·{" "}
                        {(order.amountCents / 100).toFixed(2)} {order.currency}
                      </span>
                      <span className="order-status-note">
                        {status.description}
                      </span>
                    </div>
                    <span
                      className={`order-status order-status--${status.tone}`}
                    >
                      {status.label}
                    </span>
                    <input
                      aria-label={t("manualPaymentReason")}
                      disabled={order.status === "paid"}
                      maxLength={500}
                      placeholder={t("manualPaymentReasonPlaceholder")}
                      value={adminPaymentReasons[order.id] ?? ""}
                      onChange={(event) =>
                        setAdminPaymentReasons((previous) => ({
                          ...previous,
                          [order.id]: event.target.value,
                        }))
                      }
                    />
                    <button
                      type="button"
                      onClick={() => void adminMarkOrderPaid(order.id)}
                      disabled={
                        order.status === "paid" ||
                        !(adminPaymentReasons[order.id] ?? "").trim()
                      }
                    >
                      <CreditCard size={16} aria-hidden="true" />
                      {t("paid")}
                    </button>
                  </article>
                );
              })}
            </section>
          ) : null}
          {adminTab === "queues" ? (
            <AdminQueuesSection
              adminData={adminData}
              busy={busy}
              t={t}
              runCleanup={runCleanup}
              adminRetryScan={adminRetryScan}
              adminResolveReport={adminResolveReport}
              adminReplayWebhook={adminReplayWebhook}
            />
          ) : null}
        </div>
      </div>
    </Panel>
  );
}

export default AdminConsole;
