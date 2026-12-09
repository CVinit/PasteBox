import { useEffect, type ReactNode } from "react";
import {
  ClipboardCopy,
  FileText,
  LifeBuoy,
  Megaphone,
  Scale,
} from "lucide-react";
import type { SupportContacts } from "../../api";
import { copyFor } from "../../i18n/copy";
import type { Locale, PublicPage } from "../../types";
import {
  AppearanceControls,
  type ThemeMode,
} from "../shared/AppearanceControls";
import { localizedPublicPath, splitLocalizedPath } from "../shared/routing";
import { publicLinks, publicPageForPath } from "./legalPages";

function capitalizeFirst(value: string): string {
  if (!value) return value;
  return value.charAt(0).toUpperCase() + value.slice(1);
}

export function PublicPageScreen({
  page,
  contacts,
  locale,
  headerControls,
}: {
  page: PublicPage;
  contacts: SupportContacts | null;
  locale: Locale;
  headerControls?: ReactNode;
}) {
  const t = copyFor(locale);
  useEffect(() => {
    if (typeof document !== "undefined") {
      document.title = `${page.title} — PasteBox`;
    }
  }, [page.title]);
  return (
    <main className="public-page">
      <header className="public-hero">
        <a className="brand-mark" href={localizedPublicPath("/", locale)}>
          <div className="brand-icon">
            <Scale size={22} aria-hidden="true" />
          </div>
          <div>
            <strong>PasteBox</strong>
            <span>{page.eyebrow}</span>
          </div>
        </a>
        <div className="public-hero-copy">
          <span className="eyebrow">{page.eyebrow}</span>
          <h1>{page.title}</h1>
          <p>{page.summary}</p>
        </div>
        <div className="public-hero-actions">
          {headerControls}
          <a className="ghost-button" href="/app">
            <ClipboardCopy size={16} aria-hidden="true" />
            {t("openApp")}
          </a>
          <a
            className="ghost-button"
            href={localizedPublicPath("/support", locale)}
          >
            <LifeBuoy size={16} aria-hidden="true" />
            {t("support")}
          </a>
        </div>
      </header>

      <section className="public-layout">
        <aside className="public-sidebar" aria-label={t("legalNavigation")}>
          <strong>{t("launchDocuments")}</strong>
          <nav>
            <a
              className={page.path === "/legal" ? "active" : ""}
              href={localizedPublicPath("/legal", locale)}
            >
              {t("legalHub")}
            </a>
            {publicLinks.map((link) => (
              <a
                className={page.path === link.href ? "active" : ""}
                href={localizedPublicPath(link.href, locale)}
                key={link.href}
              >
                {capitalizeFirst(t(link.labelKey))}
              </a>
            ))}
          </nav>
        </aside>

        <article className="public-doc">
          <div className="public-doc-meta">
            <Megaphone size={16} aria-hidden="true" />
            <span>
              {t("lastUpdated")} {page.updated}
            </span>
          </div>
          {page.path === "/support" ? (
            <section className="support-contact-card">
              <div>
                <span>{t("supportRequests")}</span>
                {contacts?.supportEmail ? (
                  <a href={`mailto:${contacts.supportEmail}`}>
                    {contacts.supportEmail}
                  </a>
                ) : (
                  <strong>{t("supportContactLoading")}</strong>
                )}
              </div>
              <div>
                <span>{t("abuseRequests")}</span>
                {contacts?.abuseEmail ? (
                  <a href={`mailto:${contacts.abuseEmail}`}>
                    {contacts.abuseEmail}
                  </a>
                ) : (
                  <strong>{t("abuseContactLoading")}</strong>
                )}
              </div>
            </section>
          ) : null}
          {page.sections.map((section) => (
            <section className="public-section" key={section.heading}>
              <h2>{section.heading}</h2>
              {section.body.map((paragraph) => (
                <p key={paragraph}>{paragraph}</p>
              ))}
              {section.items ? (
                <ul>
                  {section.items.map((item) => (
                    <li key={item}>{item}</li>
                  ))}
                </ul>
              ) : null}
            </section>
          ))}
          <footer className="public-doc-footer">
            <FileText size={16} aria-hidden="true" />
            <span>{t("publicDocFooter")}</span>
          </footer>
        </article>
      </section>
    </main>
  );
}

export default function PublicPageRoute({
  pathname,
  contacts,
  locale,
  onLocaleChange,
  theme = "system",
  onThemeChange,
}: {
  pathname: string;
  contacts: SupportContacts | null;
  locale: Locale;
  onLocaleChange?: (locale: Locale) => void;
  theme?: ThemeMode;
  onThemeChange?: (mode: ThemeMode) => void;
}) {
  const { basePath } = splitLocalizedPath(pathname);
  const page = publicPageForPath(basePath, locale);
  if (!page) return null;
  return (
    <PublicPageScreen
      contacts={contacts}
      headerControls={
        onThemeChange ? (
          <AppearanceControls
            locale={locale}
            onLocaleChange={onLocaleChange}
            onThemeChange={onThemeChange}
            theme={theme}
          />
        ) : null
      }
      locale={locale}
      page={page}
    />
  );
}
