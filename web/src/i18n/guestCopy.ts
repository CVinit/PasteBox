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
    hint: "游客模式会生成一个临时分享链接。",
    titlePlaceholder: "可选标题",
    textPlaceholder: "把要分享的文字粘贴到这里",
    textLimit: "游客文本上限",
    fileLimit: "游客文件上限",
    copyLink: "复制链接",
    copied: "链接已复制。",
    missingText: "先输入要分享的文字。",
    disabled: "游客工作台暂未开放，登录后可以使用 PasteBox。",
    overText: "这段文字超过游客上限，注册后可以使用更大容量。",
    modalEyebrow: "游客额度",
    modalTitle: "登录后使用完整工作台",
    cancel: "取消",
    login: "去登录",
  },
  "zh-TW": {
    hint: "訪客模式會產生一個臨時分享連結。",
    titlePlaceholder: "可選標題",
    textPlaceholder: "把要分享的文字貼到這裡",
    textLimit: "訪客文字上限",
    fileLimit: "訪客檔案上限",
    copyLink: "複製連結",
    copied: "連結已複製。",
    missingText: "先輸入要分享的文字。",
    disabled: "訪客工作台暫未開放，登入後可以使用 PasteBox。",
    overText: "這段文字超過訪客上限，註冊後可以使用更大容量。",
    modalEyebrow: "訪客額度",
    modalTitle: "登入後使用完整工作台",
    cancel: "取消",
    login: "去登入",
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
