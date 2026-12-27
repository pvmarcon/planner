"use client";

import { useCallback, useEffect, useState } from "react";
import { TopBar, type NavSection } from "@/components/TopBar";
import { DispatchForm, type DispatchFormValues } from "@/components/DispatchForm";
import { BriefingView } from "@/components/BriefingView";
import { SimBriefLoader } from "@/components/SimBriefLoader";
import type { Aircraft, Airport, BriefingResponse, MetaResponse } from "@/types/aviation";

const HISTORY_KEY = "rfs_dispatch_ofp_history_v3";
const MAX_HISTORY = 10;

const STEP_STATUS_LABELS = [
  "Buscando METAR/TAF na NOAA AWC...",
  "Amostrando ventos 250 hPa na rota...",
  "Calculando pistas e altitude densidade...",
  "Computando combustível ICAO e O&B...",
  "Finalizando mapa, velocidades e dicas...",
];

const STEP_PCTS = [22, 44, 66, 84, 95];

function sleep(ms: number) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

export default function HomePage() {
  const [airports, setAirports] = useState<Airport[]>([]);
  const [aircraftList, setAircraftList] = useState<Aircraft[]>([]);
  const [airlines, setAirlines] = useState<string[]>([]);

  const [values, setValues] = useState<DispatchFormValues>({
    origin: "SBGR",
    destination: "SCEL",
    aircraft: "B787-9",
    airline: "LATAM",
    windDir: "",
    windSpeed: "",
  });

  const [briefing, setBriefing] = useState<BriefingResponse | null>(null);
  const [isDispatched, setIsDispatched] = useState(false);
  const [activeSection, setActiveSection] = useState<NavSection>("home");
  const [error, setError] = useState("");
  const [history, setHistory] = useState<BriefingResponse[]>([]);
  const [toast, setToast] = useState("");
  const [copied, setCopied] = useState(false);

  // SimBrief-style Loader State
  const [loaderOpen, setLoaderOpen] = useState(false);
  const [loaderStep, setLoaderStep] = useState(0);
  const [loaderPct, setLoaderPct] = useState(0);
  const [loaderStatus, setLoaderStatus] = useState("Inicializando despacho...");

  const showToast = useCallback((msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(""), 2400);
  }, []);

  // Load airport/aircraft catalog from Go API & localStorage history
  useEffect(() => {
    let active = true;
    fetch("/api/meta")
      .then((res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.json() as Promise<MetaResponse>;
      })
      .then((data) => {
        if (!active) return;
        setAirports(data.airports || []);
        setAircraftList(data.aircraft || []);
        setAirlines(data.airlines || []);
      })
      .catch(() => {
        if (active) setError("Não foi possível carregar o catálogo da API Go (/api/meta).");
      });

    try {
      const raw = localStorage.getItem(HISTORY_KEY);
      if (raw) {
        const parsed = JSON.parse(raw);
        if (Array.isArray(parsed)) setHistory(parsed);
      }
    } catch {
      // ignore storage errors
    }

    return () => {
      active = false;
    };
  }, []);

  // Scroll-spy IntersectionObserver so the blue highlight on the left rail tracks what the user is viewing
  useEffect(() => {
    if (!isDispatched || !briefing) return;

    const targets: { id: string; section: NavSection }[] = [
      { id: "ofp-top", section: "ofp" },
      { id: "route-map-section", section: "map" },
      { id: "wx-section", section: "weather" },
    ];

    const observer = new IntersectionObserver(
      (entries) => {
        const visible = entries
          .filter((e) => e.isIntersecting)
          .sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top);
        if (visible.length > 0) {
          const match = targets.find((t) => t.id === visible[0].target.id);
          if (match) setActiveSection(match.section);
        }
      },
      { rootMargin: "-90px 0px -55% 0px", threshold: 0.1 }
    );

    targets.forEach((t) => {
      const node = document.getElementById(t.id);
      if (node) observer.observe(node);
    });

    return () => observer.disconnect();
  }, [isDispatched, briefing]);

  const persistHistory = useCallback((next: BriefingResponse[]) => {
    setHistory(next);
    try {
      localStorage.setItem(HISTORY_KEY, JSON.stringify(next));
    } catch {
      // ignore
    }
  }, []);

  const runDispatch = useCallback(
    async (formVals: DispatchFormValues, saveToHistory: boolean) => {
      setError("");
      const origin = formVals.origin.trim().toUpperCase();
      const destination = formVals.destination.trim().toUpperCase();

      if (!origin || !destination) {
        setError("Informe os códigos ICAO de origem e destino.");
        return;
      }

      const qs = new URLSearchParams({
        origin,
        destination,
        aircraft: formVals.aircraft,
        airline: formVals.airline.trim(),
        targetApproachAltFt: "3000",
      });
      if (formVals.windDir !== "") qs.set("manualWindDir", formVals.windDir);
      if (formVals.windSpeed !== "") qs.set("manualWindSpeed", formVals.windSpeed);

      setLoaderOpen(true);
      setLoaderStep(0);
      setLoaderPct(8);
      setLoaderStatus("Conectando ao motor Go...");

      const apiPromise = fetch(`/api/briefing?${qs.toString()}`).then(async (res) => {
        const text = await res.text();
        let data: BriefingResponse & { error?: string };
        try {
          data = JSON.parse(text);
        } catch {
          throw new Error(`HTTP ${res.status}: ${text.slice(0, 120)}`);
        }
        if (!res.ok) throw new Error(data.error || `Erro HTTP ${res.status}`);
        return data;
      });

      const animPromise = (async () => {
        for (let i = 0; i < STEP_STATUS_LABELS.length; i++) {
          setLoaderStep(i);
          setLoaderPct(STEP_PCTS[i]);
          setLoaderStatus(STEP_STATUS_LABELS[i]);
          await sleep(210);
        }
      })();

      try {
        const [result] = await Promise.all([apiPromise, animPromise]);
        setLoaderPct(100);
        setLoaderStatus("OFP compilado com sucesso.");
        await sleep(200);
        setLoaderOpen(false);

        setBriefing(result);
        setIsDispatched(true);
        setActiveSection("ofp");
        window.scrollTo({ top: 0, behavior: "smooth" });

        if (saveToHistory) {
          const next = [result, ...history].slice(0, MAX_HISTORY);
          persistHistory(next);
        }
      } catch (err) {
        setLoaderOpen(false);
        setError(err instanceof Error ? err.message : "Falha ao calcular plano de voo.");
      }
    },
    [history, persistHistory]
  );

  const handleNavigate = useCallback(
    (section: NavSection) => {
      setActiveSection(section);

      if (section === "home") {
        setIsDispatched(false);
        window.scrollTo({ top: 0, behavior: "smooth" });
        return;
      }

      if (section === "history") {
        const histEl = document.getElementById("history-heading");
        if (histEl) {
          histEl.scrollIntoView({ behavior: "smooth", block: "center" });
        } else {
          showToast("Nenhum voo no histórico ainda.");
        }
        return;
      }

      if (!briefing) return;
      if (!isDispatched) setIsDispatched(true);

      requestAnimationFrame(() => {
        const idMap: Record<string, string> = {
          ofp: "ofp-top",
          map: "route-map-section",
          weather: "wx-section",
        };
        const target = document.getElementById(idMap[section]);
        if (target) {
          const y = target.getBoundingClientRect().top + window.scrollY - 68;
          window.scrollTo({ top: Math.max(0, y), behavior: "smooth" });
        }
      });
    },
    [briefing, isDispatched, showToast]
  );

  const handleCopyMarkdown = useCallback(async () => {
    if (!briefing) return;
    try {
      await navigator.clipboard.writeText(briefing.markdown);
    } catch {
      const ta = document.createElement("textarea");
      ta.value = briefing.markdown;
      ta.style.position = "fixed";
      ta.style.opacity = "0";
      document.body.appendChild(ta);
      ta.select();
      document.execCommand("copy");
      document.body.removeChild(ta);
    }
    setCopied(true);
    showToast("OFP copiado em Markdown!");
    setTimeout(() => setCopied(false), 1800);
  }, [briefing, showToast]);

  return (
    <>
      <TopBar
        isDispatched={isDispatched}
        hasBriefing={Boolean(briefing)}
        activeSection={activeSection}
        activeRouteLabel={
          briefing ? `${briefing.origin.icao} → ${briefing.destination.icao} · ${briefing.aircraft.id}` : undefined
        }
        onNavigate={handleNavigate}
      />

      <main className={`shell ${isDispatched ? "mode-dispatched" : "mode-centered"}`}>
        <DispatchForm
          isDispatched={isDispatched}
          values={values}
          airports={airports}
          aircraftList={aircraftList}
          airlines={airlines}
          error={error}
          history={history}
          activeBriefingId={briefing?.id}
          onChange={(patch) => setValues((prev) => ({ ...prev, ...patch }))}
          onSwap={() =>
            setValues((prev) => ({
              ...prev,
              origin: prev.destination,
              destination: prev.origin,
            }))
          }
          onSubmit={() => runDispatch(values, true)}
          onSelectPreset={(preset) => {
            const next = { ...values, ...preset };
            setValues(next);
            runDispatch(next, true);
          }}
          onSelectHistory={(item) => {
            setBriefing(item);
            setValues({
              origin: item.origin.icao,
              destination: item.destination.icao,
              aircraft: item.aircraft.id,
              airline: item.airline || "",
              windDir: "",
              windSpeed: "",
            });
            setIsDispatched(true);
            setActiveSection("ofp");
          }}
          onDeleteHistory={(id) => {
            persistHistory(history.filter((h) => h.id !== id));
          }}
          onClearHistory={() => {
            persistHistory([]);
            showToast("Histórico limpo.");
          }}
        />

        {isDispatched && briefing && (
          <BriefingView
            key={briefing.id}
            briefing={briefing}
            onRecalculate={() => runDispatch(values, false)}
            onCopyMarkdown={handleCopyMarkdown}
            onApplySuggestion={(patch) => {
              const next = { ...values, ...patch };
              setValues(next);
              runDispatch(next, false);
            }}
            copied={copied}
          />
        )}
      </main>

      <SimBriefLoader
        visible={loaderOpen}
        origin={values.origin.trim().toUpperCase()}
        destination={values.destination.trim().toUpperCase()}
        aircraft={values.aircraft}
        airline={values.airline.trim()}
        activeStep={loaderStep}
        progressPct={loaderPct}
        statusText={loaderStatus}
      />

      {toast && (
        <div className="toast" role="status" aria-live="polite">
          {toast}
        </div>
      )}
    </>
  );
}
