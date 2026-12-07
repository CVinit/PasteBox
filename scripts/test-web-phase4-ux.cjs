// Automated tests for Phase 4 frontend UX & ecosystem modules:
// - Pure TS ISO/IEC 18004 SVG QR Code encoder (QrCodeSvg.tsx)
// - Rich text preview: code syntax highlighting, line numbers, safe Markdown XSS guard (RichContentView.tsx)
// - Anonymous 4-locale persistence, Relume Warm Dark Mode, OpenGraph SEO & robots.txt
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");
const ts = require("../web/node_modules/typescript");
const React = require("../web/node_modules/react");
const { renderToStaticMarkup } = require("../web/node_modules/react-dom/server");

const root = path.resolve(__dirname, "..");

function loadTsModule(relPath, extraGlobals = {}) {
  const fullPath = path.join(root, relPath);
  const source = fs.readFileSync(fullPath, "utf8");
  const transpiled = ts.transpileModule(source, {
    fileName: fullPath,
    compilerOptions: {
      module: ts.ModuleKind.CommonJS,
      target: ts.ScriptTarget.ES2022,
      jsx: ts.JsxEmit.ReactJSX,
    },
  }).outputText;

  const moduleObj = { exports: {} };
  const sandbox = {
    module: moduleObj,
    exports: moduleObj.exports,
    require: (specifier) => {
      if (specifier === "react") return React;
      if (specifier === "react/jsx-runtime") {
        return require("../web/node_modules/react/jsx-runtime");
      }
      if (specifier === "lucide-react") {
        return new Proxy(
          {},
          {
            get: (_, iconName) => (props) =>
              React.createElement("svg", {
                "data-icon": String(iconName),
                ...props,
              }),
          },
        );
      }
      if (specifier.startsWith(".")) {
        const resolvedBase = path.resolve(path.dirname(fullPath), specifier);
        for (const ext of [".ts", ".tsx", "/index.ts"]) {
          const candidate = resolvedBase + ext;
          if (fs.existsSync(candidate)) {
            return loadTsModule(path.relative(root, candidate), extraGlobals);
          }
        }
      }
      return require(specifier);
    },
    TextEncoder,
    URL,
    Blob,
    console,
    setTimeout,
    clearTimeout,
    ...extraGlobals,
  };
  vm.runInNewContext(transpiled, sandbox, { filename: fullPath });
  return moduleObj.exports;
}

test("QrCodeSvg encodes share URLs and USDT wallet addresses with valid finder patterns", () => {
  const { encodeQrMatrix, QrCodeSvg } = loadTsModule(
    "web/src/features/shared/QrCodeSvg.tsx",
  );

  const shareMatrix = encodeQrMatrix("https://pastebox.example.com/s/shr_9f82a1");
  assert.ok(shareMatrix, "share URL must encode into QR matrix");
  assert.ok(
    shareMatrix.length >= 21 && (shareMatrix.length - 17) % 4 === 0,
    `matrix dimension ${shareMatrix.length} must follow 4*V + 17`,
  );

  // Verify top-left, top-right, and bottom-left 7x7 finder outer corners are dark.
  const n = shareMatrix.length;
  for (const [r, c] of [
    [0, 0],
    [0, 6],
    [6, 0],
    [6, 6],
    [0, n - 7],
    [0, n - 1],
    [n - 7, 0],
    [n - 1, 0],
    [3, 3], // center of top-left finder
  ]) {
    assert.equal(shareMatrix[r][c], true, `finder module [${r},${c}] must be dark`);
  }

  const svgHtml = renderToStaticMarkup(
    React.createElement(QrCodeSvg, {
      value: "TXYZTronWalletAddressForEpusdtOrder123456",
      size: 160,
      label: "Scan USDT Address",
    }),
  );
  assert.ok(svgHtml.includes('<svg'), "must render an <svg> element");
  assert.ok(svgHtml.includes('aria-label="Scan USDT Address"'));
  assert.ok(svgHtml.includes('<path d="M'), "must emit compact SVG path commands");
});

test("RichContentView auto-detects Markdown vs Code, highlights syntax, and blocks unsafe URLs", () => {
  const {
    detectPreferredTextMode,
    highlightCodeLine,
    RichContentView,
    ImageLightbox,
  } = loadTsModule("web/src/features/shared/RichContentView.tsx");

  assert.equal(
    detectPreferredTextMode("# Release Notes\n\n- Added streaming ZIP\n- [Docs](https://example.com)"),
    "markdown",
  );
  assert.equal(
    detectPreferredTextMode('package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println(42)\n}'),
    "code",
  );
  assert.equal(detectPreferredTextMode("Quick plain note for pickup."), "raw");

  const codeTokensHtml = renderToStaticMarkup(
    React.createElement(
      "div",
      null,
      highlightCodeLine('const count = 42; // inline note'),
    ),
  );
  assert.ok(codeTokensHtml.includes('class="tok-keyword"'), "keyword highlighted");
  assert.ok(codeTokensHtml.includes('class="tok-number"'), "number highlighted");
  assert.ok(codeTokensHtml.includes('class="tok-comment"'), "comment highlighted");

  // Verify Markdown XSS defense: javascript: and data: links are stripped to plain text while https:// renders safely.
  const mdHtml = renderToStaticMarkup(
    React.createElement(RichContentView, {
      locale: "zh-CN",
      title: "Security Note",
      text: "# 标题\n\n安全链接 [官网](https://pastebox.example.com) 与危险链接 [XSS](javascript:alert(1))",
    }),
  );
  assert.ok(mdHtml.includes('href="https://pastebox.example.com"'));
  assert.ok(!mdHtml.includes("javascript:"), "javascript: URI must never reach href");
  assert.ok(mdHtml.includes("Markdown"), "toolbar renders mode buttons");

  const lightboxHtml = renderToStaticMarkup(
    React.createElement(ImageLightbox, {
      src: "/api/v1/attachments/att_1/download",
      alt: "diagram.png",
      locale: "en",
      onClose: () => {},
    }),
  );
  assert.ok(lightboxHtml.includes('role="dialog"'));
  assert.ok(lightboxHtml.includes('alt="diagram.png"'));
});

