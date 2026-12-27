"use client";

import { useEffect, useState } from "react";
import { ArrowLeft, Plane } from "lucide-react";

interface TopBarProps {
  isDispatched: boolean;
  onResetHome: () => void;
}

export function TopBar({ isDispatched, onResetHome }: TopBarProps) {
  const [zulu, setZulu] = useState("--:--Z");

  useEffect(() => {
    const update = () => {
      const now = new Date();
      const hh = String(now.getUTCHours()).padStart(2, "0");
      const mm = String(now.getUTCMinutes()).padStart(2, "0");
      setZulu(`${hh}:${mm}Z`);
    };
    update();
    const timer = setInterval(update, 15000);
    return () => clearInterval(timer);
  }, []);

  return (
    <div className="topbar-wrap">
      <header className="topbar liquid-glass">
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
          <span className="brand-tag mono">OFP LIVE</span>
        </button>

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
          <div
            className="status-ring-pill"
            title="Integrado ao vivo com NOAA AWC METAR/TAF e Open-Meteo 250 hPa"
          >
            <span className="ring-dot" aria-hidden="true" />
            <span className="mono">NOAA · 250 hPa</span>
          </div>
          <div className="zulu-chip mono" title="Horário UTC (Zulu)">
            {zulu}
          </div>
        </div>
      </header>
    </div>
  );
}
