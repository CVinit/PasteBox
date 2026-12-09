import type { MouseEvent, ReactNode } from "react";
import { Download, FileUp, ShieldCheck } from "lucide-react";
import type { Attachment } from "../../api";
import { copyFor } from "../../i18n/copy";
import { attachmentScanDetail } from "../../i18n/statusCopy";
import type { Locale } from "../../types";
import { localizedPublicPath } from "./routing";

function footerWorkflowLinksFor(locale: Locale): {
  heading: string;
  items: Array<{ basePath: string; label: string }>;
} {
  switch (locale) {
    case "zh-CN":
      return {
        heading: "快传工具入口",
        items: [
          { basePath: "/", label: "跨设备快传" },
          { basePath: "/send-files", label: "在线传文件" },
          { basePath: "/pickup", label: "6 位取件码" },
          { basePath: "/clipboard", label: "在线剪贴板" },
          { basePath: "/image-share", label: "粘贴截图分享" },
          { basePath: "/burn-after-reading", label: "阅后即焚" },
          { basePath: "/cli", label: "命令行 CLI" },
        ],
      };
    case "zh-TW":
      return {
        heading: "快傳工具入口",
        items: [
          { basePath: "/", label: "跨裝置快傳" },
          { basePath: "/send-files", label: "線上傳檔案" },
          { basePath: "/pickup", label: "6 位取件碼" },
          { basePath: "/clipboard", label: "線上剪貼簿" },
          { basePath: "/image-share", label: "貼上截圖分享" },
          { basePath: "/burn-after-reading", label: "閱後即焚" },
          { basePath: "/cli", label: "命令列 CLI" },
        ],
      };
    case "es":
      return {
        heading: "Herramientas PasteBox",
        items: [
          { basePath: "/", label: "Inicio" },
          { basePath: "/send-files", label: "Enviar archivos" },
          { basePath: "/pickup", label: "Código 6 dígitos" },
          { basePath: "/clipboard", label: "Portapapeles online" },
          { basePath: "/image-share", label: "Compartir capturas" },
          { basePath: "/burn-after-reading", label: "Autodestrucción" },
          { basePath: "/cli", label: "CLI y API" },
        ],
      };
    default:
      return {
        heading: "PasteBox tools",
        items: [
          { basePath: "/", label: "Transfer workspace" },
          { basePath: "/send-files", label: "Send files online" },
          { basePath: "/pickup", label: "6-digit pickup code" },
          { basePath: "/clipboard", label: "Online clipboard" },
          { basePath: "/image-share", label: "Paste screenshots" },
          { basePath: "/burn-after-reading", label: "Burn after reading" },
          { basePath: "/cli", label: "CLI & API" },
        ],
      };
  }
}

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

function isPlainLeftClick(event: MouseEvent<HTMLAnchorElement>): boolean {
  return (
    event.button === 0 &&
    !event.metaKey &&
    !event.ctrlKey &&
    !event.shiftKey &&
    !event.altKey
  );
}

function SiteFooterInner({
  locale,
  localizePaths = false,
  showWorkflowLinks = false,
  onNavigate,
}: {
  locale: Locale;
  localizePaths?: boolean;
  showWorkflowLinks?: boolean;
  onNavigate?: (href: string) => void;
}) {
  const t = copyFor(locale);
  const links = footerLinksFor(locale);
  const workflowNav = showWorkflowLinks ? footerWorkflowLinksFor(locale) : null;
  return (
    <>
      <div className="site-footer-top">
        <div className="site-footer-notice">
          <ShieldCheck aria-hidden="true" size={15} />
          <UsageBoundaryNotice locale={locale} />
        </div>
        <span className="site-footer-brand">PasteBox</span>
      </div>
      {workflowNav ? (
        <nav
          aria-label={workflowNav.heading}
          className="site-footer-links site-footer-tools"
        >
          {workflowNav.items.map((item) => {
            const href = localizedPublicPath(item.basePath, locale);
            return (
              <a
                href={href}
                key={item.basePath}
                onClick={(event) => {
                  if (onNavigate && isPlainLeftClick(event)) {
                    event.preventDefault();
                    onNavigate(href);
                  }
                }}
              >
                {item.label}
              </a>
            );
          })}
        </nav>
      ) : null}
      <nav aria-label={t("legalNavigation")} className="site-footer-links">
        {links.map((link) => {
          const href = localizePaths
            ? localizedPublicPath(link.href, locale)
            : link.href;
          return (
            <a
              href={href}
              key={link.href}
              onClick={(event) => {
                if (onNavigate && isPlainLeftClick(event)) {
                  event.preventDefault();
                  onNavigate(href);
                }
              }}
            >
              {link.label}
            </a>
          );
        })}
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
  onNavigate,
}: {
  compact?: boolean;
  locale: Locale;
  onNavigate?: (href: string) => void;
}) {
  return (
    <footer
      className={
        compact
          ? "public-footer compact site-footer-bar"
          : "public-footer site-footer-bar"
      }
    >
      <SiteFooterInner
        locale={locale}
        localizePaths
        onNavigate={onNavigate}
        showWorkflowLinks={!compact}
      />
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
