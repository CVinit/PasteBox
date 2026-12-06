import {
  CheckCircle2,
  ClipboardCopy,
  KeyRound,
  Sparkles,
  UserRound,
} from "lucide-react";
import {
  formatBytes,
  formatDuration,
  type PlanCatalog,
  type User,
} from "../../api";
import { copyFor } from "../../i18n/copy";
import { landingContentFor } from "../../i18n/landingCopy";
import type { Locale, Translate } from "../../types";
import { PickupEntry } from "../share/PickupEntry";
import {
  AppearanceControls,
  type ThemeMode,
} from "../shared/AppearanceControls";
import { PublicFooter } from "../shared/Footers";
import { GuestWorkbench } from "./GuestWorkbench";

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
}: {
  catalog: PlanCatalog | null;
  locale: Locale;
  user: User | null;
  sessionChecked: boolean;
  onLocaleChange?: (locale: Locale) => void;
  theme?: ThemeMode;
  onThemeChange?: (mode: ThemeMode) => void;
}) {
  const t = copyFor(locale);
  const content = landingContentFor(locale);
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
        <a className="brand-mark landing-brand" href="/">
          <div className="brand-icon">
            <ClipboardCopy size={22} aria-hidden="true" />
          </div>
          <div>
            <strong>PasteBox</strong>
            <span>{t("privateCloudClipboard")}</span>
          </div>
        </a>
        <nav className="landing-links" aria-label="Product navigation">
          <a href="#product">{content.navProduct}</a>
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
                href={user ? "/app" : "/login"}
              >
                {t("login")}
              </a>
              <a
                className="landing-primary-button"
                href={user ? "/app" : "/register"}
              >
                {t("register")}
              </a>
            </>
          )}
        </div>
      </header>

      <section className="landing-hero" id="product">
        <div className="landing-copy">
          <span className="eyebrow">{content.eyebrow}</span>
          <h1>{content.title}</h1>
          <p>{content.subtitle}</p>
          <div className="landing-cta-row">
            <a
              className="landing-primary-button large"
              href={user ? "/app" : "/register"}
            >
              <Sparkles size={18} aria-hidden="true" />
              {user ? t("openWorkspace") : content.primaryCta}
            </a>
            <a
              className="landing-link-button large"
              href={user ? "/app" : "/login"}
            >
              <KeyRound size={18} aria-hidden="true" />
              {user ? user.displayName || user.email : content.secondaryCta}
            </a>
          </div>
          <PickupEntry locale={locale} />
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
        </div>

        <div className="landing-hero-art">
          {guestUploads ? (
            <GuestWorkbench
              config={guestUploads}
              locale={locale}
              maxClaimQuota={catalog?.transfers?.maxClaimQuota ?? 0}
              turnstileSiteKey={catalog?.registration?.turnstileSiteKey ?? ""}
            />
          ) : null}
        </div>
      </section>

      <section className="landing-strip" aria-label="Clipboard workflow">
        {content.steps.map((step, index) => (
          <article key={step.title}>
            <span>{String(index + 1).padStart(2, "0")}</span>
            <strong>{step.title}</strong>
            <p>{step.body}</p>
          </article>
        ))}
      </section>

      <section className="landing-feature-grid" id="security">
        <div className="landing-section-heading">
          <span className="eyebrow">{content.workspaceTitle}</span>
          <h2>{content.workspaceBody}</h2>
        </div>
        {content.features.map((feature) => (
          <article className="landing-feature-card" key={feature.title}>
            <span>{feature.stat}</span>
            <strong>{feature.title}</strong>
            <p>{feature.body}</p>
          </article>
        ))}
      </section>

      {showPricing ? (
        <section className="landing-pricing" id="pricing">
          <div className="landing-section-heading">
            <span className="eyebrow">{content.navPricing}</span>
            <h2>{t("stripeUsdtPayments")}</h2>
          </div>
          <div className="landing-plan-grid">
            {priceCards.map((plan) => (
              <article
                className={`landing-plan-card landing-plan-card--${plan.id}`}
                key={plan.id}
              >
                <strong>{plan.name}</strong>
                <span>
                  {plan.activePasteLimit.toLocaleString()} {t("activePastes")}
                </span>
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
              {showcasePlan.name} ·{" "}
              {formatBytes(showcasePlan.activeStorageBytes)} ·{" "}
              {formatDuration(showcasePlan.maxRetentionSeconds)}
            </p>
          ) : null}
        </section>
      ) : null}

      <section className="landing-cta-band" aria-label={content.ctaTitle}>
        <div className="landing-cta-band-copy">
          <h2>{content.ctaTitle}</h2>
          <p>{content.ctaBody}</p>
          <ul className="landing-cta-badges">
            {content.ctaBadges.map((badge) => (
              <li key={badge}>
                <CheckCircle2 size={15} aria-hidden="true" />
                {badge}
              </li>
            ))}
          </ul>
        </div>
        <a
          className="landing-primary-button large"
          href={user ? "/app" : "/register"}
        >
          <Sparkles size={18} aria-hidden="true" />
          {user ? t("openWorkspace") : content.primaryCta}
        </a>
      </section>

      <PublicFooter locale={locale} />
    </main>
  );
}

export default LandingPage;
