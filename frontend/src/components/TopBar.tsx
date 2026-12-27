"use client";

import { useEffect, useState } from "react";
import {
  CloudSun,
  Compass,
  FileText,
  History,
  Home,
  Plane,
  Plus,
} from "lucide-react";

export type NavSection = "home" | "ofp" | "map" | "weather" | "history";

interface TopBarProps {
  isDispatched: boolean;
  hasBriefing: boolean;
  activeSection: NavSection;
  activeRouteLabel?: string;
  onNavigate: (section: NavSection) => void;
}

export function TopBar({
  isDispatched,
  hasBriefing,
  activeSection,
  activeRouteLabel,
  onNavigate,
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
      {/* Corporate Aviation Dispatch Top Bar */}
      <header className="corp-topbar">
        <div className="corp-topbar-left">
          <button
            type="button"
            className="corp-brand"
            onClick={() => onNavigate("home")}
            title="Voltar para Novo Plano"
          >
            <span className="corp-logo-box" aria-hidden="true">
              <Plane size={13} strokeWidth={2.2} />
            </span>
            <span className="corp-brand-name">RFS Dispatch</span>
          </button>

          <span className="corp-divider" aria-hidden="true" />

          <span className="corp-context">
            {isDispatched && activeRouteLabel ? (
              <span className="mono corp-route-crumb">{activeRouteLabel}</span>
            ) : (
              "Despacho Operacional"
            )}
          </span>
        </div>

        <div className="corp-topbar-right">
          {isDispatched && (
            <button
              type="button"
              className="corp-action-btn"
              onClick={() => onNavigate("home")}
            >
              <Plus size={13} />
              <span>Novo Plano</span>
            </button>
          )}

          <div className="corp-telemetry-bar mono" aria-label="Status do sistema">
            <span className="corp-meta-item" title="Ciclo de navegação ativo">
              AIRAC 2613
            </span>
            <span className="corp-sep" aria-hidden="true" />
            <span className="corp-meta-item" title="Dados meteorológicos em tempo real">
              <span className="corp-status-dot" aria-hidden="true" />
              NOAA METAR
            </span>
            <span className="corp-sep" aria-hidden="true" />
            <span className="corp-meta-item corp-utc" title="Horário UTC (Zulu)">
              {zuluTime} UTC
            </span>
          </div>
        </div>
      </header>

      {/* Fixed Left Vertical Icon Rail with Dynamic Active Highlight */}
      <nav className="sb-icon-rail" aria-label="Navegação principal">
        <div className="sb-rail-icons">
          <button
            type="button"
            className={`rail-icon-btn ${activeSection === "home" ? "active" : ""}`}
            onClick={() => onNavigate("home")}
            title="Início / Novo Plano"
            aria-label="Início / Novo Plano"
            aria-current={activeSection === "home" ? "page" : undefined}
          >
            <Home size={18} />
          </button>
          <button
            type="button"
            className={`rail-icon-btn ${activeSection === "ofp" ? "active" : ""}`}
            onClick={() => onNavigate("ofp")}
            disabled={!hasBriefing}
            title="Resumo do Plano (OFP)"
            aria-label="Resumo do Plano"
            aria-current={activeSection === "ofp" ? "page" : undefined}
          >
            <FileText size={18} />
          </button>
          <button
            type="button"
            className={`rail-icon-btn ${activeSection === "map" ? "active" : ""}`}
            onClick={() => onNavigate("map")}
            disabled={!hasBriefing}
            title="Mapa da Rota"
            aria-label="Mapa da Rota"
            aria-current={activeSection === "map" ? "page" : undefined}
          >
            <Compass size={18} />
          </button>
          <button
            type="button"
            className={`rail-icon-btn ${activeSection === "weather" ? "active" : ""}`}
            onClick={() => onNavigate("weather")}
            disabled={!hasBriefing}
            title="Meteorologia & Ventos"
            aria-label="Meteorologia & Ventos"
            aria-current={activeSection === "weather" ? "page" : undefined}
          >
            <CloudSun size={18} />
          </button>
          <button
            type="button"
            className={`rail-icon-btn ${activeSection === "history" ? "active" : ""}`}
            onClick={() => onNavigate("history")}
            title="Voos Recentes"
            aria-label="Voos Recentes"
            aria-current={activeSection === "history" ? "page" : undefined}
          >
            <History size={18} />
          </button>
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
