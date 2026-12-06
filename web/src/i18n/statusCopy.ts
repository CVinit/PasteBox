import type { Attachment, Price } from "../api";
import type {
  AttachmentScanDetail,
  AttachmentScanTone,
  Locale,
  OrderStatusDetail,
  OrderStatusTone,
  PaymentProvider,
} from "../types";
import { isChineseLocale } from "./locale";

export const orderStatusText: Record<
  string,
  Record<string, Omit<OrderStatusDetail, "tone">>
> = {
  en: {
    pending: {
      label: "Pending",
      description: "Waiting for provider confirmation.",
    },
    paid: { label: "Paid", description: "Membership is active." },
    failed: {
      label: "Failed",
      description: "Provider reported a payment failure.",
    },
    expired: {
      label: "Expired",
      description: "The payment window expired before confirmation.",
    },
    canceled: {
      label: "Canceled",
      description: "The provider order or subscription was canceled.",
    },
    refunded: {
      label: "Refunded",
      description: "Payment was refunded and matching access was revoked.",
    },
    needs_review: {
      label: "Needs review",
      description: "Support review is required before activation.",
    },
  },
  "zh-CN": {
    pending: { label: "待支付", description: "等待支付渠道确认。" },
    paid: { label: "已支付", description: "会员权益已生效。" },
    failed: { label: "支付失败", description: "支付渠道返回失败状态。" },
    expired: { label: "已过期", description: "支付窗口已过期，未确认到账。" },
    canceled: { label: "已取消", description: "渠道订单或订阅已取消。" },
    refunded: {
      label: "已退款",
      description: "已退款，匹配的会员权益已撤销。",
    },
    needs_review: { label: "需审核", description: "需要客服审核后再处理。" },
  },
  "zh-TW": {
    pending: { label: "待付款", description: "等待付款渠道確認。" },
    paid: { label: "已付款", description: "會員權益已生效。" },
    failed: { label: "付款失敗", description: "付款渠道返回失敗狀態。" },
    expired: { label: "已過期", description: "付款視窗已過期，未確認到帳。" },
    canceled: { label: "已取消", description: "渠道訂單或訂閱已取消。" },
    refunded: {
      label: "已退款",
      description: "已退款，匹配的會員權益已撤銷。",
    },
    needs_review: { label: "需審核", description: "需要客服審核後再處理。" },
  },
  es: {
    pending: {
      label: "Pendiente",
      description: "Esperando confirmación del proveedor.",
    },
    paid: { label: "Pagado", description: "La membresía está activa." },
    failed: {
      label: "Fallido",
      description: "El proveedor reportó un fallo de pago.",
    },
    expired: {
      label: "Vencido",
      description: "La ventana de pago venció antes de confirmarse.",
    },
    canceled: {
      label: "Cancelado",
      description: "El pedido o la suscripción fue cancelado.",
    },
    refunded: {
      label: "Reembolsado",
      description: "El pago fue reembolsado y el acceso relacionado revocado.",
    },
    needs_review: {
      label: "Requiere revisión",
      description: "Soporte debe revisar antes de activar.",
    },
  },
};

export const attachmentScanText: Record<
  string,
  Record<string, Omit<AttachmentScanDetail, "tone" | "canDownload">>
