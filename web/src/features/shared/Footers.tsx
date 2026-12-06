import type { ReactNode } from "react";
import { Download, FileUp, ShieldCheck } from "lucide-react";
import type { Attachment } from "../../api";
import { copyFor } from "../../i18n/copy";
import { attachmentScanDetail } from "../../i18n/statusCopy";
import type { Locale } from "../../types";

function capitalizeFirst(value: string): string {
  if (!value) return value;
  return value.charAt(0).toUpperCase() + value.slice(1);
}

export function UsageBoundaryNotice({ locale }: { locale: Locale }) {
  const t = copyFor(locale);
  return <p className="usage-boundary">{t("contentRules")}</p>;
}

function footerLinksFor(
  locale: Locale,
): Array<{ href: string; label: string }> {
  const t = copyFor(locale);
  return [
    { href: "/legal", label: t("legalHub") },
    { href: "/legal/terms", label: t("terms") },
    { href: "/legal/privacy", label: capitalizeFirst(t("privacy")) },
    { href: "/legal/cookies", label: t("cookies") },
    { href: "/legal/refund", label: t("refund") },
    { href: "/legal/abuse", label: t("abuseDmca") },
    { href: "/status", label: t("status") },
    { href: "/support", label: t("support") },
  ];
}

function SiteFooterInner({ locale }: { locale: Locale }) {
  const t = copyFor(locale);
  const links = footerLinksFor(locale);
  return (
    <>
      <div className="site-footer-top">
        <div className="site-footer-notice">
          <ShieldCheck aria-hidden="true" size={15} />
          <UsageBoundaryNotice locale={locale} />
        </div>
        <span className="site-footer-brand">PasteBox</span>
      </div>
      <nav aria-label={t("legalNavigation")} className="site-footer-links">
        {links.map((link) => (
          <a href={link.href} key={link.href}>
            {link.label}
          </a>
        ))}
      </nav>
    </>
  );
}

export function WorkspaceFooter({ locale }: { locale: Locale }) {
  return (
    <footer className="workspace-footer site-footer-bar">
      <SiteFooterInner locale={locale} />
    </footer>
  );
}

export function PublicFooter({
  compact = false,
  locale,
}: {
  compact?: boolean;
  locale: Locale;
}) {
  return (
    <footer
      className={
        compact
          ? "public-footer compact site-footer-bar"
          : "public-footer site-footer-bar"
      }
    >
      <SiteFooterInner locale={locale} />
    </footer>
  );
}

export function AttachmentDownloadItem({
  attachment,
  context,
  href,
  icon,
  locale,
}: {
  attachment: Attachment;
  context: "owner" | "public";
  href: string;
  icon: "file" | "download";
  locale: Locale;
}) {
  const scan = attachmentScanDetail(attachment, locale, context);
  const iconNode =
    icon === "download" ? (
      <Download size={14} aria-hidden="true" />
    ) : (
      <FileUp size={14} aria-hidden="true" />
    );
  const content = (
    <>
      <span className="attachment-link-main">
        {iconNode}
        <span>{attachment.fileName}</span>
      </span>
      <span className={`scan-badge scan-badge--${scan.tone}`}>
        {scan.label}
      </span>
      <span className="attachment-scan-note">{scan.description}</span>
    </>
  );

  if (!scan.canDownload) {
    return (
      <span
        className="attachment-link attachment-link--blocked"
        aria-disabled="true"
      >
        {content}
      </span>
    );
  }

  return (
    <a className="attachment-link" href={href}>
      {content}
    </a>
  );
}

export function Panel({
  className,
  title,
  meta,
  children,
}: {
  className?: string;
  title: string;
  meta: string;
  children: ReactNode;
}) {
  return (
    <section className={className ? `panel ${className}` : "panel"}>
      <div className="section-heading">
        <h2>{title}</h2>
        <span>{meta}</span>
      </div>
      {children}
    </section>
  );
}
