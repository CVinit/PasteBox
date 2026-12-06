import { Trash2 } from "lucide-react";
import { AdminSelect } from "../../AdminSelect";
import type { ManagedSecretPatch } from "../../api";
import type { SaveResult, SizeUnit, TimeUnit, Translate } from "../../types";
import {
  formatUnitValue,
  sizeUnitFactor,
  sizeUnits,
  timeUnitFactor,
  timeUnits,
} from "./adminLabels";

export function AdminSizeField({
  label,
  valueBytes,
  minBytes,
  unit,
  t,
  onChangeBytes,
  onUnitChange,
}: {
  label: string;
  valueBytes: number;
  minBytes: number;
  unit: SizeUnit;
  t: (key: string) => string;
  onChangeBytes: (value: number) => void;
  onUnitChange: (unit: SizeUnit) => void;
}) {
  const factor = sizeUnitFactor(unit);
  const min = minBytes > 0 ? minBytes / factor : 0;
  return (
    <label className="field-row field-row--unit">
      <span>{label}</span>
      <div className="unit-input">
        <input
          min={min}
          step={unit === "KB" ? 1 : 0.01}
          type="number"
          value={formatUnitValue(valueBytes, factor)}
          onChange={(event) =>
            onChangeBytes(Math.round(Number(event.target.value) * factor))
          }
        />
        <AdminSelect
          label={`${label} ${t("unit")}`}
          value={unit}
          onChange={onUnitChange}
          options={sizeUnits.map((item) => ({
            value: item,
            label: t(`unit${item}`),
          }))}
        />
      </div>
    </label>
  );
}

export function AdminTimeField({
  label,
  valueSeconds,
  minSeconds,
  unit,
  t,
  onChangeSeconds,
  onUnitChange,
}: {
  label: string;
  valueSeconds: number;
  minSeconds: number;
  unit: TimeUnit;
  t: (key: string) => string;
  onChangeSeconds: (value: number) => void;
  onUnitChange: (unit: TimeUnit) => void;
}) {
  const factor = timeUnitFactor(unit);
  const min = minSeconds > 0 ? minSeconds / factor : 0;
  return (
    <label className="field-row field-row--unit">
      <span>{label}</span>
      <div className="unit-input">
        <input
          min={min}
          step={unit === "seconds" ? 1 : 0.1}
          type="number"
          value={formatUnitValue(valueSeconds, factor)}
          onChange={(event) =>
            onChangeSeconds(Math.round(Number(event.target.value) * factor))
          }
        />
        <AdminSelect
          label={`${label} ${t("unit")}`}
          value={unit}
          onChange={onUnitChange}
          options={timeUnits.map((item) => ({
            value: item,
            label: t(`unit${item}`),
          }))}
        />
      </div>
    </label>
  );
}

export function AdminNumberField({
  label,
  value,
  min,
  step,
  unitLabel,
  onChange,
}: {
  label: string;
  value: number;
  min: number;
  step?: number;
  unitLabel: string;
  onChange: (value: number) => void;
}) {
  return (
    <label className="field-row field-row--unit">
      <span>{label}</span>
      <div className="unit-input unit-input--suffix">
        <input
          min={min}
          step={step}
          type="number"
          value={value}
          onChange={(event) => onChange(Number(event.target.value))}
        />
        <span className="field-unit-label">{unitLabel}</span>
      </div>
    </label>
  );
}

export function SaveFeedback({ result }: { result?: SaveResult }) {
  return result ? (
    <p
      className={`save-feedback${result.error ? " save-feedback--error" : ""}`}
      role={result.error ? "alert" : "status"}
    >
      {result.text}
    </p>
  ) : null;
}

export function ManagedTextField({
  label,
  value,
  type = "text",
  onChange,
}: {
  label: string;
  value: string;
  type?: "text" | "url" | "email";
  onChange: (value: string) => void;
}) {
  return (
    <label className="field-row">
      <span>{label}</span>
      <input
        type={type}
        value={value}
        onChange={(event) => onChange(event.target.value)}
      />
    </label>
  );
}

export function ManagedSecretField({
  label,
  name,
  configured,
  draft,
  t,
  onChange,
}: {
  label: string;
  name: keyof ManagedSecretPatch;
  configured: boolean;
  draft: ManagedSecretPatch;
  t: (key: string) => string;
  onChange: (name: keyof ManagedSecretPatch, value: string | undefined) => void;
}) {
  return (
    <div className="field-row managed-secret-field">
      <span>
        {label} · {configured ? t("secretConfigured") : t("secretMissing")}
      </span>
      <div className="managed-secret-input">
        <input
          autoComplete="new-password"
          type="password"
          value={draft[name] ?? ""}
          placeholder={configured ? t("secretKeepPlaceholder") : ""}
          aria-label={label}
          onChange={(event) => onChange(name, event.target.value || undefined)}
        />
        <button
          aria-label={t("clearSecret")}
          title={t("clearSecret")}
          type="button"
          onClick={() => onChange(name, "")}
        >
          <Trash2 size={16} aria-hidden="true" />
        </button>
      </div>
    </div>
  );
}
