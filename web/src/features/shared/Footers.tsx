import type { ReactNode } from "react";
import { Download, FileUp } from "lucide-react";
import type { Attachment } from "../../api";
import { copyFor } from "../../i18n/copy";
import { attachmentScanDetail } from "../../i18n/statusCopy";
import type { Locale } from "../../types";

export function UsageBoundaryNotice({ locale }: { locale: Locale }) {
  const t = copyFor(locale);
  return <p className="usage-boundary">{t("contentRules")}</p>;
}

type FooterGroup = {
  heading: string | null;
  links: Array<{ href: string; label: string }>;
};

function footerGroupsFor(locale: Locale): FooterGroup[] {
  const t = copyFor(locale);
  const groups = [
    {
      heading: t("footerLegal"),
      links: [
        { href: "/legal", label: t("legalHub") },
        { href: "/legal/terms", label: t("terms") },
        { href: "/legal/privacy", label: t("privacy") },
        { href: "/legal/cookies", label: t("cookies") },
      ],
    },
    {
      heading: t("footerTrust"),
      links: [
        { href: "/legal/refund", label: t("refund") },
        { href: "/legal/abuse", label: t("abuseDmca") },
        { href: "/status", label: t("status") },
      ],
    },
    {
      heading: t("footerSupport"),
      links: [{ href: "/support", label: t("support") }],
    },
  ];
  return groups.map((group) =>
    group.links.length === 1 && group.links[0].label === group.heading
      ? { ...group, heading: null }
      : group,
  );
}

export function WorkspaceFooter({ locale }: { locale: Locale }) {
  const t = copyFor(locale);
  const groups = footerGroupsFor(locale);
  return (
    <footer className="workspace-footer">
      <UsageBoundaryNotice locale={locale} />
      <nav aria-label={t("legalNavigation")}>
        {groups.map((group) => (
          <section
            className="workspace-footer-group"
            key={group.heading ?? group.links[0].href}
          >
            {group.heading ? <strong>{group.heading}</strong> : null}
            <div>
              {group.links.map((link) => (
                <a href={link.href} key={link.href}>
                  {link.label}
                </a>
              ))}
            </div>
          </section>
        ))}
      </nav>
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
  const t = copyFor(locale);
  const groups = footerGroupsFor(locale);
  return (
    <footer className={compact ? "public-footer compact" : "public-footer"}>
      <UsageBoundaryNotice locale={locale} />
      <nav aria-label={t("legalNavigation")}>
        {groups.map((group) => (
          <section
            className="public-footer-group"
            key={group.heading ?? group.links[0].href}
          >
            {/* This footer stacks each group as a column, so a group whose
                heading would repeat its only link keeps that row as space:
                without it the link would sit on the headings' line. */}
            <strong
              className={
                group.heading ? undefined : "public-footer-heading-empty"
              }
            >
              {group.heading ?? group.links[0].label}
            </strong>
            <div>
              {group.links.map((link) => (
                <a href={link.href} key={link.href}>
                  {link.label}
                </a>
              ))}
            </div>
          </section>
        ))}
      </nav>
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
