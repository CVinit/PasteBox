import type { LandingContent, Locale } from "../types";

export function landingContentFor(locale: Locale): LandingContent {
  if (locale === "zh-TW") {
    return {
      navProduct: "產品",
      navSecurity: "安全",
      navPricing: "方案",
      eyebrow: "跨裝置 · 檔案中轉",
      title: "傳檔案、取檔案，換個裝置接著用。",
      subtitle:
        "打開就能傳檔案：選擇或拖入檔案，上傳完成後產生分享連結，接收方打開連結即可下載。文字和圖片分享照舊，登入後還有歷史記錄和更大容量。",
      primaryCta: "免費註冊",
      secondaryCta: "登入",
      workspaceLabel: "PasteBox 工作台",
      workspaceTitle: "為什麼選 PasteBox",
      workspaceBody: "傳得更快，連結更可控，檔案更安心。",
      features: [
        {
          title: "即開即用",
          body: "不用下載用戶端，瀏覽器打開就能貼上分享，訪客也能先把流程跑一遍。",
          stat: "0 安裝",
        },
        {
          title: "分享可控",
          body: "每條連結都能設密碼、限訪問和下載次數、設到期時間，發錯了隨時一鍵收回。",
          stat: "可撤銷",
        },
        {
          title: "檔案更安心",
          body: "附件會保留病毒掃描狀態，公開下載前風險一目了然。",
          stat: "已掃描",
        },
      ],
      steps: [
        { title: "選檔案", body: "預設檔案模式，選擇或拖入要傳送的檔案。" },
        { title: "產生連結", body: "全部檔案上傳成功後產生分享連結和有效期。" },
        { title: "對方取件", body: "接收方打開連結查看檔案清單並逐個下載。" },
      ],
      ctaTitle: "現在就把第一個檔案傳出去。",
      ctaBody: "免費註冊，立刻拿到歷史記錄、更大容量和完整的分享控制。",
      ctaBadges: ["免費開始", "免安裝", "可隨時撤銷", "附件已掃描"],
    };
  }

  if (locale === "zh-CN") {
    return {
      navProduct: "产品",
      navSecurity: "安全",
      navPricing: "套餐",
      eyebrow: "跨设备 · 文件中转",
      title: "发文件、取文件，换个设备接着用。",
      subtitle:
        "打开就能发文件：选择或拖入文件，上传完成后生成分享链接，接收方打开链接即可下载。文本和图片分享照旧，登录后还有历史记录和更大容量。",
      primaryCta: "免费注册",
      secondaryCta: "登录",
      workspaceLabel: "PasteBox 工作台",
      workspaceTitle: "为什么选 PasteBox",
      workspaceBody: "传得更快，链接更可控，文件更安心。",
      features: [
        {
          title: "即开即用",
          body: "不用下载客户端，浏览器打开就能粘贴分享，游客也能先把流程跑一遍。",
          stat: "0 安装",
        },
        {
          title: "分享可控",
          body: "每条链接都能设密码、限访问和下载次数、设到期时间，发错了随时一键收回。",
          stat: "可撤销",
        },
        {
          title: "文件更安心",
          body: "附件会保留病毒扫描状态，公开下载前风险一目了然。",
          stat: "已扫描",
        },
      ],
      steps: [
        { title: "选文件", body: "默认文件模式，选择或拖入要发送的文件。" },
        { title: "生成链接", body: "全部文件上传成功后生成分享链接和有效期。" },
        { title: "对方取件", body: "接收方打开链接查看文件清单并逐个下载。" },
      ],
      ctaTitle: "现在就把第一个文件发出去。",
      ctaBody: "免费注册，立刻拿到历史记录、更大容量和完整的分享控制。",
      ctaBadges: ["免费开始", "免安装", "可随时撤销", "附件已扫描"],
    };
  }

  if (locale === "es") {
    return {
      navProduct: "Producto",
      navSecurity: "Seguridad",
      navPricing: "Planes",
      eyebrow: "Transferencia de archivos entre dispositivos",
      title: "Envía un archivo y recógelo en otro dispositivo.",
      subtitle:
        "Abre y envía: elige o arrastra un archivo y el enlace de descarga aparece cuando termina la subida. El texto y las imágenes siguen funcionando igual, y al iniciar sesión tienes historial y más capacidad.",
      primaryCta: "Registrarse gratis",
      secondaryCta: "Iniciar sesión",
      workspaceLabel: "Escritorio PasteBox",
      workspaceTitle: "Por qué PasteBox",
      workspaceBody:
        "Transferencias más rápidas, enlaces más controlados y archivos más seguros.",
      features: [
        {
          title: "Listo al instante",
          body: "Sin cliente que instalar: abre el navegador y comparte. Los invitados también pueden probar todo el flujo.",
          stat: "0 instalar",
        },
        {
          title: "Enlaces controlados",
          body: "Cada enlace admite contraseña, límite de visitas y descargas y caducidad. Revócalo con un clic si te equivocas.",
          stat: "revocable",
        },
        {
          title: "Archivos más seguros",
          body: "Los adjuntos conservan el estado de escaneo antivirus para ver el riesgo antes de cualquier descarga pública.",
          stat: "escaneado",
        },
      ],
      steps: [
        {
          title: "Elige",
          body: "Modo archivo por defecto: elige o arrastra lo que quieres enviar.",
        },
        {
          title: "Enlace",
          body: "Cuando todas las subidas terminan se crean el enlace y su caducidad.",
        },
        {
          title: "Recoge",
          body: "Quien lo recibe abre el enlace, revisa la lista y descarga cada archivo.",
        },
      ],
      ctaTitle: "Envía tu primer archivo ahora.",
      ctaBody:
        "Regístrate gratis y obtén historial, más capacidad y control total de enlaces al instante.",
      ctaBadges: [
        "Gratis para empezar",
        "Sin instalar",
        "Revocable",
        "Adjuntos escaneados",
      ],
    };
  }

  return {
    navProduct: "Product",
    navSecurity: "Security",
    navPricing: "Pricing",
    eyebrow: "Cross-device file transfer",
    title: "Send a file here, pick it up anywhere.",
    subtitle:
      "Open and send: choose or drop a file and the download link appears once every upload finishes. Text and image sharing still work as before, and signing in adds history and bigger limits.",
    primaryCta: "Register free",
    secondaryCta: "Login",
    workspaceLabel: "PasteBox workspace",
    workspaceTitle: "Why PasteBox",
    workspaceBody: "Faster handoffs, links you control, files you can trust.",
    features: [
      {
        title: "Instant, no install",
        body: "Nothing to download. Open the browser and share. Guests can run the whole flow before signing up.",
        stat: "0 install",
      },
      {
        title: "Links you control",
        body: "Every link takes a password, visit and download caps, and an expiry. Sent it to the wrong person? Revoke it in one click.",
        stat: "revocable",
      },
      {
        title: "Files you can trust",
        body: "Attachments keep their virus-scan status, so the risk is clear before anyone downloads.",
        stat: "scanned",
      },
    ],
    steps: [
      {
        title: "Choose",
        body: "File mode is the default: pick or drop the file you want to send.",
      },
      {
        title: "Link",
        body: "Once every upload finishes, the share link and its expiry appear.",
      },
      {
        title: "Pick up",
        body: "The recipient opens the link, checks the list, and downloads each file.",
      },
    ],
    ctaTitle: "Send your first file right now.",
    ctaBody:
      "Register free and get history, bigger limits, and full link control instantly.",
    ctaBadges: ["Free to start", "No install", "Revocable", "Scanned uploads"],
  };
}
