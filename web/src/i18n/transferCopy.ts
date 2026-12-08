import type { Locale } from "../types";
import { localeFor } from "./locale";

export type TransferCopy = {
  sendFile: string;
  attachToSelected: string;
  modeFile: string;
  modeImage: string;
  modeText: string;
  createRecord: string;
  linkReady: string;
  validUntil: string;
  failed: string;
  cancelSend: string;
  canceled: string;
  pickupTitle: string;
  pickupHint: string;
  pickupPlaceholder: string;
  pickupOpen: string;
  pickupInvalid: string;
  pickupCodeLabel: string;
  copyCode: string;
  pickupCodeCopied: string;
  pickupRateLimited: string;
  dropFilesHint: string;
  dropImageHint: string;
  chooseFiles: string;
  chooseImage: string;
  imageTypeError: string;
  filesStaged: string;
  removeFile: string;
  sendFiles: string;
  sendText: string;
  sendingText: string;
  queued: string;
  uploading: string;
  uploaded: string;
  uploadFailed: string;
  publishing: string;
  partialFailed: string;
  retryFailed: string;
  retrySend: string;
  totalSize: string;
  newSend: string;
  manifestFrozen: string;
  sendLocked: string;
  overFileLimit: string;
  overTotalLimit: string;
  overCountLimit: string;
  settingsLabel: string;
  settingsToggleShow: string;
  settingsToggleHide: string;
  settingsProtected: string;
  settingsSlots: string;
  expiryLabel: string;
  passwordLabel: string;
  passwordPlaceholder: string;
  loginRequired: string;
  // Claim quota is the send setting; the claim strings are the recipient side.
  claimQuotaLabel: string;
  claimQuotaHint: string;
  claimQuotaSummary: string;
  claimTitle: string;
  claimFiles: string;
  claimText: string;
  claiming: string;
  claimRemaining: string;
  claimExhausted: string;
  claimComplete: string;
  claimSessionUntil: string;
  claimFailed: string;
  // The burn-after-reading switch and the states it produces: the sender is
  // told the scope before turning it on, and the recipient page says when the
  // content is gone and where the background cleanup stands.
  burnLabel: string;
  burnHint: string;
  burnSummary: string;
  burnDestroyed: string;
  // The status channel: the connection state the browser really observes and
  // the one word each send state renders as.
  liveConnected: string;
  liveConnecting: string;
  liveReconnecting: string;
  liveDisconnected: string;
  // The server is at its connection bound: a capacity answer, not a lost
  // connection, so it gets its own word.
  liveStreamLimit: string;
  liveEnded: string;
  claimProgress: string;
  stateDraft: string;
  stateCanceled: string;
  stateClaimable: string;
  stateClaimed: string;
  stateExhausted: string;
  stateExpired: string;
  stateRevoked: string;
  stateDestroyed: string;
  // The sender's own records list and the remote-update notice.
  recordsTitle: string;
  recordsEmpty: string;
  recordsPrevious: string;
  recordsNext: string;
  recordsFiles: string;
  recordsText: string;
  remoteUpdated: string;
  remoteReload: string;
  remoteKeep: string;
};

