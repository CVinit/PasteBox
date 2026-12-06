import { Ban, CheckCircle2, RotateCcw } from "lucide-react";
import type { Report } from "../../api";
import type { AdminData, Translate } from "../../types";
import { adminStatusLabel, providerLabel } from "./adminLabels";

export function AdminQueuesSection({
  adminData,
  busy,
  t,
  runCleanup,
  adminRetryScan,
  adminResolveReport,
  adminReplayWebhook,
}: {
  adminData: AdminData;
  busy: boolean;
  t: Translate;
  runCleanup: () => Promise<void>;
  adminRetryScan: (attachmentId: string) => Promise<void>;
  adminResolveReport: (
    report: Report,
    status: "resolved" | "dismissed",
  ) => Promise<void>;
  adminReplayWebhook: (eventId: string) => Promise<void>;
}) {
  return (
    <>
      <div className="button-row admin-command-row">
        <button type="button" disabled={busy} onClick={() => void runCleanup()}>
          <RotateCcw size={16} aria-hidden="true" />
          {t("runCleanup")}
        </button>
      </div>
      <section className="admin-section admin-section--wide">
        <h3>{t("queues")}</h3>
        <div className="queue-summary-grid">
          <article className="list-card">
            <strong>{t("scanJobs")}</strong>
            <span>{adminData.queues?.scanJobs.length ?? 0}</span>
          </article>
          <article className="list-card">
            <strong>{t("scanFailures")}</strong>
            <span>{adminData.queues?.scanFailures.length ?? 0}</span>
          </article>
          <article className="list-card">
            <strong>{t("cleanupJobs")}</strong>
            <span>{adminData.queues?.cleanupJobs.length ?? 0}</span>
          </article>
          <article className="list-card">
            <strong>{t("cleanupFailures")}</strong>
            <span>{adminData.queues?.cleanupFailures.length ?? 0}</span>
          </article>
          <article className="list-card">
            <strong>{t("failedJobs")}</strong>
            <span>{adminData.queues?.failedJobs.length ?? 0}</span>
          </article>
          <article className="list-card">
            <strong>{t("queuedMails")}</strong>
            <span>{adminData.queues?.queuedMails.length ?? 0}</span>
          </article>
          <article className="list-card">
            <strong>{t("failedMails")}</strong>
            <span>{adminData.queues?.failedMails.length ?? 0}</span>
          </article>
        </div>
        {(adminData.queues?.scanJobs ?? []).slice(0, 8).map((job) => (
          <article className="list-card" key={job.id}>
            <div>
              <strong>
                {t("scanJobs")} ({job.targetId})
              </strong>
              <span>
                {adminStatusLabel(job.status, t)} · {job.attempts}{" "}
                {t("attempts")}
              </span>
              {job.error ? (
                <span className="queue-error-detail">{job.error}</span>
              ) : null}
            </div>
            <button
              type="button"
              disabled={busy}
              onClick={() => void adminRetryScan(job.targetId)}
            >
              <RotateCcw size={16} aria-hidden="true" />
              {t("retryScanNow")}
            </button>
          </article>
        ))}
        {(adminData.queues?.scanFailures ?? []).slice(0, 8).map((job) => (
          <article className="list-card" key={job.id}>
            <div>
              <strong>
                {t("scanFailures")} ({job.targetId})
              </strong>
              <span>
                {adminStatusLabel(job.status, t)} · {job.attempts}{" "}
                {t("attempts")}
              </span>
              {job.error ? (
                <span className="queue-error-detail">{job.error}</span>
              ) : null}
            </div>
            <button
              type="button"
              disabled={busy}
              onClick={() => void adminRetryScan(job.targetId)}
            >
              <RotateCcw size={16} aria-hidden="true" />
              {t("retryScanNow")}
            </button>
          </article>
        ))}
        {(adminData.queues?.failedJobs ?? [])
          .filter((job) => job.kind !== "scan_failed")
          .slice(0, 8)
          .map((job) => (
            <article className="list-card" key={job.id}>
              <div>
                <strong>
                  {job.kind} ({job.targetId})
                </strong>
                <span>
                  {adminStatusLabel(job.status, t)} · {job.attempts}{" "}
                  {t("attempts")}
                </span>
                {job.error ? (
                  <span className="queue-error-detail">{job.error}</span>
                ) : null}
              </div>
              {job.kind === "scan" ? (
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => void adminRetryScan(job.targetId)}
                >
                  <RotateCcw size={16} aria-hidden="true" />
                  {t("retryScanNow")}
                </button>
              ) : null}
            </article>
          ))}
        {(adminData.queues?.failedMails ?? []).slice(0, 5).map((mail) => (
          <article className="list-card" key={mail.id}>
            <div>
              <strong>{mail.subject}</strong>
              <span>
                {mail.to} · {adminStatusLabel(mail.status, t)} · {mail.attempts}{" "}
                {t("attempts")}
              </span>
              {mail.lastError ? <span>{mail.lastError}</span> : null}
            </div>
          </article>
        ))}
        {(adminData.queues?.reports ?? []).slice(0, 5).map((report) => (
          <article className="list-card" key={report.id}>
            <div>
              <strong>{report.target}</strong>
              <span>
                {adminStatusLabel(report.status, t)} · {report.reason}
              </span>
            </div>
            <div className="button-row compact">
              <button
                type="button"
                onClick={() => void adminResolveReport(report, "resolved")}
                disabled={report.status === "resolved"}
              >
                <CheckCircle2 size={16} aria-hidden="true" />
                {t("resolve")}
              </button>
              <button
                type="button"
                onClick={() => void adminResolveReport(report, "dismissed")}
                disabled={report.status === "dismissed"}
              >
                <Ban size={16} aria-hidden="true" />
                {t("dismiss")}
              </button>
            </div>
          </article>
        ))}
      </section>
      <section className="admin-section admin-section--compact">
        <h3>{t("webhooks")}</h3>
        {adminData.webhookEvents.slice(0, 5).map((event) => (
          <article className="list-card" key={event.id}>
            <div>
              <strong>{event.eventType}</strong>
              <span>
                {providerLabel(event.provider, t)} · {event.targetId}
              </span>
            </div>
            <button
              type="button"
              onClick={() => void adminReplayWebhook(event.id)}
            >
              <RotateCcw size={16} aria-hidden="true" />
              {t("replay")}
            </button>
          </article>
        ))}
      </section>
    </>
  );
}
