import type { AuthLink, AuthMode, Locale, View } from "../../types";

export const shareTokenFromPath =
  typeof window !== "undefined" &&
  window.location.pathname.startsWith("/s/") &&
  !window.location.pathname.slice(3).includes("/")
    ? decodeURIComponent(window.location.pathname.slice(3))
    : "";

export type ScenarioSlug =
  | "home"
  | "send-files"
  | "pickup"
  | "clipboard"
  | "image-share"
  | "burn-after-reading"
  | "cli";

export const scenarioPaths: Record<ScenarioSlug, string> = {
  home: "/",
  "send-files": "/send-files",
  pickup: "/pickup",
  clipboard: "/clipboard",
  "image-share": "/image-share",
  "burn-after-reading": "/burn-after-reading",
  cli: "/cli",
};

const scenarioByBasePath: Record<string, ScenarioSlug> = {
  "/": "home",
  "/send-files": "send-files",
  "/pickup": "pickup",
  "/clipboard": "clipboard",
  "/image-share": "image-share",
  "/burn-after-reading": "burn-after-reading",
  "/cli": "cli",
};

export const localePathPrefixes: Record<Locale, string> = {
  en: "",
  "zh-CN": "/zh-cn",
  "zh-TW": "/zh-tw",
  es: "/es",
};

export const publicPagePaths = [
  "/legal",
  "/legal/terms",
  "/legal/privacy",
  "/legal/refund",
  "/legal/abuse",
  "/legal/cookies",
  "/legal/account-deletion",
  "/legal/data-export",
  "/legal/data-retention",
  "/legal/subprocessors",
  "/support",
  "/status",
] as const;

const publicPagePathSet = new Set<string>(publicPagePaths);

export function normalizedPathname(pathname?: string): string {
  const raw =
    pathname ??
    (typeof window !== "undefined" ? window.location.pathname : "/");
  return raw.replace(/\/+$/, "") || "/";
}

export function splitLocalizedPath(pathname?: string): {
  localeFromPath: Locale | null;
  basePath: string;
} {
  const normalized = normalizedPathname(pathname);
  const lower = normalized.toLowerCase();
  const prefixes: Array<[string, Locale]> = [
    ["/zh-cn", "zh-CN"],
    ["/zh-tw", "zh-TW"],
    ["/es", "es"],
  ];
  for (const [prefix, locale] of prefixes) {
    if (lower === prefix) {
      return { localeFromPath: locale, basePath: "/" };
    }
    if (lower.startsWith(`${prefix}/`)) {
      const rest = normalized.slice(prefix.length) || "/";
      return { localeFromPath: locale, basePath: rest };
    }
  }
  return { localeFromPath: null, basePath: normalized };
}

export function localizedPublicPath(
  baseOrLocalizedPath: string,
  locale: Locale,
): string {
  const { basePath } = splitLocalizedPath(baseOrLocalizedPath);
  // Workspace, share tokens, and one-time auth action links stay unprefixed.
  if (
    basePath === "/app" ||
    basePath.startsWith("/app/") ||
    basePath.startsWith("/s/") ||
    basePath === "/email-verification" ||
    basePath === "/password-reset"
  ) {
    return basePath;
  }
  const prefix = localePathPrefixes[locale] ?? "";
  if (!prefix) {
    return basePath || "/";
  }
  if (!basePath || basePath === "/") {
    return prefix;
  }
  return `${prefix}${basePath}`;
}

export function scenarioFromPath(pathname: string): ScenarioSlug | null {
  const { basePath } = splitLocalizedPath(pathname);
  return scenarioByBasePath[basePath] ?? null;
}

export function isScenarioPath(pathname: string): boolean {
  return scenarioFromPath(pathname) !== null;
}

export function isPublicPagePath(pathname: string): boolean {
  const { basePath } = splitLocalizedPath(pathname);
  return publicPagePathSet.has(basePath);
}

export function authLinkFromLocation(): AuthLink | null {
  if (typeof window === "undefined") return null;
  const token = new URLSearchParams(window.location.search)
    .get("token")
    ?.trim();
  if (!token) return null;
  const path = normalizedPathname();
  switch (path) {
    case "/email-verification":
      return { kind: "email-verification", token };
    case "/password-reset":
      return { kind: "password-reset", token };
    default:
      return null;
  }
}

export function clearAuthLinkTokenFromLocation() {
  if (typeof window === "undefined") return;
  const url = new URL(window.location.href);
  url.searchParams.delete("token");
  const search = url.searchParams.toString();
  window.history.replaceState(
    null,
    "",
    `${url.pathname}${search ? `?${search}` : ""}${url.hash}`,
  );
}

export function authModeForPath(pathname: string): AuthMode | null {
  const normalized = normalizedPathname(pathname);
  if (
    normalized === "/password-reset" ||
    normalized === "/email-verification"
  ) {
    return "login";
  }
  const { basePath } = splitLocalizedPath(normalized);
  if (basePath === "/register") return "register";
  if (basePath === "/login") return "login";
  return null;
}

const workspaceViewsBySegment: Record<string, View> = {
  inbox: "inbox",
  sends: "sends",
  shared: "shared",
  billing: "billing",
  settings: "settings",
  admin: "admin",
};

export function workspaceViewFromPath(pathname: string): View | null {
  const normalized = normalizedPathname(pathname);
  if (normalized === "/app") return "inbox";
  if (!normalized.startsWith("/app/")) return null;
  const segment = normalized.slice("/app/".length);
  return workspaceViewsBySegment[segment] ?? null;
}

export function workspacePathForView(view: View): string {
  return `/app/${view}`;
}

export function isWorkspacePath(pathname: string): boolean {
  return workspaceViewFromPath(pathname) !== null;
}

export function isSharePath(pathname: string): boolean {
  const normalized = normalizedPathname(pathname);
  if (!normalized.startsWith("/s/")) return false;
  const token = normalized.slice(3);
  return token.length > 0 && !token.includes("/");
}

export function isKnownFrontendPath(pathname: string): boolean {
  return (
    isScenarioPath(pathname) ||
    isPublicPagePath(pathname) ||
    authModeForPath(pathname) !== null ||
    isWorkspacePath(pathname) ||
    isSharePath(pathname)
  );
}

export function moveToWorkspacePath(view?: View) {
  if (typeof window === "undefined") return;
  if (isWorkspacePath(window.location.pathname) && !view) return;
  const target = view ? workspacePathForView(view) : "/app";
  window.history.replaceState(null, "", target);
}
