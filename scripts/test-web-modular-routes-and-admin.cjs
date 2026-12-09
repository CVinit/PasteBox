// Behavioral and bundle-isolation tests for the modularized frontend.
// Uses only Node's built-in test runner plus the workspace's TypeScript and React packages.
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");
const ts = require("../web/node_modules/typescript");
const React = require("../web/node_modules/react");
const {
  renderToStaticMarkup,
} = require("../web/node_modules/react-dom/server");

const root = path.resolve(__dirname, "..");
const srcRoot = path.join(root, "web/src");
const distAssetsRoot = path.join(root, "web/dist/assets");

function resolveTsFile(fromDir, specifier) {
  const base = path.resolve(fromDir, specifier);
  const candidates = [
    base,
    `${base}.ts`,
    `${base}.tsx`,
    path.join(base, "index.ts"),
    path.join(base, "index.tsx"),
  ];
  for (const candidate of candidates) {
    if (fs.existsSync(candidate) && fs.statSync(candidate).isFile()) {
      return candidate;
    }
  }
  throw new Error(`Cannot resolve ${specifier} from ${fromDir}`);
}

function createModuleLoader(globals = {}) {
  const cache = new Map();

  function loadFile(absPath) {
    if (cache.has(absPath)) return cache.get(absPath).exports;
    const module = { exports: {} };
    cache.set(absPath, module);

    const source = fs.readFileSync(absPath, "utf8");
    const compiled = ts.transpileModule(source, {
      fileName: absPath,
      compilerOptions: {
        module: ts.ModuleKind.CommonJS,
        target: ts.ScriptTarget.ES2022,
        jsx: ts.JsxEmit.ReactJSX,
        esModuleInterop: true,
      },
    }).outputText;

    const dir = path.dirname(absPath);
    const customRequire = (specifier) => {
      if (specifier === "react") return globals.react ?? React;
      if (specifier === "react-dom") {
        return { createPortal: (node) => node };
      }
      if (specifier === "react/jsx-runtime") {
        return require("../web/node_modules/react/jsx-runtime");
      }
      if (specifier === "lucide-react") {
        return require("../web/node_modules/lucide-react");
      }
      if (specifier.endsWith(".css")) {
        return {};
      }
      if (specifier.startsWith(".")) {
        return loadFile(resolveTsFile(dir, specifier));
      }
      throw new Error(`Unexpected import ${specifier} in ${absPath}`);
    };

    const sandbox = {
      module,
      exports: module.exports,
      require: customRequire,
      URL,
      URLSearchParams,
      Blob,
      AbortController,
      setTimeout,
      clearTimeout,
      console,
      ...globals,
    };
    vm.runInNewContext(compiled, sandbox, { filename: absPath });
    return module.exports;
  }

  return (relPath) => loadFile(resolveTsFile(srcRoot, relPath));
}

test("workspace sub-routes parse, generate canonical paths, and preserve sub-routes on login redirect", () => {
  const historyCalls = [];
  const win = {
    location: {
      pathname: "/login",
      search: "",
      hash: "",
      href: "https://pastebox.example/login",
    },
    history: {
      replaceState(_state, _title, nextUrl) {
        historyCalls.push(["replace", nextUrl]);
        win.location.pathname = nextUrl;
      },
      pushState(_state, _title, nextUrl) {
        historyCalls.push(["push", nextUrl]);
        win.location.pathname = nextUrl;
      },
    },
  };
  const load = createModuleLoader({ window: win });
  const routing = load("./features/shared/routing");

  assert.equal(routing.workspaceViewFromPath("/app"), "inbox");
  assert.equal(routing.workspaceViewFromPath("/app/"), "inbox");
  for (const view of [
    "inbox",
    "sends",
    "shared",
    "billing",
    "settings",
    "admin",
  ]) {
    const subPath = routing.workspacePathForView(view);
    assert.equal(subPath, `/app/${view}`);
    assert.equal(routing.workspaceViewFromPath(subPath), view);
    assert.equal(routing.workspaceViewFromPath(`${subPath}/`), view);
    assert.equal(routing.isWorkspacePath(subPath), true);
  }

  for (const nonWorkspace of [
    "/",
    "/login",
    "/register",
    "/legal/privacy",
    "/s/share-token",
    "/app/unknown",
    "/app/sends/extra",
  ]) {
    assert.equal(routing.workspaceViewFromPath(nonWorkspace), null);
    assert.equal(routing.isWorkspacePath(nonWorkspace), false);
  }

  // Redirecting from /login lands on /app.
  routing.moveToWorkspacePath();
  assert.equal(win.location.pathname, "/app");

  // Already on /app/sends: moveToWorkspacePath() must not clobber the active sub-route.
  win.location.pathname = "/app/sends";
  historyCalls.length = 0;
  routing.moveToWorkspacePath();
  assert.equal(historyCalls.length, 0);
  assert.equal(win.location.pathname, "/app/sends");
});

