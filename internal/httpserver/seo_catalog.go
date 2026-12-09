package httpserver

type seoLocaleSpec struct {
	Code       string // "en", "zh-CN", "zh-TW", "es"
	PathPrefix string // "", "/zh-cn", "/zh-tw", "/es"
	Hreflang   string // "en", "zh-CN", "zh-TW", "es"
	OGLocale   string // "en_US", "zh_CN", "zh_TW", "es_ES"
	NavLabel   string
}

var seoLocales = []seoLocaleSpec{
	{Code: "en", PathPrefix: "", Hreflang: "en", OGLocale: "en_US", NavLabel: "English"},
	{Code: "zh-CN", PathPrefix: "/zh-cn", Hreflang: "zh-CN", OGLocale: "zh_CN", NavLabel: "简体中文"},
	{Code: "zh-TW", PathPrefix: "/zh-tw", Hreflang: "zh-TW", OGLocale: "zh_TW", NavLabel: "繁體中文"},
	{Code: "es", PathPrefix: "/es", Hreflang: "es", OGLocale: "es_ES", NavLabel: "Español"},
}

type seoFAQ struct {
	Question string
	Answer   string
}

type seoPageLocalizedCopy struct {
	Title       string
	Description string
	Breadcrumb  string
	H1          string
	Summary     string
	Highlights  []string
	FAQs        []seoFAQ
}

type seoRouteEntry struct {
	BasePath   string
	Priority   string
	ChangeFreq string
	IsToolPage bool
	Copy       map[string]seoPageLocalizedCopy
}

