import type { Locale } from "../types";

export function localeFor(language?: string): Locale {
  const normalized = language?.trim().toLowerCase() ?? "";
  if (
    normalized === "zh-tw" ||
    normalized === "zh-hk" ||
    normalized === "zh-mo" ||
    normalized.includes("hant")
  ) {
    return "zh-TW";
  }
  if (
    normalized === "zh-cn" ||
    normalized === "zh-sg" ||
    normalized.startsWith("zh")
  ) {
    return "zh-CN";
  }
  if (normalized.startsWith("es")) return "es";
  return "en";
}

export function localeFromRequestParams(): Locale | null {
  if (typeof window === "undefined") return null;
  const params = new URLSearchParams(window.location.search);
  const requested =
    params.get("lang") ?? params.get("locale") ?? params.get("hl") ?? "";
  if (!requested.trim()) return null;
  return localeFor(requested);
}

export function isChineseLocale(locale: Locale): boolean {
  return locale.startsWith("zh");
}

export function browserPreferredLocale(): Locale {
  if (typeof navigator === "undefined") return "zh-CN";
  const languages = navigator.languages?.length
    ? navigator.languages
    : [navigator.language];
  return localeFor(languages.find(Boolean));
}

export const browserLocale: Locale = browserPreferredLocale();

export function storedPreferredLocale(): Locale | null {
  if (typeof window === "undefined") return null;
  try {
    const saved = window.localStorage.getItem("pastebox.locale");
    return saved && saved.trim() ? localeFor(saved) : null;
  } catch {
    return null;
  }
}

export function savePreferredLocale(locale: Locale) {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem("pastebox.locale", locale);
  } catch {
    // Storage may be disabled in private browsing.
  }
}
