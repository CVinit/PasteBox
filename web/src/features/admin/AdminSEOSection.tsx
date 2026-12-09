import { useState } from "react";
import { ExternalLink, RotateCcw, ShieldCheck } from "lucide-react";
import { AdminSelect } from "../../AdminSelect";
import type {
  ManagedConfig,
  ManagedConfigView,
  ManagedSEOConfig,
  SEOTrafficSummary,
} from "../../api";
import type { SaveResult, Translate } from "../../types";
import { ManagedTextField, SaveFeedback } from "./AdminFields";
import { seoSourceLabel } from "./adminLabels";

type SEOWindowKey = "today" | "7d" | "30d";

const emptySEOConfig: ManagedSEOConfig = {
  googleSiteVerification: "",
  bingSiteVerification: "",
  indexNowKey: "",
  ga4MeasurementId: "",
  cloudflareBeaconToken: "",
};

export function AdminSEOSection({
  summary,
  managedView,
  busy,
  saveResult,
  t,
  onRefresh,
  onChangeManaged,
  onSaveSEO,
}: {
  summary: SEOTrafficSummary | null;
  managedView: ManagedConfigView | null;
  busy: boolean;
  saveResult?: SaveResult;
  t: Translate;
  onRefresh: () => void;
  onChangeManaged: (next: ManagedConfig) => void;
  onSaveSEO: () => void;
}) {
  const [windowKey, setWindowKey] = useState<SEOWindowKey>("30d");

  const activeWindow =
    windowKey === "today"
      ? summary?.today
      : windowKey === "7d"
        ? summary?.last7Days
        : summary?.last30Days;

  const seoCfg = managedView?.config.seo ?? emptySEOConfig;
  const patchSEO = (partial: Partial<ManagedSEOConfig>) => {
    if (!managedView) return;
    onChangeManaged({
      ...managedView.config,
      seo: {
        ...seoCfg,
        ...partial,
      },
    });
  };

  const indexNowPath = seoCfg.indexNowKey?.trim()
    ? `/${seoCfg.indexNowKey.trim()}.txt`
    : null;

  return (
    <>
      <div className="button-row admin-command-row">
        <div className="admin-single-field">
          <AdminSelect<SEOWindowKey>
            label={t("adminTabSEO")}
            value={windowKey}
            onChange={setWindowKey}
            options={[
              { value: "today", label: t("seoWindowToday") },
              { value: "7d", label: t("seoWindow7d") },
              { value: "30d", label: t("seoWindow30d") },
            ]}
          />
        </div>
        <button type="button" disabled={busy} onClick={onRefresh}>
          <RotateCcw size={16} aria-hidden="true" />
          {t("adminRefresh")}
        </button>
      </div>

      <div className="metric-grid admin-metric-grid">
        <div className="metric">
          <span>{t("seoMetricPV")}</span>
          <strong>{(activeWindow?.pv ?? 0).toLocaleString()}</strong>
        </div>
        <div className="metric">
          <span>{t("seoMetricUV")}</span>
          <strong>{(activeWindow?.uv ?? 0).toLocaleString()}</strong>
        </div>
        <div className="metric">
          <span>{t("seoMetricGV")}</span>
          <strong>{(activeWindow?.googleVisits ?? 0).toLocaleString()}</strong>
        </div>
        <div className="metric">
          <span>{t("seoMetricOrganic")}</span>
          <strong>{(activeWindow?.organicVisits ?? 0).toLocaleString()}</strong>
        </div>
        <div className="metric">
          <span>{t("seoMetricBots")}</span>
          <strong>{(activeWindow?.botCrawls ?? 0).toLocaleString()}</strong>
        </div>
        <div className="metric">
          <span>{t("seoMetricIndexed")}</span>
          <strong>{(summary?.indexedRoutes ?? 76).toLocaleString()}</strong>
        </div>
      </div>

      <section className="admin-section">
        <h3>{t("seoSourcesTitle")}</h3>
        {summary && summary.sources.length > 0 ? (
          <div className="admin-audit-table-wrap">
            <table className="admin-audit-table">
              <thead>
                <tr>
                  <th>{t("seoSourcesTitle")}</th>
                  <th>{t("seoColVisits")}</th>
                </tr>
              </thead>
              <tbody>
                {summary.sources.map((row) => (
                  <tr key={row.source}>
                    <td>{seoSourceLabel(row.source, t)}</td>
                    <td>{row.visits.toLocaleString()}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <p className="muted-note">{t("seoNoTrafficYet")}</p>
        )}
      </section>

      <section className="admin-section">
        <h3>{t("seoBotsTitle")}</h3>
        {summary && summary.botSources.length > 0 ? (
          <div className="admin-audit-table-wrap">
            <table className="admin-audit-table">
              <thead>
                <tr>
                  <th>{t("seoBotsTitle")}</th>
                  <th>{t("seoColVisits")}</th>
                </tr>
              </thead>
              <tbody>
                {summary.botSources.map((row) => (
                  <tr key={row.source}>
                    <td>{seoSourceLabel(row.source, t)}</td>
                    <td>{row.visits.toLocaleString()}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <p className="muted-note">{t("seoNoBotsYet")}</p>
        )}
      </section>

      <section className="admin-section admin-section--wide">
        <h3>{t("seoTopPagesTitle")}</h3>
        {summary && summary.topPages.length > 0 ? (
          <div className="admin-audit-table-wrap">
            <table className="admin-audit-table">
              <thead>
                <tr>
                  <th>{t("seoColPath")}</th>
                  <th>{t("seoMetricPV")}</th>
                  <th>{t("seoMetricGV")}</th>
                  <th>{t("seoMetricOrganic")}</th>
                </tr>
              </thead>
              <tbody>
                {summary.topPages.map((page) => (
                  <tr key={page.path}>
                    <td>
                      <code>{page.path}</code>
                    </td>
                    <td>{page.pv.toLocaleString()}</td>
                    <td>{page.googleVisits.toLocaleString()}</td>
                    <td>{page.organicVisits.toLocaleString()}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <p className="muted-note">{t("seoNoTrafficYet")}</p>
        )}
      </section>

      <section className="admin-section admin-section--wide">
        <h3>{t("seoEndpointsTitle")}</h3>
        <div className="button-row">
          <a
            className="ghost-button"
            href="/sitemap.xml"
            rel="noreferrer"
            target="_blank"
          >
            <ExternalLink size={15} aria-hidden="true" />
            <span>/sitemap.xml</span>
          </a>
          <a
            className="ghost-button"
            href="/robots.txt"
            rel="noreferrer"
            target="_blank"
          >
            <ExternalLink size={15} aria-hidden="true" />
            <span>/robots.txt</span>
          </a>
          <a
            className="ghost-button"
            href="/llms.txt"
            rel="noreferrer"
            target="_blank"
          >
            <ExternalLink size={15} aria-hidden="true" />
            <span>/llms.txt</span>
          </a>
          <a
            className="ghost-button"
            href="/og-image.png"
            rel="noreferrer"
            target="_blank"
          >
            <ExternalLink size={15} aria-hidden="true" />
            <span>/og-image.png</span>
          </a>
          {indexNowPath ? (
            <a
              className="ghost-button"
              href={indexNowPath}
              rel="noreferrer"
              target="_blank"
            >
              <ExternalLink size={15} aria-hidden="true" />
              <span>{indexNowPath}</span>
            </a>
          ) : null}
        </div>
      </section>

      {managedView ? (
        <section className="admin-section admin-section--wide">
          <h3>{t("seoAndAnalytics")}</h3>
          <p className="muted-note">{t("seoConfigHint")}</p>
          <div className="form-grid">
            <ManagedTextField
              label={t("googleSiteVerification")}
              value={seoCfg.googleSiteVerification ?? ""}
              onChange={(googleSiteVerification) =>
                patchSEO({ googleSiteVerification })
              }
            />
            <ManagedTextField
              label={t("bingSiteVerification")}
              value={seoCfg.bingSiteVerification ?? ""}
              onChange={(bingSiteVerification) =>
                patchSEO({ bingSiteVerification })
              }
            />
            <ManagedTextField
              label={t("indexNowKey")}
              value={seoCfg.indexNowKey ?? ""}
              onChange={(indexNowKey) => patchSEO({ indexNowKey })}
            />
            <ManagedTextField
              label={t("ga4MeasurementId")}
              value={seoCfg.ga4MeasurementId ?? ""}
              onChange={(ga4MeasurementId) => patchSEO({ ga4MeasurementId })}
            />
            <ManagedTextField
              label={t("cloudflareBeaconToken")}
              value={seoCfg.cloudflareBeaconToken ?? ""}
              onChange={(cloudflareBeaconToken) =>
                patchSEO({ cloudflareBeaconToken })
              }
            />
          </div>
          <div className="admin-save-bar">
            <button
              className="primary-button"
              type="button"
              disabled={busy}
              onClick={onSaveSEO}
            >
              <ShieldCheck size={16} aria-hidden="true" />
              {t("seoSaveButton")}
            </button>
            <SaveFeedback result={saveResult} />
          </div>
        </section>
      ) : null}
    </>
  );
}
