import type { Locale } from "../types";

export type GuestWorkbenchCopy = {
  hint: string;
  titlePlaceholder: string;
  textPlaceholder: string;
  textLimit: string;
  fileLimit: string;
  copyLink: string;
  copied: string;
  missingText: string;
  disabled: string;
  overText: string;
  modalEyebrow: string;
  modalTitle: string;
  cancel: string;
  login: string;
};

export const guestWorkbenchCopy: Record<Locale, GuestWorkbenchCopy> = {
  en: {
    hint: "Guest mode creates a temporary share link.",
    titlePlaceholder: "Optional title",
    textPlaceholder: "Paste text here",
    textLimit: "Guest text limit",
    fileLimit: "Guest file limit",
    copyLink: "Copy link",
    copied: "Link copied.",
    missingText: "Enter text before creating a share.",
    disabled: "Guest workspace is closed. Sign in to use PasteBox.",
    overText: "This text is over the guest limit. Sign in for larger text.",
    modalEyebrow: "Guest limit",
    modalTitle: "Sign in for the full workspace",
    cancel: "Cancel",
    login: "Go login",
  },
  "zh-CN": {
    hint: "免登录快传：自动生成有效期内可用的分享链接与 6 位取件码。",
    titlePlaceholder: "输入标题（选填）",
    textPlaceholder: "粘贴文本、备注或代码片段…",
    textLimit: "游客单次文本上限",
    fileLimit: "游客单文件上限",
    copyLink: "复制链接",
    copied: "链接已复制",
    missingText: "请先输入要发送的文本。",
    disabled: "当前暂未开放游客快传，请登录后使用。",
    overText: "文本长度超出游客额度，登录后可发送更长内容。",
    modalEyebrow: "超出游客额度",
    modalTitle: "登录解锁更大容量与历史记录",
    cancel: "暂不登录",
    login: "前往登录",
  },
  "zh-TW": {
    hint: "免登入快傳：自動產生效期內可用的分享連結與 6 位數取件碼。",
    titlePlaceholder: "輸入標題（選填）",
    textPlaceholder: "貼上文字、備註或程式碼片段…",
    textLimit: "訪客單次文字上限",
    fileLimit: "訪客單檔上限",
    copyLink: "複製連結",
    copied: "連結已複製",
    missingText: "請先輸入要傳送的文字。",
    disabled: "目前暫未開放訪客快傳，請登入後使用。",
    overText: "文字長度超過訪客額度，登入後可傳送更長內容。",
    modalEyebrow: "超過訪客額度",
    modalTitle: "登入解鎖更大容量與歷史紀錄",
    cancel: "暫不登入",
    login: "前往登入",
  },
  es: {
    hint: "El modo invitado crea un enlace temporal.",
    titlePlaceholder: "Título opcional",
    textPlaceholder: "Pega el texto aquí",
    textLimit: "Límite de texto invitado",
    fileLimit: "Límite de archivo invitado",
    copyLink: "Copiar enlace",
    copied: "Enlace copiado.",
    missingText: "Ingresa texto antes de compartir.",
    disabled: "El espacio invitado está cerrado. Inicia sesión para usarlo.",
    overText: "Este texto supera el límite invitado. Inicia sesión.",
    modalEyebrow: "Límite invitado",
    modalTitle: "Inicia sesión para el espacio completo",
    cancel: "Cancelar",
    login: "Ir a login",
  },
};

export function byteSize(value: string): number {
  return new Blob([value]).size;
}