> = {
  en: {
    clean: {
      label: "Clean",
      description: "Scan passed. Downloads are allowed.",
    },
    pending: {
      label: "Scan pending",
      description:
        "Owner download is allowed, but public share downloads wait for a clean scan.",
    },
    scan_failed: {
      label: "Scan failed",
      description:
        "Owner download is allowed with caution. Public share downloads are blocked until retry passes.",
    },
    malicious: {
      label: "Blocked",
      description:
        "Known malicious files are blocked for owner and public downloads.",
    },
  },
  "zh-CN": {
    clean: {
      label: "扫描通过",
      description: "文件已通过扫描，可以下载。",
    },
    pending: {
      label: "等待扫描",
      description: "所有者可下载，但公开分享下载需等待扫描通过。",
    },
    scan_failed: {
      label: "扫描失败",
      description: "所有者可谨慎下载；公开分享下载会阻止到重试通过为止。",
    },
    malicious: {
      label: "已阻止",
      description: "已知恶意文件会阻止所有者和公开下载。",
    },
  },
  "zh-TW": {
    clean: {
      label: "掃描通過",
      description: "檔案已通過掃描，可以下載。",
    },
    pending: {
      label: "等待掃描",
      description: "擁有者可下載，但公開分享下載需等待掃描通過。",
    },
    scan_failed: {
      label: "掃描失敗",
      description: "擁有者可謹慎下載；公開分享下載會阻止到重試通過為止。",
    },
    malicious: {
      label: "已阻止",
      description: "已知惡意檔案會阻止擁有者和公開下載。",
    },
  },
  es: {
    clean: {
      label: "Limpio",
      description: "Escaneo aprobado. Las descargas están permitidas.",
    },
    pending: {
      label: "Escaneo pendiente",
      description:
        "El propietario puede descargar, pero los enlaces públicos esperan un escaneo limpio.",
    },
    scan_failed: {
      label: "Escaneo fallido",
      description:
        "El propietario puede descargar con cautela. Los enlaces públicos quedan bloqueados hasta que un reintento pase.",
    },
    malicious: {
      label: "Bloqueado",
      description:
        "Los archivos maliciosos conocidos se bloquean para descargas privadas y públicas.",
    },
  },
};

export function orderStatusTone(status: string): OrderStatusTone {
  switch (status.toLowerCase()) {
    case "paid":
      return "success";
    case "failed":
    case "canceled":
    case "refunded":
      return "danger";
    case "expired":
    case "needs_review":
      return "warning";
    case "pending":
      return "pending";
    default:
      return "neutral";
  }
}

export function orderStatusDetail(
  status: string,
  locale: Locale,
): OrderStatusDetail {
  const normalized = status.toLowerCase();
  const detail = orderStatusText[locale][normalized] ?? {
    label: status || "Unknown",
    description:
      locale === "es"
        ? "El proveedor devolvió este estado."
        : isChineseLocale(locale)
          ? "支付渠道返回的状态。"
          : "Provider returned this status.",
  };
  return { ...detail, tone: orderStatusTone(normalized) };
}

export function attachmentScanDetail(
  attachment: Pick<Attachment, "scanStatus" | "risk">,
  locale: Locale,
  context: "owner" | "public",
): AttachmentScanDetail {
  const normalized = attachment.scanStatus.toLowerCase();
  const base = attachmentScanText[locale][normalized] ?? {
    label: attachment.scanStatus || "Unknown",
    description:
      locale === "es"
        ? "El escáner devolvió este estado."
        : isChineseLocale(locale)
          ? "扫描服务返回的状态。"
          : "Scanner returned this status.",
  };
  const canDownload =
    normalized === "malicious"
      ? false
      : context === "owner" || normalized === "clean";
  let tone: AttachmentScanTone = "neutral";
  if (normalized === "clean") tone = "success";
  if (normalized === "pending" || normalized === "scan_failed") {
    tone = "warning";
  }
  if (normalized === "malicious") tone = "danger";
  const risk = attachment.risk?.trim();
  const riskPrefix =
    locale === "es"
      ? "Riesgo"
      : locale === "zh-TW"
        ? "風險"
        : isChineseLocale(locale)
          ? "风险"
          : "Risk";
  return {
    ...base,
    description: risk
      ? `${base.description} ${riskPrefix}: ${risk}`
      : base.description,
    tone,
    canDownload,
  };
}

export function paymentProviderOptions(price: Price): Array<{
  provider: PaymentProvider;
  label: string;
}> {
  const options: Array<{ provider: PaymentProvider; label: string }> = [];
  if (price.stripeEnabled) {
    options.push({ provider: "stripe", label: "Stripe" });
  }
  if (price.epusdtEnabled) {
    options.push({ provider: "epusdt", label: "Epusdt" });
  }
  return options;
}
