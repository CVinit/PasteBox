import {
  Suspense,
  lazy,
  useEffect,
  useId,
  useRef,
  useState,
  type Dispatch,
  type RefObject,
  type SetStateAction,
} from "react";
import {
  Archive,
  Ban,
  ClipboardCopy,
  CreditCard,
  Download,
  Filter,
  Image as ImageIcon,
  KeyRound,
  Link2,
  LockKeyhole,
  LogOut,
  MailCheck,
  Menu,
  PanelLeftClose,
  PanelLeftOpen,
  RotateCcw,
  Search,
  Send,
  ShieldCheck,
  Tags,
  UploadCloud,
  UserRound,
  X,
} from "lucide-react";
import {
  attachmentDownloadPath,
  client,
  pasteArchiveDownloadPath,
  type AccountStatusSnapshot,
  type Order,
  type Paste,
  type Plan,
  type PlanCatalog,
  type Price,
  type Share,
  type TransferAccess,
  type TransferRecord,
  type User,
} from "../../api";
import { copyFor } from "../../i18n/copy";
import { fillCopy, type TransferCopy } from "../../i18n/transferCopy";
import type { StatusStream } from "../../statusSync";
import type {
  TextSendPhase,
  TransferQueue,
  TransferQueueShare,
} from "../../transferQueue";
import type {
  Draft,
  Locale,
  PaymentProvider,
  SaveResult,
  SendMode,
  SendSettings,
  ShareDraft,
  View,
  WorkspaceStat,
} from "../../types";
import {
  AppearanceControls,
  CopyFeedbackButton,
  ShareDeliveryExtras,
  resolveShareUrl,
  type ThemeMode,
} from "../shared/AppearanceControls";
import { Panel, WorkspaceFooter } from "../shared/Footers";
import { ImageLightbox } from "../shared/RichContentView";
import {
  SendModeTabs,
  SendQueueList,
  SendSettingsFields,
  SendShareResult,
} from "../shared/TransferControls";
import { navClass, sendZoneLabel } from "../shared/transferHelpers";
import { PasteEditor } from "./PasteEditor";
import { PasteList } from "./PasteList";
import { SendRecordsPanel } from "./SendRecordsPanel";
import { ShareBox } from "./ShareBox";

const BillingPanel = lazy(() => import("./BillingPanel"));
const SettingsPanel = lazy(() => import("./SettingsPanel"));
const AdminConsole = lazy(() => import("../admin/AdminConsole"));

