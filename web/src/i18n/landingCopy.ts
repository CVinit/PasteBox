import type { LandingContent, Locale } from "../types";

export function landingContentFor(locale: Locale): LandingContent {
  if (locale === "zh-TW") {
    return {
      navProduct: "功能",
      navSecurity: "安全",
      navPricing: "方案",
      eyebrow: "跨裝置檔案與文字快傳",
      title: "傳檔案、貼文字，換台裝置直接取。",
      subtitle:
        "打開網頁就能傳：拖入檔案或貼上文字，自動產生分享連結與 6 位數取件碼，對方輸入取件碼或開啟連結即可提取。登入後自動保留歷史紀錄並享有更高額度。",
      primaryCta: "免費註冊",
      secondaryCta: "登入",
      workspaceLabel: "PasteBox 核心體驗",
      workspaceTitle: "乾淨、可控的跨裝置中轉站",
      workspaceBody: "免裝軟體，權限隨時可收，公開下載前先過安全掃描。",
      features: [
        {
          title: "打開即傳",
          body: "無需安裝用戶端，瀏覽器開啟即可傳送檔案、圖片或程式碼片段，免登入也能直接使用。",
          stat: "免安裝",
        },
        {
          title: "權限可控",
          body: "支援設定提取密碼、可提取次數、到期時間與閱後即焚，發錯對象隨時一鍵停用連結。",
          stat: "隨時停用",
        },
        {
          title: "安全掃描",
          body: "上傳附件自動執行病毒與風險檢測，掃描狀態清晰透明，阻擋惡意檔案外流。",
          stat: "自動檢測",
        },
      ],
      steps: [
        {
          title: "選取內容",
          body: "拖入單個或多個檔案，或直接貼上截圖與文字片段。",
        },
        {
          title: "取得取件碼",
          body: "上傳完成立即產生短連結、QR Code 與 6 位數取件碼。",
        },
        {
          title: "跨裝置提取",
          body: "對方憑取件碼或連結即可檢視內容，多檔支援一鍵打包下載。",
        },
      ],
      ctaTitle: "現在就試試跨裝置快傳。",
      ctaBody: "免費註冊帳號，解鎖雲端保存紀錄、更大單檔額度與完整的外鏈管理。",
      ctaBadges: ["免費註冊", "免裝軟體", "連結隨時停用", "附件安全掃描"],
    };
  }

  if (locale === "zh-CN") {
    return {
      navProduct: "功能",
      navSecurity: "安全",
      navPricing: "套餐",
      eyebrow: "跨设备文件与文本快传",
      title: "传文件、贴文本，换台设备直接取。",
      subtitle:
        "打开网页就能传：拖入文件或粘贴文本，自动生成分享链接与 6 位取件码，对方输入取件码或打开链接即可提取。登录后自动保存历史记录并享有更高额度。",
      primaryCta: "免费注册",
      secondaryCta: "登录",
      workspaceLabel: "PasteBox 核心体验",
      workspaceTitle: "干净、可控的跨设备中转站",
      workspaceBody: "免装客户端，权限随时可收，公开下载前先过安全扫描。",
      features: [
        {
          title: "打开即传",
          body: "无需安装客户端，浏览器打开即可发送文件、图片或代码片段，免登录也能直接使用。",
          stat: "免安装",
        },
        {
          title: "权限可控",
          body: "支持设置提取密码、可提取次数、到期时间与阅后即焚，发错对象随时一键停用链接。",
          stat: "随时停用",
        },
        {
          title: "安全扫描",
          body: "上传附件自动执行病毒与风险检测，扫描状态清晰透明，拦截恶意文件外流。",
          stat: "自动检测",
        },
      ],
      steps: [
        {
          title: "放入内容",
          body: "拖入单个或多个文件，或直接粘贴截图与文本片段。",
        },
        {
          title: "获取取件码",
          body: "上传完成立即生成分享链接、二维码与 6 位取件码。",
        },
        {
          title: "跨设备提取",
          body: "对方凭取件码或链接即可查看内容，多文件支持一键打包下载。",
        },
      ],
      ctaTitle: "现在就试试跨设备快传。",
      ctaBody:
        "免费注册账号，解锁云端历史记录、更大单文件额度与完整的外链管理。",
      ctaBadges: ["免费注册", "免装客户端", "链接随时停用", "附件安全扫描"],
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