test("App workspace URL synchronization pushes sub-routes, follows popstate, and guards non-admin /app/admin", () => {
  const appAst = ts.createSourceFile(
    "App.tsx",
    fs.readFileSync(path.join(srcRoot, "App.tsx"), "utf8"),
    ts.ScriptTarget.Latest,
    true,
    ts.ScriptKind.TSX,
  );

  const effects = [];
  function visit(node) {
    if (
      ts.isCallExpression(node) &&
      node.expression.getText(appAst) === "useEffect"
    ) {
      effects.push({
        body: node.arguments[0].getText(appAst),
        deps: node.arguments[1]?.getText(appAst) ?? "",
      });
    }
    ts.forEachChild(node, visit);
  }
  visit(appAst);

  const popstateEffect = effects.find((item) =>
    item.body.includes('addEventListener("popstate"'),
  );
  const urlSyncEffect = effects.find(
    (item) =>
      item.deps === "[currentPath, user, view, workspaceRoute]" &&
      item.body.includes("window.history.pushState"),
  );
  assert.ok(popstateEffect, "App.tsx must register a popstate listener");
  assert.ok(urlSyncEffect, "App.tsx must synchronize workspace view URLs");

  let popHandler = null;
  const historyOps = [];
  const win = {
    location: { pathname: "/app" },
    addEventListener(event, fn) {
      if (event === "popstate") popHandler = fn;
    },
    removeEventListener() {},
    history: {
      pushState(_s, _t, url) {
        historyOps.push(["push", url]);
        win.location.pathname = url;
      },
      replaceState(_s, _t, url) {
        historyOps.push(["replace", url]);
        win.location.pathname = url;
      },
    },
  };
  const load = createModuleLoader({ window: win });
  const routing = load("./features/shared/routing");

  let currentPath = "/app";
  let view = "inbox";
  const runEffect = (code, extraContext = {}) => {
    const compiled = ts.transpileModule(`(${code})`, {
      compilerOptions: { target: ts.ScriptTarget.ES2022 },
    }).outputText;
    return vm.runInNewContext(compiled, {
      window: win,
      normalizedPathname: routing.normalizedPathname,
      workspaceViewFromPath: routing.workspaceViewFromPath,
      workspacePathForView: routing.workspacePathForView,
      setCurrentPath: (next) => {
        currentPath = next;
      },
      setView: (next) => {
        view = next;
      },
      ...extraContext,
    })();
  };

  // Initial /app with view === "inbox" does not push a redundant history entry.
  runEffect(urlSyncEffect.body, {
    currentPath,
    view,
    workspaceRoute: true,
    user: { id: "u_1", role: "user" },
  });
  assert.equal(historyOps.length, 0);

  // Switching to "sends" pushes /app/sends.
  view = "sends";
  runEffect(urlSyncEffect.body, {
    currentPath,
    view,
    workspaceRoute: true,
    user: { id: "u_1", role: "user" },
  });
  assert.deepEqual(historyOps, [["push", "/app/sends"]]);
  assert.equal(currentPath, "/app/sends");

  // Browser back to /app/billing via popstate updates both currentPath and view without pushing again.
  runEffect(popstateEffect.body);
  assert.equal(typeof popHandler, "function");
  win.location.pathname = "/app/billing";
  popHandler();
  assert.equal(currentPath, "/app/billing");
  assert.equal(view, "billing");
  historyOps.length = 0;
  runEffect(urlSyncEffect.body, {
    currentPath,
    view,
    workspaceRoute: true,
    user: { id: "u_1", role: "user" },
  });
  assert.equal(historyOps.length, 0);

  // Non-admin visiting /app/admin is redirected to /app/inbox via replaceState.
  win.location.pathname = "/app/admin";
  currentPath = "/app/admin";
  view = "admin";
  runEffect(urlSyncEffect.body, {
    currentPath,
    view,
    workspaceRoute: true,
    user: { id: "u_1", role: "user" },
  });
  assert.equal(view, "inbox");
  assert.equal(currentPath, "/app/inbox");
  assert.deepEqual(historyOps, [["replace", "/app/inbox"]]);
});