export type WorkspaceViewProps = {
  user: User;
  catalog: PlanCatalog | null;
  locale: Locale;
  view: View;
  currentViewLabel: string;
  sidebarCollapsed: boolean;
  setSidebarCollapsed: Dispatch<SetStateAction<boolean>>;
  mobileMenuOpen: boolean;
  setMobileMenuOpen: Dispatch<SetStateAction<boolean>>;
  mobileMenuButtonRef: RefObject<HTMLButtonElement | null>;
  navigateWorkspace: (nextView: View) => void;
  workspaceStats: WorkspaceStat[];
  storagePercent: number;
  activePlan: Plan | undefined;
  query: string;
  setQuery: Dispatch<SetStateAction<string>>;
  filter: string;
  setFilter: Dispatch<SetStateAction<string>>;
  tagFilter: string;
  setTagFilter: Dispatch<SetStateAction<string>>;
  showWorkspaceSearch: boolean;
  normalizedWorkspaceQuery: string;
  message: string;
  verificationToken: string;
  setVerificationToken: Dispatch<SetStateAction<string>>;
  startVerification: () => Promise<void>;
  finishVerification: () => Promise<void>;
  busy: boolean;
  draft: Draft;
  setDraft: Dispatch<SetStateAction<Draft>>;
  sendMode: SendMode;
  switchSendMode: (mode: SendMode) => void;
  stageSendImage: (files: File[]) => Promise<void>;
  stageSendFiles: (files: File[]) => void;
  activeSendQueue: TransferQueue;
  transferLabels: TransferCopy;
  canCreateTags: boolean;
  draftTagCount: number;
  tagsPerPasteLimit: number;
  createPaste: () => Promise<void>;
  sendSettings: SendSettings;
  setSendSettings: Dispatch<SetStateAction<SendSettings>>;
  sendExpiryOptions: Array<{ seconds: number; label: string }>;
  selectedPaste: Paste | undefined;
  setSelectedPasteId: Dispatch<SetStateAction<string>>;
  attachFile: (file: File) => Promise<void>;
  textSend: {
    phase: TextSendPhase;
    reset: () => void;
  };
  sendTextDraft: () => void;
  cancelSend: (queue: TransferQueue) => Promise<void>;
  textSendStatusText: string;
  activeSendStatusText: string;
  sendShare: TransferQueueShare | null;
  pastes: Paste[];
  run: <T>(
    action: () => Promise<T>,
    success: string,
    saveKey?: string,
  ) => Promise<T | null>;
  refreshAuthed: () => Promise<void>;
  extendPaste: (paste: Paste, seconds: number) => Promise<void>;
  updatePasteFlag: (
    paste: Paste,
    field: "pinned" | "favorite",
  ) => Promise<void>;
  editDraft: { id: string; title: string; text: string; tags: string };
  setEditDraft: Dispatch<
    SetStateAction<{ id: string; title: string; text: string; tags: string }>
  >;
  saveSelectedPaste: () => Promise<void>;
  canEditSelectedTags: boolean;
  selectedTagsReadOnly: boolean;
  remoteDraftNotice: string;
  setRemoteDraftNotice: Dispatch<SetStateAction<string>>;
  followRemotePaste: (pasteId: string) => Promise<void>;
  shareDraft: ShareDraft;
  setShareDraft: Dispatch<SetStateAction<ShareDraft>>;
  shareToken: string;
  createShare: () => Promise<void>;
  openShare: () => Promise<void>;
  shareAccess: {
    paste: Paste;
    share: Share;
    transfer?: TransferAccess;
  } | null;
  accountStatus: StatusStream<AccountStatusSnapshot>;
  filteredSendRecords: TransferRecord[];
  sendPageCursors: string[];
  setSendPageCursors: Dispatch<SetStateAction<string[]>>;
  filteredShares: Share[];
  reportDraft: { target: string; reason: string };
  setReportDraft: Dispatch<SetStateAction<{ target: string; reason: string }>>;
  submitReport: (target?: string) => Promise<void>;
  redeemCodeInput: string;
  setRedeemCodeInput: Dispatch<SetStateAction<string>>;
  redeemMembershipCode: () => Promise<void>;
  logout: () => Promise<void>;
  pricesByPlan: Map<string, Price[]>;
  orders: Order[];
  makeOrder: (
    planId: string,
    period: string,
    provider: PaymentProvider,
  ) => Promise<void>;
  profileDraft: { displayName: string; language: Locale };
  setProfileDraft: Dispatch<
    SetStateAction<{ displayName: string; language: Locale }>
  >;
  updateProfile: () => Promise<void>;
  unlinkOAuth: (provider: string) => Promise<void>;
  logoutAll: () => Promise<void>;
  exportData: () => Promise<void>;
  requestDelete: () => Promise<void>;
  cancelDelete: () => Promise<void>;
  executeDelete: () => Promise<void>;
  saveResults: Record<string, SaveResult>;
  adminRefreshSignal: number;
  setMessage: (message: string) => void;
  setCatalog: Dispatch<SetStateAction<PlanCatalog | null>>;
  theme?: ThemeMode;
  onThemeChange?: (mode: ThemeMode) => void;
};