// seoRoutes defines the 19 canonical base routes (76 localized indexable URLs across 4 locales).
var seoRoutes = []seoRouteEntry{
	{
		BasePath:   "/",
		Priority:   "1.0",
		ChangeFreq: "weekly",
		IsToolPage: true,
		Copy: map[string]seoPageLocalizedCopy{
			"en": {
				Title:       "PasteBox — Send Files & Text Online Across Devices with Pickup Code",
				Description: "Free cross-device file transfer and online clipboard. Send files, screenshots, and code snippets with a share link, QR code, or 6-digit pickup code. No install.",
				Breadcrumb:  "Home",
				H1:          "Send a file here, pick it up anywhere.",
				Summary:     "Drop files, paste screenshots, or share text snippets directly in your browser. Every transfer creates a revocable link, scannable QR code, and 6-digit pickup code with virus scanning.",
				Highlights: []string{
					"Zero client install: send files, images, and text right from the browser without creating an account.",
					"6-digit pickup codes, QR codes, passwords, expiry timers, and burn-after-reading recipient quotas.",
					"Automated attachment malware scanning and one-click streaming ZIP downloads for multi-file batches.",
				},
				FAQs: []seoFAQ{
					{Question: "Do I need an account to transfer files on PasteBox?", Answer: "No. Guest mode lets you upload files, paste images, or share text immediately and receive a share link, QR code, and 6-digit pickup code. Signing in unlocks transfer history and higher storage quotas."},
					{Question: "How does the 6-digit pickup code work?", Answer: "Every published transfer generates a case-insensitive 6-character pickup code alongside its URL. Enter that code on any phone, tablet, or desktop at PasteBox to open the transfer without typing a long URL."},
					{Question: "Are uploaded files scanned for malware?", Answer: "Yes. Uploaded attachments are scanned automatically, and public share downloads only unlock clean-scanned files so recipients see clear safety status before downloading."},
				},
			},
			"zh-CN": {
				Title:       "PasteBox — 跨设备文件快传与在线剪贴板 | 6位取件码免安装传文件",
				Description: "打开网页即可跨设备传文件、贴文本、发截图。自动生成分享链接、二维码与 6 位取件码，支持密码保护、阅后即焚、安全扫描与多文件 ZIP 打包下载。",
				Breadcrumb:  "首页",
				H1:          "传文件、贴文本，换台设备直接取。",
				Summary:     "无需安装客户端或互加好友：拖入文件或粘贴文本截图，自动生成分享链接、二维码与 6 位取件码。支持密码、有效期限、领取次数与阅后即焚。",
				Highlights: []string{
					"免安装免登录即用：手机、电脑、平板浏览器打开即传文件、图片与代码片段。",
					"6 位取件码 + 二维码双通道取件，支持提取密码、到期自动销毁与随时一键停用外链。",
					"附件自动病毒扫描拦截风险文件，多文件传输支持服务端流式 ZIP 一键打包下载。",
				},
				FAQs: []seoFAQ{
					{Question: "使用 PasteBox 传文件需要注册登录吗？", Answer: "不需要。游客模式可直接上传文件、粘贴截图或发送文本，立即获得 6 位取件码与分享链接；注册登录后可保存云端历史记录并解锁更大文件额度。"},
					{Question: "6 位取件码怎么跨设备取文件？", Answer: "发送完成后系统会自动生成不区分大小写的 6 位取件码。在另一台电脑或手机打开 PasteBox 首页输入取件码，即可直接查看或打包下载，免去跨设备输长链接的麻烦。"},
					{Question: "文件过期或开启阅后即焚后还会保留吗？", Answer: "不会。到期或全部领取名额完成会话后，分享立即禁止访问并由后台自动清理物理对象存储，保障隐私安全。"},
				},
			},
			"zh-TW": {
				Title:       "PasteBox — 跨裝置檔案快傳與線上剪貼簿 | 6位取件碼免安裝傳檔案",
				Description: "開啟網頁即可跨裝置傳送檔案、貼上文字與截圖。自動產生分享連結、QR Code 與 6 位數取件碼，支援密碼保護、閱後即焚、病毒掃描與 ZIP 打包下載。",
				Breadcrumb:  "首頁",
				H1:          "傳檔案、貼文字，換台裝置直接取。",
				Summary:     "免安裝軟體、免加通訊軟體好友：拖入檔案或貼上文字截圖，立即產生分享連結、QR Code 與 6 位數取件碼，權限與效期隨時可控。",
				Highlights: []string{
					"免裝軟體免登入即傳：手機、電腦瀏覽器開啟即可傳送檔案、圖片與程式碼片段。",
					"6 位數取件碼與 QR Code 快速提取，支援提取密碼、可領取次數與閱後即焚。",
					"上傳附件自動執行惡意軟體掃描，多檔案支援一鍵流式 ZIP 打包下載。",
				},
				FAQs: []seoFAQ{
					{Question: "在 PasteBox 傳送檔案需要註冊帳號嗎？", Answer: "不需要。訪客模式可直接在首頁傳送檔案、圖片或文字並取得 6 位數取件碼；登入帳號後可保留歷史紀錄並享有更高容量額度。"},
					{Question: "如何使用 6 位數取件碼在不同裝置領取檔案？", Answer: "上傳完成後會顯示一組不分大小寫的 6 位數取件碼，在另一台手機或電腦打開 PasteBox 輸入該取件碼即可直接提取檔案。"},
					{Question: "上傳的檔案安全嗎？", Answer: "所有附件在公開下載前皆會經過自動安全掃描，並支援提取密碼、到期自動清理與一鍵停用連結。"},
				},
			},
			"es": {
				Title:       "PasteBox — Transferencia de Archivos y Portapapeles Online entre Dispositivos",
				Description: "Envía archivos, capturas de pantalla y texto entre dispositivos gratis sin instalar nada. Enlace compartible, código QR, código de recogida de 6 dígitos y autodestrucción.",
				Breadcrumb:  "Inicio",
				H1:          "Envía un archivo y recógelo en otro dispositivo.",
				Summary:     "Arrastra archivos, pega imágenes o comparte fragmentos de código desde el navegador. Obtén al instante un enlace revocable, código QR y código de recogida de 6 dígitos con escaneo antivirus.",
				Highlights: []string{
					"Sin instalación ni registro obligatorio: transfiere archivos, imágenes y texto desde cualquier navegador.",
					"Código de recogida de 6 dígitos, código QR, contraseña, caducidad y autodestrucción tras la lectura.",
					"Escaneo antivirus automático de adjuntos y descarga agrupada en ZIP para envíos de varios archivos.",
				},
				FAQs: []seoFAQ{
					{Question: "¿Necesito crear una cuenta para enviar archivos en PasteBox?", Answer: "No. El modo invitado permite subir archivos, imágenes o texto al instante con enlace y código de 6 dígitos. Registrarse añade historial guardado y límites más amplios."},
					{Question: "¿Cómo funciona el código de recogida de 6 dígitos?", Answer: "Cada envío genera un código de 6 caracteres sin distinción entre mayúsculas y minúsculas. Introdúcelo en PasteBox desde otro móvil u ordenador para recibir los archivos al instante."},
					{Question: "¿Se analizan los archivos contra virus?", Answer: "Sí. Todos los archivos adjuntos pasan por un escaneo automático de seguridad antes de habilitar su descarga pública."},
				},
			},
		},
	},
	{
		BasePath:   "/send-files",
		Priority:   "0.9",
		ChangeFreq: "weekly",
		IsToolPage: true,
		Copy: map[string]seoPageLocalizedCopy{
			"en": {
				Title:       "Send Files Online Free — Fast Cross-Device File Transfer & ZIP | PasteBox",
				Description: "Upload and send multiple files online with per-file progress, virus scanning, streaming ZIP download, expiry control, and 6-digit pickup code. No signup required.",
				Breadcrumb:  "Send Files Online",
				H1:          "Send files online with link, QR, and pickup code.",
				Summary:     "Stage one or multiple files in a single batch transfer. Recipients inspect clean scan badges and download individual files or a streaming ZIP archive on any device.",
				Highlights: []string{
					"Multi-file batch queue with per-file progress bars and isolated retry for failed items.",
					"One-click streaming ZIP download on the recipient page without waiting for pre-compression.",
					"Revocable share links with optional password protection, expiry timer, and recipient claim caps.",
				},
				FAQs: []seoFAQ{
					{Question: "Can I send multiple files in one link?", Answer: "Yes. Drop multiple files into the transfer queue and PasteBox groups them under one share link and 6-digit pickup code, with both individual downloads and a streaming ZIP archive."},
					{Question: "What happens if one file fails during upload?", Answer: "PasteBox tracks per-file progress and lets you retry only the failed file. The share link is published only after every staged file finishes uploading cleanly."},
					{Question: "Can I revoke a file transfer after sending it?", Answer: "Signed-in senders can revoke any active share link or pickup code in one click from the Workspace."},
				},
			},
			"zh-CN": {
				Title:       "在线传文件 — 免登录跨设备多文件快传与流式 ZIP 打包下载 | PasteBox",
				Description: "免安装客户端在线发送单个或多个文件，实时显示逐文件上传进度，自动生成分享链接、二维码与 6 位取件码，接收方支持单文件或一键 ZIP 打包下载。",
				Breadcrumb:  "在线传文件",
				H1:          "打开网页传文件，多文件一键打包带走。",
				Summary:     "把一个或多个文件拖进上传区，全部上传完成后自动生成同一条链接与 6 位取件码。对方无需登录，支持逐个下载或一键流式下载 ZIP 压缩包。",
				Highlights: []string{
					"多文件批次队列：逐文件进度展示、单文件失败独立重试，全部就绪才发布链接防漏发。",
					"服务端流式 ZIP 归档：接收页一键打包下载整批干净文件，无需手动逐个保存。",
					"全链路安全可控：ClamAV 病毒扫描、提取密码、到期时间与领取名额精细控制。",
				},
				FAQs: []seoFAQ{
					{Question: "一次可以同时传多个文件吗？", Answer: "可以。拖入多个文件会自动归为同一份传输，共用一个分享链接和 6 位取件码，接收方可逐个下载或一键下载 ZIP 压缩包。"},
					{Question: "手机和电脑之间怎么最快传文件？", Answer: "在发送端网页上传文件后，直接用手机扫描屏幕上的二维码，或在接收端输入 6 位取件码即可立即下载，无需登录微信或安装传输软件。"},
					{Question: "发错文件后能撤回分享链接吗？", Answer: "登录工作区发送的文件可随时在“外链管理”或“发送记录”中一键停用链接，停用后链接与取件码同时失效。"},
				},
			},
			"zh-TW": {
				Title:       "線上傳檔案 — 免登入跨裝置多檔快傳與 ZIP 一鍵打包下載 | PasteBox",
				Description: "免安裝軟體線上傳送單個或多個檔案，支援逐檔上傳進度、失敗重試、病毒掃描、6 位數取件碼與一鍵 ZIP 打包下載。",
				Breadcrumb:  "線上傳檔案",
				H1:          "開啟網頁傳檔案，多檔一鍵打包下載。",
				Summary:     "拖入單個或多個檔案歸為同一份傳輸，全部上傳完成後自動產生分享連結、QR Code 與 6 位數取件碼，接收端支援逐檔或 ZIP 打包下載。",
				Highlights: []string{
					"多檔案批次佇列：顯示逐檔進度並支援單檔失敗重試，確保整批檔案完整不漏發。",
					"流式 ZIP 打包下載：多檔案分享頁提供一鍵打包下載，手機電腦跨平台免裝工具。",
					"安全與權限控管：自動惡意檔案掃描、提取密碼、有效期限與隨時停用外鏈。",
				},
				FAQs: []seoFAQ{
					{Question: "可以一次傳送多個檔案給對方嗎？", Answer: "可以。選取或拖入多個檔案後會合併為同一筆傳輸，共用一組連結與 6 位數取件碼，並支援一鍵下載 ZIP 壓縮檔。"},
					{Question: "手機與電腦互傳檔案最推薦哪種方式？", Answer: "電腦傳手機可直接掃描上傳成功頁的 QR Code；手機傳電腦可在電腦端輸入 6 位數取件碼直接領取。"},
					{Question: "發送後可以提前關閉下載連結嗎？", Answer: "登入帳號發送的傳輸可隨時在工作區一鍵停用分享連結，連結與取件碼會立即同步失效。"},
				},
			},
			"es": {
				Title:       "Enviar Archivos Online Gratis — Transferencia Rápida y Descarga ZIP | PasteBox",
				Description: "Sube y comparte múltiples archivos online con barra de progreso, escaneo antivirus, descarga en ZIP, código QR y código de recogida de 6 dígitos.",
				Breadcrumb:  "Enviar Archivos",
				H1:          "Envía archivos online con enlace, QR y descarga ZIP.",
				Summary:     "Agrupa uno o varios archivos en una sola entrega controlada. El destinatario verifica el estado del escaneo antivirus y descarga cada archivo o todo el lote en ZIP.",
				Highlights: []string{
					"Cola multifichero con progreso individual y reintento aislado si falla una subida.",
					"Descarga directa en archivo ZIP continuo para lotes con varios adjuntos limpios.",
					"Enlaces revocables con contraseña opcional, límite de entregas y fecha de caducidad.",
				},
				FAQs: []seoFAQ{
					{Question: "¿Puedo enviar varios archivos en un mismo enlace?", Answer: "Sí. Arrastra varios archivos y PasteBox creará un único enlace y código de 6 dígitos con descarga individual o comprimida en ZIP."},
					{Question: "¿Cómo pasar archivos del móvil al PC rápidamente?", Answer: "Sube el archivo desde el móvil y escribe el código de 6 dígitos en el navegador del PC, o escanea el código QR si envías del PC al móvil."},
					{Question: "¿Puedo desactivar un enlace después de enviarlo?", Answer: "Sí, desde tu espacio de trabajo puedes revocar cualquier enlace activo con un solo clic."},
				},
			},
		},
	},
	{
		BasePath:   "/pickup",
		Priority:   "0.9",
		ChangeFreq: "weekly",
		IsToolPage: true,
		Copy: map[string]seoPageLocalizedCopy{
			"en": {
				Title:       "Pick Up File with 6-Digit Code — Instant File & Text Pickup | PasteBox",
				Description: "Enter a 6-digit PasteBox pickup code to receive shared files, images, or text snippets instantly on any computer, phone, or smart whiteboard without signing in.",
				Breadcrumb:  "6-Digit Pickup Code",
				H1:          "Enter your 6-digit pickup code to receive files.",
				Summary:     "No chat login or long URL typing needed on public kiosks, meeting room PCs, or a second phone. Type the 6-character code to unlock your transfer right away.",
				Highlights: []string{
					"Case-insensitive 6-character code avoiding visually ambiguous characters.",
					"Protected by brute-force rate limiting plus the sender's password and expiry policies.",
					"Ideal for conference room screens, lab computers, phones, and cross-OS handoffs.",
				},
				FAQs: []seoFAQ{
					{Question: "Are PasteBox pickup codes case-sensitive?", Answer: "No. You can type lowercase or uppercase letters—PasteBox normalizes the 6-character code automatically."},
					{Question: "How do I create a 6-digit pickup code for my own files?", Answer: "Upload any file, image, or text on PasteBox using the workbench below. As soon as your upload finishes, PasteBox displays a fresh 6-digit pickup code alongside your share link and QR code."},
					{Question: "Why does a pickup code say expired or unavailable?", Answer: "Pickup codes share the exact lifetime, claim quota, and revocation state of the transfer. Once the expiry passes or all burn-after-reading claims finish, the code is permanently retired."},
				},
			},
			"zh-CN": {
				Title:       "取件码取文件 — 输入 6 位取件码跨设备提取文件与文本 | PasteBox",
				Description: "在会议室电脑、打印店主机或备用手机上无需登录聊天软件，直接输入 PasteBox 6 位取件码即可安全提取跨设备发送的文件、图片与代码文本。",
				Breadcrumb:  "取件码取件",
				H1:          "输入 6 位取件码，立即提取文件或文本。",
				Summary:     "遇到不方便登录个人账号的公共电脑、会议室大屏或跨系统设备？输入发送端生成的 6 位字母数字取件码，秒开对应文件清单与文本内容。",
				Highlights: []string{
					"6 位大写字母与数字组合，自动避开易混淆字符，输入时不区分大小写。",
					"内置防暴力猜码限流保护，与分享链接共用提取密码、领取名额与到期销毁策略。",
					"完美适配会议室投屏、文印店打印、机房主机与 iOS/Android/Windows/macOS 互传。",
				},
				FAQs: []seoFAQ{
					{Question: "输入 6 位取件码需要区分大小写吗？", Answer: "不需要，输入小写字母会自动转换为标准大写格式并精准匹配对应传输。"},
					{Question: "怎么生成自己的 6 位取件码？", Answer: "直接在当前页面的发送工作台上传文件、粘贴截图或输入文本，发布成功后系统会自动分配一个 6 位取件码、分享短链与二维码。"},
					{Question: "在公共电脑上用取件码取完文件后怎么防止别人再打开？", Answer: "发送时开启“阅后即焚”（默认 1 个领取名额），在公共电脑下载完成后点击“完成领取”，该取件码与源内容就会立即销毁。"},
				},
			},
			"zh-TW": {
				Title:       "取件碼取檔案 — 輸入 6 位數取件碼跨裝置提取檔案與文字 | PasteBox",
				Description: "在會議室電腦、影印店主機或另一支手機免登入私人通訊帳號，直接輸入 6 位數取件碼即可安全領取跨裝置傳送的檔案、截圖與文字。",
				Breadcrumb:  "取件碼提取",
				H1:          "輸入 6 位數取件碼，立即提取檔案或文字。",
				Summary:     "在不適合登入個人通訊軟體的公用電腦或跨平台裝置上，只要輸入發送端產生的 6 位數取件碼，即可直接開啟並下載檔案。",
				Highlights: []string{
					"6 位英數組合自動避開易混淆字元，輸入不分大小寫，快速不易出錯。",
					"內建防猜碼頻率限制，並完整繼承發送方設定的提取密碼、領取次數與到期時間。",
					"適合會議室簡報電腦、影印店列印、實驗室主機與跨系統手機電腦互傳。",
				},
				FAQs: []seoFAQ{
					{Question: "輸入 6 位數取件碼時要區分大小寫嗎？", Answer: "不用，系統會自動將小寫英文字母轉為大寫進行比對。"},
					{Question: "如何取得一組新的 6 位數取件碼？", Answer: "在下方傳送工作台放入檔案或貼上文字並發送，完成後畫面即會顯示專屬的 6 位數取件碼與 QR Code。"},
					{Question: "在公用電腦領取後如何確保檔案不被下一個人看到？", Answer: "發送時開啟「閱後即焚」（1 次領取名額），下載完畢點擊完成領取後，取件碼與檔案即會自動銷毀。"},
				},
			},
			"es": {
				Title:       "Recibir Archivos con Código de 6 Dígitos — Recogida Instantánea | PasteBox",
				Description: "Introduce tu código de recogida de 6 dígitos de PasteBox para descargar archivos, imágenes o texto en cualquier ordenador o móvil sin iniciar sesión.",
				Breadcrumb:  "Código de 6 Dígitos",
				H1:          "Introduce el código de 6 dígitos para recoger tu envío.",
				Summary:     "Ideal para ordenadores públicos, salas de reuniones o cambio rápido de móvil a PC. Escribe la clave de 6 caracteres sin copiar enlaces largos.",
				Highlights: []string{
					"Código de 6 caracteres sin distinción de mayúsculas/minúsculas ni caracteres ambiguos.",
					"Protección contra intentos masivos y soporte completo de contraseña y caducidad.",
					"Perfecto para proyectores, copisterías, laboratorios y transferencia entre sistemas.",
				},
				FAQs: []seoFAQ{
					{Question: "¿El código de 6 dígitos distingue mayúsculas y minúsculas?", Answer: "No, puedes escribirlo en minúsculas o mayúsculas indistintamente."},
					{Question: "¿Cómo genero un código de 6 dígitos para enviar un archivo?", Answer: "Sube tu archivo o texto en el panel inferior; al terminar la subida verás el código de 6 dígitos junto al enlace y el QR."},
					{Question: "¿Qué pasa cuando caduca el código?", Answer: "El código comparte la misma caducidad y límite de entregas que el enlace; una vez vencido o consumido, deja de funcionar."},
				},
			},
		},
	},
	{
		BasePath:   "/clipboard",
		Priority:   "0.9",
		ChangeFreq: "weekly",
		IsToolPage: true,
		Copy: map[string]seoPageLocalizedCopy{
			"en": {
				Title:       "Online Clipboard & Cloud Pastebin — Share Text, Code & Markdown | PasteBox",
				Description: "Instant online clipboard to copy and paste text, code snippets, logs, and Markdown across devices. Syntax highlighting, line numbers, password protection, and expiry.",
				Breadcrumb:  "Online Clipboard",
				H1:          "Online clipboard for text, code snippets, and Markdown.",
				Summary:     "Paste notes, terminal logs, JSON payloads, or Markdown docs on one device and copy them cleanly on another with syntax highlighting, raw copy, and `.txt` export.",
				Highlights: []string{
					"Built-in code syntax highlighting with line numbers and safe Markdown preview toggle.",
					"Private by default: unlisted tokens, optional passwords, and explicit expiration timers.",
					"Instant 6-digit pickup code and QR scan so moving text from desktop to phone takes seconds.",
				},
				FAQs: []seoFAQ{
					{Question: "Are pastes on PasteBox public like a community pastebin?", Answer: "No. PasteBox has no public discovery feed—every snippet is private or accessible only to people holding your share link or 6-digit pickup code."},
					{Question: "Does the online clipboard support code highlighting and Markdown?", Answer: "Yes. Recipient and workspace previews auto-detect source code and Markdown, offering syntax highlighting with line numbers, safe rendered Markdown, raw view, one-click copy, and `.txt` download."},
					{Question: "Can I auto-expire sensitive config or log snippets?", Answer: "Yes. Every paste has a mandatory expiry window, and you can enable burn-after-reading or add a password so logs disappear right after review."},
				},
			},
			"zh-CN": {
				Title:       "在线剪贴板 — 跨设备复制粘贴文本、代码片段与 Markdown 分享 | PasteBox",
				Description: "干净无广告的在线云剪贴板。跨手机电脑快速同步文本、代码、报错日志与 Markdown 文档，自带语法高亮、行号、提取密码、6 位取件码与阅后即焚。",
				Breadcrumb:  "在线剪贴板",
				H1:          "干净私密的跨设备在线剪贴板。",
				Summary:     "在一台设备粘贴文本、配置命令、报错日志或 Markdown 笔记，通过 6 位取件码或扫码在另一台设备一键复制，默认私密无公开广场泄露风险。",
				Highlights: []string{
					"智能识别代码与 Markdown：内置轻量语法高亮、行号展示、安全 Markdown 渲染预览与一键复制。",
					"默认私密不公开：无公共发现流，仅凭取件码或分享链接访问，可加设提取密码。",
					"强制有效期与阅后即焚：分享敏感配置、临时密钥或日志后自动过期销毁，不留长期隐患。",
				},
				FAQs: []seoFAQ{
					{Question: "粘贴在 PasteBox 上的文本会被路人搜到吗？", Answer: "不会。PasteBox 不设任何公开内容广场，且对所有分享页强制禁止搜索引擎收录（noindex），只有持有链接或 6 位取件码的人才能查看。"},
					{Question: "支持代码语法高亮和 Markdown 预览吗？", Answer: "支持。系统会自动识别常见编程语言与 Markdown 格式，提供代码高亮带行号、Markdown 排版预览、纯文本切换及导出 `.txt` 文件。"},
					{Question: "怎么把电脑上的一段长命令或链接最快发到手机？", Answer: "粘贴文本点击发送后，直接拿手机扫屏幕上的二维码即可打开并一键复制全文。"},
				},
			},
			"zh-TW": {
				Title:       "線上剪貼簿 — 跨裝置複製貼上文字、程式碼片段與 Markdown 分享 | PasteBox",
				Description: "乾淨私密的跨裝置雲端剪貼簿。快速在手機與電腦間傳送文字、程式碼、Log 紀錄與 Markdown 筆記，支援語法突顯、行號、6 位取件碼與閱後即焚。",
				Breadcrumb:  "線上剪貼簿",
				H1:          "乾淨私密的跨裝置線上剪貼簿。",
				Summary:     "在電腦貼上文字、指令、程式碼或 Markdown 內容，透過 QR Code 或 6 位數取件碼在手機端一鍵複製，預設私密不公開。",
				Highlights: []string{
					"內建程式碼語法突顯、行號顯示與安全 Markdown 預覽切換，亦支援一鍵複製與下載 .txt。",
					"無公開內容廣場且分享頁全面禁止搜尋引擎收錄，僅持連結或取件碼者可檢視。",
					"支援必填到期時間、提取密碼與閱後即焚，傳送臨時設定或除錯 Log 更安心。",
				},
				FAQs: []seoFAQ{
					{Question: "貼在線上剪貼簿的文字會被搜尋引擎收錄嗎？", Answer: "不會。所有分享連結皆設定 noindex 防抓取標頭且無公開列表，只有擁有連結或取件碼的人能開啟。"},
					{Question: "是否支援程式碼高亮與 Markdown 排版？", Answer: "支援。預覽區會自動偵測程式碼與 Markdown，可自由切換語法突顯、渲染預覽或原始純文字。"},
					{Question: "如何快速把電腦上的文字傳到手機剪貼簿？", Answer: "貼上文字送出後會立即產生 QR Code，手機相機一掃即可開啟網頁並一鍵複製。"},
				},
			},
			"es": {
				Title:       "Portapapeles Online en la Nube — Compartir Texto, Código y Markdown | PasteBox",
				Description: "Copia y pega texto, fragmentos de código, logs y Markdown entre móvil y PC al instante. Resaltado de sintaxis, código de 6 dígitos, contraseña y caducidad.",
				Breadcrumb:  "Portapapeles Online",
				H1:          "Portapapeles online privado para texto, código y Markdown.",
				Summary:     "Pega notas, comandos, logs o documentos Markdown en un dispositivo y cópialos en otro en segundos mediante código QR o código de 6 dígitos.",
				Highlights: []string{
					"Resaltado automático de sintaxis con números de línea y vista previa segura de Markdown.",
					"Privado por defecto: sin listado público y bloqueado frente a indexación en buscadores.",
					"Caducidad configurable, protección con contraseña y modo de autodestrucción tras lectura.",
				},
				FAQs: []seoFAQ{
					{Question: "¿Mis textos pegados son públicos?", Answer: "No. PasteBox no tiene muro público y bloquea los enlaces compartidos frente a buscadores; solo quien tenga tu enlace o código puede abrirlo."},
					{Question: "¿Admite resaltado de código y Markdown?", Answer: "Sí, detecta automáticamente bloques de código y Markdown con vista previa formateada, texto sin formato y descarga en .txt."},
					{Question: "¿Cómo pasar un texto largo del ordenador al móvil?", Answer: "Pega el texto, pulsa enviar y escanea el código QR resultante con la cámara del móvil para copiarlo con un toque."},
				},
			},
		},
	},
	{
		BasePath:   "/image-share",
		Priority:   "0.8",
		ChangeFreq: "weekly",
		IsToolPage: true,
		Copy: map[string]seoPageLocalizedCopy{
			"en": {
				Title:       "Paste Image & Screenshot Online — Instant Share Link & QR Code | PasteBox",
				Description: "Press Ctrl+V / Cmd+V to paste clipboard screenshots or drop images directly in your browser and get an expiring share link, QR code, and 6-digit pickup code.",
				Breadcrumb:  "Paste & Share Images",
				H1:          "Paste a screenshot, share an instant image link.",
				Summary:     "No need to save screenshots to Desktop first. Press Ctrl+V / Cmd+V anywhere on the page or drop uncompressed images to share full-resolution visuals across devices.",
				Highlights: []string{
					"Global Ctrl+V / Cmd+V clipboard paste: capture a screenshot and paste directly into the queue.",
					"Original file fidelity preserved without chat-app recompression, plus lightbox preview.",
					"Automatic expiry, optional password lock, and burn-after-reading for private UI mocks or receipts.",
				},
				FAQs: []seoFAQ{
					{Question: "Can I paste a screenshot directly from my clipboard without saving a file?", Answer: "Yes. Take a screenshot to your system clipboard and press Ctrl+V (Windows/Linux) or Cmd+V (macOS) right on this page to stage and send it immediately."},
					{Question: "Does PasteBox compress or strip quality from shared images?", Answer: "No. PasteBox stores and delivers the exact original image bytes you uploaded, avoiding the heavy compression common in messaging apps."},
					{Question: "Can I share sensitive screenshots that self-destruct after viewing?", Answer: "Yes. Toggle Burn After Reading or add a password before sending so sensitive screenshots vanish after the recipient claims them."},
				},
			},
			"zh-CN": {
				Title:       "在线粘贴图片与截图分享 — Ctrl+V 秒变外链、二维码与取件码 | PasteBox",
				Description: "截图后无需先存本地文件，打开网页直接按 Ctrl+V / Cmd+V 粘贴图片即可生成原图分享链接、二维码与 6 位取件码，不压缩画质，支持到期自动销毁。",
				Breadcrumb:  "粘贴截图分享",
				H1:          "截图直接 Ctrl+V 粘贴，原图跨设备秒传。",
				Summary:     "省去“截图 → 另存为桌面 → 打开软件找文件”的繁琐步骤：在页面直接按下 Ctrl+V / Cmd+V 或拖入图片，保留 100% 原始画质生成分享链接与取件码。",
				Highlights: []string{
					"全局剪贴板直粘：系统截图后按 Ctrl+V / Cmd+V 立即入队发送，无需落地临时文件。",
					"原图无损直传：拒绝聊天软件强制缩图压画质，支持在线缩略预览、灯箱放大与原文件下载。",
					"隐私截图更安心：支持提取密码、有效期与阅后即焚，发设计稿、报错图或票据后自动清理。",
				},
				FAQs: []seoFAQ{
					{Question: "截图后不用保存成文件就能直接上传吗？", Answer: "是的。使用系统快捷键截屏到剪贴板后，在本页直接按 Ctrl+V（Mac 按 Cmd+V）即可自动识别并入队上传。"},
					{Question: "通过 PasteBox 传图片会被压缩画质吗？", Answer: "不会。PasteBox 按原始字节存储与传输图片，接收方下载到的就是 100% 原分辨率无损文件。"},
					{Question: "多张图片可以一起发吗？", Answer: "可以。连续粘贴或拖入多张图片会归入同一批次，接收页既能逐张预览下载，也能一键打包下载 ZIP。"},
				},
			},
			"zh-TW": {
				Title:       "線上貼上圖片與截圖分享 — Ctrl+V 產生原圖連結與取件碼 | PasteBox",
				Description: "截圖後免先存檔，打開網頁直接按 Ctrl+V / Cmd+V 貼上圖片，即可產生不壓縮原圖分享連結、QR Code 與 6 位數取件碼，支援到期自動銷毀。",
				Breadcrumb:  "貼上截圖分享",
				H1:          "截圖直接貼上，原圖畫質跨裝置秒傳。",
				Summary:     "不必先把截圖存到桌面再找檔案：在頁面直接按 Ctrl+V / Cmd+V 或拖入圖片，完整保留原圖解析度並產生分享連結與 6 位數取件碼。",
				Highlights: []string{
					"剪貼簿截圖直貼：支援全域 Ctrl+V / Cmd+V 直接將剪貼簿圖片加入上傳佇列。",
					"原圖無損畫質：不經過通訊軟體壓縮，支援線上燈箱放大檢視與原始圖檔下載。",
					"隱私可控：可設定提取密碼、到期自動清理與閱後即焚，傳送設計稿或單據不外流。",
				},
				FAQs: []seoFAQ{
					{Question: "截圖後可以直接貼上不用先存檔嗎？", Answer: "可以。將畫面截圖至系統剪貼簿後，直接在本頁按 Ctrl+V（macOS 按 Cmd+V）即可自動帶入並傳送。"},
					{Question: "傳送照片或設計圖會被壓縮嗎？", Answer: "不會，PasteBox 原檔直傳，接收方下載到的檔案與您上傳的原始位元組完全一致。"},
					{Question: "可以一次傳送多張圖片嗎？", Answer: "可以，多張圖片可合併在同一筆傳輸中，並支援一鍵打包成 ZIP 下載。"},
				},
			},
			"es": {
				Title:       "Pegar Imagen y Captura Online — Enlace Rápido y Código QR | PasteBox",
				Description: "Pulsa Ctrl+V / Cmd+V para pegar capturas de pantalla desde el portapapeles y compartir imágenes en calidad original con enlace, QR y código de 6 dígitos.",
				Breadcrumb:  "Compartir Imágenes",
				H1:          "Pega una captura con Ctrl+V y compártela en calidad original.",
				Summary:     "Sin guardar archivos temporales en el escritorio: pega directamente desde el portapapeles o arrastra fotos para enviarlas sin compresión entre dispositivos.",
				Highlights: []string{
					"Pegado directo con Ctrl+V / Cmd+V desde el portapapeles del sistema.",
					"Calidad original 100% intacta sin la compresión de las apps de mensajería, con vista ampliada.",
					"Caducidad automática, contraseña opcional y autodestrucción para capturas privadas.",
				},
				FAQs: []seoFAQ{
					{Question: "¿Puedo pegar una captura de pantalla sin guardarla antes?", Answer: "Sí. Haz la captura y pulsa Ctrl+V (o Cmd+V en Mac) directamente en esta página para subirla al instante."},
					{Question: "¿PasteBox reduce la calidad de las fotos?", Answer: "No. Las imágenes se transfieren byte a byte con su resolución y formato originales."},
					{Question: "¿Puedo enviar varias imágenes juntas?", Answer: "Sí, puedes agrupar varias imágenes en un solo enlace con opción de descarga en ZIP."},
				},
			},
		},
	},
	{
		BasePath:   "/burn-after-reading",
		Priority:   "0.9",
		ChangeFreq: "weekly",
		IsToolPage: true,
		Copy: map[string]seoPageLocalizedCopy{
			"en": {
				Title:       "Burn After Reading File & Text Share — Self-Destructing Links | PasteBox",
				Description: "Send self-destructing files, passwords, env configs, and private notes online. Set 1 or N recipient claim quotas, password protection, and automatic physical wipe.",
				Breadcrumb:  "Burn After Reading",
				H1:          "Self-destructing links that vanish after pickup.",
				Summary:     "Share credentials, `.env` configs, contracts, or one-time files without leaving forgotten copies in email threads or chat history. Burn-after-reading is pre-enabled below.",
				Highlights: []string{
					"Atomic recipient claim quotas (1 or N claims): previewing metadata does not accidentally burn the link before download.",
					"30-minute download retry window per claim session so flaky mobile networks never lose a one-time file.",
					"Immediate access lockdown once claimed, followed by background physical deletion from object storage.",
				},
				FAQs: []seoFAQ{
					{Question: "Does a chat app link preview accidentally trigger Burn After Reading?", Answer: "No. PasteBox separates page preview from an explicit recipient claim action—unfurling bots or opening the gate never consumes a claim slot prematurely."},
					{Question: "What if the recipient's download drops halfway on a burn-after-reading file?", Answer: "Each claimed slot grants a bounded recipient claim session (up to 30 minutes within expiry) allowing multi-file downloads and retries until they click Complete or the session ends."},
					{Question: "Can I allow exactly 3 teammates to receive a burn-after-reading transfer?", Answer: "Yes. Set the recipient claim quota to N (for example 3). Each teammate claims one slot, and once all slots complete their sessions, the source content and attachments are destroyed."},
				},
			},
			"zh-CN": {
				Title:       "阅后即焚传文件与文本 — 一次性自毁加密分享链接 | PasteBox",
				Description: "在线生成阅后即焚一次性分享链接与 6 位取件码。支持设置 1 或 N 个领取名额与提取密码，聊天软件预览不误焚，领取完毕后立即封锁并彻底销毁源文件。",
				Breadcrumb:  "阅后即焚分享",
				H1:          "阅后即焚：领完即毁的一次性加密分享。",
				Summary:     "发送临时密钥、配置文件、私密文档或一次性安装包时，不再担心聊天记录里留下永久有效的外链。下方工作台已默认开启阅后即焚模式。",
				Highlights: []string{
					"防聊天预览误焚：仅打开页面或社交软件抓取卡片不消耗名额，接收方主动点击查看/领取才计入名额。",
					"人性化领取会话：文件领取后享有最高 30 分钟会话窗口支持多文件下载与断网重试，点击完成领取即刻销毁。",
					"支持 1 人独享或 N 人定额领取 + 提取密码双重加固，销毁后后台自动物理清理存储对象。",
				},
				FAQs: []seoFAQ{
					{Question: "把阅后即焚链接发到微信/Telegram 会因为链接预览被提前销毁吗？", Answer: "不会。PasteBox 采用显式领取机制，爬虫或打开页面外壳不会消耗名额，必须由接收人主动点击“查看内容”或“领取文件”才会占用名额。"},
					{Question: "阅后即焚传大文件时如果下载中断怎么办？", Answer: "不用担心。同一领取会话在有效期内最长保留 30 分钟，期间可多次重试下载或打包 ZIP；接收方点击“完成领取”或会话结束后才会彻底销毁。"},
					{Question: "可以设置让 3 位同事各领一次后自动销毁吗？", Answer: "可以。将可领取次数设为 3，三位同事各自领取并完成下载后，源内容与附件就会自动进入销毁清理流程。"},
				},
			},
			"zh-TW": {
				Title:       "閱後即焚傳檔案與文字 — 一次性自毀加密分享連結 | PasteBox",
				Description: "線上建立閱後即焚一次性檔案與文字分享連結。支援 1 或 N 個領取名額與提取密碼，通訊軟體連結預覽不誤觸銷毀，領取完畢自動封鎖並清理實體檔案。",
				Breadcrumb:  "閱後即焚分享",
				H1:          "閱後即焚：領取完畢即刻自毀的安全分享。",
				Summary:     "傳送臨時密碼、環境設定檔或私密文件時，避免在對話紀錄留下永久有效連結。下方工作台已預設開啟閱後即焚保護。",
				Highlights: []string{
					"防預覽誤觸：通訊軟體預覽或僅開啟頁面不扣名額，需由接收者主動點擊檢視或領取才計次。",
					"支援斷線重試：領取檔案後提供最長 30 分鐘下載會話視窗，點擊完成領取後立即封鎖存取。",
					"支援 1 或 N 名額定量領取與提取密碼雙重防護，銷毀後背景自動清除物件儲存實體檔案。",
				},
				FAQs: []seoFAQ{
					{Question: "把閱後即焚連結貼到通訊軟體會被預覽機器人誤觸銷毀嗎？", Answer: "不會。僅載入網頁或預覽卡片不會消耗名額，必須點擊主動領取動作才會佔用名額。"},
					{Question: "下載閱後即焚檔案時網路中斷怎麼辦？", Answer: "同一筆領取會話在 30 分鐘內（且未超過原到期時間）皆可重試下載；點擊完成領取或會話結束後才會正式銷毀。"},
					{Question: "可以指定讓多位成員各領一次後自動銷毀嗎？", Answer: "可以，可自由設定 N 個領取名額，待所有名額皆領取並結束會話後即自動銷毀源內容。"},
				},
			},
			"es": {
				Title:       "Autodestrucción de Archivos y Texto — Enlaces de Un Solo Uso | PasteBox",
				Description: "Comparte archivos, claves y notas confidenciales con autodestrucción tras la lectura (Burn After Reading), límite de entregas, contraseña y borrado físico automático.",
				Breadcrumb:  "Autodestrucción",
				H1:          "Enlaces autodestructivos que desaparecen tras la recogida.",
				Summary:     "Comparte credenciales, configuraciones `.env` o documentos privados sin dejar enlaces permanentes en chats o correos. El modo autodestrucción ya está activado abajo.",
				Highlights: []string{
					"Sin borrado accidental por vistas previas de mensajería: requiere acción explícita del destinatario.",
					"Sesión de descarga de hasta 30 minutos para permitir reintentos si falla la conexión móvil.",
					"Admite 1 o N plazas de recogida + contraseña opcional, con limpieza física posterior en el almacenamiento.",
				},
				FAQs: []seoFAQ{
					{Question: "¿La vista previa de WhatsApp, Slack o Telegram destruye el enlace antes de abrirlo?", Answer: "No. Abrir la portada o generar vistas previas no consume cupo; solo se descuenta cuando el receptor pulsa explícitamente para reclamar el contenido."},
					{Question: "¿Qué ocurre si se corta Internet a mitad de descarga?", Answer: "Tu sesión de recogida permanece abierta hasta 30 minutos para reintentar la descarga hasta que pulses finalizar."},
					{Question: "¿Puedo permitir que exactamente 3 personas descarguen el archivo antes de destruirse?", Answer: "Sí, configura el cupo de recogidas en 3 y el contenido se destruirá cuando concluyan las 3 entregas."},
				},
			},
		},
	},
	{
		BasePath:   "/cli",
		Priority:   "0.8",
		ChangeFreq: "weekly",
		IsToolPage: true,
		Copy: map[string]seoPageLocalizedCopy{
			"en": {
				Title:       "CLI File Upload & Terminal Pastebin — `pastebox send` & API | PasteBox",
				Description: "Upload build artifacts, server logs, and command output straight from your terminal with `pastebox send` and scoped `pbx_` API tokens. Returns share URL & 6-digit pickup code.",
				Breadcrumb:  "CLI & Developer API",
				H1:          "Send files and stdin pipes straight from your terminal.",
				Summary:     "Pipe command output or stream multi-file artifacts from Linux/macOS/CI servers with `pastebox send` and least-privilege `pbx_` personal API tokens.",
				Highlights: []string{
					"One binary CLI (`pastebox send`): upload local files or pipe `stdin` logs directly from SSH sessions.",
					"Scoped `pbx_` API tokens (`send`, `read`, `full`) stored as SHA-256 hashes with instant revocation.",
					"Supports `--burn`, `--claims`, `--password`, and `--expires`, printing both the share URL and 6-digit pickup code.",
				},
				FAQs: []seoFAQ{
					{Question: "How do I upload a file or pipe stdout from the command line?", Answer: "Create a `send`-scoped personal API token in Workspace > Settings, export `PASTEBOX_API_URL=https://www.pastebox.org` and `PASTEBOX_API_TOKEN=pbx_...`, then run `pastebox send ./build.tar.gz` or `kubectl logs pod | pastebox send --burn`."},
					{Question: "What scopes do PasteBox API tokens support?", Answer: "Personal API tokens (`pbx_...`) support three least-privilege scopes: `send` (upload/publish only, ideal for CI and headless servers), `read` (read-only access), and `full` (content management without billing or account deletion)."},
					{Question: "Does `pastebox send` return a 6-digit pickup code too?", Answer: "Yes. Every CLI transfer uses the same `/api/v1/transfers` streaming pipeline and prints both the share URL and the 6-digit pickup code to stdout."},
				},
			},
			"zh-CN": {
				Title:       "命令行传文件与终端日志分享 — `pastebox send` CLI 与 API | PasteBox",
				Description: "在 Linux/macOS 终端或 SSH 服务器直接通过 `pastebox send` 上传构建产物或管道输出日志，配合最小权限 `pbx_` API Token 秒获分享链接与 6 位取件码。",
				Breadcrumb:  "CLI 与开发者 API",
				H1:          "在终端一行命令传文件、推管道日志。",
				Summary:     "无需在远端服务器配置 SCP/SFTP 或中转跳板机：使用 `pastebox send` 子命令与仅限发送权限的 `pbx_` 个人 API Token，把日志或压缩包直接推成链接与 6 位取件码。",
				Highlights: []string{
					"原生支持文件流式上传与 `stdin` 标准输入管道（如 `docker logs app | pastebox send --burn`）。",
					"`pbx_` 个人 API Token 支持 `send` / `read` / `full` 三级最小权限作用域，服务端仅存 SHA-256 摘要且随时可吊销。",
					"完整支持 `--password`、`--burn`、`--claims`、`--expires` 参数，终端直接输出分享链接与 6 位取件码。",
				},
				FAQs: []seoFAQ{
					{Question: "怎么在远程 Linux 服务器上用命令行把文件传回本地电脑？", Answer: "在工作区“设置”创建 `send` 作用域的 `pbx_` Token，在服务器配置 `PASTEBOX_API_URL=https://www.pastebox.org` 与 `PASTEBOX_API_TOKEN`，执行 `pastebox send ./dump.sql.gz` 即可输出 6 位取件码，回本地网页输入取件码即可下载。"},
					{Question: "在服务器配置 API Token 安全吗？会泄露账号里的旧文件吗？", Answer: "非常安全。选择 `send` 最小权限作用域的 Token 仅允许发起新传输，无法读取您账号已有的历史文件，也无法修改账单或账号设置，且随时可在网页一键吊销。"},
					{Question: "可以直接把终端报错日志通过管道发送并设为阅后即焚吗？", Answer: "可以，例如执行 `journalctl -u nginx -n 200 | pastebox send --title nginx-log --burn`，无需生成临时文件即可一键生成阅后即焚分享。"},
				},
			},
			"zh-TW": {
				Title:       "命令列傳檔案與終端機 Log 分享 — `pastebox send` CLI 與 API | PasteBox",
				Description: "在 Linux/macOS 終端機或遠端 SSH 主機透過 `pastebox send` 直接上傳檔案或管線輸出 Log，搭配最小權限 `pbx_` API Token 立即取得分享連結與 6 位數取件碼。",
				Breadcrumb:  "CLI 與開發者 API",
				H1:          "在終端機一行指令傳送檔案與管線 Log。",
				Summary:     "遠端伺服器免開 SFTP 或搬運跳板機：使用 `pastebox send` 與 `send` 最小權限 `pbx_` API Token，直接將建置產物或標準輸入轉為分享連結與 6 位數取件碼。",
				Highlights: []string{
					"支援本地檔案流式上傳與 `stdin` 標準輸入管線（例如 `kubectl logs pod | pastebox send --burn`）。",
					"`pbx_` API Token 提供 `send` / `read` / `full` 三種權限範圍，資料庫僅存 SHA-256 雜湊並可隨時撤銷。",
					"支援 `--password`、`--burn`、`--claims`、`--expires` 旗標，終端機直接印出連結與 6 位數取件碼。",
				},
				FAQs: []seoFAQ{
					{Question: "如何從遠端 Linux 主機快速把檔案傳回自己的電腦？", Answer: "於工作區「設定」建立 `send` 權限的 API Token，在主機執行 `pastebox send ./backup.tar.gz`，再於本地瀏覽器輸入印出的 6 位數取件碼即可下載。"},
					{Question: "`send` 權限的 Token 放在伺服器上會洩露帳號歷史內容嗎？", Answer: "不會。`send` 作用域僅允許發送新內容，無法讀取歷史紀錄、修改帳號或操作帳單，且可隨時一鍵撤銷。"},
					{Question: "可以直接透過管線（Pipe）傳送指令輸出嗎？", Answer: "可以，直接將指令 `| pastebox send --burn` 即可把標準輸出建立為閱後即焚文字分享。"},
				},
			},
			"es": {
				Title:       "Subir Archivos desde Terminal CLI y API — `pastebox send` | PasteBox",
				Description: "Envía archivos, compilaciones y salidas de consola (`stdin`) directamente desde Linux, macOS o SSH con `pastebox send` y tokens API `pbx_` con permisos acotados.",
				Breadcrumb:  "CLI y API",
				H1:          "Envía archivos y tuberías `stdin` directo desde tu terminal.",
				Summary:     "Transfiere artefactos de servidores SSH o pipelines CI sin configurar SCP: usa `pastebox send` con tokens `pbx_` de mínimo privilegio y obtén enlace + código de 6 dígitos.",
				Highlights: []string{
					"Subida continua de archivos locales o tuberías `stdin` (`docker logs app | pastebox send --burn`).",
					"Tokens `pbx_` con ámbitos `send`, `read` o `full`, almacenados con hash SHA-256 y revocables al instante.",
					"Soporta `--password`, `--burn`, `--claims` y `--expires` imprimiendo URL y código de 6 dígitos.",
				},
				FAQs: []seoFAQ{
					{Question: "¿Cómo envío un archivo desde un servidor SSH a mi ordenador?", Answer: "Crea un token `pbx_` con alcance `send` en Ajustes, ejecuta `pastebox send ./archivo.tar.gz` en el servidor e introduce el código de 6 dígitos en tu navegador."},
					{Question: "¿Es seguro usar un token en servidores compartidos o CI?", Answer: "Sí. Un token con ámbito `send` solo puede publicar nuevos envíos; no puede leer tu historial ni tocar ajustes de cuenta o facturación."},
					{Question: "¿Puedo enviar la salida de un comando directamente?", Answer: "Sí, encadena cualquier comando con `| pastebox send --burn` sin crear archivos temporales."},
				},
			},
		},
	},
	{
		BasePath:   "/legal",
		Priority:   "0.6",
		ChangeFreq: "monthly",
		Copy: map[string]seoPageLocalizedCopy{
			"en":    {Title: "Legal & Compliance Hub — PasteBox", Description: "Overview of PasteBox Terms of Service, Privacy Policy, Refund Policy, Abuse/DMCA procedures, Data Retention, and Subprocessors.", Breadcrumb: "Legal Hub", H1: "PasteBox Legal And Support Hub", Summary: "Transparent legal, privacy, data-retention, billing refund, and abuse reporting policies for PasteBox."},
			"zh-CN": {Title: "法律与合规中心 — PasteBox", Description: "查看 PasteBox 服务条款、隐私政策、退款规则、违规与侵权举报机制、数据保留周期及子处理方说明。", Breadcrumb: "法律与合规", H1: "PasteBox 法律与支持中心", Summary: "汇总 PasteBox 服务条款、隐私保护、数据保留期限、订阅退款与违规举报处理规则。"},
			"zh-TW": {Title: "法律與合規中心 — PasteBox", Description: "檢視 PasteBox 服務條款、隱私權政策、退款規則、檢舉與 DMCA 處理流程、資料保留期限及子處理者清單。", Breadcrumb: "法律與合規", H1: "PasteBox 法律與支援中心", Summary: "彙整 PasteBox 服務條款、隱私保護、資料保留週期、方案退款與違規檢舉規範。"},
			"es":    {Title: "Centro Legal y de Cumplimiento — PasteBox", Description: "Consulta los Términos de Servicio, Política de Privacidad, Reembolsos, Abuso/DMCA, Retención de Datos y Subencargados de PasteBox.", Breadcrumb: "Centro Legal", H1: "Centro Legal y de Soporte de PasteBox", Summary: "Documentación pública sobre términos de uso, privacidad, retención de datos, reembolsos y reporte de abusos."},
		},
	},
	{
		BasePath:   "/legal/terms",
		Priority:   "0.5",
		ChangeFreq: "monthly",
		Copy: map[string]seoPageLocalizedCopy{
			"en":    {Title: "Terms of Service — PasteBox", Description: "PasteBox Terms of Service covering acceptable use, temporary transfer expiration, membership quotas, and content boundaries.", Breadcrumb: "Terms of Service", H1: "Terms Of Service", Summary: "Rules governing PasteBox cloud clipboard and file transfer usage, quotas, expirations, and prohibited content."},
			"zh-CN": {Title: "服务条款 — PasteBox", Description: "PasteBox 服务条款：说明账号责任、临时传输到期清理规则、套餐配额边界与禁止上传的违法侵权内容。", Breadcrumb: "服务条款", H1: "服务条款", Summary: "规范 PasteBox 文件快传与云剪贴板的使用边界、配额时效及内容合规要求。"},
			"zh-TW": {Title: "服務條款 — PasteBox", Description: "PasteBox 服務條款：說明帳號責任、臨時傳輸到期清理規則、方案配額與禁止上傳之違法侵權內容。", Breadcrumb: "服務條款", H1: "服務條款", Summary: "規範 PasteBox 檔案快傳與雲端剪貼簿的使用邊界、配額效期與內容合規要求。"},
			"es":    {Title: "Términos de Servicio — PasteBox", Description: "Condiciones de uso de PasteBox sobre transferencias temporales, cuotas de planes, caducidad y contenido prohibido.", Breadcrumb: "Términos de Servicio", H1: "Términos de Servicio", Summary: "Condiciones que regulan el uso de PasteBox, límites de almacenamiento, caducidad y normas de contenido."},
		},
	},
	{
		BasePath:   "/legal/privacy",
		Priority:   "0.6",
		ChangeFreq: "monthly",
		Copy: map[string]seoPageLocalizedCopy{
			"en":    {Title: "Privacy Policy — PasteBox", Description: "How PasteBox handles uploaded files, paste text, session cookies, security logs, object storage expiration, and user data rights.", Breadcrumb: "Privacy Policy", H1: "Privacy Policy", Summary: "Minimal data collection, explicit content expiration, zero ad-tracking cookies, and self-service export/deletion."},
			"zh-CN": {Title: "隐私政策 — PasteBox", Description: "了解 PasteBox 如何处理上传文件、剪贴板文本、会话 Cookie、安全审计日志、到期物理清理及用户数据导出与注销权利。", Breadcrumb: "隐私政策", H1: "隐私政策", Summary: "遵循最小化数据收集原则，无广告追踪 Cookie，所有内容到期自动清理并支持自助导出与注销。"},
			"zh-TW": {Title: "隱私權政策 — PasteBox", Description: "了解 PasteBox 如何處理上傳檔案、剪貼簿文字、工作階段 Cookie、安全稽核紀錄、到期清理及資料匯出與刪除權利。", Breadcrumb: "隱私權政策", H1: "隱私權政策", Summary: "遵循資料最小化原則，無廣告追蹤 Cookie，內容到期自動清理並支援自助匯出與刪除帳號。"},
			"es":    {Title: "Política de Privacidad — PasteBox", Description: "Cómo gestiona PasteBox tus archivos, textos, cookies de sesión, registros de seguridad, borrado por caducidad y derechos de datos.", Breadcrumb: "Política de Privacidad", H1: "Política de Privacidad", Summary: "Recopilación mínima de datos, sin cookies publicitarias, caducidad explícita y exportación o borrado autoservicio."},
		},
	},
	{
		BasePath:   "/legal/refund",
		Priority:   "0.5",
		ChangeFreq: "monthly",
		Copy: map[string]seoPageLocalizedCopy{
			"en":    {Title: "Refund & Cancellation Policy — PasteBox", Description: "Billing refund and subscription cancellation rules for PasteBox Stripe subscriptions and fixed-duration USDT membership orders.", Breadcrumb: "Refund Policy", H1: "Refund Policy", Summary: "Clear rules and support intake process for Stripe subscription cancellations and Epusdt fixed-duration order reviews."},
			"zh-CN": {Title: "退款与取消政策 — PasteBox", Description: "PasteBox 会员套餐退款与取消说明，涵盖 Stripe 订阅退款申请与 Epusdt 固定期限订单处理规则。", Breadcrumb: "退款政策", H1: "退款政策", Summary: "说明 Stripe 订阅取消/退款与 USDT 固定时长订单的审核条件与工单提交流程。"},
			"zh-TW": {Title: "退款與取消政策 — PasteBox", Description: "PasteBox 會員方案退款與取消說明，涵蓋 Stripe 訂閱退款申請與 Epusdt 固定效期訂單處理規則。", Breadcrumb: "退款政策", H1: "退款政策", Summary: "說明 Stripe 訂閱取消/退款與 USDT 固定效期訂單的審核條件與申請方式。"},
			"es":    {Title: "Política de Reembolsos y Cancelación — PasteBox", Description: "Condiciones de cancelación y reembolso para suscripciones Stripe y pedidos de duración fija en USDT de PasteBox.", Breadcrumb: "Política de Reembolsos", H1: "Política de Reembolsos", Summary: "Proceso claro para cancelaciones de Stripe y revisión de pedidos de membresía en USDT."},
		},
	},
	{
		BasePath:   "/legal/abuse",
		Priority:   "0.5",
		ChangeFreq: "monthly",
		Copy: map[string]seoPageLocalizedCopy{
			"en":    {Title: "Abuse & DMCA Takedown Policy — PasteBox", Description: "How to report malicious files, phishing links, or copyright infringement (DMCA) on PasteBox for rapid review and takedown.", Breadcrumb: "Abuse & DMCA", H1: "Abuse And DMCA Policy", Summary: "Direct abuse reporting channels, automated malware blocking, and rapid takedown workflow for infringing or harmful shares."},
			"zh-CN": {Title: "违规举报与侵权处理政策 (DMCA) — PasteBox", Description: "如何举报 PasteBox 上的恶意文件、违规外链或版权侵权内容（DMCA），以及平台冻结与下架响应流程。", Breadcrumb: "违规与侵权举报", H1: "违规与版权侵权处理政策", Summary: "提供应用内与邮件举报通道，结合自动病毒扫描拦截与人工快速下架机制。"},
			"zh-TW": {Title: "濫用檢舉與著作權侵權政策 (DMCA) — PasteBox", Description: "如何檢舉 PasteBox 上的惡意檔案、違規分享連結或著作權侵權內容（DMCA），以及平台下架處理流程。", Breadcrumb: "濫用與 DMCA", H1: "濫用與著作權侵權政策", Summary: "提供線上檢舉與聯絡信箱，結合自動惡意檔案攔截與快速封鎖下架機制。"},
			"es":    {Title: "Política de Abuso y Retirada DMCA — PasteBox", Description: "Cómo reportar archivos maliciosos, enlaces abusivos o infracciones de derechos de autor (DMCA) en PasteBox.", Breadcrumb: "Abuso y DMCA", H1: "Política de Abuso y DMCA", Summary: "Canales directos de denuncia, bloqueo automático de malware y retirada rápida de enlaces infractores."},
		},
	},
	{
		BasePath:   "/legal/cookies",
		Priority:   "0.4",
		ChangeFreq: "monthly",
		Copy: map[string]seoPageLocalizedCopy{
			"en":    {Title: "Cookie & Local Storage Notice — PasteBox", Description: "Exact list of strictly necessary session, CSRF, share-access cookies, and UI preference localStorage keys used by PasteBox.", Breadcrumb: "Cookie Notice", H1: "Cookie Notice", Summary: "PasteBox uses strictly functional cookies for authentication, CSRF security, and share authorization—no ad-network tracking cookies."},
			"zh-CN": {Title: "Cookie 与本地存储说明 — PasteBox", Description: "公开列出 PasteBox 使用的必要登录会话、CSRF 防护、分享访问授权 Cookie 以及语言/主题偏好本地存储项。", Breadcrumb: "Cookie 说明", H1: "Cookie 与本地存储说明", Summary: "仅使用保障登录安全、CSRF 防护与分享鉴权的必要功能性 Cookie，不使用跨站广告追踪 Cookie。"},
			"zh-TW": {Title: "Cookie 與本機儲存說明 — PasteBox", Description: "列出 PasteBox 用於登入工作階段、CSRF 安全防護、分享授權的必要 Cookie 以及語言/主題偏好設定。", Breadcrumb: "Cookie 說明", H1: "Cookie 與本機儲存說明", Summary: "僅使用維持登入安全與分享授權的功能性 Cookie，絕無跨站廣告追蹤 Cookie。"},
			"es":    {Title: "Aviso de Cookies y Almacenamiento Local — PasteBox", Description: "Detalle de las cookies estrictamente necesarias de sesión, CSRF y acceso a enlaces utilizadas en PasteBox.", Breadcrumb: "Cookies", H1: "Aviso de Cookies", Summary: "Usamos únicamente cookies funcionales para sesión, protección CSRF y acceso seguro a transferencias."},
		},
	},
	{
		BasePath:   "/legal/account-deletion",
		Priority:   "0.4",
		ChangeFreq: "monthly",
		Copy: map[string]seoPageLocalizedCopy{
			"en":    {Title: "Account Deletion Instructions — PasteBox", Description: "Step-by-step instructions to schedule or immediately execute PasteBox account deletion and wipe active pastes, shares, and files.", Breadcrumb: "Account Deletion", H1: "Account Deletion Instructions", Summary: "Self-service scheduled or immediate account deletion directly from Workspace > Settings."},
			"zh-CN": {Title: "账号注销与数据删除指南 — PasteBox", Description: "如何在 PasteBox 工作区设置中自助发起账号注销、随时撤销冷静期请求或立即执行账号与关联内容彻底删除。", Breadcrumb: "账号注销指南", H1: "账号注销说明", Summary: "支持在工作区设置中自助申请冷静期注销或立即彻底删除账号及有效传输内容。"},
			"zh-TW": {Title: "帳號刪除與資料清除指南 — PasteBox", Description: "如何在 PasteBox 工作區設定中自助申請刪除帳號、取消冷靜期排程或立即清除帳號與所有有效內容。", Breadcrumb: "帳號刪除指南", H1: "帳號刪除說明", Summary: "支援於工作區設定自助排程刪除或立即永久清除帳號與有效分享內容。"},
			"es":    {Title: "Instrucciones de Eliminación de Cuenta — PasteBox", Description: "Guía paso a paso para programar o ejecutar al instante el borrado completo de tu cuenta y archivos en PasteBox.", Breadcrumb: "Eliminar Cuenta", H1: "Instrucciones para Eliminar la Cuenta", Summary: "Borrado de cuenta programado o inmediato disponible directamente desde Ajustes."},
		},
	},
	{
		BasePath:   "/legal/data-export",
		Priority:   "0.4",
		ChangeFreq: "monthly",
		Copy: map[string]seoPageLocalizedCopy{
			"en":    {Title: "Data Export Instructions — PasteBox", Description: "How to download a machine-readable JSON archive of your PasteBox profile, active pastes, shares, billing orders, and audit trail.", Breadcrumb: "Data Export", H1: "Data Export Instructions", Summary: "One-click self-service JSON data export from Workspace > Settings."},
			"zh-CN": {Title: "个人数据导出指南 — PasteBox", Description: "如何在 PasteBox 工作区一键导出包含账号资料、有效内容元数据、分享记录、订单与安全审计日志的 JSON 数据包。", Breadcrumb: "数据导出指南", H1: "个人数据导出说明", Summary: "在工作区设置中一键下载完整机器可读的个人账号 JSON 数据归档。"},
			"zh-TW": {Title: "個人資料匯出指南 — PasteBox", Description: "如何在 PasteBox 工作區一鍵匯出包含帳號資料、有效內容、分享紀錄、訂單與稽核紀錄的 JSON 檔案。", Breadcrumb: "資料匯出指南", H1: "個人資料匯出說明", Summary: "於工作區設定一鍵下載機器可讀的個人帳號 JSON 資料封存檔。"},
			"es":    {Title: "Instrucciones de Exportación de Datos — PasteBox", Description: "Cómo descargar en JSON tu perfil, contenido activo, enlaces compartidos, pedidos y registros de auditoría en PasteBox.", Breadcrumb: "Exportar Datos", H1: "Instrucciones de Exportación de Datos", Summary: "Exportación inmediata en formato JSON desde la sección de Ajustes."},
		},
	},
	{
		BasePath:   "/legal/data-retention",
		Priority:   "0.5",
		ChangeFreq: "monthly",
		Copy: map[string]seoPageLocalizedCopy{
			"en":    {Title: "Data Retention Matrix — PasteBox", Description: "Retention schedules for guest transfers, account pastes, S3 object storage cleanup, session tokens, billing records, and audit logs.", Breadcrumb: "Data Retention", H1: "Data Retention Matrix", Summary: "Clear lifecycle timelines showing when expired transfers, object bytes, tokens, and operational logs are purged."},
			"zh-CN": {Title: "数据保留期限矩阵 — PasteBox", Description: "透明公开游客快传、账号内容、S3 对象存储物理清理、登录会话、账单记录与安全审计日志的保留周期。", Breadcrumb: "数据保留期限", H1: "数据保留期限矩阵", Summary: "清晰列出各类传输内容、附件字节、会话凭证与审计记录的自动清理时间表。"},
			"zh-TW": {Title: "資料保留期限矩陣 — PasteBox", Description: "公開說明訪客傳輸、帳號內容、S3 物件儲存清理、登入工作階段、帳單紀錄與稽核紀錄的保留週期。", Breadcrumb: "資料保留期限", H1: "資料保留期限矩陣", Summary: "清楚列出各類傳輸內容、附件檔案、憑證與系統紀錄的自動清理時程。"},
			"es":    {Title: "Matriz de Retención de Datos — PasteBox", Description: "Plazos de conservación y borrado para envíos de invitados, archivos en S3, sesiones, pedidos y registros de auditoría.", Breadcrumb: "Retención de Datos", H1: "Matriz de Retención de Datos", Summary: "Calendario detallado de caducidad y limpieza física para cada categoría de datos."},
		},
	},
	{
		BasePath:   "/legal/subprocessors",
		Priority:   "0.4",
		ChangeFreq: "monthly",
		Copy: map[string]seoPageLocalizedCopy{
			"en":    {Title: "Subprocessors & Infrastructure — PasteBox", Description: "Third-party infrastructure, S3-compatible object storage, payment processors, Turnstile verification, and SMTP providers used by PasteBox.", Breadcrumb: "Subprocessors", H1: "Subprocessors", Summary: "Infrastructure and third-party service categories involved in operating PasteBox."},
			"zh-CN": {Title: "子处理方与基础设施清单 — PasteBox", Description: "列出支撑 PasteBox 运行的对象存储、支付网关（Stripe/USDT）、人机验证（Cloudflare Turnstile）与邮件投递基础设施类别。", Breadcrumb: "子处理方清单", H1: "子处理方与基础设施", Summary: "公开透明地说明参与数据处理的基础设施与第三方服务职责范围。"},
			"zh-TW": {Title: "子處理者與基礎設施清單 — PasteBox", Description: "列出支援 PasteBox 運作的物件儲存、金流服務（Stripe/USDT）、人機驗證（Turnstile）與郵件發送服務類別。", Breadcrumb: "子處理者清單", H1: "子處理者與基礎設施", Summary: "透明說明參與服務運作的雲端基礎設施與第三方供應商角色。"},
			"es":    {Title: "Subencargados e Infraestructura — PasteBox", Description: "Proveedores de infraestructura, almacenamiento S3, pasarelas de pago, verificación Turnstile y correo utilizados por PasteBox.", Breadcrumb: "Subencargados", H1: "Subencargados", Summary: "Categorías de infraestructura y proveedores externos que respaldan el servicio."},
		},
	},
	{
		BasePath:   "/support",
		Priority:   "0.6",
		ChangeFreq: "monthly",
		Copy: map[string]seoPageLocalizedCopy{
			"en":    {Title: "Support & Abuse Contact — PasteBox", Description: "Contact PasteBox support for billing inquiries, account recovery, bug reports, or urgent abuse and DMCA takedown requests.", Breadcrumb: "Support", H1: "Support Contact", Summary: "Direct support email and abuse intake channels with what details to include for fast resolution."},
			"zh-CN": {Title: "客户支持与联系我们 — PasteBox", Description: "联系 PasteBox 官方支持团队处理账单订单咨询、账号协助、问题反馈或违规侵权内容紧急举报。", Breadcrumb: "客户支持", H1: "支持与联系方式", Summary: "获取官方支持邮箱与违规举报通道，附上订单号或链接标识以便快速处理。"},
			"zh-TW": {Title: "客戶支援與聯絡我們 — PasteBox", Description: "聯絡 PasteBox 支援團隊處理帳單諮詢、帳號協助、功能回報或緊急違規侵權檢舉。", Breadcrumb: "客戶支援", H1: "支援與聯絡方式", Summary: "提供官方客戶支援信箱與濫用檢舉管道，快速協助解決訂單與使用問題。"},
			"es":    {Title: "Soporte y Contacto — PasteBox", Description: "Contacta con el equipo de soporte de PasteBox para consultas de facturación, ayuda con tu cuenta o reportes de abuso.", Breadcrumb: "Soporte", H1: "Contacto de Soporte", Summary: "Canales oficiales de atención al usuario y recepción de reportes de seguridad o abuso."},
		},
	},
	{
		BasePath:   "/status",
		Priority:   "0.6",
		ChangeFreq: "weekly",
		Copy: map[string]seoPageLocalizedCopy{
			"en":    {Title: "Service Status & Announcements — PasteBox", Description: "PasteBox service operational status, API and worker health architecture, attachment scanning availability, and maintenance updates.", Breadcrumb: "Status", H1: "Status And Announcements", Summary: "Operational overview for PasteBox API, background scan/cleanup workers, and object storage."},
			"zh-CN": {Title: "服务状态与运行公告 — PasteBox", Description: "查看 PasteBox 核心传输 API、后台病毒扫描与自动清理队列、对象存储连接状态及维护公告。", Breadcrumb: "服务状态", H1: "服务状态与公告", Summary: "PasteBox 核心 API、后台扫描清理任务与存储组件的运行状态说明。"},
			"zh-TW": {Title: "服務狀態與系統公告 — PasteBox", Description: "檢視 PasteBox 傳輸 API、背景安全掃描與自動清理佇列、物件儲存連線狀態及維護公告。", Breadcrumb: "服務狀態", H1: "服務狀態與公告", Summary: "PasteBox 核心 API、背景掃描清理工作程序與儲存服務的運作狀態說明。"},
			"es":    {Title: "Estado del Servicio y Anuncios — PasteBox", Description: "Estado operativo de la API de PasteBox, escaneo antivirus en segundo plano, almacenamiento de objetos y avisos de mantenimiento.", Breadcrumb: "Estado", H1: "Estado y Anuncios", Summary: "Información operativa sobre la disponibilidad de transferencias, escaneo y limpieza automática."},
		},
	},
}
