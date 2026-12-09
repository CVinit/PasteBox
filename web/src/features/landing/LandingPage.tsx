import { useEffect } from "react";
import { ArrowRight, ClipboardCopy, UserRound } from "lucide-react";
import {
  formatBytes,
  formatDuration,
  type PlanCatalog,
  type User,
} from "../../api";
import { copyFor } from "../../i18n/copy";
import { landingContentFor } from "../../i18n/landingCopy";
import { scenarioSpecFor } from "../../i18n/seoCopy";
import type { Locale, Translate } from "../../types";
import { PickupEntry } from "../share/PickupEntry";
import {
  AppearanceControls,
  type ThemeMode,
} from "../shared/AppearanceControls";
import { PublicFooter } from "../shared/Footers";
import { localizedPublicPath, type ScenarioSlug } from "../shared/routing";
import { GuestWorkbench } from "./GuestWorkbench";
import { CliCommandBuilder, ScenarioContentSections } from "./ScenarioSections";

export function landingFacts(
  catalog: PlanCatalog | null,
  t: Translate,
): Array<{ label: string; value: string }> {
  if (!catalog) return [];
  const guest = catalog.guestUploads;
  const freePlan =
    catalog.plans.find((plan) => plan.id === "free") ?? catalog.plans[0];
  // Describe what the visitor can do right now: the guest allowance while guest
  // sending is open, the free plan once it is not.
  const allowance =
    guest?.enabled || !freePlan
      ? {
          capacity: guest?.singlePasteBytes ?? 0,
          retention: guest?.retentionSeconds ?? 0,
          fileLimit: guest?.singleFileBytes ?? 0,
          signup: t("factSignupNotRequired"),
        }
      : {
          capacity: freePlan.singlePasteBytes,
          retention: freePlan.maxRetentionSeconds,
          fileLimit: freePlan.singleFileBytes,
          signup: t("factSignupRequired"),
        };
  const facts = [
    { label: t("factCapacity"), value: formatBytes(allowance.capacity) },
    { label: t("factRetention"), value: formatDuration(allowance.retention) },
    { label: t("factFileLimit"), value: formatBytes(allowance.fileLimit) },
    { label: t("factSignup"), value: allowance.signup },
  ];
  return facts.slice(0, 4);
}

