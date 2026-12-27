"use client";

import { ArrowLeftRight, ArrowRight, X } from "lucide-react";
import { AirlineLogo } from "@/components/AirlineLogo";
import type { Aircraft, Airport, BriefingResponse } from "@/types/aviation";

export interface DispatchFormValues {
  origin: string;
  destination: string;
  aircraft: string;
  airline: string;
  windDir: string;
  windSpeed: string;
}

interface DispatchFormProps {
  isDispatched: boolean;
  values: DispatchFormValues;
  airports: Airport[];
  aircraftList: Aircraft[];
  airlines: string[];
  error: string;
  history: BriefingResponse[];
  activeBriefingId?: string;
  onChange: (patch: Partial<DispatchFormValues>) => void;
  onSwap: () => void;
  onSubmit: () => void;
  onSelectPreset: (preset: Partial<DispatchFormValues>) => void;
  onSelectHistory: (item: BriefingResponse) => void;
  onDeleteHistory: (id: string) => void;
  onClearHistory: () => void;
}

const PRESETS = [
  { label: "SBSP → SBRJ", origin: "SBSP", destination: "SBRJ", aircraft: "B737-800", airline: "GOL" },
  { label: "SBGR → SCEL", origin: "SBGR", destination: "SCEL", aircraft: "B787-9", airline: "LATAM" },
  { label: "SBGR → LPPT", origin: "SBGR", destination: "LPPT", aircraft: "A330-900neo", airline: "TAP Air Portugal" },
  { label: "SBKP → KMCO", origin: "SBKP", destination: "KMCO", aircraft: "A330-900neo", airline: "Azul" },
  { label: "SBGR → OTHH", origin: "SBGR", destination: "OTHH", aircraft: "B777-300ER", airline: "Qatar Airways" },
];