test("admin data loader fetches only the active tab slice and preserves loaded config drafts", async () => {
  const load = createModuleLoader();
  const { fetchAdminTabSlice } = load("./features/admin/adminDataLoader");

  const calls = [];
  const spyClient = {
    adminDashboard: async () => {
      calls.push("adminDashboard");
      return { users: 42 };
    },
    adminOrders: async () => {
      calls.push("adminOrders");
      return { orders: [{ id: "ord_1" }] };
    },
    adminQueues: async () => {
      calls.push("adminQueues");
      return {
        scanJobs: [],
        scanFailures: [],
        cleanupJobs: [],
        cleanupFailures: [],
        failedJobs: [],
        queuedMails: [],
        failedMails: [],
        reports: [],
      };
    },
    adminRuntimeConfig: async () => {
      calls.push("adminRuntimeConfig");
      return { logLevel: "info" };
    },
    adminManagedConfig: async () => {
      calls.push("adminManagedConfig");
      return { config: {}, secrets: {} };
    },
    adminRuntimePanel: async () => {
      calls.push("adminRuntimePanel");
      return { resources: { cpuPercent: 12 } };
    },
    adminManualWorkItems: async () => {
      calls.push("adminManualWorkItems");
      return { items: [{ id: "mw_1", kind: "open_report" }] };
    },
    adminRedemptionBatches: async () => {
      calls.push("adminRedemptionBatches");
      return { batches: [{ id: "rb_1" }] };
    },
    adminAlerts: async () => {
      calls.push("adminAlerts");
      return { alerts: [{ id: "al_1" }] };
    },
    adminWebhookEvents: async () => {
      calls.push("adminWebhookEvents");
      return { webhookEvents: [{ id: "wh_1" }] };
    },
    adminAuditLogs: async () => {
      calls.push("adminAuditLogs");
      return { auditLogs: [{ id: "au_1" }] };
    },
    adminSEOTraffic: async () => {
      calls.push("adminSEOTraffic");
      return {
        today: { pv: 10, uv: 6, googleVisits: 4, organicVisits: 5, botCrawls: 3 },
        last7Days: { pv: 80, uv: 45, googleVisits: 32, organicVisits: 40, botCrawls: 20 },
        last30Days: { pv: 320, uv: 190, googleVisits: 130, organicVisits: 165, botCrawls: 95 },
        daily: [],
        sources: [{ source: "google", visits: 130 }],
        botSources: [{ source: "bot_google", visits: 60 }],
        topPages: [{ path: "/", pv: 150, googleVisits: 70, organicVisits: 90 }],
        indexedRoutes: 76,
      };
    },
  };

  const expectedInitialCalls = {
    overview: ["adminDashboard", "adminRuntimePanel", "adminManualWorkItems"],
    seo: ["adminSEOTraffic", "adminManagedConfig"],
    users: [],
    files: [],
    shares: [],
    orders: ["adminOrders"],
    audit: ["adminAuditLogs"],
    plans: ["adminRuntimeConfig", "adminRedemptionBatches"],
    guest: ["adminRuntimeConfig"],
    security: ["adminRuntimeConfig", "adminManagedConfig"],
    configuration: ["adminManagedConfig"],
    services: ["adminRuntimeConfig", "adminRuntimePanel", "adminAlerts"],
    queues: ["adminQueues", "adminWebhookEvents"],
  };

  for (const [tab, expected] of Object.entries(expectedInitialCalls)) {
    calls.length = 0;
    const patch = await fetchAdminTabSlice(spyClient, tab, {
      hasRuntimeConfig: false,
      hasManagedConfig: false,
      force: false,
    });
    assert.deepEqual(
      calls,
      expected,
      `tab "${tab}" must only request its own endpoints`,
    );
    assert.ok(calls.length <= 3, `tab "${tab}" must never trigger an 11-call waterfall`);
    if (tab === "overview") {
      assert.deepEqual(patch.stats, { users: 42 });
      assert.equal(patch.data.manualWorkItems.length, 1);
    }
  }

  // Once runtimeConfig & managedConfig are loaded, switching to guest/security/configuration
  // without force=true must NOT re-fetch and overwrite unsaved admin drafts.
  for (const tab of ["guest", "security", "configuration"]) {
    calls.length = 0;
    await fetchAdminTabSlice(spyClient, tab, {
      hasRuntimeConfig: true,
      hasManagedConfig: true,
      force: false,
    });
    assert.deepEqual(calls, [], `tab "${tab}" must reuse existing config draft`);
  }

  // Explicit force=true refreshes static config slices as well.
  calls.length = 0;
  await fetchAdminTabSlice(spyClient, "security", {
    hasRuntimeConfig: true,
    hasManagedConfig: true,
    force: true,
  });
  assert.deepEqual(calls, ["adminRuntimeConfig", "adminManagedConfig"]);
});

