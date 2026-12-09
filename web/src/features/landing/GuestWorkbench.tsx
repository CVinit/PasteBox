import { useEffect, useId, useMemo, useRef, useState } from "react";
import { Ban, Link2, RotateCcw, UploadCloud } from "lucide-react";
import {
  client,
  formatBytes,
  formatDuration,
  type ApiError,
  type GuestUploadConfig,
  type TransferItemInput,
} from "../../api";
import { copyFor } from "../../i18n/copy";
import { byteSize, guestWorkbenchCopy } from "../../i18n/guestCopy";
import { fillCopy, transferCopyFor } from "../../i18n/transferCopy";
import {
  useTextSend,
  useTransferQueue,
  type TextSendAdapter,
  type TransferQueue,
  type TransferQueueAdapter,
  type TransferQueueShare,
} from "../../transferQueue";
import {
  defaultSendSettings,
  type Locale,
  type SendLimits,
  type SendMode,
  type SendSettings,
} from "../../types";
import { TurnstileWidget } from "../shared/TurnstileWidget";
import {
  SendModeTabs,
  SendQueueList,
  SendSettingsFields,
  SendShareResult,
} from "../shared/TransferControls";
import {
  checkSendLimits,
  clampExpirySeconds,
  expiryOptionsFor,
  sendLimitCopy,
  sendQueueStatus,
  sendZoneLabel,
  shareFromTransfer,
  stageOneImage,
  textSendStatus,
} from "../shared/transferHelpers";

type GuestSendOptions = {
  tokenRef: { current: string };
  turnstileToken?: string;
  expiresInSeconds: number;
  password: string;
  claimQuota: number;
  burnAfterReading: boolean;
  title?: string;
  text?: string;
};

// createGuestSend creates one guest transfer and remembers the guest token the
// rest of the send needs. Both guest send shapes (files and text) go through it,
// so they cannot drift in which credentials they carry.
async function createGuestSend(
  options: GuestSendOptions,
  items: TransferItemInput[],
  idempotencyKey: string,
): Promise<string> {
  const created = await client.createGuestTransfer({
    guestToken: options.tokenRef.current || undefined,
    turnstileToken: options.turnstileToken || undefined,
    idempotencyKey,
    expiresInSeconds: options.expiresInSeconds,
    password: options.password,
    claimQuota: options.claimQuota,
    burnAfterReading: options.burnAfterReading,
    title: options.title?.trim() || undefined,
    text: options.text,
    items,
  });
  options.tokenRef.current = created.guestToken;
  return created.transfer.id;
}

// publishGuestSend publishes one guest transfer and returns what the success
// panel shows.
async function publishGuestSend(
  tokenRef: { current: string },
  transferId: string,
): Promise<TransferQueueShare> {
  const published = await client.publishGuestTransfer(
    transferId,
    tokenRef.current,
  );
  return shareFromTransfer(published.transfer);
}

// guestTransferQueueAdapter wires one guest send area to the transfer endpoints,
// so file mode and image mode upload, publish and cancel identically.
function guestTransferQueueAdapter(
  options: GuestSendOptions,
): TransferQueueAdapter {
  return {
    create: (manifest, idempotencyKey) =>
      createGuestSend(options, manifest, idempotencyKey),
    upload: async (transferId, itemId, file, onProgress, signal) => {
      await client.uploadGuestTransferItem(
        transferId,
        itemId,
        file,
        options.tokenRef.current,
        onProgress,
        { signal },
      );
    },
    publish: (transferId) => publishGuestSend(options.tokenRef, transferId),
    cancel: async (transferId) => {
      await client.cancelGuestTransfer(transferId, options.tokenRef.current);
    },
  };
}

// guestTextTransferAdapter sends text as the content of one transfer: no files
// to upload, just create and publish under the same credentials.
function guestTextTransferAdapter(options: GuestSendOptions): TextSendAdapter {
  return {
    create: (idempotencyKey) => createGuestSend(options, [], idempotencyKey),
    publish: (transferId) => publishGuestSend(options.tokenRef, transferId),
  };
}

