import type {
  AdminQueues,
  AlertEvent,
  LogLevel,
  ManagedConfigView,
  ManualWorkItem,
  Order,
  RedemptionBatch,
  RuntimeConfig,
  RuntimePanel,
  SEOTrafficSummary,
  WebhookEvent,
} from "./api";

export type View =
  | "inbox"
  | "sends"
  | "shared"
  | "billing"
  | "settings"
  | "admin";
export type PaymentProvider = "stripe" | "epusdt";

export type WorkspaceStat = {
  label: string;
  value: string;
  detail: string;
  tone: "pastes" | "storage" | "shares" | "attachments";
};

export type Draft = {
  title: string;
  text: string;
  tags: string;
  expiresInSeconds: number;
  pinned: boolean;
  favorite: boolean;
};

export type ShareDraft = {
  password: string;
  loginRequired: boolean;
  maxVisits: number;
  maxDownloads: number;
  expiresInSeconds: number;
};

// SendSettings are the expiry and privacy choices of one file send. They are
// read when the transfer is created, so they apply to every file in the batch.
export type SendSettings = {
  password: string;
  loginRequired: boolean;
  // claimQuota is how many anonymous claims the send grants. It is not a
  // recipient list: the slots are anonymous and never verified as people.
  claimQuota: number;
  // burnAfterReading destroys the content once nobody can be handed it any
  // more. It is off by default and only the sender turns it on.
  burnAfterReading: boolean;
};

export type RedemptionDraft = {
  planId: string;
  durationDays: number;
  quantity: number;
  note: string;
};

export type AdminData = {
  orders: Order[];
  queues: AdminQueues | null;
  webhookEvents: WebhookEvent[];
  runtimeConfig: RuntimeConfig | null;
  managedConfig: ManagedConfigView | null;
  runtimePanel: RuntimePanel | null;
  manualWorkItems: ManualWorkItem[];
  redemptionBatches: RedemptionBatch[];
  alerts: AlertEvent[];
  seoTraffic: SEOTrafficSummary | null;
};

export type Locale = "en" | "zh-CN" | "zh-TW" | "es";

export type OrderStatusTone =
  | "pending"
  | "success"
  | "warning"
  | "danger"
  | "neutral";
export type AttachmentScanTone = "success" | "warning" | "danger" | "neutral";

export type OrderStatusDetail = {
  label: string;
  description: string;
  tone: OrderStatusTone;
};

export type AttachmentScanDetail = {
  label: string;
  description: string;
  tone: AttachmentScanTone;
  canDownload: boolean;
};

export type PublicPageSection = {
  heading: string;
  body: string[];
  items?: string[];
};

export type PublicPage = {
  path: string;
  title: string;
  eyebrow: string;
  summary: string;
  updated: string;
  sections: PublicPageSection[];
};

export type AuthLinkKind = "email-verification" | "password-reset";

export type AuthLink = {
  kind: AuthLinkKind;
  token: string;
};

export type AuthMode = "login" | "register";
export type AdminTab =
  | "overview"
  | "seo"
  | "users"
  | "files"
  | "shares"
  | "orders"
  | "audit"
  | "plans"
  | "guest"
  | "security"
  | "configuration"
  | "services"
  | "queues";
export type SizeUnit = "KB" | "MB" | "GB";
export type TimeUnit = "seconds" | "minutes" | "hours" | "days";

export type AuthFormState = {
  email: string;
  password: string;
  displayName: string;
  emailVerificationCode: string;
  turnstileToken: string;
};

export type LandingFeature = {
  title: string;
  body: string;
  stat: string;
};

export type LandingContent = {
  navProduct: string;
  navSecurity: string;
  navPricing: string;
  eyebrow: string;
  title: string;
  subtitle: string;
  primaryCta: string;
  secondaryCta: string;
  workspaceLabel: string;
  workspaceTitle: string;
  workspaceBody: string;
  features: LandingFeature[];
  steps: Array<{ title: string; body: string }>;
  ctaTitle: string;
  ctaBody: string;
  ctaBadges: string[];
};

export type PublicShareGate =
  | "loading"
  | "open"
  | "password"
  | "login"
  | "error";

export type Translate = (key: string) => string;

export type SaveResult = {
  text: string;
  error: boolean;
};

export type SendLimits = {
  singleFileBytes: number;
  singlePasteBytes: number;
  attachmentsPerPasteLimit: number;
};

export type SendLimitViolation = "file" | "total" | "count";

export type SendMode = "file" | "image" | "text";

export const defaultDraft: Draft = {
  title: "",
  text: "",
  tags: "",
  expiresInSeconds: 24 * 60 * 60,
  pinned: false,
  favorite: false,
};

export const defaultShareDraft: ShareDraft = {
  password: "",
  loginRequired: false,
  maxVisits: 5,
  maxDownloads: 5,
  expiresInSeconds: 24 * 60 * 60,
};

// The existing policy default: a send keeps the record's expiry and starts
// without a password, so nothing is protected until the sender asks for it.
// One anonymous claim is granted by default, matching the server.
export const defaultSendSettings: SendSettings = {
  password: "",
  loginRequired: false,
  claimQuota: 1,
  burnAfterReading: false,
};

export const defaultRedemptionDraft: RedemptionDraft = {
  planId: "plus",
  durationDays: 30,
  quantity: 1,
  note: "",
};

export const emptyAdminData: AdminData = {
  orders: [],
  queues: null,
  webhookEvents: [],
  runtimeConfig: null,
  managedConfig: null,
  runtimePanel: null,
  manualWorkItems: [],
  redemptionBatches: [],
  alerts: [],
  seoTraffic: null,
};

export const supportedLocales: Array<{ value: Locale; label: string }> = [
  { value: "en", label: "English" },
  { value: "zh-CN", label: "简体中文" },
  { value: "zh-TW", label: "繁體中文" },
  { value: "es", label: "Español" },
];

export const logLevelOptions: LogLevel[] = ["debug", "info", "warn", "error"];
