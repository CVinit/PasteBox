import { useEffect } from "react";
import { notFoundCopyFor } from "../../i18n/seoCopy";
import type { Locale } from "../../types";
import type { ThemeMode } from "../shared/AppearanceControls";
import { NotFoundScreen } from "./ScenarioSections";

export default function NotFoundPage({
  locale,
  onLocaleChange,
  theme = "system",
  onThemeChange,
  onNavigate,
}: {
  locale: Locale;
  onLocaleChange?: (locale: Locale) => void;
  theme?: ThemeMode;
  onThemeChange?: (mode: ThemeMode) => void;
  onNavigate?: (href: string) => void;
}) {
  const notFoundLabels = notFoundCopyFor(locale);
  useEffect(() => {
    if (typeof document !== "undefined") {
      document.title = notFoundLabels.documentTitle;
    }
  }, [notFoundLabels.documentTitle]);

  return (
    <NotFoundScreen
      locale={locale}
      onLocaleChange={onLocaleChange}
      onNavigate={onNavigate}
      onThemeChange={onThemeChange}
      theme={theme}
    />
  );
}
