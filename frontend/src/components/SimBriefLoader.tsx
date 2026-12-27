"use client";

import { AirlineLogo } from "@/components/AirlineLogo";

export const LOADER_STEPS = [
  "Consultando meteorologia ao vivo (NOAA METAR & TAF)",
  "Amostrando ventos em altitude (250 hPa / FL340)",
  "Selecionando pistas ideais pelo vento real",
  "Calculando combustível ICAO e limites de peso",
  "Montando mapa da rota, velocidades e flaps",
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

  const radius = 26;
  const circumference = 2 * Math.PI * radius;
  const strokeOffset = circumference - (Math.min(100, progressPct) / 100) * circumference;

  return (
    <div
      className="loader-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="loader-route-title"
    >
      <div className="loader-sheet liquid-glass">
        {/* Iconic SimBrief rounded-square circular progress ring */}
        <div className="simbrief-spinner-wrap">
          <div className="simbrief-spinner-box">
            <svg viewBox="0 0 64 64" width="54" height="54" className="simbrief-ring-svg">
              <circle
                cx="32"
                cy="32"
                r={radius}
                fill="none"
                stroke="rgba(255,255,255,0.14)"
                strokeWidth="5"
              />
              <circle
                cx="32"
                cy="32"
                r={radius}
                fill="none"
                stroke="#f5f5f7"
                strokeWidth="5"
                strokeLinecap="round"
                strokeDasharray={circumference}
                strokeDashoffset={strokeOffset}
                transform="rotate(-90 32 32)"
                className="simbrief-ring-progress"
              />
            </svg>
            <span className="simbrief-ring-pct mono">{progressPct}%</span>
          </div>
        </div>

        <div className="loader-header-center">
          <div className="loader-route-row">
            {airline && <AirlineLogo airline={airline} size={22} />}
            <h2 id="loader-route-title" className="mono">
              {origin} → {destination}
            </h2>
          </div>
          <p className="loader-sub">
            {airline ? `${airline} · ${aircraft}` : aircraft} — Gerando Plano de Voo (OFP)
          </p>
        </div>

        <div className="loader-meta mono">
          <span>{statusText}</span>
          <span>AIRAC 2613</span>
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
