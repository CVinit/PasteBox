import { useState } from "react";
import {
  Check,
  ClipboardCopy,
  Globe,
  Moon,
  QrCode,
  Share2,
  Sun,
} from "lucide-react";
import { copyFor } from "../../i18n/copy";
import { localeFor } from "../../i18n/locale";
import { supportedLocales, type Locale } from "../../types";
import { QrCodeSvg } from "./QrCodeSvg";

export type ThemeMode = "light" | "dark" | "system";

export function storedThemeMode(): ThemeMode {
  if (typeof window === "undefined") return "system";
  try {
    const raw = window.localStorage.getItem("pastebox.theme");
    if (raw === "light" || raw === "dark" || raw === "system") return raw;
  } catch {
    // Fallback when storage is blocked.
  }
  return "system";
}

export function saveThemeMode(mode: ThemeMode) {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem("pastebox.theme", mode);
  } catch {
    // Ignore storage write errors.
  }
}

export function resolveEffectiveTheme(mode: ThemeMode): "light" | "dark" {
  if (mode === "light" || mode === "dark") return mode;
  if (
    typeof window !== "undefined" &&
    typeof window.matchMedia === "function" &&
    window.matchMedia("(prefers-color-scheme: dark)").matches
  ) {
    return "dark";
  }
  return "light";
}

export function canUseNativeShare(): boolean {
  return (
    typeof navigator !== "undefined" && typeof navigator.share === "function"
  );
}

export function AppearanceControls({
  locale,
  onLocaleChange,
  theme,
  onThemeChange,
  showLocale = true,
}: {
  locale: Locale;
  onLocaleChange?: (locale: Locale) => void;
  theme: ThemeMode;
  onThemeChange: (mode: ThemeMode) => void;
  showLocale?: boolean;
}) {
  const t = copyFor(locale);
  const nextTheme = (): ThemeMode => {
    if (theme === "system") return "dark";
    if (theme === "dark") return "light";
    return "system";
  };
  const themeLabel =
    theme === "dark"
      ? t("themeDark")
      : theme === "light"
        ? t("themeLight")
        : t("themeSystem");

  return (
    <div className="appearance-controls">
      {showLocale && onLocaleChange ? (
        <label className="locale-switcher" title={t("switchLanguage")}>
          <Globe aria-hidden="true" size={15} />
          <select
            aria-label={t("switchLanguage")}
            onChange={(event) => onLocaleChange(localeFor(event.target.value))}
            value={locale}
          >
            {supportedLocales.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </select>
        </label>
      ) : null}
      <button
        aria-label={`${t("switchTheme")}: ${themeLabel}`}
        className="ghost-button theme-toggle-btn"
        onClick={() => onThemeChange(nextTheme())}
        title={`${t("switchTheme")}: ${themeLabel}`}
        type="button"
      >
        {theme === "dark" ? (
          <Moon aria-hidden="true" size={15} />
        ) : (
          <Sun aria-hidden="true" size={15} />
        )}
        <span>{themeLabel}</span>
      </button>
    </div>
  );
}

export function resolveShareUrl(url: string): string {
  if (!url) return "";
  if (url.startsWith("http://") || url.startsWith("https://")) return url;
  if (typeof window !== "undefined") {
    return `${window.location.origin}${url.startsWith("/") ? "" : "/"}${url}`;
  }
  return url;
}

export function CopyFeedbackButton({
  value,
  label,
  copiedLabel,
  className = "",
  disabled = false,
  onCopied,
}: {
  value: string;
  label: string;
  copiedLabel: string;
  className?: string;
  disabled?: boolean;
  onCopied?: (value: string) => void;
}) {
  const [copied, setCopied] = useState(false);

  async function handleCopy() {
    if (!value || disabled) return;
    try {
      await navigator.clipboard?.writeText(value);
    } catch {
      // Fallback handled by optional caller callback.
    }
    onCopied?.(value);
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1800);
  }

  return (
    <button
      className={`${className}${copied ? " is-copied" : ""}`.trim()}
      disabled={disabled || !value}
      onClick={() => void handleCopy()}
      type="button"
    >
      {copied ? (
        <Check aria-hidden="true" size={15} />
      ) : (
        <ClipboardCopy aria-hidden="true" size={15} />
      )}
      <span>{copied ? copiedLabel : label}</span>
    </button>
  );
}

export function ShareDeliveryExtras({
  url,
  title,
  locale,
  defaultShowQr = false,
  showCopy = true,
}: {
  url: string;
  title?: string;
  locale: Locale;
  defaultShowQr?: boolean;
  showCopy?: boolean;
}) {
  const t = copyFor(locale);
  const [showQr, setShowQr] = useState(defaultShowQr);
  const [copied, setCopied] = useState(false);

  if (!url) return null;
  const fullUrl = resolveShareUrl(url);

  async function copyUrl() {
    try {
      await navigator.clipboard?.writeText(fullUrl);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      // Ignore clipboard permission errors.
    }
  }

  async function shareNative() {
    try {
      await navigator.share?.({
        title: title || "PasteBox",
        url: fullUrl,
      });
    } catch {
      // User dismissed share sheet.
    }
  }

  return (
    <div className="share-delivery-extras">
      <div className="button-row compact">
        <button
          aria-expanded={showQr}
          className="ghost-button"
          onClick={() => setShowQr((open) => !open)}
          type="button"
        >
          <QrCode aria-hidden="true" size={15} />
          {showQr ? t("hideQrCode") : t("showQrCode")}
        </button>
        {canUseNativeShare() ? (
          <button className="ghost-button" onClick={shareNative} type="button">
            <Share2 aria-hidden="true" size={15} />
            {t("systemShare")}
          </button>
        ) : null}
        {showCopy ? (
          <button className="ghost-button" onClick={copyUrl} type="button">
            {copied ? (
              <Check aria-hidden="true" size={15} />
            ) : (
              <ClipboardCopy aria-hidden="true" size={15} />
            )}
            {copied ? t("copiedToast") : t("copyShareLink")}
          </button>
        ) : null}
      </div>
      {showQr ? (
        <div className="qr-code-card">
          <QrCodeSvg label={t("qrCodeTitle")} size={148} value={fullUrl} />
          <span>{t("qrCodeTitle")}</span>
        </div>
      ) : null}
    </div>
  );
}