export function LandingPage({
  catalog,
  locale,
  user,
  sessionChecked,
  onLocaleChange,
  theme = "system",
  onThemeChange,
  scenario = "home",
  onNavigate,
}: {
  catalog: PlanCatalog | null;
  locale: Locale;
  user: User | null;
  sessionChecked: boolean;
  onLocaleChange?: (locale: Locale) => void;
  theme?: ThemeMode;
  onThemeChange?: (mode: ThemeMode) => void;
  scenario?: ScenarioSlug;
  onNavigate?: (href: string) => void;
}) {
  const t = copyFor(locale);
  const content = landingContentFor(locale);
  const spec = scenarioSpecFor(locale, scenario);
  const homeHref = localizedPublicPath("/", locale);
  const loginHref = localizedPublicPath("/login", locale);
  const registerHref = localizedPublicPath("/register", locale);
  const heroTitle = scenario === "home" ? content.title : spec.h1;
  const heroSubtitle = scenario === "home" ? content.subtitle : spec.lead;
  useEffect(() => {
    if (typeof document !== "undefined") {
      document.title = spec.documentTitle;
    }
  }, [spec.documentTitle]);
  const plans = catalog?.plans ?? [];
  const visiblePaidPlanIds = new Set(
    (catalog?.prices ?? [])
      .filter(
        (price) =>
          price.visible && price.purchaseEnabled && price.planId !== "free",
      )
      .map((price) => price.planId),
  );
  const priceCards = plans.filter(
    (plan) => plan.id === "free" || visiblePaidPlanIds.has(plan.id),
  );
  const showPricing =
    catalog?.pricingVisible !== false &&
    visiblePaidPlanIds.size > 0 &&
    priceCards.length > 0;
  const showcasePlan = priceCards[0];
  // The guest workbench states the guest allowance, so it only appears once the
  // server has published that allowance. Until then the hero shows the clay
  // scene alone rather than numbers this build guessed at.
  const guestUploads = catalog?.guestUploads;
  const facts = landingFacts(catalog, t);

  return (
    <main className="landing-page">
      <header className="landing-nav">
        <a
          className="brand-mark landing-brand"
          href={homeHref}
          onClick={(event) => {
            if (
              onNavigate &&
              event.button === 0 &&
              !event.metaKey &&
              !event.ctrlKey &&
              !event.shiftKey &&
              !event.altKey
            ) {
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
        <nav className="landing-links" aria-label="Product navigation">
          <a href="#seo-workflows-heading">{content.navProduct}</a>
          <a href="#security">{content.navSecurity}</a>
          {showPricing ? <a href="#pricing">{content.navPricing}</a> : null}
        </nav>
        <div className="landing-actions">
          {onThemeChange ? (
            <AppearanceControls
              locale={locale}
              onLocaleChange={onLocaleChange}
              onThemeChange={onThemeChange}
              showLocale={!user}
              theme={theme}
            />
          ) : null}
          {!sessionChecked ? (
            <span role="status">{t("loadingSession")}</span>
          ) : user ? (
            <a className="landing-primary-button landing-user" href="/app">
              <UserRound size={18} aria-hidden="true" />
              <span>{user.displayName || user.email}</span>
              <span>{t("openWorkspace")}</span>
            </a>
          ) : (
            <>
              <a
                className="landing-link-button"
                href={user ? "/app" : loginHref}
              >
                {t("login")}
              </a>
              <a
                className="landing-primary-button"
                href={user ? "/app" : registerHref}
              >
                {t("register")}
              </a>
            </>
          )}
        </div>
      </header>

      <section className="landing-hero" id="product">
        <div className="landing-copy">
          {scenario !== "home" ? (
            <span className="feature-stat-tag">{spec.eyebrow}</span>
          ) : null}
          <h1>{heroTitle}</h1>
          <p className="landing-lead">{heroSubtitle}</p>
          <PickupEntry
            autoFocus={spec.focusPickup}
            highlighted={spec.focusPickup}
            locale={locale}
          />
          {facts.length > 0 ? (
            <ul className="landing-facts">
              {facts.map((fact) => (
                <li key={fact.label}>
                  <strong>{fact.value}</strong>
                  <span>{fact.label}</span>
                </li>
              ))}
            </ul>
          ) : null}
          <div className="landing-account-prompt">
            {user ? (
              <a className="landing-inline-cta" href="/app">
                <span>{t("openWorkspace")}</span>
                <ArrowRight size={15} aria-hidden="true" />
              </a>
            ) : (
              <>
                <span>{t("wantSavedHistory")}</span>
                <a className="landing-inline-cta" href={registerHref}>
                  <span>{content.primaryCta}</span>
                  <ArrowRight size={14} aria-hidden="true" />
                </a>
              </>
            )}
          </div>
          {spec.showCliBuilder ? <CliCommandBuilder locale={locale} /> : null}
        </div>

        <div className="landing-hero-art">
          {guestUploads ? (
            <GuestWorkbench
              config={guestUploads}
              initialBurnAfterReading={spec.initialBurnAfterReading}
              initialMode={spec.initialMode}
              locale={locale}
              maxClaimQuota={catalog?.transfers?.maxClaimQuota ?? 0}
              turnstileSiteKey={catalog?.registration?.turnstileSiteKey ?? ""}
            />
          ) : null}
        </div>
      </section>

      <section className="landing-feature-grid" id="security">
        {content.features.map((feature) => (
          <article className="landing-feature-card" key={feature.title}>
            <span className="feature-stat-tag">{feature.stat}</span>
            <strong>{feature.title}</strong>
            <p>{feature.body}</p>
          </article>
        ))}
      </section>

      <ScenarioContentSections
        activeScenario={scenario}
        locale={locale}
        onNavigate={onNavigate}
        spec={spec}
      />

      {showPricing ? (
        <section className="landing-pricing" id="pricing">
          <div className="landing-section-heading">
            <h2>{t("stripeUsdtPayments")}</h2>
          </div>
          <div className="landing-plan-grid">
            {priceCards.map((plan) => (
              <article
                className={`landing-plan-card landing-plan-card--${plan.id}`}
                key={plan.id}
              >
                <div className="landing-plan-head">
                  <strong>{plan.name}</strong>
                  <span>
                    {plan.activePasteLimit.toLocaleString()} {t("activePastes")}
                  </span>
                </div>
                <dl>
                  <div>
                    <dt>{t("storage")}</dt>
                    <dd>{formatBytes(plan.activeStorageBytes)}</dd>
                  </div>
                  <div>
                    <dt>{t("retention")}</dt>
                    <dd>{formatDuration(plan.maxRetentionSeconds)}</dd>
                  </div>
                </dl>
              </article>
            ))}
          </div>
          {showcasePlan ? (
            <p className="landing-footnote">
              {showcasePlan.name} /{" "}
              {formatBytes(showcasePlan.activeStorageBytes)} /{" "}
              {formatDuration(showcasePlan.maxRetentionSeconds)}
            </p>
          ) : null}
        </section>
      ) : null}

      <PublicFooter locale={locale} onNavigate={onNavigate} />
    </main>
  );
}

export default LandingPage;
