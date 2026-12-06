import {
  ClipboardCopy,
  Github,
  KeyRound,
  MailCheck,
  ShieldCheck,
  Sparkles,
} from "lucide-react";
import type { RegistrationConfig } from "../../api";
import { copyFor } from "../../i18n/copy";
import { landingContentFor } from "../../i18n/landingCopy";
import type { AuthFormState, AuthMode, Locale } from "../../types";
import {
  AppearanceControls,
  type ThemeMode,
} from "../shared/AppearanceControls";
import { PublicFooter } from "../shared/Footers";
import { TurnstileWidget } from "../shared/TurnstileWidget";
import {
  buildRegistrationEmail,
  splitEmailForRegistration,
} from "../shared/transferHelpers";

export function AuthScreen({
  mode,
  auth,
  busy,
  message,
  passwordResetLinkActive,
  onAuth,
  onLogin,
  onRegister,
  onStartRegistrationVerification,
  onGoogle,
  onGithub,
  onPasswordReset,
  onFinishPasswordReset,
  onCancelPasswordReset,
  registration,
  locale,
  onLocaleChange,
  theme = "system",
  onThemeChange,
}: {
  mode: AuthMode;
  auth: AuthFormState;
  busy: boolean;
  message: string;
  passwordResetLinkActive: boolean;
  onAuth: (value: AuthFormState) => void;
  onLogin: () => void;
  onRegister: () => void;
  onStartRegistrationVerification: () => void;
  onGoogle: () => void;
  onGithub: () => void;
  onPasswordReset: () => void;
  onFinishPasswordReset: () => void;
  onCancelPasswordReset: () => void;
  registration?: RegistrationConfig;
  locale: Locale;
  onLocaleChange?: (locale: Locale) => void;
  theme?: ThemeMode;
  onThemeChange?: (mode: ThemeMode) => void;
}) {
  const t = copyFor(locale);
  const content = landingContentFor(locale);
  const isRegister = mode === "register";
  const isPasswordReset = passwordResetLinkActive;
  const allowedDomains = registration?.allowedDomains ?? [];
  const registrationEmail = splitEmailForRegistration(
    auth.email,
    allowedDomains,
  );

  return (
    <main className="auth-screen product-auth-screen">
      <section className="auth-product-panel">
        <a className="brand-mark landing-brand" href="/">
          <div className="brand-icon">
            <ClipboardCopy size={22} aria-hidden="true" />
          </div>
          <div>
            <strong>PasteBox</strong>
            <span>{t("privateCloudClipboard")}</span>
          </div>
        </a>
        <div className="auth-product-copy">
          <span className="eyebrow">{content.eyebrow}</span>
          <h1>{isRegister ? content.primaryCta : content.secondaryCta}</h1>
          <p>{content.subtitle}</p>
        </div>
        <div className="auth-preview-card">
          {content.features.map((feature) => (
            <article key={feature.title}>
              <span>{feature.stat}</span>
              <strong>{feature.title}</strong>
              <p>{feature.body}</p>
            </article>
          ))}
        </div>
      </section>

      <section className="auth-panel auth-form-panel">
        {onThemeChange ? (
          <AppearanceControls
            locale={locale}
            onLocaleChange={onLocaleChange}
            onThemeChange={onThemeChange}
            theme={theme}
          />
        ) : null}
        <div className="auth-mode-tabs" aria-label="Authentication mode">
          <a className={isRegister ? "" : "active"} href="/login">
            {t("login")}
          </a>
          <a className={isRegister ? "active" : ""} href="/register">
            {t("register")}
          </a>
        </div>

        <form
          className="auth-form"
          onSubmit={(event) => {
            event.preventDefault();
            if (isRegister) {
              onRegister();
            } else if (isPasswordReset) {
              onFinishPasswordReset();
            } else {
              onLogin();
            }
          }}
        >
          {!isPasswordReset && (!isRegister || allowedDomains.length === 0) ? (
            <label>
              {t("email")}
              <input
                autoComplete="email"
                type="email"
                value={auth.email}
                onChange={(event) =>
                  onAuth({ ...auth, email: event.target.value })
                }
              />
            </label>
          ) : null}
          {isRegister && allowedDomains.length > 0 ? (
            <div className="auth-email-grid">
              <label>
                {t("emailName")}
                <input
                  autoComplete="username"
                  value={registrationEmail.local}
                  onChange={(event) =>
                    onAuth({
                      ...auth,
                      email: buildRegistrationEmail(
                        event.target.value,
                        registrationEmail.domain,
                      ),
                    })
                  }
                />
              </label>
              <label>
                {t("emailDomain")}
                <select
                  value={registrationEmail.domain}
                  onChange={(event) =>
                    onAuth({
                      ...auth,
                      email: buildRegistrationEmail(
                        registrationEmail.local,
                        event.target.value,
                      ),
                    })
                  }
                >
                  {allowedDomains.map((domain) => (
                    <option key={domain} value={domain}>
                      @{domain}
                    </option>
                  ))}
                </select>
              </label>
            </div>
          ) : null}
          <label>
            {isPasswordReset ? t("newPassword") : t("password")}
            <input
              autoComplete={
                isRegister || isPasswordReset
                  ? "new-password"
                  : "current-password"
              }
              value={auth.password}
              type="password"
              onChange={(event) =>
                onAuth({ ...auth, password: event.target.value })
              }
            />
          </label>
          {isRegister ? (
            <label>
              {t("displayName")}
              <input
                autoComplete="name"
                value={auth.displayName}
                onChange={(event) =>
                  onAuth({ ...auth, displayName: event.target.value })
                }
              />
            </label>
          ) : null}
          {isRegister && registration?.requireEmailVerification ? (
            <div className="auth-code-row">
              <label>
                {t("registrationCode")}
                <input
                  inputMode="numeric"
                  maxLength={12}
                  value={auth.emailVerificationCode}
                  onChange={(event) =>
                    onAuth({
                      ...auth,
                      emailVerificationCode: event.target.value,
                    })
                  }
                />
              </label>
              <button
                className="auth-secondary-action"
                type="button"
                onClick={onStartRegistrationVerification}
                disabled={busy || !auth.email.trim()}
              >
                <MailCheck size={16} aria-hidden="true" />
                {t("sendRegistrationCode")}
              </button>
            </div>
          ) : null}
          {isRegister && registration?.requireTurnstile ? (
            <div className="auth-turnstile">
              <span>{t("turnstileChallenge")}</span>
              {registration.turnstileSiteKey ? (
                <TurnstileWidget
                  siteKey={registration.turnstileSiteKey}
                  locale={locale}
                  onToken={(token) =>
                    onAuth({ ...auth, turnstileToken: token })
                  }
                />
              ) : (
                <p className="status-line">{t("turnstileNotConfigured")}</p>
              )}
            </div>
          ) : null}
          <button className="auth-submit" type="submit" disabled={busy}>
            {isRegister ? (
              <Sparkles size={16} aria-hidden="true" />
            ) : (
              <KeyRound size={16} aria-hidden="true" />
            )}
            {isRegister
              ? t("register")
              : isPasswordReset
                ? t("updatePassword")
                : t("login")}
          </button>
        </form>

        {!isPasswordReset ? (
          <>
            <button
              className="auth-oauth-button"
              type="button"
              onClick={onGoogle}
              disabled={busy}
            >
              <ShieldCheck size={16} aria-hidden="true" />
              {t("google")}
            </button>
            <button
              className="auth-oauth-button"
              type="button"
              onClick={onGithub}
              disabled={busy}
            >
              <Github size={16} aria-hidden="true" />
              {t("github")}
            </button>
          </>
        ) : null}

        {isPasswordReset ? (
          <div className="auth-link-callout">
            <MailCheck size={16} aria-hidden="true" />
            <span>{t("passwordResetLinkReady")}</span>
          </div>
        ) : null}

        {!isRegister && !isPasswordReset ? (
          <button
            className="auth-forgot-button"
            type="button"
            onClick={onPasswordReset}
            disabled={busy || !auth.email.trim()}
          >
            <MailCheck size={16} aria-hidden="true" />
            <span>{t("forgotPassword")}</span>
            <strong>{t("sendResetEmail")}</strong>
          </button>
        ) : null}

        {isPasswordReset ? (
          <button
            className="auth-text-button"
            type="button"
            onClick={onCancelPasswordReset}
            disabled={busy}
          >
            {t("backToLogin")}
          </button>
        ) : null}

        {message ? <p className="status-line">{message}</p> : null}
      </section>
      <PublicFooter compact locale={locale} />
    </main>
  );
}

export default AuthScreen;
