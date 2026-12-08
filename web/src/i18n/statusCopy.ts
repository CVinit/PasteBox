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
    pending: { label: "待支付", description: "等待支付结果确认。" },
    paid: { label: "已支付", description: "套餐权益已生效。" },
    failed: {
      label: "支付未成功",
      description: "扣款未完成，请重试或更换支付方式。",
    },
    expired: { label: "已超时", description: "订单超时未支付，已自动关闭。" },
    canceled: { label: "已取消", description: "该笔订单或订阅已取消。" },
    refunded: {
      label: "已退款",
      description: "款项已原路退回，对应套餐权益已收回。",
    },
    needs_review: {
      label: "待人工核实",
      description: "正在核实入账信息，确认后自动生效。",
    },
  },
  "zh-TW": {
    pending: { label: "待付款", description: "等待付款結果確認。" },
    paid: { label: "已付款", description: "方案權益已生效。" },
    failed: {
      label: "付款未成功",
      description: "扣款未完成，請重試或更換付款方式。",
    },
    expired: { label: "已逾時", description: "訂單逾時未付款，已自動關閉。" },
    canceled: { label: "已取消", description: "此筆訂單或訂閱已取消。" },
    refunded: {
      label: "已退款",
      description: "款項已退回，對應方案權益已收回。",
    },
    needs_review: {
      label: "待人工核實",
      description: "正在核實入帳資訊，確認後自動生效。",
    },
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
      description: "安全扫描已通过，可正常下载。",
    },
    pending: {
      label: "扫描中",
      description: "本人可直接下载；安全扫描通过后开放外链下载。",
    },
    scan_failed: {
      label: "扫描异常",
      description:
        "本人可自行下载（请注意甄别）；外链下载已暂停，重新扫描通过后恢复。",
    },
    malicious: {
      label: "已拦截",
      description: "检测到高风险内容，已禁止下载。",
    },
  },
  "zh-TW": {
    clean: {
      label: "掃描通過",
      description: "安全掃描已通過，可正常下載。",
    },
    pending: {
      label: "掃描中",
      description: "本人可直接下載；安全掃描通過後開放外鏈下載。",
    },
    scan_failed: {
      label: "掃描異常",
      description:
        "本人可自行下載（請留意安全）；外鏈下載已暫停，重新掃描通過後恢復。",
    },
    malicious: {
      label: "已攔截",
      description: "偵測到高風險內容，已禁止下載。",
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
        : locale === "zh-TW"
          ? "付款管道回傳此狀態。"
          : isChineseLocale(locale)
            ? "支付渠道返回此状态。"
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
        : locale === "zh-TW"
          ? "掃描服務回傳此狀態。"
          : isChineseLocale(locale)
            ? "扫描服务返回此状态。"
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
