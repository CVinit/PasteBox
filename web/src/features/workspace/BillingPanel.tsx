import { ClipboardCopy, KeyRound, LifeBuoy } from "lucide-react";
import {
  formatBytes,
  formatDuration,
  type Order,
  type PlanCatalog,
  type Price,
} from "../../api";
import { copyFor } from "../../i18n/copy";
import {
  orderStatusDetail,
  paymentProviderOptions,
} from "../../i18n/statusCopy";
import type { Locale, PaymentProvider } from "../../types";
import { Panel } from "../shared/Footers";
import { QrCodeSvg } from "../shared/QrCodeSvg";

export function BillingPanel({
  catalog,
  pricesByPlan,
  orders,
  locale,
  busy,
  redeemCodeInput,
  onRedeemCodeInput,
  onRedeemCode,
  onMakeOrder,
}: {
  catalog: PlanCatalog | null;
  pricesByPlan: Map<string, Price[]>;
  orders: Order[];
  locale: Locale;
  busy: boolean;
  redeemCodeInput: string;
  onRedeemCodeInput: (value: string) => void;
  onRedeemCode: () => void;
  onMakeOrder: (
    planId: string,
    period: string,
    provider: PaymentProvider,
  ) => void;
}) {
  const t = copyFor(locale);
  return (
    <Panel title={t("billing")} meta={t("billingStatusTitle")}>
      <section className="notice-card">
        <LifeBuoy size={18} aria-hidden="true" />
        <div className="notice-card-copy">
          <strong>{t("billingSupport")}</strong>
          <p>{t("billingSupportBody")}</p>
          <div className="policy-inline-links">
            <a href="/legal/refund">{t("refundPolicy")}</a>
            <a href="/support">{t("support")}</a>
          </div>
        </div>
      </section>
      <section className="settings-section-card billing-redeem-card">
        <div className="settings-card-head">
          <KeyRound size={18} aria-hidden="true" />
          <strong>{t("redeemCodeTitle")}</strong>
        </div>
        <div className="billing-redeem-bar">
          <input
            value={redeemCodeInput}
            onChange={(event) => onRedeemCodeInput(event.target.value)}
            placeholder={t("redeemCodePlaceholder")}
            autoComplete="off"
            spellCheck={false}
          />
          <button
            className="primary-button"
            type="button"
            onClick={() => onRedeemCode()}
            disabled={busy || !redeemCodeInput.trim()}
          >
            {t("redeemCodeAction")}
          </button>
        </div>
      </section>
      {catalog?.pricingVisible !== false ? (
        <div className="plan-grid">
          {(catalog?.plans ?? [])
            .filter(
              (plan) =>
                plan.id === "free" ||
                (pricesByPlan.get(plan.id)?.length ?? 0) > 0,
            )
            .map((plan) => (
              <article className="plan-card" key={plan.id}>
                <div className="plan-card-head">
                  <strong>{plan.name}</strong>
                  <span className="plan-card-badge">
                    {plan.activePasteLimit.toLocaleString()} {t("activePastes")}
                  </span>
                </div>
                <dl>
                  <div>
                    <dt>{t("storage")}</dt>
                    <dd>{formatBytes(plan.activeStorageBytes)}</dd>
                  </div>
                  <div>
                    <dt>{t("file")}</dt>
                    <dd>{formatBytes(plan.singleFileBytes)}</dd>
                  </div>
                  <div>
                    <dt>{t("retention")}</dt>
                    <dd>{formatDuration(plan.maxRetentionSeconds)}</dd>
                  </div>
                  <div>
                    <dt>{t("traffic")}</dt>
                    <dd>{formatBytes(plan.dailyShareDownloadBytes)}</dd>
                  </div>
                </dl>
                <div className="price-list">
                  {(pricesByPlan.get(plan.id) ?? []).flatMap((price) => {
                    const providers = paymentProviderOptions(price);
                    if (providers.length === 0) {
                      return [
                        <button type="button" key={price.id} disabled>
                          {t("unavailable")} · {price.period} ·{" "}
                          {(price.amountCents / 100).toFixed(2)}{" "}
                          {price.currency}
                        </button>,
                      ];
                    }
                    return providers.map((option) => (
                      <button
                        type="button"
                        key={`${price.id}-${option.provider}`}
                        onClick={() =>
                          onMakeOrder(plan.id, price.period, option.provider)
                        }
                      >
                        {option.label} · {price.period} ·{" "}
                        {(price.amountCents / 100).toFixed(2)} {price.currency}
                      </button>
                    ));
                  })}
                </div>
              </article>
            ))}
        </div>
      ) : null}
      {orders.map((order) => {
        const status = orderStatusDetail(order.status, locale);
        return (
          <article className="list-card" key={order.id}>
            <div>
              <strong>{order.planId}</strong>
              <span>
                {order.provider} · {(order.amountCents / 100).toFixed(2)}{" "}
                {order.currency}
              </span>
              <span className="order-status-note">{status.description}</span>
              {order.status === "pending" ? (
                <div className="order-payment-info">
                  {order.checkoutUrl ? (
                    <a
                      href={order.checkoutUrl}
                      rel="noreferrer"
                      target="_blank"
                    >
                      {t("openCheckout")}
                    </a>
                  ) : null}
                  {order.address ? (
                    <div className="epusdt-payment-box">
                      <span>
                        {order.chain || "USDT"} {t("paymentAddress")}:{" "}
                        <code>{order.address}</code>
                      </span>
                      <button
                        className="ghost-button"
                        onClick={() =>
                          void navigator.clipboard?.writeText(
                            order.address ?? "",
                          )
                        }
                        type="button"
                      >
                        <ClipboardCopy aria-hidden="true" size={14} />
                        {t("copy")}
                      </button>
                      <div className="qr-code-card">
                        <QrCodeSvg
                          label={t("paymentAddress")}
                          size={124}
                          value={order.address}
                        />
                      </div>
                    </div>
                  ) : null}
                </div>
              ) : null}
            </div>
            <span className={`order-status order-status--${status.tone}`}>
              {status.label}
            </span>
          </article>
        );
      })}
    </Panel>
  );
}

export default BillingPanel;