export function DispatchForm({
  isDispatched,
  values,
  airports,
  aircraftList,
  airlines,
  error,
  history,
  activeBriefingId,
  onChange,
  onSwap,
  onSubmit,
  onSelectPreset,
  onSelectHistory,
  onDeleteHistory,
  onClearHistory,
}: DispatchFormProps) {
  const originAp = airports.find((a) => a.icao === values.origin.trim().toUpperCase());
  const destAp = airports.find((a) => a.icao === values.destination.trim().toUpperCase());

  const generalAv = aircraftList.filter((a) => a.category === "Geral / Executiva");
  const regional = aircraftList.filter((a) => a.category === "Regional / Turboélice");
  const narrowbodies = aircraftList.filter((a) => a.category === "Narrowbody");
  const widebodies = aircraftList.filter((a) => a.category === "Widebody");

  return (
    <aside className="dispatch-rail">
      {!isDispatched && (
        <div className="hero-header">
          <h1>Despacho de Voo em Tempo Real</h1>
          <p>
            Plano de voo completo estilo SimBrief com mapa da rota, clima real ao vivo e dicas operacionais para qualquer piloto.
          </p>
        </div>
      )}

      <section
        className={isDispatched ? "card card-form liquid-glass" : "card card-form"}
        aria-labelledby="form-heading"
      >
        <div className="card-head">
          <h2 id="form-heading">Parâmetros do Voo</h2>
          <span className="meta-chip mono">
            {airports.length || 67} ICAO · {aircraftList.length || 18} ACFT
          </span>
        </div>

        <form
          onSubmit={(e) => {
            e.preventDefault();
            onSubmit();
          }}
          noValidate
        >
          <div className="route-row">
            <div className="field">
              <label htmlFor="origin-input">Origem</label>
              <input
                id="origin-input"
                type="text"
                maxLength={4}
                list="airports-list"
                placeholder="SBGR"
                autoComplete="off"
                value={values.origin}
                onChange={(e) => onChange({ origin: e.target.value.toUpperCase() })}
                className="input icao"
                required
              />
              <span className="field-hint">
                {originAp
                  ? `${originAp.city} (${originAp.iata})${originAp.shortRunway ? " · Curta" : ""}`
                  : "Código ICAO de saída"}
              </span>
            </div>

            <button
              type="button"
              className="swap-btn"
              onClick={onSwap}
              title="Inverter origem e destino"
              aria-label="Inverter origem e destino"
            >
              <ArrowLeftRight size={14} />
            </button>

            <div className="field">
              <label htmlFor="dest-input">Destino</label>
              <input
                id="dest-input"
                type="text"
                maxLength={4}
                list="airports-list"
                placeholder="SCEL"
                autoComplete="off"
                value={values.destination}
                onChange={(e) => onChange({ destination: e.target.value.toUpperCase() })}
                className="input icao"
                required
              />
              <span className="field-hint">
                {destAp
                  ? `${destAp.city} (${destAp.iata})${destAp.shortRunway ? " · Curta" : ""}`
                  : "Código ICAO de chegada"}
              </span>
            </div>
          </div>

          <datalist id="airports-list">
            {airports.map((a) => (
              <option key={a.icao} value={a.icao}>
                {a.icao} ({a.iata}) — {a.name} · {a.country}
              </option>
            ))}
          </datalist>

          <div className="field">
            <label htmlFor="aircraft-select">Aeronave</label>
            <select
              id="aircraft-select"
              className="select"
              value={values.aircraft}
              onChange={(e) => onChange({ aircraft: e.target.value })}
              required
            >
              {generalAv.length > 0 && (
                <optgroup label="Aviação Geral / Executiva (Cessna)">
                  {generalAv.map((ac) => (
                    <option key={ac.id} value={ac.id}>
                      {ac.id} — {ac.name} ({ac.maxPax} PAX)
                    </option>
                  ))}
                </optgroup>
              )}
              {regional.length > 0 && (
                <optgroup label="Regional / Turboélice (Embraer & ATR)">
                  {regional.map((ac) => (
                    <option key={ac.id} value={ac.id}>
                      {ac.id} — {ac.name} ({ac.maxPax} PAX)
                    </option>
                  ))}
                </optgroup>
              )}
              {narrowbodies.length > 0 && (
                <optgroup label="Narrowbody (Boeing & Airbus)">
                  {narrowbodies.map((ac) => (
                    <option key={ac.id} value={ac.id}>
                      {ac.id} — {ac.name} ({ac.maxPax} PAX)
                    </option>
                  ))}
                </optgroup>
              )}
              {widebodies.length > 0 && (
                <optgroup label="Widebody (Longo Curso)">
                  {widebodies.map((ac) => (
                    <option key={ac.id} value={ac.id}>
                      {ac.id} — {ac.name} ({ac.maxPax} PAX)
                    </option>
                  ))}
                </optgroup>
              )}
            </select>
          </div>

          <div className="field">
            <label htmlFor="airline-input">
              <span>Companhia Aérea</span>
              <span className="opt-tag">opcional</span>
            </label>
            <div className="airline-input-wrap">
              {values.airline.trim() && (
                <span className="airline-input-logo">
                  <AirlineLogo airline={values.airline} size={20} />
                </span>
              )}
              <input
                id="airline-input"
                type="text"
                list="airlines-list"
                placeholder="Ex: LATAM, GOL, Azul, TAP Air Portugal"
                autoComplete="off"
                value={values.airline}
                onChange={(e) => onChange({ airline: e.target.value })}
                className={`input ${values.airline.trim() ? "has-logo" : ""}`}
              />
            </div>
            <datalist id="airlines-list">
              {airlines.map((name) => (
                <option key={name} value={name} />
              ))}
            </datalist>
          </div>

          <details className="wind-disclosure">
            <summary>
              <span>Sobrescrever vento manualmente</span>
              <span className="opt-tag mono">padrão: METAR ao vivo</span>
            </summary>
            <div className="wind-row">
              <div className="field">
                <label htmlFor="wind-dir-input">Direção (°)</label>
                <input
                  id="wind-dir-input"
                  type="number"
                  min={0}
                  max={360}
                  placeholder="Auto"
                  value={values.windDir}
                  onChange={(e) => onChange({ windDir: e.target.value })}
                  className="input mono"
                />
              </div>
              <div className="field">
                <label htmlFor="wind-speed-input">Velocidade (kt)</label>
                <input
                  id="wind-speed-input"
                  type="number"
                  min={0}
                  max={99}
                  placeholder="Auto"
                  value={values.windSpeed}
                  onChange={(e) => onChange({ windSpeed: e.target.value })}
                  className="input mono"
                />
              </div>
            </div>
          </details>

          {error && (
            <div className="form-error" role="alert">
              {error}
            </div>
          )}

          <button type="submit" className="btn-primary">
            <span>Gerar Plano de Voo</span>
            <ArrowRight size={14} />
          </button>
        </form>
      </section>

      {!isDispatched && (
        <div className="presets-row" aria-label="Rotas rápidas">
          {PRESETS.map((p) => (
            <button
              key={p.label}
              type="button"
              className="preset-pill mono"
              onClick={() =>
                onSelectPreset({
                  origin: p.origin,
                  destination: p.destination,
                  aircraft: p.aircraft,
                  airline: p.airline,
                  windDir: "",
                  windSpeed: "",
                })
              }
            >
              <AirlineLogo airline={p.airline} size={15} />
              <span>{p.label}</span>
            </button>
          ))}
        </div>
      )}

      {history.length > 0 && (
        <section className="card" aria-labelledby="history-heading">
          <div className="card-head">
            <h2 id="history-heading">Voos Recentes</h2>
            <button type="button" className="btn-text" onClick={onClearHistory}>
              Limpar
            </button>
          </div>
          <div className="history-list">
            {history.map((item) => {
              const isActive = activeBriefingId === item.id;
              return (
                <div
                  key={item.id}
                  className={`history-row ${isActive ? "active" : ""}`}
                  role="button"
                  tabIndex={0}
                  onClick={() => onSelectHistory(item)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" || e.key === " ") {
                      e.preventDefault();
                      onSelectHistory(item);
                    }
                  }}
                >
                  <div className="history-left">
                    {item.airline && <AirlineLogo airline={item.airline} size={20} />}
                    <div className="history-info">
                      <span className="history-route mono">
                        {item.origin.icao} → {item.destination.icao}
                      </span>
                      <span className="history-sub">
                        {item.aircraft.id}
                        {item.airline ? ` · ${item.airline}` : ""} ·{" "}
                        {item.route.distanceNM.toLocaleString("pt-BR")} NM
                      </span>
                    </div>
                  </div>
                  <button
                    type="button"
                    className="history-del"
                    aria-label="Remover plano do histórico"
                    onClick={(e) => {
                      e.stopPropagation();
                      onDeleteHistory(item.id);
                    }}
                  >
                    <X size={13} />
                  </button>
                </div>
              );
            })}
          </div>
        </section>
      )}
    </aside>
  );
}
