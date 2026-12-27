"use client";

import { Radio } from "lucide-react";

export const LOADER_STEPS = [
  "Consultando NOAA AWC (METAR & TAF ao vivo)",
  "Amostrando ventos em altitude 250 hPa (FL340)",
  "Calculando vento de proa/través, DA e pistas ativas",
  "Aplicando política de combustível ICAO e O&B",
  "Gerando V-Speeds dinâmicas, flaps e TOD",
];

interface SimBriefLoaderProps {
  visible: boolean;
  origin: string;
  destination: string;
  aircraft: string;
  airline: string;
  activeStep: number;
  progressPct: number;
  statusText: string;
}

export function SimBriefLoader({
  visible,
  origin,
  destination,
  aircraft,
  airline,
  activeStep,
  progressPct,
  statusText,
}: SimBriefLoaderProps) {
  if (!visible) return null;

  return (
    <div
      className="loader-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="loader-route-title"
    >
      <div className="loader-sheet liquid-glass">
        <div className="loader-kicker mono">
          <Radio size={11} />
          <span>DISPATCH ENGINE · LIVE TELEMETRY</span>
        </div>
        <h2 id="loader-route-title" className="mono">
          {origin} → {destination}
        </h2>
        <p className="loader-sub">
          {airline ? `${airline} · ${aircraft}` : aircraft} — Compilando Operational Flight Plan
        </p>

        <div className="loader-meta mono">
          <span>{statusText}</span>
          <span>{progressPct}%</span>
        </div>
        <div className="loader-track">
          <div className="loader-fill" style={{ width: `${progressPct}%` }} />
        </div>

        <ul className="loader-steps">
          {LOADER_STEPS.map((label, idx) => {
            const state =
              progressPct >= 100 || idx < activeStep
                ? "done"
                : idx === activeStep
                ? "active"
                : "";
            return (
              <li key={label} className={state}>
                <span className="step-indicator" aria-hidden="true" />
                <span>{label}</span>
              </li>
            );
          })}
        </ul>
      </div>
    </div>
  );
}