export function GuestWorkbench({
  config,
  locale,
  maxClaimQuota,
  turnstileSiteKey = "",
  initialMode = "file",
  initialBurnAfterReading = false,
}: {
  config: GuestUploadConfig;
  locale: Locale;
  maxClaimQuota: number;
  turnstileSiteKey?: string;
  initialMode?: SendMode;
  initialBurnAfterReading?: boolean;
}) {
  const labels = guestWorkbenchCopy[locale] ?? guestWorkbenchCopy.en;
  const transferLabels = transferCopyFor(locale);
  const t = useMemo(() => copyFor(locale), [locale]);
  // The guest send settings live next to the files: expiry stays inside the
  // guest retention and the optional password protects whatever gets sent.
  const [sendExpirySeconds, setSendExpirySeconds] = useState(
    config.retentionSeconds,
  );
  const [sendPassword, setSendPassword] = useState("");
  // One anonymous claim is granted by default, matching the server, and the
  // count is a slot count rather than a recipient list.
  const [sendClaimQuota, setSendClaimQuota] = useState(1);
  // Burning is off unless the guest asks for it, exactly like an account send.
  const [sendBurnAfterReading, setSendBurnAfterReading] = useState(
    initialBurnAfterReading,
  );
  useEffect(() => {
    setSendExpirySeconds((current) =>
      clampExpirySeconds(current, config.retentionSeconds),
    );
  }, [config.retentionSeconds]);
  const expiryOptions = useMemo(
    () => expiryOptionsFor(config.retentionSeconds, sendExpirySeconds, t),
    [config.retentionSeconds, sendExpirySeconds, t],
  );
  const [mode, setMode] = useState<SendMode>(initialMode);
  useEffect(() => {
    setMode(initialMode);
    setSendBurnAfterReading(initialBurnAfterReading);
  }, [initialMode, initialBurnAfterReading]);
  const [title, setTitle] = useState("");
  const [text, setText] = useState("");
  const guestTokenRef = useRef("");
  const [guestTurnstileToken, setGuestTurnstileToken] = useState("");
  const [status, setStatus] = useState("");
  const [limitMessage, setLimitMessage] = useState("");
  const fileInputId = useId();
  const imageInputId = useId();
  // Every guest send is the same transfer flow as the account one, so all three
  // modes share one behaviour for progress, retry and publish. The guest token
  // lives in a ref because one send spans several requests.
  const guestFileAdapter = useMemo<TransferQueueAdapter>(
    () =>
      guestTransferQueueAdapter({
        tokenRef: guestTokenRef,
        turnstileToken: guestTurnstileToken,
        expiresInSeconds: sendExpirySeconds,
        password: sendPassword,
        claimQuota: sendClaimQuota,
        burnAfterReading: sendBurnAfterReading,
      }),
    [
      guestTurnstileToken,
      sendExpirySeconds,
      sendPassword,
      sendClaimQuota,
      sendBurnAfterReading,
    ],
  );
  const guestImageAdapter = useMemo<TransferQueueAdapter>(
    () =>
      guestTransferQueueAdapter({
        tokenRef: guestTokenRef,
        turnstileToken: guestTurnstileToken,
        expiresInSeconds: sendExpirySeconds,
        password: sendPassword,
        claimQuota: sendClaimQuota,
        burnAfterReading: sendBurnAfterReading,
        title,
      }),
    [
      guestTurnstileToken,
      sendExpirySeconds,
      sendPassword,
      sendClaimQuota,
      sendBurnAfterReading,
      title,
    ],
  );
  const guestTextAdapter = useMemo<TextSendAdapter>(
    () =>
      guestTextTransferAdapter({
        tokenRef: guestTokenRef,
        turnstileToken: guestTurnstileToken,
        expiresInSeconds: sendExpirySeconds,
        password: sendPassword,
        claimQuota: sendClaimQuota,
        burnAfterReading: sendBurnAfterReading,
        title,
        text,
      }),
    [
      guestTurnstileToken,
      sendExpirySeconds,
      sendPassword,
      sendClaimQuota,
      sendBurnAfterReading,
      title,
      text,
    ],
  );
  const guestFileQueue = useTransferQueue(guestFileAdapter);
  const guestImageQueue = useTransferQueue(guestImageAdapter);
  const guestText = useTextSend(guestTextAdapter);
  const guestLimits = useMemo<SendLimits>(
    () => ({
      singleFileBytes: config.singleFileBytes,
      singlePasteBytes: config.singlePasteBytes,
      attachmentsPerPasteLimit: config.attachmentsPerPasteLimit,
    }),
    [
      config.singleFileBytes,
      config.singlePasteBytes,
      config.attachmentsPerPasteLimit,
    ],
  );
  const textBytes = byteSize(text);

  // Switching modes keeps every draft: staged files, a staged image and the
  // typed text all stay where they were, so a switch cannot lose work.
  function switchSendMode(nextMode: SendMode) {
    setMode(nextMode);
    setStatus("");
  }

  function showLimit(message: string) {
    setLimitMessage(message);
  }

  // Text mode sends the body as the content of its own transfer, so it gets the
  // same link, pickup code and expiry as a file send.
  function sendGuestText() {
    if (!config.enabled) {
      setStatus(labels.disabled);
      return;
    }
    if (text.trim() === "") {
      setStatus(labels.missingText);
      return;
    }
    if (textBytes > config.singleTextBytes) {
      showLimit(labels.overText);
      return;
    }
    setStatus("");
    void guestText.send(`${title}\u0000${text}`);
  }

  // The guest file queue declares every file up front, so the share only
  // appears once the whole manifest landed.
  function stageGuestFiles(files: File[]) {
    if (files.length === 0) return;
    if (!config.enabled) {
      setStatus(labels.disabled);
      return;
    }
    const violation = checkSendLimits(guestFileQueue.items, files, guestLimits);
    if (violation) {
      const message = sendLimitCopy(violation, transferLabels);
      // Running out of room is the guest upgrade prompt; too many files is a
      // plain status, because signing in is not the fix for it.
      if (violation === "count") {
        setStatus(message);
      } else {
        showLimit(message);
      }
      return;
    }
    if (!guestFileQueue.addFiles(files)) {
      setStatus(transferLabels.manifestFrozen);
      return;
    }
    setStatus("");
  }

  // Image mode sends one image; the shared helper decides whether a pick
  // replaces a draft, starts over, or has to be refused. Running out of room is
  // the guest upgrade prompt, so that one case opens the modal.
  async function stageGuestImage(files: File[]) {
    if (!config.enabled) {
      setStatus(labels.disabled);
      return;
    }
    const result = await stageOneImage(
      guestImageQueue,
      files[0],
      guestLimits,
      transferLabels,
    );
    if (result.kind === "limit") {
      showLimit(result.message);
    } else if (result.kind === "error") {
      setStatus(result.message);
    } else if (result.kind === "staged") {
      setStatus("");
    }
  }

  // A cancel only claims success when the server confirmed it dropped the draft.
  async function cancelGuestSend(queue: TransferQueue) {
    const canceled = await queue.cancel();
    setStatus(canceled ? transferLabels.canceled : transferLabels.failed);
  }

  const activeQueue = mode === "image" ? guestImageQueue : guestFileQueue;
  const guestStatusText = sendQueueStatus(
    activeQueue.phase,
    activeQueue.counts,
    activeQueue.error,
    transferLabels,
  );
  const guestTextStatusText = textSendStatus(
    guestText.phase,
    guestText.error,
    transferLabels,
  );
  const guestTextShare = guestText.phase === "sent" ? guestText.share : null;

  async function copyGuestText(value: string, message = labels.copied) {
    if (!value) return;
    try {
      await navigator.clipboard?.writeText(value);
      setStatus(message);
    } catch {
      setStatus(value);
    }
  }

  const activePanelId = `guest-panel-${mode}`;
  const activeTabId = `guest-tab-${mode}`;
  const modalTitleId = "guest-limit-modal-title";
  const workbenchPasteRef = useRef({
    stageGuestImage,
    stageGuestFiles,
    switchSendMode,
    setText,
  });
  workbenchPasteRef.current = {
    stageGuestImage,
    stageGuestFiles,
    switchSendMode,
    setText,
  };

  useEffect(() => {
    function handleWindowPaste(event: ClipboardEvent) {
      const target = event.target instanceof HTMLElement ? event.target : null;
      if (
        target &&
        (target.tagName === "INPUT" ||
          target.tagName === "TEXTAREA" ||
          target.tagName === "SELECT" ||
          target.isContentEditable)
      ) {
        return;
      }
      if (target?.closest(".guest-workbench-panel")) return;
      const clipboard = event.clipboardData;
      if (!clipboard) return;
      const files = Array.from(clipboard.files);
      if (files.length > 0) {
        event.preventDefault();
        if (files.length === 1 && files[0].type.startsWith("image/")) {
          workbenchPasteRef.current.switchSendMode("image");
          void workbenchPasteRef.current.stageGuestImage(files);
        } else {
          workbenchPasteRef.current.switchSendMode("file");
          workbenchPasteRef.current.stageGuestFiles(files);
        }
        return;
      }
      const pastedText = clipboard.getData("text/plain");
      if (pastedText && pastedText.trim() !== "") {
        event.preventDefault();
        workbenchPasteRef.current.switchSendMode("text");
        workbenchPasteRef.current.setText(pastedText);
      }
    }
    window.addEventListener("paste", handleWindowPaste);
    return () => window.removeEventListener("paste", handleWindowPaste);
  }, []);

  const currentUsedBytes =
    mode === "text"
      ? textBytes
      : activeQueue.items.reduce((sum, item) => sum + item.file.size, 0);

  return (
    <div className="guest-workbench" aria-label={labels.hint}>
      <div className="guest-workbench-head">
        <SendModeTabs
          ariaLabel="PasteBox"
          className="guest-workbench-tabs"
          idPrefix="guest"
          mode={mode}
          onSelect={switchSendMode}
          labels={transferLabels}
        />
        <span className="guest-capacity-meter">
          {formatBytes(currentUsedBytes)} /{" "}
          {formatBytes(config.singlePasteBytes)}
        </span>
      </div>
      <div
        aria-labelledby={activeTabId}
        className="guest-workbench-panel"
        id={activePanelId}
        onPaste={(event) => {
          const pasted = Array.from(event.clipboardData.files);
          if (pasted.length === 0) return;
          if (mode === "image") {
            void stageGuestImage(pasted);
          } else if (mode === "file") {
            stageGuestFiles(pasted);
          }
        }}
        role="tabpanel"
      >
        {mode !== "file" ? (
          <input
            aria-label={labels.titlePlaceholder}
            className="guest-title-input"
            value={title}
            onChange={(event) => setTitle(event.target.value)}
            placeholder={labels.titlePlaceholder}
          />
        ) : null}
        {mode === "text" ? (
          <div className="guest-field guest-field--text">
            <textarea
              aria-label={transferLabels.modeText}
              value={text}
              onChange={(event) => setText(event.target.value)}
              placeholder={labels.textPlaceholder}
            />
            <small className="guest-limit-note">
              {labels.textLimit}: {formatBytes(config.singleTextBytes)}
            </small>
          </div>
        ) : mode === "image" ? (
          <>
            <label
              aria-disabled={!guestImageQueue.canStage}
              className={`guest-upload-box ${guestImageQueue.canStage ? "" : "guest-upload-box--locked"}`}
              htmlFor={imageInputId}
              onDragOver={(event) => event.preventDefault()}
              onDrop={(event) => {
                event.preventDefault();
                void stageGuestImage(Array.from(event.dataTransfer.files));
              }}
            >
              <UploadCloud size={22} aria-hidden="true" />
              <strong>
                {guestImageQueue.items[0]?.file.name ??
                  transferLabels.chooseImage}
              </strong>
              <span>
                {guestImageQueue.canStage
                  ? transferLabels.dropImageHint
                  : sendZoneLabel(guestImageQueue.phase, transferLabels)}
              </span>
              <input
                accept="image/*"
                className="visually-hidden-file-input"
                disabled={!guestImageQueue.canStage}
                id={imageInputId}
                type="file"
                onChange={(event) => {
                  const files = Array.from(event.target.files ?? []);
                  event.target.value = "";
                  void stageGuestImage(files);
                }}
              />
              <small className="guest-limit-note">
                {labels.fileLimit}: {formatBytes(config.singleFileBytes)}
              </small>
            </label>
            <SendQueueList
              canRemove={guestImageQueue.canStage}
              items={guestImageQueue.items}
              labels={transferLabels}
              onRemove={guestImageQueue.removeFile}
            />
          </>
        ) : (
          <>
            <label
              aria-disabled={!guestFileQueue.canStage}
              className={`guest-upload-box ${guestFileQueue.canStage ? "" : "guest-upload-box--locked"}`}
              htmlFor={fileInputId}
              onDragOver={(event) => event.preventDefault()}
              onDrop={(event) => {
                event.preventDefault();
                stageGuestFiles(Array.from(event.dataTransfer.files));
              }}
            >
              <UploadCloud size={22} aria-hidden="true" />
              <strong>{transferLabels.chooseFiles}</strong>
              <span>
                {guestFileQueue.canStage
                  ? transferLabels.dropFilesHint
                  : sendZoneLabel(guestFileQueue.phase, transferLabels)}
              </span>
              <input
                className="visually-hidden-file-input"
                disabled={!guestFileQueue.canStage}
                id={fileInputId}
                multiple
                type="file"
                onChange={(event) => {
                  const files = Array.from(event.target.files ?? []);
                  event.target.value = "";
                  stageGuestFiles(files);
                }}
              />
              <small className="guest-limit-note">
                {labels.fileLimit}: {formatBytes(config.singleFileBytes)}
              </small>
            </label>
            <SendQueueList
              canRemove={guestFileQueue.canStage}
              items={guestFileQueue.items}
              labels={transferLabels}
              onRemove={guestFileQueue.removeFile}
            />
          </>
        )}
        <SendSettingsFields
          burnAfterReading={sendBurnAfterReading}
          claimQuota={sendClaimQuota}
          expiresInSeconds={sendExpirySeconds}
          expiryOptions={expiryOptions}
          labels={transferLabels}
          maxClaimQuota={maxClaimQuota}
          onBurnAfterReading={setSendBurnAfterReading}
          onClaimQuota={setSendClaimQuota}
          onExpiry={setSendExpirySeconds}
          onPassword={setSendPassword}
          password={sendPassword}
        />
        {config.requireTurnstile ? (
          turnstileSiteKey ? (
            <div className="guest-field">
              <span>{t("turnstileChallenge")}</span>
              <TurnstileWidget
                siteKey={turnstileSiteKey}
                locale={locale}
                onToken={setGuestTurnstileToken}
              />
            </div>
          ) : (
            <p className="guest-status">{t("turnstileNotConfigured")}</p>
          )
        ) : null}
      </div>
      <div className="guest-workbench-actions">
        <span className="guest-hint-text">{labels.hint}</span>
        <div className="guest-action-buttons">
          {mode === "text" ? (
            <button
              className="primary-button"
              type="button"
              onClick={sendGuestText}
              disabled={
                guestText.phase === "sending" ||
                text.trim() === "" ||
                (config.requireTurnstile && !guestTurnstileToken)
              }
            >
              <Link2 size={16} aria-hidden="true" />
              {guestText.phase === "sending"
                ? transferLabels.sendingText
                : transferLabels.sendText}
            </button>
          ) : (
            <>
              {activeQueue.canSend ? (
                <button
                  className="primary-button"
                  type="button"
                  onClick={activeQueue.start}
                  disabled={config.requireTurnstile && !guestTurnstileToken}
                >
                  <UploadCloud size={16} aria-hidden="true" />
                  {fillCopy(transferLabels.sendFiles, {
                    count: activeQueue.items.length,
                  })}
                </button>
              ) : activeQueue.canStage ? (
                <button className="primary-button" type="button" disabled>
                  <UploadCloud size={16} aria-hidden="true" />
                  {transferLabels.sendFile}
                </button>
              ) : null}
              {activeQueue.phase === "failed" ? (
                <button type="button" onClick={activeQueue.retry}>
                  <RotateCcw size={16} aria-hidden="true" />
                  {activeQueue.counts.failed > 0
                    ? transferLabels.retryFailed
                    : transferLabels.retrySend}
                </button>
              ) : null}
              {activeQueue.phase === "uploading" ||
              activeQueue.phase === "publishing" ||
              activeQueue.phase === "failed" ? (
                <button
                  type="button"
                  onClick={() => void cancelGuestSend(activeQueue)}
                >
                  <Ban size={16} aria-hidden="true" />
                  {transferLabels.cancelSend}
                </button>
              ) : null}
            </>
          )}
        </div>
      </div>
      {mode === "text" ? (
        guestTextStatusText ? (
          <p className="guest-status">{guestTextStatusText}</p>
        ) : null
      ) : guestStatusText ? (
        <p className="guest-status">{guestStatusText}</p>
      ) : null}
      {mode === "text" ? (
        guestTextShare ? (
          <SendShareResult
            copyLabel={labels.copyLink}
            labels={transferLabels}
            lineClassName="guest-status"
            locale={locale}
            onCopy={(value) => void copyGuestText(value)}
            onCopyCode={(code) =>
              void copyGuestText(code, transferLabels.pickupCodeCopied)
            }
            onReset={guestText.reset}
            resetLabel={transferLabels.newSend}
            share={guestTextShare}
            showReadyLine={false}
            wrapperClassName="guest-share-block"
          />
        ) : null
      ) : activeQueue.share ? (
        <SendShareResult
          copyLabel={labels.copyLink}
          labels={transferLabels}
          lineClassName="guest-status"
          locale={locale}
          onCopy={(value) => void copyGuestText(value)}
          onCopyCode={(code) =>
            void copyGuestText(code, transferLabels.pickupCodeCopied)
          }
          onReset={activeQueue.reset}
          resetLabel={transferLabels.newSend}
          share={activeQueue.share}
          showReadyLine={false}
          wrapperClassName="guest-share-block"
        />
      ) : null}
      {status ? <p className="guest-status">{status}</p> : null}
      {limitMessage ? (
        <div className="guest-limit-backdrop" role="presentation">
          <section
            aria-modal="true"
            aria-labelledby={modalTitleId}
            className="guest-limit-modal"
            role="dialog"
          >
            <h3 id={modalTitleId}>{labels.modalTitle}</h3>
            <p>{limitMessage}</p>
            <div className="guest-limit-actions">
              <button type="button" onClick={() => setLimitMessage("")}>
                {labels.cancel}
              </button>
              <a className="primary-button" href="/login">
                {labels.login}
              </a>
            </div>
          </section>
        </div>
      ) : null}
    </div>
  );
}