test("Phase 4 locales, theme resolver, dark mode variables, OpenGraph tags, and robots.txt are complete", () => {
  const { phase4Copy } = loadTsModule("web/src/i18n/phase4Copy.ts");
  const enKeys = Object.keys(phase4Copy.en).sort();
  assert.ok(enKeys.length >= 30, "phase4Copy must define Phase 4 keys");
  for (const locale of ["zh-CN", "zh-TW", "es"]) {
    assert.deepEqual(
      Object.keys(phase4Copy[locale]).sort(),
      enKeys,
      `phase4Copy.${locale} must match en keys exactly`,
    );
  }

  const storage = new Map();
  const windowMock = {
    localStorage: {
      getItem: (k) => (storage.has(k) ? storage.get(k) : null),
      setItem: (k, v) => storage.set(k, String(v)),
    },
    matchMedia: (q) => ({ matches: q.includes("dark") }),
  };

  const localeMod = loadTsModule("web/src/i18n/locale.ts", {
    window: windowMock,
    navigator: { language: "en-US" },
  });
  assert.equal(localeMod.storedPreferredLocale(), null);
  localeMod.savePreferredLocale("zh-TW");
  assert.equal(localeMod.storedPreferredLocale(), "zh-TW");

  const appearanceMod = loadTsModule(
    "web/src/features/shared/AppearanceControls.tsx",
    { window: windowMock, navigator: { language: "en-US" } },
  );
  assert.equal(appearanceMod.resolveEffectiveTheme("light"), "light");
  assert.equal(appearanceMod.resolveEffectiveTheme("dark"), "dark");
  assert.equal(appearanceMod.resolveEffectiveTheme("system"), "dark");
  appearanceMod.saveThemeMode("dark");
  assert.equal(appearanceMod.storedThemeMode(), "dark");

  const css = fs.readFileSync(path.join(root, "web/src/styles.css"), "utf8");
  assert.ok(
    css.includes(':root[data-theme="dark"]'),
    "Swiss dark mode root variables must exist",
  );
  assert.ok(
    css.includes("--brand-teal: #0f766e;"),
    "Swiss Instrument Courier Pine accent must be active",
  );
  assert.ok(
    css.includes("--field-bg: #101317;"),
    "dark form field background must be recessed",
  );
  assert.ok(
    !css.includes("--relume-gradient"),
    "decorative coral-violet gradient must be removed",
  );

  const transferMod = loadTsModule(
    "web/src/features/shared/TransferControls.tsx",
  );
  const transferCopyMod = loadTsModule("web/src/i18n/transferCopy.ts");
  const collapsedSettingsHtml = renderToStaticMarkup(
    React.createElement(transferMod.SendSettingsFields, {
      burnAfterReading: true,
      claimQuota: 3,
      expiresInSeconds: 86400,
      expiryOptions: [{ seconds: 86400, label: "24 小时" }],
      labels: transferCopyMod.transferCopyFor("zh-CN"),
      maxClaimQuota: 10,
      onBurnAfterReading: () => {},
      onClaimQuota: () => {},
      onExpiry: () => {},
      onPassword: () => {},
      password: "secret",
    }),
  );
  assert.ok(
    collapsedSettingsHtml.includes('aria-expanded="false"'),
    "SendSettingsFields must default to collapsed summary disclosure",
  );
  assert.ok(collapsedSettingsHtml.includes("24 小时"));
  assert.ok(collapsedSettingsHtml.includes("可领 3 次"));
  assert.ok(collapsedSettingsHtml.includes("已设密码"));
  assert.ok(collapsedSettingsHtml.includes("阅后即焚"));
  assert.ok(
    !collapsedSettingsHtml.includes('type="password"'),
    "collapsed SendSettingsFields must hide raw inputs until expanded",
  );

  const indexHtml = fs.readFileSync(path.join(root, "web/index.html"), "utf8");
  assert.ok(indexHtml.includes('property="og:title"'), "OpenGraph title tag must exist");
  assert.ok(indexHtml.includes('name="twitter:card"'), "Twitter card tag must exist");

  const robots = fs.readFileSync(path.join(root, "web/public/robots.txt"), "utf8");
  assert.ok(robots.includes("Disallow: /s/"), "robots.txt must disallow private share links");
  assert.ok(robots.includes("Disallow: /api/"), "robots.txt must disallow API routes");
});