test("modular screens render localized markup and decouple adminCopy from public copyFor", () => {
  const load = createModuleLoader({
    window: {
      location: {
        pathname: "/",
        search: "",
        origin: "https://pastebox.example",
        href: "https://pastebox.example/",
      },
    },
    navigator: { language: "zh-CN", languages: ["zh-CN"] },
  });

  const { copyFor } = load("./i18n/copy");
  const { adminCopyFor } = load("./features/admin/adminLabels");
  // Public copyFor falls back to key for admin-only strings rather than importing AdminManagement.
  assert.equal(copyFor("zh-CN")("adminUserSearch"), "adminUserSearch");
  assert.notEqual(adminCopyFor("zh-CN")("adminUserSearch"), "adminUserSearch");

  const PublicPageRoute = load("./features/legal/PublicPageScreen").default;
  const AuthScreen = load("./features/auth/AuthScreen").default;
  const LandingPage = load("./features/landing/LandingPage").default;
  const AdminConsole = load("./features/admin/AdminConsole").default;

  const supportEnHtml = renderToStaticMarkup(
    React.createElement(PublicPageRoute, {
      pathname: "/support",
      contacts: {
        supportEmail: "help@pastebox.example",
        abuseEmail: "abuse@pastebox.example",
      },
      locale: "en",
    }),
  );
  assert.ok(supportEnHtml.includes("Support Contact"));
  assert.ok(supportEnHtml.includes("mailto:help@pastebox.example"));
  assert.ok(supportEnHtml.includes("mailto:abuse@pastebox.example"));

  const supportZhHtml = renderToStaticMarkup(
    React.createElement(PublicPageRoute, {
      pathname: "/support",
      contacts: {
        supportEmail: "help@pastebox.example",
        abuseEmail: "abuse@pastebox.example",
      },
      locale: "zh-CN",
    }),
  );
  assert.ok(supportZhHtml.includes("联系支持"));
  assert.ok(supportZhHtml.includes("mailto:help@pastebox.example"));
  assert.ok(supportZhHtml.includes("mailto:abuse@pastebox.example"));

  const supportTwHtml = renderToStaticMarkup(
    React.createElement(PublicPageRoute, {
      pathname: "/support",
      contacts: {
        supportEmail: "help@pastebox.example",
        abuseEmail: "abuse@pastebox.example",
      },
      locale: "zh-TW",
    }),
  );
  assert.ok(supportTwHtml.includes("聯絡支援"));

  const missingHtml = renderToStaticMarkup(
    React.createElement(PublicPageRoute, {
      pathname: "/unknown",
      contacts: null,
      locale: "en",
    }),
  );
  assert.equal(missingHtml, "");

  for (const locale of ["en", "zh-CN", "zh-TW", "es"]) {
    const authHtml = renderToStaticMarkup(
      React.createElement(AuthScreen, {
        mode: "register",
        auth: {
          email: "alice@example.com",
          password: "",
          displayName: "Alice",
          emailVerificationCode: "",
          turnstileToken: "",
        },
        busy: false,
        message: "",
        passwordResetLinkActive: false,
        onAuth: () => {},
        onLogin: () => {},
        onRegister: () => {},
        onStartRegistrationVerification: () => {},
        onGoogle: () => {},
        onGithub: () => {},
        onPasswordReset: () => {},
        onFinishPasswordReset: () => {},
        onCancelPasswordReset: () => {},
        registration: {
          allowedDomains: ["example.com"],
          requireEmailVerification: true,
          requireTurnstile: false,
          turnstileSiteKey: "",
        },
        locale,
      }),
    );
    assert.ok(authHtml.includes("@example.com"));

    const landingHtml = renderToStaticMarkup(
      React.createElement(LandingPage, {
        catalog: {
          pricingVisible: true,
          plans: [
            {
              id: "free",
              name: "Free",
              activePasteLimit: 20,
              activeStorageBytes: 10485760,
              singleTextBytes: 65536,
              singleFileBytes: 5242880,
              singlePasteBytes: 10485760,
              attachmentsPerPasteLimit: 5,
              tagsPerPasteLimit: 0,
              maxRetentionSeconds: 86400,
              dailyUploadBytes: 20971520,
              dailyShareDownloadBytes: 52428800,
            },
          ],
          prices: [],
        },
        locale,
        user: null,
        sessionChecked: true,
      }),
    );
    assert.ok(landingHtml.includes("PasteBox"));
    assert.equal((landingHtml.match(/<li>/g) ?? []).length >= 4, true);

    const adminHtml = renderToStaticMarkup(
      React.createElement(AdminConsole, {
        user: {
          id: "adm_1",
          email: "admin@pastebox.example",
          displayName: "Admin",
          language: locale,
          role: "admin",
          emailVerified: true,
          planId: "pro",
        },
        catalog: { plans: [], prices: [] },
        locale,
        busy: false,
        saveResults: {},
        run: async () => null,
        onMessage: () => {},
        onRefreshAuthed: async () => {},
        onUpdateCatalog: () => {},
      }),
    );
    assert.ok(adminHtml.includes("admin-console"));
  }
});

