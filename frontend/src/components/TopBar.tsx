"use client";

import { useEffect, useState } from "react";
import {
  ArrowLeft,
  CloudSun,
  Compass,
  FileText,
  History,
  Home,
  Plane,
} from "lucide-react";

interface TopBarProps {
  isDispatched: boolean;
  hasBriefing: boolean;
  onResetHome: () => void;
  onOpenCurrentOFP: () => void;
}

export function TopBar({
  isDispatched,
  hasBriefing,
  onResetHome,
  onOpenCurrentOFP,
}: TopBarProps) {
  const [zuluDate, setZuluDate] = useState("-- ---");
  const [zuluTime, setZuluTime] = useState("--:--");

  useEffect(() => {
    const update = () => {
      const now = new Date();
      const months = [
        "Jan", "Feb", "Mar", "Apr", "May", "Jun",
        "Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
      ];
      const dd = String(now.getUTCDate()).padStart(2, "0");
      const mon = months[now.getUTCMonth()];
      const hh = String(now.getUTCHours()).padStart(2, "0");
      const mm = String(now.getUTCMinutes()).padStart(2, "0");
      setZuluDate(`${dd} ${mon}`);
      setZuluTime(`${hh}:${mm}`);
    };
    update();
    const timer = setInterval(update, 15000);
    return () => clearInterval(timer);
  }, []);

  return (
    <>
      {/* SimBrief-style Top Bar (Liquid Glass Functional Layer) */}
      <header className="sb-topbar liquid-glass">
        <div className="sb-topbar-left">
          <button
            type="button"
            className="brand-btn"
            onClick={onResetHome}
            title="Voltar ao início"
          >
            <span className="brand-mark" aria-hidden="true">
              <Plane size={14} strokeWidth={2} />
            </span>
            <span className="brand-title">RFS Dispatch</span>
            <span className="brand-sep">/</span>
            <span className="brand-tag mono">SIMBRIEF EDITION</span>
          </button>
        </div>

        <div className="topbar-right">
          {isDispatched && (
            <button
              type="button"
              className="btn-secondary"
              onClick={onResetHome}
            >
              <ArrowLeft size={13} />
              <span>Novo Voo</span>
            </button>
          )}
          <span className="airac-pill mono" title="Ciclo de navegação ativo">
            AIRAC 2613
          </span>
          <div
            className="status-ring-pill"
            title="Integrado ao vivo com NOAA AWC METAR/TAF e Open-Meteo 250 hPa"
          >
            <span className="ring-dot" aria-hidden="true" />
            <span className="mono">NOAA · 250 hPa</span>
          </div>
          <div className="zulu-chip mono" title="Horário UTC (Zulu)">
            {zuluTime}Z
          </div>
        </div>
      </header>

      {/* SimBrief-style Fixed Left Icon Rail (Desktop) */}
      <nav className="sb-icon-rail liquid-glass" aria-label="Navegação principal">
        <div className="sb-rail-icons">
          <button
            type="button"
            className={`rail-icon-btn ${!isDispatched ? "active" : ""}`}
            onClick={onResetHome}
            title="Novo Plano de Voo"
            aria-label="Novo Plano de Voo"
          >
            <Home size={18} />
          </button>
          <button
            type="button"
            className={`rail-icon-btn ${isDispatched ? "active" : ""}`}
            onClick={onOpenCurrentOFP}
            disabled={!hasBriefing}
            title="Plano de Voo Atual (OFP)"
            aria-label="Plano de Voo Atual"
          >
            <FileText size={18} />
          </button>
          <a
            href="#route-map-section"
            className={`rail-icon-btn ${!isDispatched ? "disabled-link" : ""}`}
            title="Mapa da Rota"
            aria-label="Mapa da Rota"
          >
            <Compass size={18} />
          </a>
          <a
            href="#wx-heading"
            className={`rail-icon-btn ${!isDispatched ? "disabled-link" : ""}`}
            title="Meteorologia Ao Vivo"
            aria-label="Meteorologia Ao Vivo"
          >
            <CloudSun size={18} />
          </a>
          <a
            href="#history-heading"
            className="rail-icon-btn"
            title="Histórico de Voos"
            aria-label="Histórico de Voos"
          >
            <History size={18} />
          </a>
        </div>

        <div className="sb-rail-footer mono">
          <span className="rail-date">{zuluDate}</span>
          <span className="rail-time">{zuluTime}Z</span>
          <span className="rail-disclaimer">Sim Only</span>
        </div>
      </nav>
    </>
  );
}
