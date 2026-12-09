import { useState, type MouseEvent } from "react";
import {
  ArrowRight,
  Check,
  ClipboardCopy,
  Copy,
  HelpCircle,
  Terminal,
} from "lucide-react";
import { copyFor } from "../../i18n/copy";
import {
  allScenarioSpecsFor,
  cliBuilderCopyFor,
  exploreWorkflowHeadingFor,
  notFoundCopyFor,
  type ScenarioPageSpec,
} from "../../i18n/seoCopy";
import type { Locale } from "../../types";
import { PickupEntry } from "../share/PickupEntry";
import {
  AppearanceControls,
  type ThemeMode,
} from "../shared/AppearanceControls";
import { PublicFooter } from "../shared/Footers";
import { localizedPublicPath, type ScenarioSlug } from "../shared/routing";

function shouldInterceptPlainLeftClick(
  event: MouseEvent<HTMLAnchorElement>,
): boolean {
  return (
    event.button === 0 &&
    !event.metaKey &&
    !event.ctrlKey &&
    !event.shiftKey &&
    !event.altKey
  );
}

export function CliCommandBuilder({ locale }: { locale: Locale }) {
  const cliLabels = cliBuilderCopyFor(locale);
  const [sourceKind, setSourceKind] = useState<"file" | "stdin">("file");
  const [target, setTarget] = useState("./release-bundle.tar.gz");
  const [burn, setBurn] = useState(true);
  const [usePassword, setUsePassword] = useState(false);
  const [claims, setClaims] = useState(1);
  const [copied, setCopied] = useState(false);

  const flags: string[] = [];
  if (burn) {
    flags.push("--burn");
    if (claims > 1) flags.push(`--claims ${claims}`);
  }
  if (usePassword) {
    flags.push('--password "<secret>"');
  }
  const flagSuffix = flags.length > 0 ? ` ${flags.join(" ")}` : "";
  const cleanTarget =
    target.trim() ||
    (sourceKind === "file" ? "./artifact.zip" : "docker logs app --tail 200");
  const command =
    sourceKind === "file"
      ? `PASTEBOX_API_URL="https://www.pastebox.org" \\\nPASTEBOX_API_TOKEN="pbx_<your_send_token>" \\\npastebox send ${cleanTarget}${flagSuffix}`
      : `${cleanTarget} | \\\nPASTEBOX_API_URL="https://www.pastebox.org" \\\nPASTEBOX_API_TOKEN="pbx_<your_send_token>" \\\npastebox send --title "terminal-output"${flagSuffix}`;

  async function handleCopy() {
    try {
      await navigator.clipboard?.writeText(command);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1800);
    } catch {
      setCopied(false);
    }
  }

  return (
    <section className="seo-cli-builder" aria-label={cliLabels.heading}>
      <div className="seo-cli-head">
        <div className="seo-cli-title">
          <Terminal size={18} aria-hidden="true" />
          <strong>{cliLabels.heading}</strong>
        </div>
        <div className="seo-cli-mode-switch" role="group">
          <button
            className={sourceKind === "file" ? "active" : ""}
            type="button"
            onClick={() => {
              setSourceKind("file");
              if (target.includes("logs")) setTarget("./release-bundle.tar.gz");
            }}
          >
            {cliLabels.modeFile}
          </button>
          <button
            className={sourceKind === "stdin" ? "active" : ""}
            type="button"
            onClick={() => {
              setSourceKind("stdin");
              if (target.startsWith("./")) {
                setTarget("docker logs api --tail 200");
              }
            }}
          >
            {cliLabels.modeStdin}
          </button>
        </div>
      </div>
      <p className="seo-cli-subtitle">{cliLabels.subtitle}</p>
      <div className="seo-cli-controls">
        <label className="seo-cli-target">
          <span>{cliLabels.targetLabel}</span>
          <input
            type="text"
            value={target}
            onChange={(event) => setTarget(event.target.value)}
          />
        </label>
        <div className="seo-cli-toggles">
          <label className="seo-cli-check">
            <input
              type="checkbox"
              checked={burn}
              onChange={(event) => setBurn(event.target.checked)}
            />
            <span>{cliLabels.burnLabel}</span>
          </label>
          <label className="seo-cli-check">
            <input
              type="checkbox"
              checked={usePassword}
              onChange={(event) => setUsePassword(event.target.checked)}
            />
            <span>{cliLabels.passwordLabel}</span>
          </label>
          {burn ? (
            <label className="seo-cli-claims">
              <span>{cliLabels.claimsLabel}</span>
              <input
                type="number"
                min={1}
                max={20}
                value={claims}
                onChange={(event) =>
                  setClaims(
                    Math.max(1, Math.min(20, Number(event.target.value) || 1)),
                  )
                }
              />
            </label>
          ) : null}
        </div>
      </div>
      <pre className="seo-cli-code">
        <code>{command}</code>
      </pre>
      <div className="seo-cli-foot">
        <small>{cliLabels.tokenNote}</small>
        <button
          className="primary-button"
          type="button"
          onClick={() => void handleCopy()}
        >
          {copied ? (
            <Check size={15} aria-hidden="true" />
          ) : (
            <Copy size={15} aria-hidden="true" />
          )}
          <span>
            {copied ? cliLabels.copiedCommand : cliLabels.copyCommand}
          </span>
        </button>
      </div>
    </section>
  );
}