test("multilingual subdirectory routes, 6 interactive scenario tool pages, 404 screen, and AdminSEOSection render cleanly in all 4 locales", () => {
  const load = createModuleLoader({
    window: {
      location: {
        pathname: "/",
        search: "",
        origin: "https://www.pastebox.org",
        href: "https://www.pastebox.org/",
      },
    },
    navigator: { language: "en-US", languages: ["en-US"] },
  });

  const routing = load("./features/shared/routing");
  const { scenarioSpecFor } = load("./i18n/seoCopy");
  const LandingPage = load("./features/landing/LandingPage").default;
  const NotFoundPage = load("./features/landing/NotFoundPage").default;
  const { AdminSEOSection } = load("./features/admin/AdminSEOSection");
  const { adminCopyFor } = load("./features/admin/adminLabels");

  const zhCnParsed = routing.splitLocalizedPath("/zh-cn/clipboard");
  assert.equal(zhCnParsed.localeFromPath, "zh-CN");
  assert.equal(zhCnParsed.basePath, "/clipboard");
  const zhTwParsed = routing.splitLocalizedPath("/zh-tw");
  assert.equal(zhTwParsed.localeFromPath, "zh-TW");
  assert.equal(zhTwParsed.basePath, "/");
  const esParsed = routing.splitLocalizedPath("/es/legal/privacy");
  assert.equal(esParsed.localeFromPath, "es");
  assert.equal(esParsed.basePath, "/legal/privacy");
  assert.equal(routing.localizedPublicPath("/clipboard", "zh-CN"), "/zh-cn/clipboard");
  assert.equal(routing.localizedPublicPath("/zh-cn/clipboard", "en"), "/clipboard");
  assert.equal(routing.localizedPublicPath("/zh-cn", "es"), "/es");
  assert.equal(routing.isPublicPagePath("/zh-tw/legal/terms"), true);
  assert.equal(routing.scenarioFromPath("/es/burn-after-reading"), "burn-after-reading");
  assert.equal(routing.isKnownFrontendPath("/zh-cn/cli"), true);
  assert.equal(routing.isKnownFrontendPath("/unknown-soft-404"), false);

  const mockCatalog = {
    pricingVisible: false,
    guestUploads: {
      enabled: true,
      requireTurnstile: false,
      retentionSeconds: 21600,
      activePasteLimit: 5,
      activeStorageBytes: 52428800,
      singleTextBytes: 65536,
      singleFileBytes: 10485760,
      singlePasteBytes: 15728640,
      attachmentsPerPasteLimit: 3,
      dailyUploadBytes: 104857600,
      dailyShareDownloadBytes: 104857600,
      shareDownloadsEnabled: true,
    },
    transfers: { maxClaimQuota: 10 },
    plans: [],
    prices: [],
  };

  for (const locale of ["en", "zh-CN", "zh-TW", "es"]) {
    for (const slug of [
      "home",
      "send-files",
      "pickup",
      "clipboard",
      "image-share",
      "burn-after-reading",
      "cli",
    ]) {
      const spec = scenarioSpecFor(locale, slug);
      assert.ok(spec.documentTitle.length >= 20);
      assert.equal(spec.steps.length, 3);
      assert.equal(spec.faqs.length, 3);

      const html = renderToStaticMarkup(
        React.createElement(LandingPage, {
          catalog: mockCatalog,
          locale,
          user: null,
          sessionChecked: true,
          scenario: slug,
        }),
      );
      assert.ok(html.includes("guest-workbench"), `${locale} ${slug} must keep GuestWorkbench in first screen`);
      if (slug === "cli") {
        assert.ok(html.includes("pastebox send"), `${locale} cli page must render CLI builder`);
      }
    }

    const notFoundHtml = renderToStaticMarkup(
      React.createElement(NotFoundPage, { locale }),
    );
    assert.ok(notFoundHtml.includes("404"));

    const seoAdminHtml = renderToStaticMarkup(
      React.createElement(AdminSEOSection, {
        summary: {
          today: { pv: 12, uv: 8, googleVisits: 5, organicVisits: 7, botCrawls: 4 },
          last7Days: { pv: 90, uv: 50, googleVisits: 38, organicVisits: 49, botCrawls: 30 },
          last30Days: { pv: 410, uv: 240, googleVisits: 185, organicVisits: 220, botCrawls: 112 },
          daily: [],
          sources: [
            { source: "google", visits: 185 },
            { source: "ai_search", visits: 21 },
          ],
          botSources: [
            { source: "bot_google", visits: 80 },
            { source: "bot_ai", visits: 32 },
          ],
          topPages: [{ path: "/zh-cn/clipboard", pv: 95, googleVisits: 44, organicVisits: 60 }],
          indexedRoutes: 76,
        },
        managedView: {
          config: {
            version: 1,
            site: {
              appName: "PasteBox",
              publicUrl: "https://www.pastebox.org",
              supportEmail: "support@pastebox.org",
              abuseEmail: "abuse@pastebox.org",
              corsAllowedOrigins: ["https://www.pastebox.org"],
            },
            workerHeartbeatMaxAgeSeconds: 120,
            s3: { endpoint: "", bucket: "pastebox", region: "auto", usePathStyle: false },
            scanner: { provider: "clamav", clamav: { addr: "clamav:3310", timeout: 30 } },
            googleOAuth: { clientId: "", redirectUrl: "" },
            githubOAuth: { clientId: "", redirectUrl: "" },
            turnstile: { siteKey: "", verifyUrl: "" },
            telegram: { chatId: "", apiBaseUrl: "" },
            mailerProvider: "smtp",
            smtp: { host: "", port: 587, username: "", fromEmail: "", fromName: "", tlsMode: "starttls" },
            devAuthTokens: false,
            stripeEnabled: false,
            epusdtEnabled: false,
            stripe: { checkoutUrlTemplate: "" },
            epusdt: { pid: "", checkoutUrlTemplate: "", address: "", chain: "" },
            seo: { indexNowKey: "pastebox-key-2026" },
          },
          secrets: {
            s3AccessKey: false,
            s3SecretKey: false,
            googleClientSecret: false,
            githubClientSecret: false,
            turnstileSecretKey: false,
            telegramBotToken: false,
            smtpPassword: false,
            stripeWebhookSecret: false,
            epusdtSecretKey: false,
          },
          updatedAt: "2026-12-09T00:00:00Z",
        },
        busy: false,
        t: adminCopyFor(locale),
        onRefresh: () => {},
        onChangeManaged: () => {},
        onSaveSEO: () => {},
      }),
    );
    for (const rawIdentifier of ["bot_google", "bot_ai", "ai_search", "googleSiteVerification"]) {
      assert.ok(
        !seoAdminHtml.includes(`>${rawIdentifier}<`),
        `AdminSEOSection in ${locale} must localize ${rawIdentifier}`,
      );
    }
    assert.ok(seoAdminHtml.includes("/sitemap.xml"));
    assert.ok(seoAdminHtml.includes("/pastebox-key-2026.txt"));
  }
});