export const transferCopy: Record<Locale, TransferCopy> = {
  en: {
    sendFile: "Send a file",
    attachToSelected: "Attach to selected record",
    modeFile: "File",
    modeImage: "Image",
    modeText: "Text",
    createRecord: "Save private",
    linkReady: "Share link is ready.",
    validUntil: "Valid until",
    failed: "The file could not be sent.",
    cancelSend: "Cancel this send",
    canceled: "The send was canceled and its content will be cleaned up.",
    pickupTitle: "Get files",
    pickupHint: "Open a share link or type the 6-character code you were sent.",
    pickupPlaceholder: "Share link or 6-character code",
    pickupOpen: "Open",
    pickupInvalid: "That link or pickup code is invalid or has expired.",
    pickupCodeLabel: "Pickup code",
    copyCode: "Copy code",
    pickupCodeCopied: "Pickup code copied.",
    pickupRateLimited: "Too many pickup code attempts. Try again shortly.",
    dropFilesHint: "Drop files here or choose several at once",
    chooseFiles: "Choose files",
    chooseImage: "Choose image",
    imageTypeError: "Choose an image file.",
    dropImageHint: "Drop or paste one image",
    filesStaged: "{count} files ready to send",
    removeFile: "Remove",
    sendFiles: "Send {count} files",
    sendText: "Create share link",
    sendingText: "Sending...",
    queued: "Waiting",
    uploading: "Uploading",
    uploaded: "Uploaded",
    uploadFailed: "Upload failed",
    publishing: "Creating the share link...",
    partialFailed: "Some files did not upload.",
    retryFailed: "Retry failed files",
    retrySend: "Retry this send",
    totalSize: "Total",
    newSend: "Send another",
    manifestFrozen: "This send has already started.",
    sendLocked: "This send is finished.",
    overFileLimit: "A file is over the per-file size limit.",
    overTotalLimit:
      "The chosen files are over the total size limit for one send.",
    overCountLimit: "Too many files for one send.",
    settingsLabel: "Send settings",
    settingsToggleShow: "Options",
    settingsToggleHide: "Hide",
    settingsProtected: "Password",
    settingsSlots: "{count} claims",
    expiryLabel: "Expiry",
    passwordLabel: "Share password",
    passwordPlaceholder: "Password (optional)",
    loginRequired: "Require sign-in",
    claimQuotaHint: "A claim is an anonymous slot, not a verified person.",
    claimQuotaLabel: "Claims allowed",
    claimQuotaSummary: "{count} anonymous claims allowed",
    claimTitle: "Claim this transfer",
    claimFiles: "Claim files",
    claimText: "View content",
    claiming: "Claiming...",
    claimRemaining: "{count} claims left",
    claimExhausted: "All claims have been used.",
    claimComplete: "Finish claim",
    claimSessionUntil: "Claim session valid until",
    claimFailed: "Could not claim this transfer.",
    burnLabel: "Burn after reading",
    burnHint:
      "Burn after reading destroys the text and files once every claim is used and its session ended, or when the share expires. A copy a recipient already saved cannot be recalled.",
    burnSummary:
      "Burn after reading is on: the content is destroyed once every claim is used and its session ended, or when the send expires.",
    burnDestroyed:
      "This transfer was destroyed: its text and files are no longer available, and the files are being removed in the background. Copies already saved by a recipient are not affected.",
    liveConnected: "Live",
    liveConnecting: "Connecting",
    liveReconnecting: "Reconnecting",
    liveDisconnected: "Connection lost",
    liveEnded: "Reopen to continue",
    liveStreamLimit: "Too many open connections",
    claimProgress: "{claimed}/{quota} claimed",
    stateDraft: "Draft",
    stateCanceled: "Canceled",
    stateClaimable: "Claimable",
    stateClaimed: "Claimed",
    stateExhausted: "All claims used",
    stateExpired: "Expired",
    stateRevoked: "Link revoked",
    stateDestroyed: "Destroyed",
    recordsTitle: "Sends",
    recordsEmpty: "No sends yet.",
    recordsPrevious: "Previous page",
    recordsNext: "Next page",
    recordsFiles: "{count} files",
    recordsText: "Text",
    remoteUpdated:
      "This record changed on another device. Your unsaved edits were kept.",
    remoteReload: "Load the newer version",
    remoteKeep: "Keep my edits",
  },
  "zh-CN": {
    sendFile: "发送文件",
    attachToSelected: "添加附件到当前内容",
    modeFile: "发文件",
    modeImage: "发图片",
    modeText: "发文本",
    createRecord: "仅存为私密内容",
    linkReady: "链接与取件码已生成",
    validUntil: "有效期至",
    failed: "发送失败，请重试。",
    cancelSend: "取消发送",
    canceled: "发送已取消，已上传碎片将在后台自动清理。",
    pickupTitle: "凭码取件",
    pickupHint: "输入 6 位取件码或粘贴分享链接，直接提取文件。",
    pickupPlaceholder: "6 位取件码或完整分享链接",
    pickupOpen: "提取",
    pickupInvalid: "取件码或链接无效，或已过期失效。",
    pickupCodeLabel: "6 位取件码",
    copyCode: "复制取件码",
    pickupCodeCopied: "取件码已复制",
    pickupRateLimited: "尝试过于频繁，请稍后再试。",
    dropFilesHint: "拖入文件，或点击选择（支持多选）",
    chooseFiles: "选择文件",
    chooseImage: "选择图片",
    imageTypeError: "请选择有效的图片文件。",
    dropImageHint: "拖入图片，或直接 Ctrl/Cmd + V 粘贴",
    filesStaged: "已选 {count} 个文件",
    removeFile: "移除",
    sendFiles: "发送 {count} 个文件",
    sendText: "生成分享链接",
    sendingText: "正在发送…",
    queued: "等待上传",
    uploading: "上传中",
    uploaded: "已完成",
    uploadFailed: "上传失败",
    publishing: "正在生成取件链接…",
    partialFailed: "部分文件上传失败，可单独重试。",
    retryFailed: "重试失败文件",
    retrySend: "重新发送",
    totalSize: "总大小",
    newSend: "继续发送",
    manifestFrozen: "正在上传中，暂不可增删文件。",
    sendLocked: "本次发送已完成。",
    overFileLimit: "存在超出单文件大小上限的文件。",
    overTotalLimit: "文件总大小超出单次发送上限。",
    overCountLimit: "文件数量超出单次发送上限。",
    settingsLabel: "安全与有效期",
    settingsToggleShow: "更多选项",
    settingsToggleHide: "收起",
    settingsProtected: "已设密码",
    settingsSlots: "可领 {count} 次",
    expiryLabel: "有效时长",
    passwordLabel: "提取密码",
    passwordPlaceholder: "留空则不设密码",
    loginRequired: "仅限登录用户提取",
    claimQuotaHint: "按成功提取的次数扣减（不校验访问者身份），领完即止。",
    claimQuotaLabel: "可提取次数",
    claimQuotaSummary: "最多可提取 {count} 次",
    claimTitle: "提取内容",
    claimFiles: "提取并查看文件",
    claimText: "提取并查看正文",
    claiming: "正在提取…",
    claimRemaining: "剩余可提取 {count} 次",
    claimExhausted: "提取次数已用完，链接已关闭。",
    claimComplete: "结束本次提取",
    claimSessionUntil: "本次提取有效至",
    claimFailed: "提取失败，请刷新重试。",
    burnLabel: "阅后即焚",
    burnHint:
      "开启后，提取次数用尽且提取窗口结束（或链接到期）时立即销毁正文与附件；对方已下载到本地的文件无法撤回。",
    burnSummary:
      "已开启阅后即焚：提取次数用尽并结束提取后，内容与附件将自动销毁。",
    burnDestroyed:
      "该分享已销毁：正文与文件均已失效并由后台彻底清理，此前已下载到本地的文件不受影响。",
    liveConnected: "实时同步",
    liveConnecting: "连接中",
    liveReconnecting: "正在重连",
    liveDisconnected: "连接已断开",
    liveEnded: "刷新页面可恢复同步",
    liveStreamLimit: "同时打开的页面过多",
    claimProgress: "已提取 {claimed}/{quota} 次",
    stateDraft: "上传中",
    stateCanceled: "已取消",
    stateClaimable: "待提取",
    stateClaimed: "已提取",
    stateExhausted: "次数已用完",
    stateExpired: "已过期",
    stateRevoked: "已停用",
    stateDestroyed: "已销毁",
    recordsTitle: "发送记录",
    recordsEmpty: "还没有发送过文件或文本。",
    recordsPrevious: "上一页",
    recordsNext: "下一页",
    recordsFiles: "{count} 个文件",
    recordsText: "纯文本",
    remoteUpdated: "该内容已在其他设备更新，你当前未保存的修改仍保留在本地。",
    remoteReload: "加载最新内容",
    remoteKeep: "保留当前修改",
  },
  "zh-TW": {
    sendFile: "傳送檔案",
    attachToSelected: "新增附件至目前內容",
    modeFile: "傳檔案",
    modeImage: "傳圖片",
    modeText: "傳文字",
    createRecord: "僅存為私密內容",
    linkReady: "連結與取件碼已產生",
    validUntil: "有效期至",
    failed: "傳送失敗，請重試。",
    cancelSend: "取消傳送",
    canceled: "傳送已取消，已上傳片段將於背景自動清理。",
    pickupTitle: "憑碼取件",
    pickupHint: "輸入 6 位數取件碼或貼上分享連結，直接提取檔案。",
    pickupPlaceholder: "6 位數取件碼或完整分享連結",
    pickupOpen: "提取",
    pickupInvalid: "取件碼或連結無效，或已過期失效。",
    pickupCodeLabel: "6 位數取件碼",
    copyCode: "複製取件碼",
    pickupCodeCopied: "取件碼已複製",
    pickupRateLimited: "嘗試過於頻繁，請稍後再試。",
    dropFilesHint: "拖入檔案，或點擊選擇（支援多選）",
    chooseFiles: "選擇檔案",
    chooseImage: "選擇圖片",
    imageTypeError: "請選擇有效的圖片檔案。",
    dropImageHint: "拖入圖片，或直接 Ctrl/Cmd + V 貼上",
    filesStaged: "已選 {count} 個檔案",
    removeFile: "移除",
    sendFiles: "傳送 {count} 個檔案",
    sendText: "產生分享連結",
    sendingText: "正在傳送…",
    queued: "等待上傳",
    uploading: "上傳中",
    uploaded: "已完成",
    uploadFailed: "上傳失敗",
    publishing: "正在產生取件連結…",
    partialFailed: "部分檔案上傳失敗，可單獨重試。",
    retryFailed: "重試失敗檔案",
    retrySend: "重新傳送",
    totalSize: "總大小",
    newSend: "繼續傳送",
    manifestFrozen: "正在上傳中，暫無法增刪檔案。",
    sendLocked: "本次傳送已完成。",
    overFileLimit: "包含超過單一檔案大小上限的檔案。",
    overTotalLimit: "檔案總大小超過單次傳送上限。",
    overCountLimit: "檔案數量超過單次傳送上限。",
    settingsLabel: "安全與效期",
    settingsToggleShow: "更多選項",
    settingsToggleHide: "收合",
    settingsProtected: "已設密碼",
    settingsSlots: "可領 {count} 次",
    expiryLabel: "有效時長",
    passwordLabel: "提取密碼",
    passwordPlaceholder: "留空則不設密碼",
    loginRequired: "僅限登入使用者提取",
    claimQuotaHint: "依成功提取的次數扣減（不驗證造訪者身分），領完即止。",
    claimQuotaLabel: "可提取次數",
    claimQuotaSummary: "最多可提取 {count} 次",
    claimTitle: "提取內容",
    claimFiles: "提取並檢視檔案",
    claimText: "提取並檢視內文",
    claiming: "正在提取…",
    claimRemaining: "剩餘可提取 {count} 次",
    claimExhausted: "提取次數已用完，連結已關閉。",
    claimComplete: "結束本次提取",
    claimSessionUntil: "本次提取有效至",
    claimFailed: "提取失敗，請重新整理後再試。",
    burnLabel: "閱後即焚",
    burnHint:
      "啟用後，提取次數用盡且提取視窗結束（或連結到期）時立即銷毀內文與附件；對方已下載至本機的檔案無法撤回。",
    burnSummary:
      "已啟用閱後即焚：提取次數用盡並結束提取後，內容與附件將自動銷毀。",
    burnDestroyed:
      "此分享已銷毀：內文與檔案皆已失效並由背景徹底清理，先前已下載至本機的檔案不受影響。",
    liveConnected: "即時同步",
    liveConnecting: "連線中",
    liveReconnecting: "重新連線中",
    liveDisconnected: "連線已中斷",
    liveEnded: "重新整理頁面即可恢復同步",
    liveStreamLimit: "同時開啟的分頁過多",
    claimProgress: "已提取 {claimed}/{quota} 次",
    stateDraft: "上傳中",
    stateCanceled: "已取消",
    stateClaimable: "待提取",
    stateClaimed: "已提取",
    stateExhausted: "次數已用完",
    stateExpired: "已過期",
    stateRevoked: "已停用",
    stateDestroyed: "已銷毀",
    recordsTitle: "傳送紀錄",
    recordsEmpty: "尚未傳送過任何檔案或文字。",
    recordsPrevious: "上一頁",
    recordsNext: "下一頁",
    recordsFiles: "{count} 個檔案",
    recordsText: "純文字",
    remoteUpdated: "此內容已在其他裝置更新，你目前尚未儲存的變更仍保留於本機。",
    remoteReload: "載入最新內容",
    remoteKeep: "保留目前變更",
  },
  es: {
    sendFile: "Enviar archivo",
    attachToSelected: "Adjuntar al registro seleccionado",
    modeFile: "Archivo",
    modeImage: "Imagen",
    modeText: "Texto",
    createRecord: "Guardar privado",
    linkReady: "Enlace listo.",
    validUntil: "Válido hasta",
    failed: "No se pudo enviar el archivo.",
    cancelSend: "Cancelar este envío",
    canceled: "Envío cancelado; su contenido se limpiará en segundo plano.",
    pickupTitle: "Recibir archivos",
    pickupHint:
      "Abre un enlace o escribe el código de 6 caracteres que te enviaron.",
    pickupPlaceholder: "Enlace o código de 6 caracteres",
    pickupOpen: "Abrir",
    pickupInvalid: "El enlace o el código no es válido o ha caducado.",
    pickupCodeLabel: "Código de recogida",
    copyCode: "Copiar código",
    pickupCodeCopied: "Código copiado.",
    pickupRateLimited:
      "Demasiados intentos de código. Inténtalo en un momento.",
    dropFilesHint: "Arrastra archivos o elige varios a la vez",
    chooseFiles: "Elegir archivos",
    chooseImage: "Elegir imagen",
    imageTypeError: "Elige un archivo de imagen.",
    dropImageHint: "Arrastra o pega una imagen",
    filesStaged: "{count} archivos listos para enviar",
    removeFile: "Quitar",
    sendFiles: "Enviar {count} archivos",
    sendText: "Enviar con enlace",
    sendingText: "Enviando...",
    queued: "En espera",
    uploading: "Subiendo",
    uploaded: "Subido",
    uploadFailed: "Error al subir",
    publishing: "Creando el enlace...",
    partialFailed: "Algunos archivos no se subieron.",
    retryFailed: "Reintentar archivos fallidos",
    retrySend: "Reintentar este envío",
    totalSize: "Total",
    newSend: "Enviar otro",
    manifestFrozen: "Este envío ya empezó.",
    sendLocked: "Este envío ya terminó.",
    overFileLimit: "Un archivo supera el límite de tamaño por archivo.",
    overTotalLimit:
      "Los archivos elegidos superan el tamaño total de un envío.",
    overCountLimit: "Demasiados archivos para un envío.",
    settingsLabel: "Ajustes de envío",
    settingsToggleShow: "Opciones",
    settingsToggleHide: "Ocultar",
    settingsProtected: "Con clave",
    settingsSlots: "{count} reclamos",
    expiryLabel: "Caducidad",
    passwordLabel: "Contraseña del enlace",
    passwordPlaceholder: "Contraseña (opcional)",
    loginRequired: "Requerir sesión",
    claimQuotaHint: "Un reclamo es un cupo anónimo, no una persona verificada.",
    claimQuotaLabel: "Reclamos permitidos",
    claimQuotaSummary: "{count} reclamos anónimos permitidos",
    claimTitle: "Reclamar esta transferencia",
    claimFiles: "Reclamar archivos",
    claimText: "Ver contenido",
    claiming: "Reclamando...",
    claimRemaining: "Quedan {count} reclamos",
    claimExhausted: "Se usaron todos los reclamos.",
    claimComplete: "Finalizar reclamo",
    claimSessionUntil: "Sesión de reclamo válida hasta",
    claimFailed: "No se pudo reclamar esta transferencia.",
    burnLabel: "Autodestrucción",
    burnHint:
      "La autodestrucción borra el texto y los archivos cuando se usen todos los reclamos y terminen sus sesiones, o al vencer el enlace. Una copia ya guardada por quien los recibió no se puede recuperar.",
    burnSummary:
      "La autodestrucción está activada: el contenido se borra cuando se usen todos los reclamos y terminen sus sesiones, o al vencer el envío.",
    burnDestroyed:
      "Esta transferencia fue destruida: el texto y los archivos ya no están disponibles y los archivos se eliminan en segundo plano. Las copias ya guardadas no se ven afectadas.",
    liveConnected: "Conectado",
    liveConnecting: "Conectando",
    liveReconnecting: "Reconectando",
    liveDisconnected: "Conexión perdida",
    liveEnded: "Vuelve a abrir la página",
    liveStreamLimit: "Demasiadas conexiones abiertas",
    claimProgress: "{claimed}/{quota} reclamados",
    stateDraft: "Borrador",
    stateCanceled: "Cancelada",
    stateClaimable: "Reclamable",
    stateClaimed: "Reclamada",
    stateExhausted: "Sin reclamos disponibles",
    stateExpired: "Vencida",
    stateRevoked: "Enlace revocado",
    stateDestroyed: "Destruida",
    recordsTitle: "Envíos",
    recordsEmpty: "Todavía no hay envíos.",
    recordsPrevious: "Página anterior",
    recordsNext: "Página siguiente",
    recordsFiles: "{count} archivos",
    recordsText: "Texto",
    remoteUpdated:
      "Este registro cambió en otro dispositivo. Tus cambios sin guardar se conservaron.",
    remoteReload: "Cargar la versión más reciente",
    remoteKeep: "Mantener mis cambios",
  },
};

export function transferCopyFor(locale: Locale): TransferCopy {
  return transferCopy[locale] ?? transferCopy.en;
}

// fillCopy renders a copy template such as "Send {count} files" without
// splitting the sentence into fragments that other languages would reorder.
export function fillCopy(
  template: string,
  values: Record<string, string | number>,
): string {
  return template.replace(/\{(\w+)\}/g, (match, key: string) =>
    key in values ? String(values[key]) : match,
  );
}