export function WorkspaceView({
  user,
  catalog,
  locale,
  view,
  currentViewLabel,
  sidebarCollapsed,
  setSidebarCollapsed,
  mobileMenuOpen,
  setMobileMenuOpen,
  mobileMenuButtonRef,
  navigateWorkspace,
  workspaceStats,
  storagePercent,
  activePlan,
  query,
  setQuery,
  filter,
  setFilter,
  tagFilter,
  setTagFilter,
  showWorkspaceSearch,
  normalizedWorkspaceQuery,
  message,
  verificationToken,
  setVerificationToken,
  startVerification,
  finishVerification,
  busy,
  draft,
  setDraft,
  sendMode,
  switchSendMode,
  stageSendImage,
  stageSendFiles,
  activeSendQueue,
  transferLabels,
  canCreateTags,
  draftTagCount,
  tagsPerPasteLimit,
  createPaste,
  sendSettings,
  setSendSettings,
  sendExpiryOptions,
  selectedPaste,
  setSelectedPasteId,
  attachFile,
  textSend,
  sendTextDraft,
  cancelSend,
  textSendStatusText,
  activeSendStatusText,
  sendShare,
  pastes,
  run,
  refreshAuthed,
  extendPaste,
  updatePasteFlag,
  editDraft,
  setEditDraft,
  saveSelectedPaste,
  canEditSelectedTags,
  selectedTagsReadOnly,
  remoteDraftNotice,
  setRemoteDraftNotice,
  followRemotePaste,
  shareDraft,
  setShareDraft,
  shareToken,
  createShare,
  openShare,
  shareAccess,
  accountStatus,
  filteredSendRecords,
  sendPageCursors,
  setSendPageCursors,
  filteredShares,
  reportDraft,
  setReportDraft,
  submitReport,
  redeemCodeInput,
  setRedeemCodeInput,
  redeemMembershipCode,
  logout,
  pricesByPlan,
  orders,
  makeOrder,
  profileDraft,
  setProfileDraft,
  updateProfile,
  unlinkOAuth,
  logoutAll,
  exportData,
  requestDelete,
  cancelDelete,
  executeDelete,
  saveResults,
  adminRefreshSignal,
  setMessage,
  setCatalog,
  theme = "system",
  onThemeChange,
}: WorkspaceViewProps) {
  const t = copyFor(locale);
  const attachmentInputId = useId();
  const attachInputId = useId();
  const imageInputId = useId();
  const [lightbox, setLightbox] = useState<{ src: string; alt: string } | null>(
    null,
  );
  const inboxPasteRef = useRef({
    view,
    draft,
    setDraft,
    switchSendMode,
    stageSendImage,
    stageSendFiles,
  });
  inboxPasteRef.current = {
    view,
    draft,
    setDraft,
    switchSendMode,
    stageSendImage,
    stageSendFiles,
  };

  useEffect(() => {
    function handleWindowPaste(event: ClipboardEvent) {
      if (inboxPasteRef.current.view !== "inbox") return;
      const target = event.target instanceof HTMLElement ? event.target : null;
      if (
        target &&
        (target.tagName === "INPUT" ||
          target.tagName === "TEXTAREA" ||
          target.tagName === "SELECT" ||
          target.isContentEditable)
      ) {
        return;
      }
      if (target?.closest(".send-panel")) return;
      const clipboard = event.clipboardData;
      if (!clipboard) return;
      const files = Array.from(clipboard.files);
      if (files.length > 0) {
        event.preventDefault();
        if (files.length === 1 && files[0].type.startsWith("image/")) {
          inboxPasteRef.current.switchSendMode("image");
          void inboxPasteRef.current.stageSendImage(files);
        } else {
          inboxPasteRef.current.switchSendMode("file");
          inboxPasteRef.current.stageSendFiles(files);
        }
        return;
      }
      const pastedText = clipboard.getData("text/plain");
      if (pastedText && pastedText.trim() !== "") {
        event.preventDefault();
        inboxPasteRef.current.switchSendMode("text");
        inboxPasteRef.current.setDraft({
          ...inboxPasteRef.current.draft,
          text: pastedText,
        });
      }
    }
    window.addEventListener("paste", handleWindowPaste);
    return () => window.removeEventListener("paste", handleWindowPaste);
  }, []);

  const panelFallback = (
    <p className="status-line" role="status">
      {t("loadingSession")}
    </p>
  );

  return (
    <main
      className={`app-shell${sidebarCollapsed ? " app-shell--sidebar-collapsed" : ""}${mobileMenuOpen ? " app-shell--menu-open" : ""}`}
      onKeyDown={(event) => {
        if (event.key === "Escape" && mobileMenuOpen) {
          setMobileMenuOpen(false);
          mobileMenuButtonRef.current?.focus();
        }
      }}
    >
      <aside className="sidebar" aria-label={t("workspaceMenu")}>
        <div className="sidebar-heading">
          <div className="brand-mark">
            <div className="brand-icon">
              <ClipboardCopy size={22} aria-hidden="true" />
            </div>
            <div>
              <strong>PasteBox</strong>
              <span>{user.email}</span>
            </div>
          </div>
          <span className="mobile-view-label" title={currentViewLabel}>
            {currentViewLabel}
          </span>
          <button
            aria-controls="workspace-navigation"
            aria-expanded={!sidebarCollapsed}
            aria-label={t(
              sidebarCollapsed ? "expandSidebar" : "collapseSidebar",
            )}
            className="sidebar-toggle"
            onClick={() => setSidebarCollapsed((collapsed) => !collapsed)}
            title={t(sidebarCollapsed ? "expandSidebar" : "collapseSidebar")}
            type="button"
          >
            {sidebarCollapsed ? (
              <PanelLeftOpen size={20} aria-hidden="true" />
            ) : (
              <PanelLeftClose size={20} aria-hidden="true" />
            )}
          </button>
          <button
            aria-controls="workspace-menu workspace-tools"
            aria-expanded={mobileMenuOpen}
            aria-label={t("workspaceMenu")}
            className="mobile-menu-toggle"
            onClick={() => setMobileMenuOpen((open) => !open)}
            ref={mobileMenuButtonRef}
            type="button"
          >
            {mobileMenuOpen ? (
              <X size={20} aria-hidden="true" />
            ) : (
              <Menu size={20} aria-hidden="true" />
            )}
          </button>
        </div>

        <div className="workspace-menu" id="workspace-menu">
          <p className="mobile-account">{user.email}</p>
          <nav className="nav-list" id="workspace-navigation">
            <button
              aria-label={t("inbox")}
              title={t("inbox")}
              className={navClass(view, "inbox")}
              type="button"
              onClick={() => navigateWorkspace("inbox")}
            >
              <Archive size={18} aria-hidden="true" />
              <span className="nav-label">{t("inbox")}</span>
            </button>
            <button
              aria-label={t("sends")}
              title={t("sends")}
              className={navClass(view, "sends")}
              type="button"
              onClick={() => navigateWorkspace("sends")}
            >
              <Send size={18} aria-hidden="true" />
              <span className="nav-label">{t("sends")}</span>
            </button>
            <button
              aria-label={t("shares")}
              title={t("shares")}
              className={navClass(view, "shared")}
              type="button"
              onClick={() => navigateWorkspace("shared")}
            >
              <Link2 size={18} aria-hidden="true" />
              <span className="nav-label">{t("shares")}</span>
            </button>
            {catalog?.pricingVisible !== false ? (
              <button
                aria-label={t("billing")}
                title={t("billing")}
                className={navClass(view, "billing")}
                type="button"
                onClick={() => navigateWorkspace("billing")}
              >
                <CreditCard size={18} aria-hidden="true" />
                <span className="nav-label">{t("billing")}</span>
              </button>
            ) : null}
            <button
              aria-label={t("settings")}
              title={t("settings")}
              className={navClass(view, "settings")}
              type="button"
              onClick={() => navigateWorkspace("settings")}
            >
              <UserRound size={18} aria-hidden="true" />
              <span className="nav-label">{t("settings")}</span>
            </button>
            {user.role === "admin" ? (
              <button
                aria-label={t("admin")}
                title={t("admin")}
                className={navClass(view, "admin")}
                type="button"
                onClick={() => navigateWorkspace("admin")}
              >
                <ShieldCheck size={18} aria-hidden="true" />
                <span className="nav-label">{t("admin")}</span>
              </button>
            ) : null}
          </nav>

          <section className="quota-panel" aria-label={t("currentPlan")}>
            <div className="quota-heading">
              <span className="quota-label">{t("currentPlan")}</span>
              <strong>{activePlan?.name ?? user.planId}</strong>
            </div>
            <dl className="workspace-usage">
              {workspaceStats.map((stat) => (
                <div className="usage-stat" key={stat.tone}>
                  <dt>{stat.label}</dt>
                  <dd>
                    <strong>{stat.value}</strong>
                    <span>{stat.detail}</span>
                  </dd>
                </div>
              ))}
            </dl>
            <div
              className="quota-bar"
              role="progressbar"
              aria-label={t("storage")}
              aria-valuemin={0}
              aria-valuemax={100}
              aria-valuenow={storagePercent}
            >
              <span style={{ width: `${storagePercent}%` }} />
            </div>
          </section>

          {catalog?.pricingVisible === false ? (
            <section className="sidebar-redeem-card">
              <div className="sidebar-redeem-header">
                <KeyRound size={15} aria-hidden="true" />
                <strong>{t("redeemCodeTitle")}</strong>
              </div>
              <div className="sidebar-redeem-form">
                <input
                  value={redeemCodeInput}
                  onChange={(event) => setRedeemCodeInput(event.target.value)}
                  placeholder={t("redeemCodePlaceholder")}
                  autoComplete="off"
                  spellCheck={false}
                />
                <button
                  type="button"
                  onClick={() => void redeemMembershipCode()}
                  disabled={busy || !redeemCodeInput.trim()}
                >
                  {t("redeemCodeAction")}
                </button>
              </div>
            </section>
          ) : null}

          <div className="sidebar-utility-dock">
            {onThemeChange ? (
              <AppearanceControls
                locale={locale}
                onThemeChange={onThemeChange}
                showLocale={false}
                theme={theme}
              />
            ) : null}

            <button
              aria-label={t("logout")}
              className="ghost-button sidebar-logout"
              onClick={logout}
              title={t("logout")}
              type="button"
            >
              <LogOut size={16} aria-hidden="true" />
              <span className="nav-label">{t("logout")}</span>
            </button>
          </div>
        </div>
      </aside>

      <section className="workspace">
        {showWorkspaceSearch ? (
          <header className="topbar" id="workspace-tools">
            <label className="search-box">
              <Search size={18} aria-hidden="true" />
              <input
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                type="search"
                placeholder={t("search")}
              />
              {query ? (
                <button
                  type="button"
                  className="search-clear-button"
                  onClick={() => setQuery("")}
                  aria-label={t("clearSearch")}
                >
                  <X size={14} aria-hidden="true" />
                </button>
              ) : null}
            </label>
            {view === "inbox" ? (
              <label className="select-box">
                <Filter size={18} aria-hidden="true" />
                <select
                  value={filter}
                  onChange={(event) => setFilter(event.target.value)}
                >
                  <option value="all">{t("all")}</option>
                  <option value="text">{t("text")}</option>
                  <option value="image">{t("images")}</option>
                  <option value="file">{t("files")}</option>
                  <option value="expiring">{t("expiring")}</option>
                  <option value="shared">{t("shared")}</option>
                  <option value="favorite">{t("favorites")}</option>
                </select>
              </label>
            ) : null}
          </header>
        ) : null}

        {message ? (
          <p className="status-line workspace-feedback" role="status">
            {message}
          </p>
        ) : null}

        {!user.emailVerified ? (
          <section className="verify-banner">
            <div>
              <strong>{t("emailVerificationRequired")}</strong>
              <span>{user.email}</span>
            </div>
            <input
              value={verificationToken}
              onChange={(event) => setVerificationToken(event.target.value)}
              placeholder={t("verificationToken")}
            />
            <button type="button" onClick={startVerification} disabled={busy}>
              <Send size={16} aria-hidden="true" />
              {t("send")}
            </button>
            <button
              type="button"
              onClick={finishVerification}
              disabled={busy || !verificationToken}
            >
              <MailCheck size={16} aria-hidden="true" />
              {t("verify")}
            </button>
          </section>
        ) : null}

        {view === "inbox" ? (
          <>
            <section className="composer" aria-label={t("newPrivatePaste")}>
              <div className="composer-toolbar">
                <SendModeTabs
                  ariaLabel={t("newPrivatePaste")}
                  className="send-mode-tabs"
                  idPrefix="send"
                  mode={sendMode}
                  onSelect={switchSendMode}
                  labels={transferLabels}
                />
                <div className="privacy-badge">
                  <LockKeyhole size={14} aria-hidden="true" />
                  <span>{t("private")}</span>
                </div>
              </div>
              <div
                aria-labelledby={`send-tab-${sendMode}`}
                className="send-panel"
                id={`send-panel-${sendMode}`}
                onPaste={(event) => {
                  const pasted = Array.from(event.clipboardData.files);
                  if (pasted.length === 0) return;
                  if (sendMode === "image") {
                    void stageSendImage(pasted);
                  } else if (sendMode === "file") {
                    stageSendFiles(pasted);
                  }
                }}
                role="tabpanel"
              >
                <input
                  className="title-input"
                  value={draft.title}
                  onChange={(event) =>
                    setDraft({ ...draft, title: event.target.value })
                  }
                  placeholder={t("titleThisPaste")}
                />
                {sendMode === "text" ? (
                  <textarea
                    value={draft.text}
                    onChange={(event) =>
                      setDraft({ ...draft, text: event.target.value })
                    }
                    placeholder={t("pasteTextPlaceholder")}
                  />
                ) : null}
                {sendMode !== "text" ? (
                  <>
                    <label
                      aria-disabled={!activeSendQueue.canStage}
                      className={`drop-zone ${activeSendQueue.canStage ? "" : "drop-zone--locked"}`}
                      htmlFor={
                        sendMode === "image" ? imageInputId : attachmentInputId
                      }
                      onDragOver={(event) => event.preventDefault()}
                      onDrop={(event) => {
                        event.preventDefault();
                        const dropped = Array.from(event.dataTransfer.files);
                        if (sendMode === "image") {
                          void stageSendImage(dropped);
                        } else {
                          stageSendFiles(dropped);
                        }
                      }}
                    >
                      <UploadCloud size={20} aria-hidden="true" />
                      <input
                        accept={sendMode === "image" ? "image/*" : undefined}
                        className="visually-hidden-file-input"
                        disabled={!activeSendQueue.canStage}
                        id={
                          sendMode === "image"
                            ? imageInputId
                            : attachmentInputId
                        }
                        multiple={sendMode === "file"}
                        type="file"
                        onChange={(event) => {
                          const files = Array.from(event.target.files ?? []);
                          event.target.value = "";
                          if (sendMode === "image") {
                            void stageSendImage(files);
                          } else {
                            stageSendFiles(files);
                          }
                        }}
                      />
                      {activeSendQueue.canStage
                        ? `${sendMode === "image" ? transferLabels.chooseImage : transferLabels.sendFile} · ${sendMode === "image" ? transferLabels.dropImageHint : transferLabels.dropFilesHint}`
                        : sendZoneLabel(activeSendQueue.phase, transferLabels)}
                    </label>
                    <SendQueueList
                      canRemove={activeSendQueue.canStage}
                      items={activeSendQueue.items}
                      labels={transferLabels}
                      onRemove={activeSendQueue.removeFile}
                    />
                  </>
                ) : null}
                <div className="composer-controls">
                  <label className="tag-input-wrap">
                    <Tags size={16} aria-hidden="true" />
                    <input
                      value={draft.tags}
                      onChange={(event) =>
                        setDraft({ ...draft, tags: event.target.value })
                      }
                      placeholder={
                        canCreateTags
                          ? t("tagsSeparatedByComma")
                          : t("upgradeForTags")
                      }
                      disabled={!canCreateTags}
                    />
                    <span className="tag-limit-note">
                      {canCreateTags
                        ? `${draftTagCount}/${tagsPerPasteLimit}`
                        : t("upgradeForTags")}
                    </span>
                  </label>
                </div>
                <SendSettingsFields
                  burnAfterReading={sendSettings.burnAfterReading}
                  claimQuota={sendSettings.claimQuota}
                  expiresInSeconds={draft.expiresInSeconds}
                  expiryOptions={sendExpiryOptions}
                  labels={transferLabels}
                  loginRequired={sendSettings.loginRequired}
                  maxClaimQuota={catalog?.transfers?.maxClaimQuota ?? 0}
                  onBurnAfterReading={(value) =>
                    setSendSettings({
                      ...sendSettings,
                      burnAfterReading: value,
                    })
                  }
                  onExpiry={(seconds) =>
                    setDraft({ ...draft, expiresInSeconds: seconds })
                  }
                  onLoginRequired={(value) =>
                    setSendSettings({ ...sendSettings, loginRequired: value })
                  }
                  onClaimQuota={(value) =>
                    setSendSettings({ ...sendSettings, claimQuota: value })
                  }
                  onPassword={(value) =>
                    setSendSettings({ ...sendSettings, password: value })
                  }
                  password={sendSettings.password}
                />

                <div className="button-row compact composer-action-bar">
                  {sendMode === "file" && selectedPaste ? (
                    <>
                      <button
                        type="button"
                        onClick={() =>
                          document.getElementById(attachInputId)?.click()
                        }
                      >
                        <Link2 size={16} aria-hidden="true" />
                        {transferLabels.attachToSelected}
                      </button>
                      <input
                        className="visually-hidden-file-input"
                        id={attachInputId}
                        type="file"
                        onChange={(event) => {
                          const file = event.target.files?.[0];
                          event.target.value = "";
                          if (file) void attachFile(file);
                        }}
                      />
                    </>
                  ) : null}
                  {sendMode === "text" ? (
                    <>
                      <button
                        className="primary-button"
                        type="button"
                        onClick={createPaste}
                        disabled={busy || draft.text.trim() === ""}
                      >
                        <Archive size={16} aria-hidden="true" />
                        {transferLabels.createRecord}
                      </button>
                      <button
                        type="button"
                        disabled={
                          draft.text.trim() === "" ||
                          textSend.phase === "sending"
                        }
                        onClick={sendTextDraft}
                      >
                        <Link2 size={16} aria-hidden="true" />
                        {textSend.phase === "sending"
                          ? transferLabels.sendingText
                          : transferLabels.sendText}
                      </button>
                    </>
                  ) : null}
                  {sendMode !== "text" && activeSendQueue.canSend ? (
                    <button
                      className="primary-button"
                      type="button"
                      onClick={activeSendQueue.start}
                    >
                      <UploadCloud size={16} aria-hidden="true" />
                      {fillCopy(transferLabels.sendFiles, {
                        count: activeSendQueue.items.length,
                      })}
                    </button>
                  ) : null}
                  {sendMode !== "text" && activeSendQueue.phase === "failed" ? (
                    <button type="button" onClick={activeSendQueue.retry}>
                      <RotateCcw size={16} aria-hidden="true" />
                      {activeSendQueue.counts.failed > 0
                        ? transferLabels.retryFailed
                        : transferLabels.retrySend}
                    </button>
                  ) : null}
                  {sendMode === "text" && textSend.phase === "failed" ? (
                    <button type="button" onClick={sendTextDraft}>
                      <RotateCcw size={16} aria-hidden="true" />
                      {transferLabels.retrySend}
                    </button>
                  ) : null}
                  {sendMode !== "text" &&
                  (activeSendQueue.phase === "uploading" ||
                    activeSendQueue.phase === "publishing" ||
                    activeSendQueue.phase === "failed") ? (
                    <button
                      type="button"
                      onClick={() => void cancelSend(activeSendQueue)}
                    >
                      <Ban size={16} aria-hidden="true" />
                      {transferLabels.cancelSend}
                    </button>
                  ) : null}
                </div>
                {sendMode === "text" ? (
                  textSendStatusText ? (
                    <div className="send-status">
                      <p className="status-line">{textSendStatusText}</p>
                    </div>
                  ) : null
                ) : activeSendStatusText ? (
                  <div className="send-status">
                    <p className="status-line">{activeSendStatusText}</p>
                  </div>
                ) : null}
                {sendShare ? (
                  <SendShareResult
                    copyLabel={t("copy")}
                    labels={transferLabels}
                    lineClassName="status-line"
                    locale={locale}
                    onCopy={(value) =>
                      void navigator.clipboard?.writeText(value)
                    }
                    onReset={
                      sendMode === "text"
                        ? textSend.reset
                        : activeSendQueue.reset
                    }
                    resetLabel={transferLabels.newSend}
                    share={sendShare}
                    wrapperClassName="send-status"
                  />
                ) : null}
              </div>
            </section>

            {tagFilter ? (
              <div className="tag-filter-bar">
                <button
                  className="status-pill tag-filter-pill"
                  type="button"
                  onClick={() => setTagFilter("")}
                  aria-label={`${t("clearTagFilter")}: ${tagFilter}`}
                >
                  <Tags size={14} aria-hidden="true" />
                  <span>
                    {t("filteredByTag")}: {tagFilter}
                  </span>
                </button>
              </div>
            ) : null}

            <section
              className={`content-grid${selectedPaste ? "" : " content-grid--list-only"}`}
            >
              <PasteList
                pastes={pastes}
                selectedId={selectedPaste?.id ?? ""}
                onSelect={setSelectedPasteId}
                onCopy={(text) => void navigator.clipboard?.writeText(text)}
                onDelete={async (id) => {
                  const deleted = await run(
                    () => client.deletePaste(id),
                    t("pasteDeleted"),
                  );
                  if (deleted === null) return;
                  setSelectedPasteId((current) =>
                    current === id ? "" : current,
                  );
                  await refreshAuthed();
                }}
                onExtend={(paste, seconds) => void extendPaste(paste, seconds)}
                onToggleFlag={(paste, field) =>
                  void updatePasteFlag(paste, field)
                }
                onFilterTag={setTagFilter}
                activeTag={tagFilter}
                locale={locale}
                renderFooterActions={(paste) => {
                  const cleanOrPendingCount = paste.attachments.filter(
                    (item) => item.scanStatus !== "malicious",
                  ).length;
                  const firstImage = paste.attachments.find(
                    (item) =>
                      item.contentType.startsWith("image/") &&
                      item.scanStatus !== "malicious",
                  );
                  if (cleanOrPendingCount < 2 && !firstImage) return null;
                  return (
                    <>
                      {cleanOrPendingCount >= 2 ? (
                        <a
                          className="attachment-link archive-download-link"
                          href={pasteArchiveDownloadPath(paste.id)}
                          onClick={(event) => event.stopPropagation()}
                        >
                          <Download aria-hidden="true" size={14} />
                          <span>{t("downloadZip")}</span>
                        </a>
                      ) : null}
                      {firstImage ? (
                        <button
                          type="button"
                          onClick={(event) => {
                            event.stopPropagation();
                            setLightbox({
                              src: attachmentDownloadPath(firstImage.id),
                              alt: firstImage.fileName,
                            });
                          }}
                        >
                          <ImageIcon aria-hidden="true" size={14} />
                          {t("zoomImage")}
                        </button>
                      ) : null}
                    </>
                  );
                }}
              />
              {selectedPaste ? (
                <aside className="side-panel" aria-label={t("edit")}>
                  <button
                    className="ghost-button detail-close"
                    onClick={() => setSelectedPasteId("")}
                    type="button"
                  >
                    <X size={16} aria-hidden="true" />
                    {t("closeDetails")}
                  </button>
                  <PasteEditor
                    paste={selectedPaste}
                    draft={editDraft}
                    onDraft={setEditDraft}
                    onSave={saveSelectedPaste}
                    tagLimit={tagsPerPasteLimit}
                    canEditTags={canEditSelectedTags}
                    tagsReadOnly={selectedTagsReadOnly}
                    remoteNotice={remoteDraftNotice === selectedPaste?.id}
                    onReloadRemote={() => {
                      if (selectedPaste)
                        void followRemotePaste(selectedPaste.id);
                    }}
                    onKeepRemote={() => setRemoteDraftNotice("")}
                    locale={locale}
                  />
                  <ShareBox
                    paste={selectedPaste}
                    draft={shareDraft}
                    token={shareToken}
                    onDraft={setShareDraft}
                    onCreate={createShare}
                    onOpen={() => void openShare()}
                    access={shareAccess}
                    locale={locale}
                  />
                </aside>
              ) : null}
            </section>
          </>
        ) : null}

        {view === "sends" ? (
          <SendRecordsPanel
            connection={accountStatus.connection}
            labels={transferLabels}
            locale={locale}
            onCopy={(value) => void navigator.clipboard?.writeText(value)}
            records={filteredSendRecords}
            emptyMessage={
              normalizedWorkspaceQuery
                ? t("noMatchingResults")
                : transferLabels.recordsEmpty
            }
            canPrevious={sendPageCursors.length > 1}
            canNext={Boolean(accountStatus.snapshot?.nextTransferCursor)}
            onPrevious={() => setSendPageCursors((pages) => pages.slice(0, -1))}
            onNext={() => {
              const cursor = accountStatus.snapshot?.nextTransferCursor;
              if (cursor) setSendPageCursors((pages) => [...pages, cursor]);
            }}
          />
        ) : null}

        {view === "shared" ? (
          <Panel
            title={t("shares")}
            meta={`${filteredShares.length} ${t("sharedLinks")}`}
          >
            {filteredShares.length === 0 ? (
              <p className="status-line">
                {normalizedWorkspaceQuery
                  ? t("noMatchingResults")
                  : t("sharesEmpty")}
              </p>
            ) : (
              filteredShares.map((share) => {
                const fullShareUrl = resolveShareUrl(share.url);
                const isRevoked = Boolean(share.revokedAt);
                return (
                  <article
                    className="list-card share-record-card"
                    key={share.id}
                  >
                    <div className="share-record-main">
                      <strong className="mono-url-text">{fullShareUrl}</strong>
                      <span>
                        {share.visitCount}/{share.maxVisits || "∞"}{" "}
                        {t("visits")} / {share.downloadCount}/
                        {share.maxDownloads || "∞"} {t("downloads")}
                      </span>
                      <span>
                        {share.loginRequired
                          ? t("loginRequired")
                          : t("anonymous")}{" "}
                        / {t("expires")}{" "}
                        {new Date(share.expiresAt).toLocaleString()}
                      </span>
                      {!isRevoked ? (
                        <ShareDeliveryExtras
                          locale={locale}
                          showCopy={false}
                          url={share.url}
                        />
                      ) : null}
                    </div>
                    <div className="button-row compact share-record-actions">
                      <CopyFeedbackButton
                        copiedLabel={t("copiedShort")}
                        disabled={isRevoked}
                        label={t("copyShareLink")}
                        value={fullShareUrl}
                      />
                      <button
                        type="button"
                        onClick={() => {
                          void run(
                            () => client.revokeShare(share.id),
                            t("shareRevoked"),
                          ).then(refreshAuthed);
                        }}
                        disabled={isRevoked}
                      >
                        {t("revoke")}
                      </button>
                      <button
                        className="ghost-button"
                        type="button"
                        onClick={() => {
                          setReportDraft({
                            target: `share:${share.id}`,
                            reason: reportDraft.reason,
                          });
                          void submitReport(`share:${share.id}`);
                        }}
                      >
                        {t("report")}
                      </button>
                    </div>
                  </article>
                );
              })
            )}
          </Panel>
        ) : null}

        {view === "billing" ? (
          <Suspense fallback={panelFallback}>
            <BillingPanel
              catalog={catalog}
              pricesByPlan={pricesByPlan}
              orders={orders}
              locale={locale}
              busy={busy}
              redeemCodeInput={redeemCodeInput}
              onRedeemCodeInput={setRedeemCodeInput}
              onRedeemCode={() => void redeemMembershipCode()}
              onMakeOrder={(planId, period, provider) =>
                void makeOrder(planId, period, provider)
              }
            />
          </Suspense>
        ) : null}

        {view === "settings" ? (
          <Suspense fallback={panelFallback}>
            <SettingsPanel
              user={user}
              locale={locale}
              busy={busy}
              profileDraft={profileDraft}
              reportDraft={reportDraft}
              onProfileDraft={setProfileDraft}
              onUpdateProfile={() => void updateProfile()}
              onUnlinkOAuth={(provider) => void unlinkOAuth(provider)}
              onLogoutAll={() => void logoutAll()}
              onExportData={() => void exportData()}
              onRequestDelete={() => void requestDelete()}
              onCancelDelete={() => void cancelDelete()}
              onExecuteDelete={() => void executeDelete()}
              onReportDraft={setReportDraft}
              onSubmitReport={() => void submitReport()}
            />
          </Suspense>
        ) : null}

        {view === "admin" && user.role === "admin" ? (
          <Suspense fallback={panelFallback}>
            <AdminConsole
              user={user}
              catalog={catalog}
              locale={locale}
              busy={busy}
              saveResults={saveResults}
              refreshSignal={adminRefreshSignal}
              run={run}
              onMessage={setMessage}
              onRefreshAuthed={refreshAuthed}
              onUpdateCatalog={setCatalog}
            />
          </Suspense>
        ) : null}
        <WorkspaceFooter locale={locale} />
      </section>
      {lightbox ? (
        <ImageLightbox
          alt={lightbox.alt}
          locale={locale}
          onClose={() => setLightbox(null)}
          src={lightbox.src}
        />
      ) : null}
    </main>
  );
}

export default WorkspaceView;