test("Vite production build emits route-level async chunks and excludes admin/legal payloads from share pickup", async () => {
  if (!fs.existsSync(distAssetsRoot)) {
    const vite = await import("../web/node_modules/vite/dist/node/index.js");
    await vite.build({
      root: path.join(root, "web"),
      logLevel: "silent",
    });
  }
  assert.ok(
    fs.existsSync(distAssetsRoot),
    "web/dist/assets must exist",
  );
  const assetFiles = fs
    .readdirSync(distAssetsRoot)
    .filter((name) => name.endsWith(".js"));

  for (const expectedPrefix of [
    "index-",
    "PublicShareScreen-",
    "LandingPage-",
    "AuthScreen-",
    "PublicPageScreen-",
    "WorkspaceView-",
    "AdminConsole-",
  ]) {
    assert.ok(
      assetFiles.some((name) => name.startsWith(expectedPrefix)),
      `expected code-split chunk starting with ${expectedPrefix}, got: ${assetFiles.join(", ")}`,
    );
  }

  const readChunk = (prefix) => {
    const fileName = assetFiles.find((name) => name.startsWith(prefix));
    assert.ok(fileName, `missing chunk ${prefix}`);
    const fullPath = path.join(distAssetsRoot, fileName);
    return {
      fileName,
      bytes: fs.statSync(fullPath).size,
      content: fs.readFileSync(fullPath, "utf8"),
    };
  };

  const entryChunk = readChunk("index-");
  const shareChunk = readChunk("PublicShareScreen-");
  const adminChunk = readChunk("AdminConsole-");
  const legalChunk = readChunk("PublicPageScreen-");

  assert.ok(
    adminChunk.bytes > 50 * 1024 &&
      adminChunk.content.includes("admin-console--menu-open") &&
      adminChunk.content.includes("admin-audit-table") &&
      adminChunk.content.includes("admin-select-menu"),
    "AdminConsole chunk should hold the heavy admin management UI, audit table, and AdminSelect",
  );
  assert.ok(
    legalChunk.content.includes("PasteBox Legal And Support Hub"),
    "PublicPageScreen chunk should hold legal hub prose",
  );

  for (const chunk of [entryChunk, shareChunk]) {
    assert.ok(
      !chunk.content.includes("PasteBox Legal And Support Hub"),
      `${chunk.fileName} must not bundle legal hub prose`,
    );
    assert.ok(
      !chunk.content.includes("admin-console--menu-open") &&
        !chunk.content.includes("admin-audit-table") &&
        !chunk.content.includes("admin-select-menu") &&
        !chunk.content.includes("Find accounts, manage access"),
      `${chunk.fileName} must not bundle AdminConsole, AdminManagement, or AdminSelect`,
    );
  }

  const shareInitialJsBytes = entryChunk.bytes + shareChunk.bytes;
  assert.ok(
    shareInitialJsBytes < 350 * 1024,
    `entry + PublicShareScreen JS (${shareInitialJsBytes} B) must stay well below the old 481 KB monolith`,
  );
});
