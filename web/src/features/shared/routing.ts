import type { AuthLink, AuthMode, View } from "../../types";

export const shareTokenFromPath =
  typeof window !== "undefined" && window.location.pathname.startsWith("/s/")
    ? decodeURIComponent(window.location.pathname.slice(3))
    : "";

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

export function isPublicPagePath(pathname: string): boolean {
  return publicPagePathSet.has(normalizedPathname(pathname));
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
  if (normalized === "/register") return "register";
  if (
    normalized === "/login" ||
    normalized === "/password-reset" ||
    normalized === "/email-verification"
  ) {
    return "login";
  }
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

export function moveToWorkspacePath(view?: View) {
  if (typeof window === "undefined") return;
  if (isWorkspacePath(window.location.pathname) && !view) return;
  const target = view ? workspacePathForView(view) : "/app";
  window.history.replaceState(null, "", target);
}
