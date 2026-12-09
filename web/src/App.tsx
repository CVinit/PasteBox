import {
  Suspense,
  lazy,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";

import {
  accountStatusStreamPath,
  client,
  formatBytes,
  shareStatusStreamPath,
  type AccountStatusSnapshot,
  type ApiError,
  type Order,
  type Paste,
  type PlanCatalog,
  type Price,
  type Quota,
  type Share,
  type SupportContacts,
  type TransferAccess,
  type TransferRecord,
  type TransferStatusSnapshot,
  type User,
} from "./api";
import {
  resolveEffectiveTheme,
  saveThemeMode,
  storedThemeMode,
  type ThemeMode,
} from "./features/shared/AppearanceControls";
import {
  authLinkFromLocation,
  authModeForPath,
  clearAuthLinkTokenFromLocation,
  isKnownFrontendPath,
  isPublicPagePath,
  isScenarioPath,
  isWorkspacePath,
  localizedPublicPath,
  moveToWorkspacePath,
  normalizedPathname,
  scenarioFromPath,
  shareTokenFromPath,
  splitLocalizedPath,
  workspacePathForView,
  workspaceViewFromPath,
} from "./features/shared/routing";
import {
  checkSendLimits,
  clampExpirySeconds,
  expiryOptionsFor,
  newClaimOperationId,
  parseTagInput,
  searchParams,
  sendLimitCopy,
  sendQueueStatus,
  shareFromTransfer,
  stageOneImage,
  textSendStatus,
  transferStateLabel,
} from "./features/shared/transferHelpers";
import {
  browserLocale,
  copyFor,
  localeFor,
  localeFromRequestParams,
  savePreferredLocale,
  storedPreferredLocale,
  transferCopyFor,
} from "./i18n";
import { useStatusStream } from "./statusSync";
import {
  useTextSend,
  useTransferQueue,
  type TextSendAdapter,
  type TransferQueue,
  type TransferQueueAdapter,
} from "./transferQueue";
import {
  defaultDraft,
  defaultSendSettings,
  defaultShareDraft,
  type AuthLink,
  type Draft,
  type Locale,
  type PaymentProvider,
  type PublicShareGate,
  type SaveResult,
  type SendMode,
  type SendSettings,
  type ShareDraft,
  type View,
  type WorkspaceStat,
} from "./types";
import "./styles.css";

const PublicPageRoute = lazy(() => import("./features/legal/PublicPageScreen"));
const PublicShareScreen = lazy(
  () => import("./features/share/PublicShareScreen"),
);
const AuthScreen = lazy(() => import("./features/auth/AuthScreen"));
const LandingPage = lazy(() => import("./features/landing/LandingPage"));
const NotFoundPage = lazy(() => import("./features/landing/NotFoundPage"));
const WorkspaceView = lazy(() => import("./features/workspace/WorkspaceView"));

function App() {
  const [guestLocale, setGuestLocale] = useState<Locale | null>(
    () => localeFromRequestParams() ?? storedPreferredLocale(),
  );
  const [themeMode, setThemeMode] = useState<ThemeMode>(() =>
    storedThemeMode(),
  );
  const requestLocale = useMemo(
    () => guestLocale ?? browserLocale,
    [guestLocale],
  );
  const [user, setUser] = useState<User | null>(null);
  const [sessionChecked, setSessionChecked] = useState(false);
  const [catalog, setCatalog] = useState<PlanCatalog | null>(null);
  const [quota, setQuota] = useState<Quota | null>(null);
  const [pastes, setPastes] = useState<Paste[]>([]);
  const [shares, setShares] = useState<Share[]>([]);
  const [orders, setOrders] = useState<Order[]>([]);
  const [adminRefreshSignal, setAdminRefreshSignal] = useState(0);
  const [currentPath, setCurrentPath] = useState<string>(() =>
    normalizedPathname(),
  );
  const [view, setView] = useState<View>(
    () => workspaceViewFromPath(normalizedPathname()) ?? "inbox",
  );
  const [sidebarCollapsed, setSidebarCollapsed] = useState(() => {
    try {
      return (
        window.localStorage.getItem("pastebox.sidebarCollapsed") === "true"
      );
    } catch {
      return false;
    }
  });
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const mobileMenuButtonRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    try {
      window.localStorage.setItem(
        "pastebox.sidebarCollapsed",
        String(sidebarCollapsed),
      );
    } catch {
      // Navigation still works when browser storage is unavailable.
    }
  }, [sidebarCollapsed]);

  useEffect(() => {
    function handlePopState() {
      const nextPath = normalizedPathname();
      setCurrentPath(nextPath);
      const nextView = workspaceViewFromPath(nextPath);
      if (nextView) setView(nextView);
    }
    window.addEventListener("popstate", handlePopState);
    return () => window.removeEventListener("popstate", handlePopState);
  }, []);

  function navigateWorkspace(nextView: View) {
    setView(nextView);
    setMobileMenuOpen(false);
    if (mobileMenuOpen) mobileMenuButtonRef.current?.focus();
  }

  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState("all");
  const [tagFilter, setTagFilter] = useState("");
  const [redeemCodeInput, setRedeemCodeInput] = useState("");
  useEffect(() => {
    setQuery("");
  }, [view]);
  const [draft, setDraft] = useState<Draft>(defaultDraft);
  const [selectedPasteId, setSelectedPasteId] = useState<string>("");
  useEffect(() => {
    setSelectedPasteId("");
    setMobileMenuOpen(false);
  }, [user?.id]);
  const [editDraft, setEditDraft] = useState({
    id: "",
    title: "",
    text: "",
    tags: "",
  });
  const [shareDraft, setShareDraft] = useState<ShareDraft>(defaultShareDraft);
  const [sendSettings, setSendSettings] =
    useState<SendSettings>(defaultSendSettings);
  const [shareToken, setShareToken] = useState("");
  const [publicShareToken] = useState(shareTokenFromPath);
  const [publicSharePassword, setPublicSharePassword] = useState("");
  const [publicShareGate, setPublicShareGate] = useState<PublicShareGate>(
    shareTokenFromPath ? "loading" : "error",
  );
  const autoOpenedShareToken = useRef("");
  const [shareAccess, setShareAccess] = useState<{
    paste: Paste;
    share: Share;
    transfer?: TransferAccess;
  } | null>(null);
  const claimOperation = useRef({ token: "", operationId: "" });
  const [claimBusy, setClaimBusy] = useState(false);
  const shareStatusRefresh = useRef({ token: "", attempts: 0 });
  const publicShareStatus = useStatusStream<TransferStatusSnapshot>(
    shareAccess?.transfer
      ? shareStatusStreamPath(shareAccess.share.token)
      : null,
  );
  const [authLink, setAuthLink] = useState<AuthLink | null>(() =>
    authLinkFromLocation(),
  );
  const [passwordResetLinkActive, setPasswordResetLinkActive] = useState(false);
  const [verificationToken, setVerificationToken] = useState("");
  const [reportDraft, setReportDraft] = useState({
    target: "",
    reason: "",
  });
  const [auth, setAuth] = useState({
    email: "",
    password: "",
    displayName: "",
    emailVerificationCode: "",
    turnstileToken: "",
  });
  const [resetToken, setResetToken] = useState("");
  const [profileDraft, setProfileDraft] = useState({
    displayName: "",
    language: requestLocale,
  });
  const [message, setMessage] = useState("");
  const [saveResults, setSaveResults] = useState<Record<string, SaveResult>>(
    {},
  );
  const [busy, setBusy] = useState(false);
  const [supportContacts, setSupportContacts] =
    useState<SupportContacts | null>(null);
  const { localeFromPath, basePath: currentBasePath } = useMemo(
    () => splitLocalizedPath(currentPath),
    [currentPath],
  );
  const locale = useMemo(() => {
    if (localeFromPath) return localeFromPath;
    if (
      (isScenarioPath(currentPath) || isPublicPagePath(currentPath)) &&
      currentBasePath !== "/" &&
      !guestLocale
    ) {
      return "en";
    }
    return localeFor(user?.language ?? guestLocale ?? browserLocale);
  }, [
    currentBasePath,
    currentPath,
    guestLocale,
    localeFromPath,
    user?.language,
  ]);
  const t = useMemo(() => copyFor(locale), [locale]);
  const transferLabels = useMemo(() => transferCopyFor(locale), [locale]);
  const handleLocaleChange = useCallback(
    (nextLocale: Locale) => {
      savePreferredLocale(nextLocale);
      setGuestLocale(nextLocale);
      if (
        isScenarioPath(currentPath) ||
        isPublicPagePath(currentPath) ||
        authModeForPath(currentPath) !== null
      ) {
        const nextPath = localizedPublicPath(currentPath, nextLocale);
        if (nextPath !== currentPath && typeof window !== "undefined") {
          window.history.pushState(null, "", nextPath);
          setCurrentPath(nextPath);
        }
      }
    },
    [currentPath],
  );
  const handlePublicNavigate = useCallback((nextHref: string) => {
    if (typeof window === "undefined") return;
    const nextPath = normalizedPathname(nextHref);
    window.history.pushState(null, "", nextPath);
    setCurrentPath(nextPath);
    if (typeof window.scrollTo === "function") {
      window.scrollTo({ top: 0, behavior: "smooth" });
    }
  }, []);
  const handleThemeChange = useCallback((nextTheme: ThemeMode) => {
    saveThemeMode(nextTheme);
    setThemeMode(nextTheme);
  }, []);
  useEffect(() => {
    document.documentElement.lang = locale;
  }, [locale]);
  useEffect(() => {
    const applyTheme = () => {
      document.documentElement.dataset.theme = resolveEffectiveTheme(themeMode);
    };
    applyTheme();
    if (themeMode !== "system" || typeof window.matchMedia !== "function") {
      return;
    }
    const media = window.matchMedia("(prefers-color-scheme: dark)");
    if (typeof media.addEventListener === "function") {
      media.addEventListener("change", applyTheme);
      return () => media.removeEventListener("change", applyTheme);
    }
    return undefined;
  }, [themeMode]);

  useEffect(() => {
    if (!shareAccess || shareAccess.share.maxVisits > 0) return;
    const share = shareAccess.share;
    const pending = shareAccess.paste.attachments.some(
      (attachment) => attachment.scanStatus === "pending",
    );
    if (!pending) return;
    if (shareStatusRefresh.current.token !== share.token) {
      shareStatusRefresh.current = { token: share.token, attempts: 0 };
    }
    if (shareStatusRefresh.current.attempts >= 20) return;
    shareStatusRefresh.current.attempts += 1;
    const timer = window.setTimeout(() => {
      void client
        .accessShare(share.token, publicSharePassword)
        .then((result) => setShareAccess(result))
        .catch(() => undefined);
    }, 3000);
    return () => window.clearTimeout(timer);
  }, [shareAccess, publicSharePassword]);

  const scenarioRoute = scenarioFromPath(currentPath);
  const knownFrontendRoute = isKnownFrontendPath(currentPath);
  const publicPageRoute = isPublicPagePath(currentPath);
  const authRoute = authModeForPath(currentPath);
  const workspaceRoute = isWorkspacePath(currentPath);
  const shouldProbeSession = Boolean(
    authLink?.kind === "email-verification" ||
    workspaceRoute ||
    authRoute ||
    scenarioRoute !== null,
  );

  useEffect(() => {
    if (!user || !workspaceRoute) return;
    if (view === "admin" && user.role !== "admin") {
      setView("inbox");
      window.history.replaceState(null, "", "/app/inbox");
      setCurrentPath("/app/inbox");
      return;
    }
    const activeUrlView = workspaceViewFromPath(currentPath);
    if (activeUrlView !== view) {
      const targetPath = workspacePathForView(view);
      window.history.pushState(null, "", targetPath);
      setCurrentPath(targetPath);
    }
  }, [currentPath, user, view, workspaceRoute]);

  const activePlan = useMemo(() => {
    const planId = user?.planId ?? "free";
    return (
      quota?.plan ??
      catalog?.plans.find((plan) => plan.id === planId) ??
      catalog?.plans[0]
    );
  }, [catalog, quota, user]);
  const storageUsed = quota?.activeStorageBytes ?? 0;
  const storageLimit = activePlan?.activeStorageBytes ?? 0;
  const storagePercent =
    storageLimit > 0
      ? Math.min(100, Math.round((storageUsed / storageLimit) * 100))
      : 0;

  const selectedPaste = useMemo(
    () => pastes.find((paste) => paste.id === selectedPasteId),
    [pastes, selectedPasteId],
  );
  const tagsPerPasteLimit = activePlan?.tagsPerPasteLimit ?? 0;
  const canCreateTags = tagsPerPasteLimit > 0;
  const draftTagCount = parseTagInput(draft.tags).length;
  const selectedTagsReadOnly = Boolean(
    selectedPaste && selectedPaste.tags.length > tagsPerPasteLimit,
  );
  const canEditSelectedTags = tagsPerPasteLimit > 0 && !selectedTagsReadOnly;

  const expiringCount = useMemo(
    () => pastes.filter((paste) => paste.secondsToLive <= 24 * 60 * 60).length,
    [pastes],
  );
  const attachmentCount = useMemo(
    () => pastes.reduce((total, paste) => total + paste.attachments.length, 0),
    [pastes],
  );
  const sharedPasteCount = useMemo(
    () => pastes.filter((paste) => paste.shareCount > 0).length,
    [pastes],
  );
  const workspaceStats: WorkspaceStat[] = useMemo(
    () => [
      {
        label: t("activePastesLabel"),
        value: String(quota?.activePasteCount ?? pastes.length),
        detail: `${activePlan?.activePasteLimit ?? 0} ${t("planLimit")}`,
        tone: "pastes",
      },
      {
        label: t("storage"),
        value: formatBytes(storageUsed),
        detail: `${storagePercent}% ${t("storageOf")} ${formatBytes(storageLimit)}`,
        tone: "storage",
      },
      {
        label: t("sharedLinks"),
        value: String(shares.length),
        detail: `${sharedPasteCount} ${t("pastesExposed")}`,
        tone: "shares",
      },
      {
        label: t("attachmentsLabel"),
        value: String(attachmentCount),
        detail: expiringCount
          ? `${expiringCount} ${t("expiringIn24h")}`
          : t("noUrgentExpiry"),
        tone: "attachments",
      },
    ],
    [
      activePlan?.activePasteLimit,
      attachmentCount,
      expiringCount,
      pastes.length,
      quota?.activePasteCount,
      sharedPasteCount,
      shares.length,
      storageLimit,
      storagePercent,
      storageUsed,
      t,
    ],
  );
  const currentViewLabel = t(view === "shared" ? "shares" : view);
  useEffect(() => {
    if (publicShareToken) {
      const shareTitle = shareAccess?.paste.title?.trim();
      document.title = shareTitle
        ? `${shareTitle} - PasteBox`
        : `${t("sharedPaste")} - PasteBox`;
      return;
    }
    if (publicPageRoute || scenarioRoute !== null || !knownFrontendRoute) {
      return;
    }
    if (authRoute) {
      document.title = `${t(authRoute === "register" ? "register" : "login")} - PasteBox`;
      return;
    }
    if (user && workspaceRoute) {
      document.title = `${currentViewLabel} - PasteBox`;
      return;
    }
    document.title = `PasteBox - ${t("privateCloudClipboard")}`;
  }, [
    authRoute,
    currentViewLabel,
    knownFrontendRoute,
    publicPageRoute,
    publicShareToken,
    scenarioRoute,
    shareAccess?.paste.title,
    t,
    user,
    workspaceRoute,
  ]);

  const pricesByPlan = useMemo(() => {
    const grouped = new Map<string, Price[]>();
    for (const price of catalog?.prices ?? []) {
      if (!price.visible) continue;
      const current = grouped.get(price.planId) ?? [];
      current.push(price);
      grouped.set(price.planId, current);
    }
    return grouped;
  }, [catalog]);

  const loadSupportContacts = useCallback(async () => {
    try {
      setSupportContacts(await client.supportContacts());
    } catch {
      setSupportContacts(null);
    }
  }, []);

  const refreshAuthed = useCallback(async () => {
    const [quotaResult, pasteResult, shareResult, orderResult] =
      await Promise.allSettled([
        client.quota(),
        client.pastes(searchParams(query, filter, tagFilter)),
        client.shares(),
        client.orders(),
      ]);
    if (quotaResult.status === "fulfilled") setQuota(quotaResult.value);
    if (pasteResult.status === "fulfilled") {
      setPastes(pasteResult.value.pastes);
    }
    if (shareResult.status === "fulfilled") setShares(shareResult.value.shares);
    if (orderResult.status === "fulfilled") setOrders(orderResult.value.orders);
  }, [filter, query, tagFilter]);

  const loadCore = useCallback(async () => {
    const [planCatalog, meResult] = await Promise.allSettled([
      client.plans(),
      client.me(),
    ]);
    if (planCatalog.status === "fulfilled") {
      setCatalog(planCatalog.value);
    }
    if (meResult.status === "fulfilled") {
      setUser(meResult.value);
      setProfileDraft({
        displayName: meResult.value.displayName,
        language: localeFor(meResult.value.language),
      });
      if (isWorkspacePath(normalizedPathname())) await refreshAuthed();
    }
    setSessionChecked(true);
  }, [refreshAuthed]);

  useEffect(() => {
    if (
      user &&
      authRoute &&
      !passwordResetLinkActive &&
      authLink?.kind !== "password-reset"
    ) {
      moveToWorkspacePath();
      setCurrentPath(normalizedPathname());
      void refreshAuthed();
    }
  }, [user, authRoute, passwordResetLinkActive, authLink, refreshAuthed]);

  const [sendPageCursors, setSendPageCursors] = useState<string[]>([""]);
  const sendPageCursor = sendPageCursors[sendPageCursors.length - 1];
  const accountStatus = useStatusStream<AccountStatusSnapshot>(
    user ? accountStatusStreamPath(sendPageCursor, selectedPasteId) : null,
  );
  const [sendRecords, setSendRecords] = useState<TransferRecord[]>([]);
  // remoteDraftNotice names the record whose remote version was held back, so
  // the editor can offer the choice instead of making it for the user.
  const [remoteDraftNotice, setRemoteDraftNotice] = useState("");
  const appliedSnapshotAt = useRef(0);
  const pasteSnapshot = useRef<Map<string, string>>(new Map());
  const editorStateRef = useRef({ selectedPasteId, editDraft });
  editorStateRef.current = { selectedPasteId, editDraft };
  const remoteRefreshGeneration = useRef(0);

  useEffect(() => {
    setSendRecords(accountStatus.snapshot?.transfers ?? []);
  }, [accountStatus.snapshot]);

  const showWorkspaceSearch =
    view === "inbox" || view === "sends" || view === "shared";
  const normalizedWorkspaceQuery = query.trim().toLowerCase();
  const filteredSendRecords = useMemo(() => {
    if (!normalizedWorkspaceQuery) return sendRecords;
    return sendRecords.filter((record) => {
      const stateText = transferStateLabel(record.state, transferLabels);
      return [
        record.title ?? "",
        record.pickupCode ?? "",
        record.shareUrl ?? "",
        record.shareToken ?? "",
        record.transferId,
        record.state,
        stateText,
      ]
        .join(" ")
        .toLowerCase()
        .includes(normalizedWorkspaceQuery);
    });
  }, [normalizedWorkspaceQuery, sendRecords, transferLabels]);
  const filteredShares = useMemo(() => {
    if (!normalizedWorkspaceQuery) return shares;
    const pasteTitles = new Map(pastes.map((paste) => [paste.id, paste.title]));
    return shares.filter((share) =>
      [
        share.url,
        share.token,
        share.id,
        share.pasteId,
        pasteTitles.get(share.pasteId) ?? "",
      ]
        .join(" ")
        .toLowerCase()
        .includes(normalizedWorkspaceQuery),
    );
  }, [normalizedWorkspaceQuery, pastes, shares]);

  // draftDirty is the whole protection: a draft that differs from the stored
  // record is never replaced by a remote version without the user asking.
  const draftDirty = useMemo(() => {
    if (!selectedPaste) return false;
    return (
      editDraft.title !== selectedPaste.title ||
      editDraft.text !== selectedPaste.text ||
      editDraft.tags !== selectedPaste.tags.join(", ")
    );
  }, [editDraft, selectedPaste]);

  // followRemotePaste replaces the editor with the version the server now holds.
  // Auto-follow requires a clean draft; the explicit reload button opts in.
  const followRemotePaste = useCallback(async (pasteId: string) => {
    const generation = ++remoteRefreshGeneration.current;
    const originalDraft = editorStateRef.current.editDraft;
    try {
      const fresh = await client.paste(pasteId);
      const current = editorStateRef.current;
      if (
        generation !== remoteRefreshGeneration.current ||
        current.selectedPasteId !== pasteId
      ) {
        return;
      }
      // Typing can start after the caller's dirty check but before this
      // response. Only replace the exact draft this request started with.
      if (current.editDraft !== originalDraft) {
        setRemoteDraftNotice(pasteId);
        return;
      }
      setPastes((items) =>
        items.some((item) => item.id === pasteId)
          ? items.map((item) => (item.id === pasteId ? fresh : item))
          : [...items, fresh],
      );
      setEditDraft({
        id: fresh.id,
        title: fresh.title,
        text: fresh.text,
        tags: fresh.tags.join(", "),
      });
      setRemoteDraftNotice("");
    } catch {
      // A failed follow-up leaves the draft as it was; the next snapshot or
      // the user's own refresh brings the newer version in.
    }
  }, []);

  // applyPasteChanges reacts to the record markers the channel reports. A
  // marker that moved on the server while the local list still shows the old
  // version is a remote edit; one the local list already shows is this device's
  // own save, so it costs nothing.
  useEffect(() => {
    const snapshot = accountStatus.snapshot;
    if (!snapshot || accountStatus.receivedAt === 0) return;
    if (appliedSnapshotAt.current === accountStatus.receivedAt) return;
    appliedSnapshotAt.current = accountStatus.receivedAt;

    const previous = pasteSnapshot.current;
    const next = new Map(
      snapshot.pastes.map((marker) => [
        marker.id,
        `${marker.status}|${marker.updatedAt}`,
      ]),
    );
    pasteSnapshot.current = next;

    const local = new Map(
      pastes.map((paste) => [paste.id, `${paste.status}|${paste.updatedAt}`]),
    );
    const stale: string[] = [];
    for (const [id, key] of next) {
      if (previous.get(id) === key) continue;
      if (local.get(id) === key) continue;
      stale.push(id);
    }
    const added = [...next.keys()].some((id) => !previous.has(id));
    const removed = [...previous.keys()].some((id) => !next.has(id));
    if (stale.length === 0 && !added && !removed) return;

    if (selectedPasteId && stale.includes(selectedPasteId) && draftDirty) {
      setRemoteDraftNotice(selectedPasteId);
      return;
    }
    if (selectedPasteId && stale.includes(selectedPasteId)) {
      void followRemotePaste(selectedPasteId);
      return;
    }
    void refreshAuthed();
  }, [
    accountStatus.receivedAt,
    accountStatus.snapshot,
    draftDirty,
    followRemotePaste,
    pastes,
    refreshAuthed,
    selectedPasteId,
  ]);

  // The lifetime a send may promise comes from the active plan, so the composer
  // cannot offer a duration the service would shorten.
  const sendRetentionSeconds = activePlan?.maxRetentionSeconds ?? 0;
  const sendExpiryOptions = useMemo(
    () => expiryOptionsFor(sendRetentionSeconds, draft.expiresInSeconds, t),
    [sendRetentionSeconds, draft.expiresInSeconds, t],
  );
  // A plan change must not leave the composer promising a lifetime the plan no
  // longer allows.
  useEffect(() => {
    if (sendRetentionSeconds <= 0) return;
    setDraft((current) => {
      const clamped = clampExpirySeconds(
        current.expiresInSeconds,
        sendRetentionSeconds,
      );
      return clamped === current.expiresInSeconds
        ? current
        : { ...current, expiresInSeconds: clamped };
    });
  }, [sendRetentionSeconds]);

  const [sendMode, setSendMode] = useState<SendMode>("file");
  // Tags name the record a send creates, so the composer's tag input applies to
  // every mode and stays plan-gated like any other record field.
  const sendTags = useMemo(
    () => (canCreateTags ? parseTagInput(draft.tags) : []),
    [canCreateTags, draft.tags],
  );
  // One send is a queue of files that share a single transfer, so the account
  // entry point and the guest workbench behave the same way. File and image mode
  // send the same shape (a manifest), which is why they share one adapter.
  const sendAdapter = useMemo<TransferQueueAdapter>(
    () => ({
      create: async (manifest, idempotencyKey) => {
        const created = await client.createTransfer({
          idempotencyKey,
          expiresInSeconds: draft.expiresInSeconds,
          password: sendSettings.password,
          loginRequired: sendSettings.loginRequired,
          claimQuota: sendSettings.claimQuota,
          burnAfterReading: sendSettings.burnAfterReading,
          title: draft.title.trim() || undefined,
          tags: sendTags,
          items: manifest,
        });
        return created.transfer.id;
      },
      upload: async (transferId, itemId, file, onProgress, signal) => {
        await client.uploadTransferItem(
          transferId,
          itemId,
          file,
          onProgress,
          signal,
        );
      },
      publish: async (transferId) => {
        const published = await client.publishTransfer(transferId);
        return shareFromTransfer(published.transfer);
      },
      cancel: async (transferId) => {
        await client.cancelTransfer(transferId);
      },
    }),
    [
      draft.expiresInSeconds,
      draft.title,
      sendSettings.burnAfterReading,
      sendSettings.claimQuota,
      sendSettings.loginRequired,
      sendSettings.password,
      sendTags,
    ],
  );
  // Text mode has no files to upload: its transfer is created with the body and
  // published straight away.
  const textSendAdapter = useMemo<TextSendAdapter>(
    () => ({
      create: async (idempotencyKey) => {
        const created = await client.createTransfer({
          idempotencyKey,
          expiresInSeconds: draft.expiresInSeconds,
          password: sendSettings.password,
          loginRequired: sendSettings.loginRequired,
          claimQuota: sendSettings.claimQuota,
          burnAfterReading: sendSettings.burnAfterReading,
          title: draft.title.trim() || undefined,
          text: draft.text,
          tags: sendTags,
          items: [],
        });
        return created.transfer.id;
      },
      publish: async (transferId) => {
        const published = await client.publishTransfer(transferId);
        return shareFromTransfer(published.transfer);
      },
    }),
    [
      draft.expiresInSeconds,
      draft.text,
      draft.title,
      sendSettings.burnAfterReading,
      sendSettings.claimQuota,
      sendSettings.loginRequired,
      sendSettings.password,
      sendTags,
    ],
  );
  const sendQueue = useTransferQueue(sendAdapter);
  const imageQueue = useTransferQueue(sendAdapter);
  const textSend = useTextSend(textSendAdapter);
  const activeSendQueue = sendMode === "image" ? imageQueue : sendQueue;
  const sendLimits = useMemo(
    () => ({
      singleFileBytes: activePlan?.singleFileBytes ?? 0,
      singlePasteBytes: activePlan?.singlePasteBytes ?? 0,
      attachmentsPerPasteLimit: activePlan?.attachmentsPerPasteLimit ?? 0,
    }),
    [activePlan],
  );
  const sendShare =
    sendMode === "text"
      ? textSend.phase === "sent"
        ? textSend.share
        : null
      : activeSendQueue.phase === "published"
        ? activeSendQueue.share
        : null;
  // A finished send refreshes the list and quota. Editor selection remains an
  // explicit record click, not a side effect of publishing content.
  useEffect(() => {
    if (!sendShare?.pasteId) return;
    void refreshAuthed();
  }, [refreshAuthed, sendShare]);

  useEffect(() => {
    if (publicPageRoute || publicShareToken || catalog) return;
    void client
      .plans()
      .then(setCatalog)
      .catch(() => undefined);
  }, [catalog, publicPageRoute, publicShareToken]);

  useEffect(() => {
    if (!publicPageRoute) return;
    void loadSupportContacts();
  }, [loadSupportContacts, publicPageRoute]);

  useEffect(() => {
    if (publicPageRoute) return;
    if (!shouldProbeSession) return;
    void loadCore();
  }, [loadCore, publicPageRoute, shouldProbeSession]);

  useEffect(() => {
    if (publicPageRoute) return;
    if (user && workspaceRoute && (view === "inbox" || !query)) {
      void refreshAuthed();
    }
  }, [
    filter,
    publicPageRoute,
    query,
    refreshAuthed,
    tagFilter,
    user,
    view,
    workspaceRoute,
  ]);

  useEffect(() => {
    if (!authLink || publicPageRoute) return;

    const link = authLink;
    setAuthLink(null);
    clearAuthLinkTokenFromLocation();

    if (link.kind === "password-reset") {
      setResetToken(link.token);
      setPasswordResetLinkActive(true);
      setMessage("");
      return;
    }

    async function completeAuthLink() {
      const updated = await run(
        () => client.finishEmailVerification(link.token),
        t("emailVerified"),
      );
      if (updated) {
        await applyVerifiedEmail(updated);
      }
    }

    void completeAuthLink();
  }, [authLink, loadCore, publicPageRoute, refreshAuthed, t, user]);

  useEffect(() => {
    if (!selectedPaste) {
      setEditDraft({ id: "", title: "", text: "", tags: "" });
      return;
    }
    setEditDraft({
      id: selectedPaste.id,
      title: selectedPaste.title,
      text: selectedPaste.text,
      tags: selectedPaste.tags.join(", "),
    });
  }, [selectedPaste?.id]);

  async function run<T>(
    action: () => Promise<T>,
    success: string,
    saveKey?: string,
  ): Promise<T | null> {
    setBusy(true);
    setMessage("");
    if (saveKey)
      setSaveResults((previous) => ({
        ...previous,
        [saveKey]: { text: t("saving"), error: false },
      }));
    try {
      const result = await action();
      if (!saveKey) setMessage(success);
      if (saveKey)
        setSaveResults((previous) => ({
          ...previous,
          [saveKey]: { text: success, error: false },
        }));
      return result;
    } catch (error) {
      const apiError = error as ApiError;
      if (!saveKey) setMessage(apiError.message || t("requestFailed"));
      if (saveKey)
        setSaveResults((previous) => ({
          ...previous,
          [saveKey]: {
            text: apiError.message || t("requestFailed"),
            error: true,
          },
        }));
      return null;
    } finally {
      setBusy(false);
    }
  }

  async function applyVerifiedEmail(updated: User) {
    setAuth((current) => ({ ...current, email: updated.email }));
    setVerificationToken("");
    if (!user) {
      setMessage(t("emailVerifiedLogin"));
      await loadCore();
      return;
    }
    if (updated.id !== user.id) {
      setMessage(t("emailVerifiedDifferentAccount"));
      return;
    }
    setUser(updated);
    setProfileDraft({
      displayName: updated.displayName,
      language: localeFor(updated.language),
    });
    await refreshAuthed();
  }

  async function register() {
    if (user || !sessionChecked) return;
    const result = await run(
      () =>
        client.register({
          email: auth.email,
          password: auth.password,
          displayName: auth.displayName,
          language: locale,
          emailVerificationCode: auth.emailVerificationCode,
          turnstileToken: auth.turnstileToken,
        }),
      t("accountReady"),
    );
    if (result) {
      setUser(result.user);
      setVerificationToken(result.devEmailVerificationToken ?? "");
      setProfileDraft({
        displayName: result.user.displayName,
        language: localeFor(result.user.language),
      });
      moveToWorkspacePath();
      setCurrentPath(normalizedPathname());
      await refreshAuthed();
    }
  }

  async function login() {
    const result = await run(
      () => client.login({ email: auth.email, password: auth.password }),
      t("signedIn"),
    );
    if (result) {
      setUser(result.user);
      setVerificationToken("");
      setProfileDraft({
        displayName: result.user.displayName,
        language: localeFor(result.user.language),
      });
      moveToWorkspacePath();
      setCurrentPath(normalizedPathname());
      await refreshAuthed();
    }
  }

  async function startRegistrationVerification() {
    const result = await run(
      () => client.startRegistrationVerification(auth.email),
      t("registrationCodeIssued"),
    );
    if (result?.devToken) {
      setAuth((current) => ({
        ...current,
        emailVerificationCode: result.devToken ?? "",
      }));
    }
  }

  function googleOAuth() {
    window.location.assign(client.googleOAuthStartPath("/app", locale));
  }

  function githubOAuth() {
    window.location.assign(client.githubOAuthStartPath("/app", locale));
  }

  async function startVerification() {
    const result = await run(
      () => client.startEmailVerification(),
      t("verificationIssued"),
    );
    if (result?.devToken) setVerificationToken(result.devToken);
  }

  async function finishVerification() {
    const updated = await run(
      () => client.finishEmailVerification(verificationToken),
      t("emailVerified"),
    );
    if (updated) {
      await applyVerifiedEmail(updated);
    }
  }

  async function logout() {
    await run(() => client.logout(), t("signedOut"));
    setUser(null);
    setPastes([]);
    setShares([]);
    setQuota(null);
  }

  async function logoutAll() {
    await run(() => client.logoutAll(), t("allSessionsSignedOut"));
    setUser(null);
    setPastes([]);
    setShares([]);
    setQuota(null);
  }

  async function passwordReset() {
    const result = await run(
      () => client.passwordReset(auth.email),
      t("passwordResetIssued"),
    );
    if (result?.devToken) {
      setResetToken(result.devToken);
      setPasswordResetLinkActive(true);
      setMessage("");
    }
  }

  async function finishPasswordReset() {
    const result = await run(
      () => client.finishPasswordReset(resetToken, auth.password),
      t("passwordUpdated"),
    );
    if (result) {
      setResetToken("");
      setPasswordResetLinkActive(false);
      setAuth((current) => ({ ...current, password: "" }));
      if (
        typeof window !== "undefined" &&
        normalizedPathname() === "/password-reset"
      ) {
        window.history.replaceState(null, "", "/login");
        setCurrentPath("/login");
      }
    }
  }

  function cancelPasswordReset() {
    setResetToken("");
    setPasswordResetLinkActive(false);
    setMessage("");
    if (
      typeof window !== "undefined" &&
      normalizedPathname() === "/password-reset"
    ) {
      window.history.replaceState(null, "", "/login");
      setCurrentPath("/login");
    }
  }

  async function submitReport(target = reportDraft.target) {
    const report = await run(
      () => client.report({ target, reason: reportDraft.reason || "abuse" }),
      t("reportSubmitted"),
    );
    if (report) {
      setReportDraft({ target: "", reason: "" });
      setAdminRefreshSignal((value) => value + 1);
    }
  }

  async function createPaste() {
    const paste = await run(
      () =>
        client.createPaste({
          title: draft.title,
          text: draft.text,
          tags: draft.tags
            ? canCreateTags
              ? parseTagInput(draft.tags)
              : []
            : [],
          pinned: draft.pinned,
          favorite: draft.favorite,
          expiresInSeconds: draft.expiresInSeconds,
        }),
      t("pasteCreated"),
    );
    if (paste) {
      setDraft(defaultDraft);
      await refreshAuthed();
    }
  }

  // The send area declares every file before anything is uploaded, because the
  // server publishes one share for the whole manifest only once all of it has
  // landed. Files can only join a send that has not started yet.
  // Switching modes keeps every draft: staged files, a staged image and the
  // typed text all stay where they were, so a switch cannot lose work.
  function switchSendMode(nextMode: SendMode) {
    setSendMode(nextMode);
    setMessage("");
  }

  function stageSendFiles(files: File[]) {
    if (files.length === 0) return;
    const labels = transferCopyFor(locale);
    const violation = checkSendLimits(sendQueue.items, files, sendLimits);
    if (violation) {
      setMessage(sendLimitCopy(violation, labels));
      return;
    }
    if (!sendQueue.addFiles(files)) {
      setMessage(labels.manifestFrozen);
      return;
    }
    setMessage("");
  }

  // Image mode sends one image; the shared helper decides whether a pick
  // replaces a draft, starts over, or has to be refused.
  async function stageSendImage(files: File[]) {
    const result = await stageOneImage(
      imageQueue,
      files[0],
      sendLimits,
      transferCopyFor(locale),
    );
    if (result.kind === "error" || result.kind === "limit") {
      setMessage(result.message);
    } else if (result.kind === "staged") {
      setMessage("");
    }
  }

  // A text send is one create plus one publish; the body is the content.
  function sendTextDraft() {
    if (draft.text.trim() === "") return;
    setMessage("");
    void textSend.send(`${draft.title}\u0000${draft.text}`);
  }

  const activeSendStatusText = sendQueueStatus(
    activeSendQueue.phase,
    activeSendQueue.counts,
    activeSendQueue.error,
    transferLabels,
  );
  const textSendStatusText = textSendStatus(
    textSend.phase,
    textSend.error,
    transferLabels,
  );

  // A cancel only claims success when the server confirmed it dropped the draft.
  async function cancelSend(queue: TransferQueue) {
    const labels = transferCopyFor(locale);
    const canceled = await queue.cancel();
    setMessage(canceled ? labels.canceled : labels.failed);
  }

  // Attaching a file to an existing record stays an explicit action, so the
  // file-first entry point cannot silently modify a historical note.
  async function attachFile(file: File) {
    let targetPaste = selectedPaste;
    if (!targetPaste) {
      const createdPaste = await run(
        () =>
          client.createPaste({
            title: file.name,
            text: "",
            tags: [],
            pinned: false,
            favorite: false,
            expiresInSeconds: draft.expiresInSeconds,
          }),
        t("pasteCreated"),
      );
      if (!createdPaste) return;
      targetPaste = createdPaste;
    }

    const uploaded = await run(
      () => client.uploadAttachment(targetPaste.id, file),
      t("attachmentUploaded"),
    );
    if (uploaded) await refreshAuthed();
  }

  async function createShare() {
    if (!selectedPaste) return;
    const share = await run(
      () =>
        client.createShare(selectedPaste.id, {
          password: shareDraft.password,
          loginRequired: shareDraft.loginRequired,
          maxVisits: shareDraft.maxVisits,
          maxDownloads: shareDraft.maxDownloads,
          expiresInSeconds: shareDraft.expiresInSeconds,
        }),
      t("shareLinkCreated"),
    );
    if (share) {
      setShareToken(share.token);
      await refreshAuthed();
    }
  }

  async function openShare(token = shareToken) {
    const result = await run(
      () => client.accessShare(token, shareDraft.password),
      t("shareOpened"),
    );
    if (result) setShareAccess(result);
  }

  // A destroyed send is a terminal state rather than a failed request, so the
  // page says what happened and where the background cleanup stands instead of
  // echoing the server's wording.
  function publicShareFailureMessage(error: unknown): string {
    const apiError = error as ApiError;
    if (apiError.code === "transfer_destroyed") {
      return transferCopyFor(locale).burnDestroyed;
    }
    return apiError.message || transferCopyFor(locale).claimFailed;
  }

  async function openPublicShare(
    passwordOverride?: string,
    options?: { silentPasswordPrompt?: boolean },
  ) {
    const token = publicShareToken.trim();
    if (!token) {
      setShareAccess(null);
      setPublicShareGate("error");
      return;
    }
    const password =
      passwordOverride !== undefined ? passwordOverride : publicSharePassword;
    setBusy(true);
    setMessage("");
    try {
      const result = await client.accessShare(token, password);
      setShareAccess(result);
      setPublicShareGate("open");
    } catch (error) {
      // The content is gone, so the page must not keep showing a stale view.
      setShareAccess(null);
      const apiError = error as ApiError;
      if (apiError.code === "invalid_share_password") {
        setPublicShareGate("password");
        setMessage(
          options?.silentPasswordPrompt ? "" : publicShareFailureMessage(error),
        );
      } else if (apiError.code === "login_required") {
        setPublicShareGate("login");
        setMessage("");
      } else {
        setPublicShareGate("error");
        setMessage(publicShareFailureMessage(error));
      }
    } finally {
      setBusy(false);
    }
  }

  // Open passwordless shares immediately upon arriving at /s/<token> so
  // recipients never land on an unnecessary password form. The ref prevents
  // React StrictMode's double-mount from sending two access requests.
  useEffect(() => {
    if (!publicShareToken || publicPageRoute) return;
    if (autoOpenedShareToken.current === publicShareToken) return;
    autoOpenedShareToken.current = publicShareToken;
    setPublicShareGate("loading");
    setShareAccess(null);
    setMessage("");
    void openPublicShare("", { silentPasswordPrompt: true });
  }, [publicPageRoute, publicShareToken]);

  // claimPublicShare spends one anonymous claim slot and then re-opens the page,
  // so what the recipient sees is the server's answer — the claimed session and,
  // for text, the body — rather than a client guess. The operation id is kept
  // per share so a retry after a network failure replays the same claim instead
  // of spending another slot.
  // runClaimAction is the shared shape of the two claim actions: both report a
  // failure the same way and both re-open the page, because the server owns the
  // claim state and its remaining count.
  async function runClaimAction(action: () => Promise<unknown>) {
    setClaimBusy(true);
    setMessage("");
    try {
      await action();
      await openPublicShare();
      // The claim credential arrived after the channel opened, so the channel
      // has to be replaced by one that carries it.
      publicShareStatus.reconnect();
    } catch (error) {
      setMessage(publicShareFailureMessage(error));
    } finally {
      setClaimBusy(false);
    }
  }

  // claimPublicShare spends one anonymous claim slot. The operation id is kept
  // per share so a retry after a network failure replays the same claim instead
  // of spending another slot.
  async function claimPublicShare() {
    const access = shareAccess;
    if (!access?.transfer) return;
    const token = access.share.token;
    if (claimOperation.current.token !== token) {
      claimOperation.current = { token, operationId: newClaimOperationId() };
    }
    await runClaimAction(() =>
      client.claimTransfer(
        token,
        publicSharePassword,
        claimOperation.current.operationId,
      ),
    );
  }

  // completePublicClaim ends the session early. The slot it spent is not
  // refunded, so the page is re-opened to show the server's remaining count.
  async function completePublicClaim() {
    const access = shareAccess;
    const claimId = access?.transfer?.claimId;
    if (!access || !claimId) return;
    await runClaimAction(() =>
      client.completeTransferClaim(access.share.token, claimId),
    );
  }

  async function saveSelectedPaste() {
    if (!selectedPaste || editDraft.id !== selectedPaste.id) return;
    const updated = await run(
      () =>
        client.updatePaste(selectedPaste.id, {
          title: editDraft.title,
          text: editDraft.text,
          tags: canEditSelectedTags
            ? parseTagInput(editDraft.tags)
            : selectedPaste.tags,
        }),
      t("pasteUpdated"),
    );
    if (updated) {
      setPastes((items) =>
        items.map((item) => (item.id === updated.id ? updated : item)),
      );
      // Saving settles the record the notice was about.
      setRemoteDraftNotice("");
      await refreshAuthed();
    }
  }

  async function updatePasteFlag(paste: Paste, field: "pinned" | "favorite") {
    const updated = await run(
      () => client.updatePaste(paste.id, { [field]: !paste[field] }),
      field === "pinned" ? t("pinUpdated") : t("favoriteUpdated"),
    );
    if (updated) {
      setPastes((items) =>
        items.map((item) => (item.id === updated.id ? updated : item)),
      );
      await refreshAuthed();
    }
  }

  async function extendPaste(paste: Paste, expiresInSeconds: number) {
    const updated = await run(
      () => client.extendPaste(paste.id, expiresInSeconds),
      t("expirationExtended"),
    );
    if (updated) {
      setPastes((items) =>
        items.map((item) => (item.id === updated.id ? updated : item)),
      );
      await refreshAuthed();
    }
  }

  async function makeOrder(
    planId: string,
    period: string,
    provider: PaymentProvider,
  ) {
    const order = await run(
      () => client.createOrder({ provider, planId, period }),
      t("orderCreated"),
    );
    if (order) await refreshAuthed();
  }

  async function exportData() {
    const payload = await run(() => client.exportMe(), t("exportGenerated"));
    if (payload) {
      const url = URL.createObjectURL(
        new Blob([JSON.stringify(payload, null, 2)], {
          type: "application/json",
        }),
      );
      const link = document.createElement("a");
      link.href = url;
      link.download = "pastebox-export.json";
      link.click();
      URL.revokeObjectURL(url);
    }
  }

  async function requestDelete() {
    const updated = await run(
      () => client.requestDelete(),
      t("deletionScheduled"),
    );
    if (updated) setUser(updated);
  }

  async function cancelDelete() {
    const updated = await run(
      () => client.cancelDelete(),
      t("deletionCanceled"),
    );
    if (updated) setUser(updated);
  }

  async function executeDelete() {
    const result = await run(() => client.executeDelete(), t("accountDeleted"));
    if (result) {
      setUser(null);
      setPastes([]);
      setShares([]);
      setQuota(null);
    }
  }

  async function updateProfile() {
    const nextLocale = localeFor(profileDraft.language);
    const nextT = copyFor(nextLocale);
    const updated = await run(
      () => client.updateMe(profileDraft),
      nextT("profileUpdated"),
    );
    if (updated) {
      setUser(updated);
      setProfileDraft({
        displayName: updated.displayName,
        language: localeFor(updated.language),
      });
    }
  }

  async function unlinkOAuth(provider: string) {
    const updated = await run(
      () => client.unlinkOAuth(provider),
      t("oauthUnlinked"),
    );
    if (updated) setUser(updated);
  }

  async function redeemMembershipCode() {
    const code = redeemCodeInput.trim();
    if (!code) return;
    const updated = await run(
      () => client.redeemCode(code),
      t("redeemCodeSuccess"),
    );
    if (updated) {
      setUser(updated);
      setRedeemCodeInput("");
      await refreshAuthed();
    }
  }

  const routeFallback = (
    <main className="session-loading" role="status">
      {t("loadingSession")}
    </main>
  );

  if (publicPageRoute) {
    return (
      <Suspense fallback={routeFallback}>
        <PublicPageRoute
          pathname={currentPath}
          contacts={supportContacts}
          locale={locale}
          onLocaleChange={handleLocaleChange}
          theme={themeMode}
          onThemeChange={handleThemeChange}
        />
      </Suspense>
    );
  }

  if (publicShareToken) {
    return (
      <Suspense fallback={routeFallback}>
        <PublicShareScreen
          gate={publicShareGate}
          password={publicSharePassword}
          access={shareAccess}
          message={message}
          busy={busy}
          claimBusy={claimBusy}
          onPassword={setPublicSharePassword}
          onOpen={() => void openPublicShare()}
          onClaim={() => void claimPublicShare()}
          onCompleteClaim={() => void completePublicClaim()}
          live={publicShareStatus.snapshot}
          liveConnection={publicShareStatus.connection}
          locale={locale}
          onLocaleChange={handleLocaleChange}
          theme={themeMode}
          onThemeChange={handleThemeChange}
        />
      </Suspense>
    );
  }

  if (authRoute && !sessionChecked && !passwordResetLinkActive) {
    return routeFallback;
  }

  if (authRoute && (!user || passwordResetLinkActive)) {
    return (
      <Suspense fallback={routeFallback}>
        <AuthScreen
          mode={authRoute}
          auth={auth}
          busy={busy}
          message={message}
          passwordResetLinkActive={passwordResetLinkActive}
          onAuth={setAuth}
          onLogin={() => void login()}
          onRegister={() => void register()}
          onStartRegistrationVerification={() =>
            void startRegistrationVerification()
          }
          onGoogle={googleOAuth}
          onGithub={githubOAuth}
          onPasswordReset={() => void passwordReset()}
          onFinishPasswordReset={() => void finishPasswordReset()}
          onCancelPasswordReset={cancelPasswordReset}
          registration={catalog?.registration}
          locale={locale}
          onLocaleChange={handleLocaleChange}
          theme={themeMode}
          onThemeChange={handleThemeChange}
        />
      </Suspense>
    );
  }

  if (!knownFrontendRoute) {
    return (
      <Suspense fallback={routeFallback}>
        <NotFoundPage
          locale={locale}
          onLocaleChange={handleLocaleChange}
          onNavigate={handlePublicNavigate}
          theme={themeMode}
          onThemeChange={handleThemeChange}
        />
      </Suspense>
    );
  }

  if (scenarioRoute !== null || !user) {
    return (
      <Suspense fallback={routeFallback}>
        <LandingPage
          catalog={catalog}
          locale={locale}
          user={user}
          sessionChecked={sessionChecked}
          onLocaleChange={handleLocaleChange}
          onNavigate={handlePublicNavigate}
          scenario={scenarioRoute ?? "home"}
          theme={themeMode}
          onThemeChange={handleThemeChange}
        />
      </Suspense>
    );
  }

  return (
    <Suspense fallback={routeFallback}>
      <WorkspaceView
        user={user}
        catalog={catalog}
        locale={locale}
        view={view}
        currentViewLabel={currentViewLabel}
        sidebarCollapsed={sidebarCollapsed}
        setSidebarCollapsed={setSidebarCollapsed}
        mobileMenuOpen={mobileMenuOpen}
        setMobileMenuOpen={setMobileMenuOpen}
        mobileMenuButtonRef={mobileMenuButtonRef}
        navigateWorkspace={navigateWorkspace}
        workspaceStats={workspaceStats}
        storagePercent={storagePercent}
        activePlan={activePlan}
        query={query}
        setQuery={setQuery}
        filter={filter}
        setFilter={setFilter}
        tagFilter={tagFilter}
        setTagFilter={setTagFilter}
        showWorkspaceSearch={showWorkspaceSearch}
        normalizedWorkspaceQuery={normalizedWorkspaceQuery}
        message={message}
        verificationToken={verificationToken}
        setVerificationToken={setVerificationToken}
        startVerification={startVerification}
        finishVerification={finishVerification}
        busy={busy}
        draft={draft}
        setDraft={setDraft}
        sendMode={sendMode}
        switchSendMode={switchSendMode}
        stageSendImage={stageSendImage}
        stageSendFiles={stageSendFiles}
        activeSendQueue={activeSendQueue}
        transferLabels={transferLabels}
        canCreateTags={canCreateTags}
        draftTagCount={draftTagCount}
        tagsPerPasteLimit={tagsPerPasteLimit}
        createPaste={createPaste}
        sendSettings={sendSettings}
        setSendSettings={setSendSettings}
        sendExpiryOptions={sendExpiryOptions}
        selectedPaste={selectedPaste}
        setSelectedPasteId={setSelectedPasteId}
        attachFile={attachFile}
        textSend={textSend}
        sendTextDraft={sendTextDraft}
        cancelSend={cancelSend}
        textSendStatusText={textSendStatusText}
        activeSendStatusText={activeSendStatusText}
        sendShare={sendShare}
        pastes={pastes}
        run={run}
        refreshAuthed={refreshAuthed}
        extendPaste={extendPaste}
        updatePasteFlag={updatePasteFlag}
        editDraft={editDraft}
        setEditDraft={setEditDraft}
        saveSelectedPaste={saveSelectedPaste}
        canEditSelectedTags={canEditSelectedTags}
        selectedTagsReadOnly={selectedTagsReadOnly}
        remoteDraftNotice={remoteDraftNotice}
        setRemoteDraftNotice={setRemoteDraftNotice}
        followRemotePaste={followRemotePaste}
        shareDraft={shareDraft}
        setShareDraft={setShareDraft}
        shareToken={shareToken}
        createShare={createShare}
        openShare={() => openShare()}
        shareAccess={shareAccess}
        accountStatus={accountStatus}
        filteredSendRecords={filteredSendRecords}
        sendPageCursors={sendPageCursors}
        setSendPageCursors={setSendPageCursors}
        filteredShares={filteredShares}
        reportDraft={reportDraft}
        setReportDraft={setReportDraft}
        submitReport={submitReport}
        redeemCodeInput={redeemCodeInput}
        setRedeemCodeInput={setRedeemCodeInput}
        redeemMembershipCode={redeemMembershipCode}
        logout={logout}
        pricesByPlan={pricesByPlan}
        orders={orders}
        makeOrder={makeOrder}
        profileDraft={profileDraft}
        setProfileDraft={setProfileDraft}
        updateProfile={updateProfile}
        unlinkOAuth={unlinkOAuth}
        logoutAll={logoutAll}
        exportData={exportData}
        requestDelete={requestDelete}
        cancelDelete={cancelDelete}
        executeDelete={executeDelete}
        saveResults={saveResults}
        adminRefreshSignal={adminRefreshSignal}
        setMessage={setMessage}
        setCatalog={setCatalog}
        theme={themeMode}
        onThemeChange={handleThemeChange}
      />
    </Suspense>
  );
}

export default App;