export function ScenarioContentSections({
  activeScenario,
  locale,
  spec,
  onNavigate,
}: {
  activeScenario: ScenarioSlug;
  locale: Locale;
  spec: ScenarioPageSpec;
  onNavigate?: (href: string) => void;
}) {
  const workflows = allScenarioSpecsFor(locale);
  const exploreHeading = exploreWorkflowHeadingFor(locale);

  return (
    <>
      <section
        className="seo-steps-section"
        aria-labelledby="seo-steps-heading"
      >
        <div className="landing-section-heading">
          <h2 id="seo-steps-heading">{spec.stepsHeading}</h2>
        </div>
        <div className="seo-steps-grid">
          {spec.steps.map((step) => (
            <article className="seo-step-card" key={step.title}>
              <strong>{step.title}</strong>
              <p>{step.body}</p>
            </article>
          ))}
        </div>
      </section>

      <section
        className="seo-workflows-section"
        aria-labelledby="seo-workflows-heading"
      >
        <div className="landing-section-heading">
          <h2 id="seo-workflows-heading">{exploreHeading}</h2>
        </div>
        <div className="seo-workflows-grid">
          {workflows.map((item) => {
            const href = localizedPublicPath(item.basePath, locale);
            const isActive = item.slug === activeScenario;
            return (
              <a
                aria-current={isActive ? "page" : undefined}
                className={
                  isActive
                    ? "seo-workflow-card seo-workflow-card--active"
                    : "seo-workflow-card"
                }
                href={href}
                key={item.slug}
                onClick={(event) => {
                  if (onNavigate && shouldInterceptPlainLeftClick(event)) {
                    event.preventDefault();
                    onNavigate(href);
                  }
                }}
              >
                <span className="feature-stat-tag">{item.cardTag}</span>
                <strong>
                  <span>{item.cardTitle}</span>
                  <ArrowRight size={15} aria-hidden="true" />
                </strong>
                <p>{item.cardSummary}</p>
              </a>
            );
          })}
        </div>
      </section>

      {spec.faqs.length > 0 ? (
        <section className="seo-faq-section" aria-labelledby="seo-faq-heading">
          <div className="landing-section-heading">
            <h2 id="seo-faq-heading">{spec.faqHeading}</h2>
          </div>
          <div className="seo-faq-list">
            {spec.faqs.map((faq, idx) => (
              <details
                className="seo-faq-item"
                key={faq.question}
                open={idx === 0}
              >
                <summary>
                  <HelpCircle size={16} aria-hidden="true" />
                  <span>{faq.question}</span>
                </summary>
                <p>{faq.answer}</p>
              </details>
            ))}
          </div>
        </section>
      ) : null}
    </>
  );
}

export function NotFoundScreen({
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
  const t = copyFor(locale);
  const notFoundLabels = notFoundCopyFor(locale);
  const workflows = allScenarioSpecsFor(locale);
  const homeHref = localizedPublicPath("/", locale);

  return (
    <main className="landing-page seo-not-found-page">
      <header className="landing-nav">
        <a
          className="brand-mark landing-brand"
          href={homeHref}
          onClick={(event) => {
            if (onNavigate && shouldInterceptPlainLeftClick(event)) {
              event.preventDefault();
              onNavigate(homeHref);
            }
          }}
        >
          <div className="brand-icon">
            <ClipboardCopy size={22} aria-hidden="true" />
          </div>
          <div>
            <strong>PasteBox</strong>
            <span>{t("privateCloudClipboard")}</span>
          </div>
        </a>
        <div className="landing-actions">
          {onThemeChange ? (
            <AppearanceControls
              locale={locale}
              onLocaleChange={onLocaleChange}
              onThemeChange={onThemeChange}
              theme={theme}
            />
          ) : null}
          <a
            className="landing-primary-button"
            href={homeHref}
            onClick={(event) => {
              if (onNavigate && shouldInterceptPlainLeftClick(event)) {
                event.preventDefault();
                onNavigate(homeHref);
              }
            }}
          >
            <span>{notFoundLabels.backHome}</span>
          </a>
        </div>
      </header>

      <section className="seo-not-found-card">
        <span className="feature-stat-tag">{notFoundLabels.eyebrow}</span>
        <h1>{notFoundLabels.h1}</h1>
        <p className="landing-lead">{notFoundLabels.body}</p>
        <PickupEntry locale={locale} highlighted />
      </section>

      <section className="seo-workflows-section">
        <div className="landing-section-heading">
          <h2>{notFoundLabels.exploreTools}</h2>
        </div>
        <div className="seo-workflows-grid">
          {workflows.map((item) => {
            const href = localizedPublicPath(item.basePath, locale);
            return (
              <a
                className="seo-workflow-card"
                href={href}
                key={item.slug}
                onClick={(event) => {
                  if (onNavigate && shouldInterceptPlainLeftClick(event)) {
                    event.preventDefault();
                    onNavigate(href);
                  }
                }}
              >
                <span className="feature-stat-tag">{item.cardTag}</span>
                <strong>
                  <span>{item.cardTitle}</span>
                  <ArrowRight size={15} aria-hidden="true" />
                </strong>
                <p>{item.cardSummary}</p>
              </a>
            );
          })}
        </div>
      </section>

      <PublicFooter locale={locale} onNavigate={onNavigate} />
    </main>
  );
}
