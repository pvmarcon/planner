"use client";

import { useMemo, useState } from "react";
import { AlertTriangle, Check, Copy, Info, RefreshCw } from "lucide-react";
import type { BriefingResponse } from "@/types/aviation";

interface BriefingViewProps {
  briefing: BriefingResponse;
  onRecalculate: () => void;
  onCopyMarkdown: () => void;
  copied: boolean;
}

export function BriefingView({
  briefing: b,
  onRecalculate,
  onCopyMarkdown,
  copied,
}: BriefingViewProps) {
  const [approachAltFt, setApproachAltFt] = useState<number>(b.tod.targetAltFt || 3000);
  const [customAlt, setCustomAlt] = useState<string>("");

  const tod = useMemo(() => {
    const fl = b.route.cruise.finalFL;
    const cruiseAlt = fl * 100;
    const delta = Math.max(0, cruiseAlt - approachAltFt);
    const baseNM = Math.round((delta / 1000) * 3);
    const windCorr = Math.round((b.cruiseWind.componentKt * 0.5) / 10);
    const withDecel = Math.max(10, baseNM + windCorr + 10);
    const vs = Math.round((b.route.cruise.groundSpeed * 5) / 100) * 100;
    return { fl, delta, baseNM, windCorr, withDecel, vs, targetAltFt: approachAltFt };
  }, [b.route.cruise.finalFL, b.route.cruise.groundSpeed, b.cruiseWind.componentKt, approachAltFt]);

  const f = b.payload.fuel;
  const w = b.payload.weights;

  const weightBars = [
    { label: "ZFW", actual: w.zfwKg, max: w.mzfwKg },
    { label: "TOW", actual: w.towKg, max: w.mtowKg },
    { label: "LW", actual: w.lwKg, max: w.mlwKg },
  ];

  const fuelChips = [
    { label: "Taxi", val: `${f.taxiKg.toLocaleString("pt-BR")} kg` },
    { label: "Trip Fuel", val: `${f.tripKg.toLocaleString("pt-BR")} kg` },
    { label: "Contingency 5%", val: `${f.contingencyKg.toLocaleString("pt-BR")} kg` },
    { label: "Alternate 30m", val: `${f.alternateKg.toLocaleString("pt-BR")} kg` },
    { label: "Final Res 30m", val: `${f.finalReserveKg.toLocaleString("pt-BR")} kg` },
    ...(f.extraWxKg > 0
      ? [{ label: "Extra Wx", val: `+${f.extraWxKg.toLocaleString("pt-BR")} kg` }]
      : []),
  ];

  return (
    <section className="briefing-canvas" aria-live="polite">
      {/* OFP Banner */}
      <div className="card ofp-banner stagger-1">
        <div>
          <div className="ofp-route-line">
            <span className="mono icao-hero">{b.origin.icao}</span>
            <span className="ofp-arrow" aria-hidden="true">
              →
            </span>
            <span className="mono icao-hero">{b.destination.icao}</span>
            {b.airline && <span className="pill-outline">{b.airline}</span>}
            <span className="pill-outline mono">{b.aircraft.id}</span>
          </div>
          <p className="ofp-sub">
            {b.origin.name} → {b.destination.name} · {b.aircraft.name}
          </p>
        </div>

        <div className="ofp-actions">
          <button
            type="button"
            className="btn-secondary"
            onClick={onRecalculate}
            title="Atualizar METAR e re-sortear PAX/Cargo"
          >
            <RefreshCw size={13} />
            <span>Recalcular</span>
          </button>
          <button
            type="button"
            className="btn-primary btn-compact"
            onClick={onCopyMarkdown}
          >
            {copied ? <Check size={13} /> : <Copy size={13} />}
            <span>{copied ? "Copiado" : "Copiar OFP (MD)"}</span>
          </button>
        </div>
      </div>

      {/* Operational Alerts */}
      {b.alerts && b.alerts.length > 0 && (
        <div className="alerts-stack stagger-2">
          {b.alerts.map((a, idx) => (
            <div key={idx} className={`alert-banner alert-${a.level}`}>
              {a.level === "info" ? <Info size={15} /> : <AlertTriangle size={15} />}
              <span>{a.text}</span>
            </div>
          ))}
        </div>
      )}

      {/* cmux-style Live Weather & Winds Aloft */}
      <article className="card stagger-2" aria-labelledby="wx-heading">
        <div className="card-head">
          <h2 id="wx-heading">Meteorologia Ao Vivo &amp; Ventos em Altitude</h2>
          <span className="meta-chip mono">
            {b.originWeather.source} · {b.cruiseWind.source}
          </span>
        </div>

        <div className="wx-grid">
          <div className="wx-pane">
            <div className="wx-pane-head">
              <span className="mono wx-station">{b.originWeather.icao} · ORIG</span>
              <span className={`flt-cat mono cat-${b.originWeather.flightCategory}`}>
                {b.originWeather.flightCategory}
              </span>
            </div>
            <div className="wx-stats mono">
              {b.originWeather.tempC}°C / {b.originWeather.dewpointC}°C · QNH{" "}
              {Math.round(b.originWeather.qnhHpa)} · DA{" "}
              {b.originWeather.densityAltFt.toLocaleString("pt-BR")} ft
            </div>
            <code className="metar-terminal mono">{b.originWeather.rawMetar}</code>
          </div>

          <div className="wx-pane">
            <div className="wx-pane-head">
              <span className="mono wx-station">{b.destWeather.icao} · DEST</span>
              <span className={`flt-cat mono cat-${b.destWeather.flightCategory}`}>
                {b.destWeather.flightCategory}
              </span>
            </div>
            <div className="wx-stats mono">
              {b.destWeather.tempC}°C / {b.destWeather.dewpointC}°C · QNH{" "}
              {Math.round(b.destWeather.qnhHpa)} · DA{" "}
              {b.destWeather.densityAltFt.toLocaleString("pt-BR")} ft
            </div>
            <code className="metar-terminal mono">{b.destWeather.rawMetar}</code>
          </div>

          <div className="wx-pane">
            <div className="wx-pane-head">
              <span className="mono wx-station">ALOFT · 250 hPa</span>
              <span className="meta-chip mono">{b.cruiseWind.componentLabel}</span>
            </div>
            <div className="wx-stats mono">
              {String(b.cruiseWind.windDirDeg).padStart(3, "0")}° / {b.cruiseWind.windSpeedKt} kt ·{" "}
              {b.cruiseWind.tempC}°C
            </div>
            <p className="wx-note">
              Amostrado no ponto médio ortodrômico ({b.cruiseWind.midLat.toFixed(1)}°,{" "}
              {b.cruiseWind.midLon.toFixed(1)}°).
            </p>
          </div>
        </div>
      </article>

      {/* Card 1: Resumo da Rota */}
      <article className="card stagger-3" aria-labelledby="route-heading">
        <div className="card-head">
          <h2 id="route-heading">1. Resumo da Rota</h2>
          <span className="meta-chip mono">
            TAS {b.route.cruise.tas} kt · GS {b.route.cruise.groundSpeed} kt
          </span>
        </div>

        <div className="kpi-grid kpi-4">
          <div className="kpi-box">
            <span className="kpi-label">Distância</span>
            <span className="kpi-val mono">
              {b.route.distanceNM.toLocaleString("pt-BR")} NM
            </span>
            <span className="kpi-sub mono">
              Proa {String(b.route.bearingDeg).padStart(3, "0")}°
            </span>
          </div>

          <div className="kpi-box">
            <span className="kpi-label">Tempo Estimado (ETE)</span>
            <span className="kpi-val mono">{b.route.durationFormatted}</span>
            <span className="kpi-sub mono">{b.cruiseWind.componentLabel}</span>
          </div>

          <div className="kpi-box kpi-span-2">
            <span className="kpi-label">Nível de Cruzeiro (RVSM)</span>
            <span className="kpi-val mono t-accent">{b.route.cruise.display}</span>
            <span className="kpi-sub">{b.route.cruise.detail}</span>
          </div>
        </div>

        <div className="runway-grid">
          <div className="rwy-box">
            <div className="rwy-top">
              <span className="kpi-label">Decolagem Sugerida</span>
              <span
                className={`status-pill ${
                  b.takeoff.isShortOrWet ? "status-warn" : "status-nominal"
                }`}
              >
                {b.takeoff.conditionLabel}
              </span>
            </div>
            <div className="rwy-main">
              <span className="mono rwy-id">RWY {b.route.depRunway.runway.id}</span>
              <span className="mono rwy-len">
                {b.route.depRunway.runway.lengthM.toLocaleString("pt-BR")} m
              </span>
            </div>
            <p className="rwy-reason mono">{b.route.depRunway.reason}</p>
            {b.origin.notes && <p className="rwy-note">{b.origin.notes}</p>}
          </div>

          <div className="rwy-box">
            <div className="rwy-top">
              <span className="kpi-label">Pouso Sugerido</span>
              <span
                className={`status-pill ${
                  b.landing.isShortOrWet ? "status-warn" : "status-nominal"
                }`}
              >
                {b.landing.conditionLabel}
              </span>
            </div>
            <div className="rwy-main">
              <span className="mono rwy-id">RWY {b.route.arrRunway.runway.id}</span>
              <span className="mono rwy-len">
                {b.route.arrRunway.runway.lengthM.toLocaleString("pt-BR")} m
              </span>
            </div>
            <p className="rwy-reason mono">{b.route.arrRunway.reason}</p>
            {b.destination.notes && <p className="rwy-note">{b.destination.notes}</p>}
          </div>
        </div>
      </article>

      {/* Card 2: Cargas, Pesos & Combustível ICAO */}
      <article className="card stagger-4" aria-labelledby="payload-heading">
        <div className="card-head">
          <h2 id="payload-heading">2. Cargas, Pesos (O&amp;B) &amp; Combustível ICAO</h2>
          {b.payload.isWeightRestricted && (
            <span className="status-pill status-warn">
              Peso Reduzido ({b.payload.restrictionReason})
            </span>
          )}
        </div>

        <div className="kpi-grid kpi-4">
          <div className="kpi-box">
            <span className="kpi-label">PAX</span>
            <span className="kpi-val mono">{b.payload.pax}</span>
            <span className="kpi-sub mono">
              de {b.payload.maxPax} ({b.payload.occupancyPct}%)
            </span>
          </div>

          <div className="kpi-box">
            <span className="kpi-label">CARGO</span>
            <span className="kpi-val mono">
              {b.payload.cargoKg.toLocaleString("pt-BR")} kg
            </span>
            <span className="kpi-sub">Porão / Bagagem</span>
          </div>

          <div className="kpi-box">
            <span className="kpi-label">MEALS</span>
            <span className="kpi-val mono">{b.payload.mealsCount}x</span>
            <span className="kpi-sub">{b.payload.mealsLabel}</span>
          </div>

          <div className="kpi-box">
            <span className="kpi-label">BLOCK FUEL</span>
            <span className="kpi-val mono t-accent">{f.blockFuelFormatted}</span>
            <span className="kpi-sub mono">
              {f.blockFuelKg.toLocaleString("pt-BR")} kg
            </span>
          </div>
        </div>

        <div className="fuel-grid">
          {fuelChips.map((chip) => (
            <div key={chip.label} className="fuel-chip">
              <span className="fuel-chip-lbl">{chip.label}</span>
              <span className="fuel-chip-val mono">{chip.val}</span>
            </div>
          ))}
        </div>

        <div className="weights-grid">
          {weightBars.map((wb) => {
            const pct = Math.min(100, Math.round((wb.actual / wb.max) * 100));
            const barClass =
              wb.actual > wb.max ? "bar-danger" : pct >= 92 ? "bar-warn" : "";
            return (
              <div key={wb.label}>
                <div className="weight-head mono">
                  <span>{wb.label}</span>
                  <span>
                    {wb.actual.toLocaleString("pt-BR")} / {wb.max.toLocaleString("pt-BR")} kg ({pct}%)
                  </span>
                </div>
                <div className="bar-track">
                  <div className={`bar-fill ${barClass}`} style={{ width: `${pct}%` }} />
                </div>
              </div>
            );
          })}
        </div>
      </article>

      {/* Card 3: Decolagem, V-Speeds & Flaps */}
      <article className="card stagger-5" aria-labelledby="takeoff-heading">
        <div className="card-head">
          <h2 id="takeoff-heading">3. Decolagem, V-Speeds &amp; Flaps</h2>
          <span
            className={`status-pill ${
              b.takeoff.isShortOrWet ? "status-warn" : "status-nominal"
            }`}
          >
            {b.takeoff.conditionLabel}
          </span>
        </div>

        <div className="vspeeds-grid">
          <div className="vspeed-card">
            <span className="kpi-label">Flap / Empuxo</span>
            <span className="mono vspeed-flap">{b.takeoff.flapPosition}</span>
            <span className="kpi-sub">{b.takeoff.thrustSetting}</span>
          </div>
          <div className="vspeed-card">
            <span className="kpi-label">V1</span>
            <span className="mono vspeed-num">{b.takeoff.v1Kt} kt</span>
          </div>
          <div className="vspeed-card">
            <span className="kpi-label">VR</span>
            <span className="mono vspeed-num t-accent">{b.takeoff.vrKt} kt</span>
          </div>
          <div className="vspeed-card">
            <span className="kpi-label">V2</span>
            <span className="mono vspeed-num">{b.takeoff.v2Kt} kt</span>
          </div>
        </div>

        <p className="section-note">{b.takeoff.notes}</p>

        <div className="table-wrap">
          <table className="data-table">
            <thead>
              <tr>
                <th>IAS / Momento</th>
                <th>Posição</th>
                <th>Procedimento</th>
              </tr>
            </thead>
            <tbody>
              {b.takeoff.retraction.map((s) => (
                <tr key={s.ias}>
                  <td className="mono">{s.ias}</td>
                  <td className="mono">
                    <strong>{s.flap}</strong>
                  </td>
                  <td className="cell-muted">{s.note}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </article>

      {/* Card 4: Aproximação, Flaps & Frenagem */}
      <article className="card stagger-5" aria-labelledby="landing-heading">
        <div className="card-head">
          <h2 id="landing-heading">4. Aproximação, Flaps &amp; Frenagem</h2>
          <span
            className={`status-pill ${
              b.landing.isShortOrWet ? "status-warn" : "status-nominal"
            }`}
          >
            {b.landing.conditionLabel}
          </span>
        </div>

        <div className="landing-strip">
          <div className="landing-item">
            <span className="kpi-label">VREF</span>
            <span className="mono cfg-num">{b.landing.vrefKt} kt</span>
          </div>
          <div className="landing-item">
            <span className="kpi-label">VAPP (c/ Vento)</span>
            <span className="mono cfg-num t-accent">
              {b.landing.vappKt} kt (+{b.landing.windAddKt})
            </span>
          </div>
          <div className="landing-item">
            <span className="kpi-label">AUTOBRAKE</span>
            <span className="mono cfg-num t-orange">{b.landing.autobrake}</span>
          </div>
          <div className="landing-item">
            <span className="kpi-label">Reverso</span>
            <span className="cfg-desc">{b.landing.reverse}</span>
          </div>
        </div>

        <div className="table-wrap">
          <table className="data-table">
            <thead>
              <tr>
                <th>Distância</th>
                <th>IAS Alvo</th>
                <th>Flaps</th>
                <th>Gear</th>
                <th>Procedimento</th>
              </tr>
            </thead>
            <tbody>
              {b.landing.steps.map((s) => (
                <tr key={s.distNM}>
                  <td className="mono">
                    <strong>{s.distNM}</strong>
                  </td>
                  <td className="mono">{s.ias}</td>
                  <td className="mono">
                    <strong>{s.flap}</strong>
                  </td>
                  <td>
                    {s.gear === "GEAR DOWN" ? (
                      <span className="gear-badge mono">GEAR DOWN</span>
                    ) : (
                      <span className="mono">{s.gear}</span>
                    )}
                  </td>
                  <td className="cell-muted">{s.note}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </article>

      {/* Card 5: Cálculo Manual de TOD (Apple Segmented Control) */}
      <article className="card stagger-5" aria-labelledby="tod-heading">
        <div className="card-head">
          <h2 id="tod-heading">5. Cálculo Manual de TOD (Regra 3x + Vento)</h2>
          <span className="meta-chip mono">ΔALT ÷ 1000 × 3</span>
        </div>

        <div className="tod-bar">
          <span className="kpi-label">Altitude de Aproximação (IAF)</span>
          <div className="tod-controls">
            <div className="apple-segmented" role="group" aria-label="Altitude de aproximação">
              <button
                type="button"
                className={`seg-btn ${approachAltFt === 3000 && !customAlt ? "active" : ""}`}
                onClick={() => {
                  setApproachAltFt(3000);
                  setCustomAlt("");
                }}
              >
                3.000 ft
              </button>
              <button
                type="button"
                className={`seg-btn ${approachAltFt === 5000 && !customAlt ? "active" : ""}`}
                onClick={() => {
                  setApproachAltFt(5000);
                  setCustomAlt("");
                }}
              >
                5.000 ft
              </button>
            </div>

            <input
              type="number"
              min={1000}
              max={15000}
              step={500}
              placeholder="Outra (ft)"
              aria-label="Outra altitude de aproximação em pés"
              value={customAlt}
              onChange={(e) => {
                setCustomAlt(e.target.value);
                const val = Number(e.target.value);
                if (val >= 500 && val <= 20000) {
                  setApproachAltFt(val);
                }
              }}
              className="tod-custom-input mono"
            />
          </div>
        </div>

        <div className="kpi-grid kpi-4">
          <div className="kpi-box">
            <span className="kpi-label">TOD Exato (3x)</span>
            <span className="kpi-val mono">{tod.baseNM} NM</span>
            <span className="kpi-sub mono">({(tod.delta / 1000).toFixed(1)} × 3)</span>
          </div>
          <div className="kpi-box">
            <span className="kpi-label">Correção de Vento</span>
            <span className="kpi-val mono">
              {tod.windCorr > 0 ? `+${tod.windCorr}` : tod.windCorr} NM
            </span>
            <span className="kpi-sub">Vento em rota</span>
          </div>
          <div className="kpi-box">
            <span className="kpi-label">TOD Recomendado</span>
            <span className="kpi-val mono t-accent">{tod.withDecel} NM</span>
            <span className="kpi-sub">+10 NM desaceleração</span>
          </div>
          <div className="kpi-box">
            <span className="kpi-label">Razão de Descida</span>
            <span className="kpi-val mono">
              -{tod.vs.toLocaleString("pt-BR")} fpm
            </span>
            <span className="kpi-sub mono">
              FL{tod.fl} → {tod.targetAltFt.toLocaleString("pt-BR")} ft
            </span>
          </div>
        </div>
      </article>
    </section>
  );
}
