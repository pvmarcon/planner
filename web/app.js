/**
 * RFS Dispatch — Frontend Controller (Linear/Vercel UI + SimBrief Dispatch Loader + Go API)
 */

(function () {
  const HISTORY_KEY = "rfs_dispatch_ofp_history_v2";
  const MAX_HISTORY = 10;

  let metaAirports = {};
  let currentBriefing = null;
  let historyItems = [];
  let selectedApproachAltFt = 3000;

  const el = {
    body: document.body,
    zuluTime: document.getElementById("zulu-time"),
    brandHomeBtn: document.getElementById("brand-home-btn"),
    newFlightBtn: document.getElementById("new-flight-btn"),
    catalogCount: document.getElementById("catalog-count"),
    form: document.getElementById("briefing-form"),
    originInput: document.getElementById("origin-input"),
    destInput: document.getElementById("dest-input"),
    originHint: document.getElementById("origin-hint"),
    destHint: document.getElementById("dest-hint"),
    swapBtn: document.getElementById("swap-route-btn"),
    aircraftSelect: document.getElementById("aircraft-select"),
    airlineInput: document.getElementById("airline-input"),
    windDirInput: document.getElementById("wind-dir-input"),
    windSpeedInput: document.getElementById("wind-speed-input"),
    manualWindDetails: document.getElementById("manual-wind-details"),
    airportsList: document.getElementById("airports-list"),
    airlinesList: document.getElementById("airlines-list"),
    formError: document.getElementById("form-error"),
    historyCard: document.getElementById("history-card"),
    historyList: document.getElementById("history-list"),
    clearHistoryBtn: document.getElementById("clear-history-btn"),
    briefingCanvas: document.getElementById("briefing-canvas"),
    rerollBtn: document.getElementById("reroll-btn"),
    copyBtn: document.getElementById("copy-markdown-btn"),
    alertsContainer: document.getElementById("alerts-container"),
    todCustomAlt: document.getElementById("tod-custom-alt"),
    loader: document.getElementById("dispatch-loader"),
    loaderTitle: document.getElementById("loader-title"),
    loaderSubtitle: document.getElementById("loader-subtitle"),
    loaderStatusText: document.getElementById("loader-status-text"),
    loaderPct: document.getElementById("loader-pct"),
    loaderBarFill: document.getElementById("loader-bar-fill"),
    loaderSteps: document.getElementById("loader-steps"),
    toast: document.getElementById("toast")
  };

  async function init() {
    startZuluClock();
    bindEvents();
    await loadCatalog();
    loadHistory();

    // Always start in centered simplified mode as requested
    setMode("centered");
    el.originInput.value = "SBGR";
    el.destInput.value = "SCEL";
    if (el.aircraftSelect.querySelector('option[value="B787-9"]')) {
      el.aircraftSelect.value = "B787-9";
    }
    el.airlineInput.value = "LATAM";
    updateAirportHints();
  }

  async function loadCatalog() {
    try {
      const resp = await fetch("/api/meta");
      if (!resp.ok) throw new Error("Falha ao carregar catálogo");
      const data = await resp.json();

      metaAirports = {};
      data.airports.forEach((ap) => {
        metaAirports[ap.icao] = ap;
      });

      el.catalogCount.textContent = `${data.airports.length} ICAO · ${data.aircraft.length} ACFT`;

      el.airportsList.innerHTML = data.airports
        .map((a) => `<option value="${a.icao}">${a.icao} — ${a.name} (${a.city})</option>`)
        .join("");

      el.airlinesList.innerHTML = data.airlines
        .map((name) => `<option value="${name}"></option>`)
        .join("");

      const narrow = data.aircraft.filter((a) => a.category === "Narrowbody");
      const wide = data.aircraft.filter((a) => a.category === "Widebody");
      const mkOpts = (list) =>
        list
          .map((ac) => `<option value="${ac.id}">${ac.id} — ${ac.name} (${ac.maxPax} PAX)</option>`)
          .join("");

      el.aircraftSelect.innerHTML = `
        <optgroup label="Narrowbody (Curto / Médio Alcance)">${mkOpts(narrow)}</optgroup>
        <optgroup label="Widebody (Médio / Longo Alcance)">${mkOpts(wide)}</optgroup>
      `;
    } catch (err) {
      showError("Erro ao conectar ao backend Go (/api/meta).");
    }
  }

  function startZuluClock() {
    const tick = () => {
      const now = new Date();
      const hh = String(now.getUTCHours()).padStart(2, "0");
      const mm = String(now.getUTCMinutes()).padStart(2, "0");
      el.zuluTime.textContent = `${hh}:${mm}Z`;
    };
    tick();
    setInterval(tick, 15000);
  }

  function setMode(mode) {
    if (mode === "dispatched") {
      el.body.classList.remove("mode-centered");
      el.body.classList.add("mode-dispatched");
      el.briefingCanvas.hidden = false;
      el.newFlightBtn.hidden = false;
    } else {
      el.body.classList.remove("mode-dispatched");
      el.body.classList.add("mode-centered");
      el.briefingCanvas.hidden = true;
      el.newFlightBtn.hidden = true;
    }
  }

  function updateAirportHints() {
    const orig = metaAirports[el.originInput.value.trim().toUpperCase()];
    const dest = metaAirports[el.destInput.value.trim().toUpperCase()];

    el.originHint.textContent = orig
      ? `${orig.name}${orig.shortRunway ? " · Pista curta" : ""}`
      : "ICAO de partida";
    el.destHint.textContent = dest
      ? `${dest.name}${dest.shortRunway ? " · Pista curta" : ""}`
      : "ICAO de chegada";
  }

  function bindEvents() {
    el.originInput.addEventListener("input", updateAirportHints);
    el.destInput.addEventListener("input", updateAirportHints);

    el.swapBtn.addEventListener("click", () => {
      const tmp = el.originInput.value;
      el.originInput.value = el.destInput.value;
      el.destInput.value = tmp;
      updateAirportHints();
    });

    el.brandHomeBtn.addEventListener("click", () => setMode("centered"));
    el.newFlightBtn.addEventListener("click", () => {
      setMode("centered");
      window.scrollTo({ top: 0, behavior: "smooth" });
    });

    el.form.addEventListener("submit", (e) => {
      e.preventDefault();
      dispatchFlight(true);
    });

    document.querySelectorAll(".preset-chip").forEach((btn) => {
      btn.addEventListener("click", () => {
        el.originInput.value = btn.dataset.origin;
        el.destInput.value = btn.dataset.dest;
        el.aircraftSelect.value = btn.dataset.aircraft;
        el.airlineInput.value = btn.dataset.airline || "";
        el.windDirInput.value = "";
        el.windSpeedInput.value = "";
        el.manualWindDetails.open = false;
        updateAirportHints();
        dispatchFlight(true);
      });
    });

    el.rerollBtn.addEventListener("click", () => {
      if (!currentBriefing) return;
      dispatchFlight(false);
    });

    el.copyBtn.addEventListener("click", async () => {
      if (!currentBriefing) return;
      const md = currentBriefing.markdown || "";
      try {
        await navigator.clipboard.writeText(md);
        showToast("OFP copiado em Markdown!");
      } catch {
        const ta = document.createElement("textarea");
        ta.value = md;
        ta.style.position = "fixed";
        ta.style.opacity = "0";
        document.body.appendChild(ta);
        ta.select();
        document.execCommand("copy");
        document.body.removeChild(ta);
        showToast("OFP copiado em Markdown!");
      }
    });

    document.querySelectorAll(".tod-btn").forEach((btn) => {
      btn.addEventListener("click", () => {
        selectedApproachAltFt = Number(btn.dataset.alt);
        el.todCustomAlt.value = "";
        updateTodButtonsUI();
        recalcTODClient();
      });
    });

    el.todCustomAlt.addEventListener("input", () => {
      const val = Number(el.todCustomAlt.value);
      if (val >= 500 && val <= 20000) {
        selectedApproachAltFt = val;
        document.querySelectorAll(".tod-btn").forEach((b) => b.classList.remove("active"));
        recalcTODClient();
      }
    });

    el.clearHistoryBtn.addEventListener("click", () => {
      historyItems = [];
      saveHistory();
      renderHistory();
      showToast("Histórico limpo.");
    });
  }

  function showError(msg) {
    if (!msg) {
      el.formError.hidden = true;
      el.formError.textContent = "";
      return;
    }
    el.formError.textContent = msg;
    el.formError.hidden = false;
  }

  /**
   * SimBrief-style animated dispatch loader running concurrently with Go API request
   */
  async function dispatchFlight(saveToHist) {
    showError("");
    const origin = el.originInput.value.trim().toUpperCase();
    const destination = el.destInput.value.trim().toUpperCase();
    const aircraft = el.aircraftSelect.value;
    const airline = el.airlineInput.value.trim();

    if (!origin || !destination) {
      showError("Informe os códigos ICAO de origem e destino.");
      return;
    }

    const qs = new URLSearchParams({
      origin,
      destination,
      aircraft,
      airline,
      targetApproachAltFt: String(selectedApproachAltFt)
    });

    if (el.windDirInput.value !== "") {
      qs.set("manualWindDir", el.windDirInput.value);
    }
    if (el.windSpeedInput.value !== "") {
      qs.set("manualWindSpeed", el.windSpeedInput.value);
    }

    // Start SimBrief-style loader
    startLoaderUI(origin, destination, aircraft, airline);

    const apiPromise = fetch(`/api/briefing?${qs.toString()}`).then(async (res) => {
      const text = await res.text();
      let data = {};
      try {
        data = JSON.parse(text);
      } catch {
        throw new Error(`HTTP ${res.status}: ${text.slice(0, 120)}`);
      }
      if (!res.ok) throw new Error(data.error || `Erro HTTP ${res.status}`);
      return data;
    });

    // Run stepped visual progress while awaiting live NOAA + Open-Meteo Go response
    const animPromise = runLoaderSteps();

    try {
      const [briefing] = await Promise.all([apiPromise, animPromise]);
      completeLoaderUI();
      await sleep(220);
      el.loader.hidden = true;

      currentBriefing = briefing;
      renderBriefing(briefing);
      setMode("dispatched");
      window.scrollTo({ top: 0, behavior: "smooth" });

      if (saveToHist) {
        addToHistory(briefing);
      }
    } catch (err) {
      el.loader.hidden = true;
      showError(err.message || "Falha ao calcular plano de voo.");
    }
  }

  function startLoaderUI(origin, dest, aircraft, airline) {
    el.loaderTitle.textContent = `${origin} → ${dest}`;
    el.loaderSubtitle.textContent = airline
      ? `${airline} · ${aircraft} — Compilando Operational Flight Plan`
      : `${aircraft} — Compilando Operational Flight Plan`;
    el.loaderBarFill.style.width = "8%";
    el.loaderPct.textContent = "8%";
    el.loaderStatusText.textContent = "Conectando ao motor Go...";
    el.loaderSteps.querySelectorAll("li").forEach((li) => {
      li.classList.remove("active", "done");
    });
    el.loader.hidden = false;
  }

  async function runLoaderSteps() {
    const labels = [
      "Buscando METAR/TAF na NOAA AWC...",
      "Amostrando ventos 250 hPa na rota...",
      "Calculando pistas e altitude densidade...",
      "Computando combustível ICAO e O&B...",
      "Finalizando V-Speeds, flaps e TOD..."
    ];
    const pcts = [22, 44, 66, 84, 95];
    const items = Array.from(el.loaderSteps.querySelectorAll("li"));

    for (let i = 0; i < items.length; i++) {
      if (i > 0) {
        items[i - 1].classList.remove("active");
        items[i - 1].classList.add("done");
      }
      items[i].classList.add("active");
      el.loaderStatusText.textContent = labels[i];
      el.loaderBarFill.style.width = `${pcts[i]}%`;
      el.loaderPct.textContent = `${pcts[i]}%`;
      await sleep(230);
    }
  }

  function completeLoaderUI() {
    el.loaderSteps.querySelectorAll("li").forEach((li) => {
      li.classList.remove("active");
      li.classList.add("done");
    });
    el.loaderStatusText.textContent = "OFP compilado com sucesso.";
    el.loaderBarFill.style.width = "100%";
    el.loaderPct.textContent = "100%";
  }

  function sleep(ms) {
    return new Promise((r) => setTimeout(r, ms));
  }

  function renderBriefing(b) {
    // Re-trigger stagger animations cleanly
    el.briefingCanvas.querySelectorAll("[class*='stagger-']").forEach((node) => {
      node.style.animation = "none";
      void node.offsetHeight;
      node.style.animation = "";
    });

    // Header
    document.getElementById("out-origin-icao").textContent = b.origin.icao;
    document.getElementById("out-dest-icao").textContent = b.destination.icao;
    document.getElementById("out-acft-badge").textContent = b.aircraft.id;

    const airlineBadge = document.getElementById("out-airline-badge");
    if (b.airline) {
      airlineBadge.textContent = b.airline;
      airlineBadge.hidden = false;
    } else {
      airlineBadge.hidden = true;
    }

    document.getElementById("out-route-subtitle").textContent =
      `${b.origin.name} → ${b.destination.name} · ${b.aircraft.name}`;

    // Alerts
    if (b.alerts && b.alerts.length > 0) {
      el.alertsContainer.hidden = false;
      el.alertsContainer.innerHTML = b.alerts
        .map((a) => {
          const icon = a.level === "danger" ? "▲" : a.level === "warning" ? "⚠" : "ℹ";
          return `<div class="alert-item alert-${a.level}"><span>${icon}</span><span>${escapeHtml(a.text)}</span></div>`;
        })
        .join("");
    } else {
      el.alertsContainer.hidden = true;
      el.alertsContainer.innerHTML = "";
    }

    // Live Weather Panel
    document.getElementById("out-wx-sources").textContent = `${b.originWeather.source} · ${b.cruiseWind.source}`;
    renderStationWx("orig", b.originWeather);
    renderStationWx("dest", b.destWeather);

    document.getElementById("wx-aloft-comp").textContent = b.cruiseWind.componentLabel;
    document.getElementById("wx-aloft-stats").textContent =
      `${String(b.cruiseWind.windDirDeg).padStart(3, "0")}° / ${b.cruiseWind.windSpeedKt} kt · ${b.cruiseWind.tempC}°C`;
    document.getElementById("wx-aloft-note").textContent =
      `Ponto médio (${b.cruiseWind.midLat.toFixed(1)}°, ${b.cruiseWind.midLon.toFixed(1)}°) · ${b.cruiseWind.source}`;

    // Card 1: Route Summary
    document.getElementById("out-gs-tag").textContent =
      `TAS ${b.route.cruise.tas} kt · GS ${b.route.cruise.groundSpeed} kt`;
    document.getElementById("out-distance").textContent = `${b.route.distanceNM.toLocaleString("pt-BR")} NM`;
    document.getElementById("out-bearing").textContent = `Proa ${String(b.route.bearingDeg).padStart(3, "0")}°`;
    document.getElementById("out-duration").textContent = b.route.durationFormatted;
    document.getElementById("out-wind-impact").textContent = b.cruiseWind.componentLabel;
    document.getElementById("out-fl").textContent = b.route.cruise.display;
    document.getElementById("out-fl-detail").textContent = b.route.cruise.detail;

    // Runways
    setStatusPill("out-dep-badge", b.takeoff.conditionLabel, b.takeoff.isShortOrWet);
    document.getElementById("out-dep-rwy").textContent = `RWY ${b.route.depRunway.runway.id}`;
    document.getElementById("out-dep-len").textContent = `${b.route.depRunway.runway.lengthM.toLocaleString("pt-BR")} m`;
    document.getElementById("out-dep-reason").textContent = b.route.depRunway.reason;
    document.getElementById("out-dep-note").textContent = b.origin.notes || "";

    setStatusPill("out-arr-badge", b.landing.conditionLabel, b.landing.isShortOrWet);
    document.getElementById("out-arr-rwy").textContent = `RWY ${b.route.arrRunway.runway.id}`;
    document.getElementById("out-arr-len").textContent = `${b.route.arrRunway.runway.lengthM.toLocaleString("pt-BR")} m`;
    document.getElementById("out-arr-reason").textContent = b.route.arrRunway.reason;
    document.getElementById("out-arr-note").textContent = b.destination.notes || "";

    // Card 2: Payload, Fuel ICAO & Weights
    const wBadge = document.getElementById("out-weight-badge");
    if (b.payload.isWeightRestricted) {
      wBadge.textContent = `Peso Reduzido (${b.payload.restrictionReason})`;
      wBadge.hidden = false;
    } else {
      wBadge.hidden = true;
    }

    document.getElementById("out-pax").textContent = `${b.payload.pax}`;
    document.getElementById("out-pax-sub").textContent = `de ${b.payload.maxPax} (${b.payload.occupancyPct}%)`;
    document.getElementById("out-cargo").textContent = `${b.payload.cargoKg.toLocaleString("pt-BR")} kg`;
    document.getElementById("out-meals").textContent = `${b.payload.mealsCount}x`;
    document.getElementById("out-meals-sub").textContent = b.payload.mealsLabel;
    document.getElementById("out-fuel-time").textContent = b.payload.fuel.blockFuelFormatted;
    document.getElementById("out-fuel-kg").textContent = `${b.payload.fuel.blockFuelKg.toLocaleString("pt-BR")} kg`;

    const f = b.payload.fuel;
    const fuelParts = [
      { label: "Taxi", val: `${f.taxiKg.toLocaleString("pt-BR")} kg` },
      { label: "Trip Fuel", val: `${f.tripKg.toLocaleString("pt-BR")} kg` },
      { label: "Contingency 5%", val: `${f.contingencyKg.toLocaleString("pt-BR")} kg` },
      { label: "Alternate 30m", val: `${f.alternateKg.toLocaleString("pt-BR")} kg` },
      { label: "Final Res 30m", val: `${f.finalReserveKg.toLocaleString("pt-BR")} kg` }
    ];
    if (f.extraWxKg > 0) {
      fuelParts.push({ label: "Extra Wx", val: `+${f.extraWxKg.toLocaleString("pt-BR")} kg` });
    }
    document.getElementById("out-fuel-grid").innerHTML = fuelParts
      .map(
        (p) => `<div class="fuel-chip"><span class="fuel-chip-label">${p.label}</span><span class="fuel-chip-val mono">${p.val}</span></div>`
      )
      .join("");

    const w = b.payload.weights;
    renderWeightBar("w-zfw", w.zfwKg, w.mzfwKg);
    renderWeightBar("w-tow", w.towKg, w.mtowKg);
    renderWeightBar("w-lw", w.lwKg, w.mlwKg);

    // Card 3: Takeoff & V-Speeds
    setStatusPill("out-to-badge", b.takeoff.conditionLabel, b.takeoff.isShortOrWet);
    document.getElementById("out-to-flap").textContent = b.takeoff.flapPosition;
    document.getElementById("out-to-thrust").textContent = b.takeoff.thrustSetting;
    document.getElementById("out-v1").textContent = `${b.takeoff.v1Kt} kt`;
    document.getElementById("out-vr").textContent = `${b.takeoff.vrKt} kt`;
    document.getElementById("out-v2").textContent = `${b.takeoff.v2Kt} kt`;
    document.getElementById("out-to-notes").textContent = b.takeoff.notes;

    document.getElementById("out-to-retraction").innerHTML = b.takeoff.retraction
      .map(
        (s) => `
        <tr>
          <td class="mono">${escapeHtml(s.ias)}</td>
          <td class="mono"><strong>${escapeHtml(s.flap)}</strong></td>
          <td class="cell-muted">${escapeHtml(s.note)}</td>
        </tr>`
      )
      .join("");

    // Card 4: Approach & Landing
    setStatusPill("out-ldg-badge", b.landing.conditionLabel, b.landing.isShortOrWet);
    document.getElementById("out-ldg-vref").textContent = `${b.landing.vrefKt} kt`;
    document.getElementById("out-ldg-vapp").textContent = `${b.landing.vappKt} kt (+${b.landing.windAddKt})`;
    document.getElementById("out-ldg-autobrake").textContent = b.landing.autobrake;
    document.getElementById("out-ldg-reverse").textContent = b.landing.reverse;

    document.getElementById("out-ldg-steps").innerHTML = b.landing.steps
      .map((s) => {
        const gearHtml =
          s.gear === "GEAR DOWN"
            ? `<span class="gear-tag mono">GEAR DOWN</span>`
            : `<span class="mono">${escapeHtml(s.gear)}</span>`;
        return `
        <tr>
          <td class="mono"><strong>${escapeHtml(s.distNM)}</strong></td>
          <td class="mono">${escapeHtml(s.ias)}</td>
          <td class="mono"><strong>${escapeHtml(s.flap)}</strong></td>
          <td>${gearHtml}</td>
          <td class="cell-muted">${escapeHtml(s.note)}</td>
        </tr>`;
      })
      .join("");

    // Card 5: TOD
    selectedApproachAltFt = b.tod.targetAltFt;
    if (selectedApproachAltFt !== 3000 && selectedApproachAltFt !== 5000) {
      el.todCustomAlt.value = selectedApproachAltFt;
    } else {
      el.todCustomAlt.value = "";
    }
    updateTodButtonsUI();
    renderTOD(b.tod);
  }

  function renderStationWx(prefix, wx) {
    document.getElementById(`wx-${prefix}-icao`).textContent = wx.icao;
    const catEl = document.getElementById(`wx-${prefix}-cat`);
    catEl.textContent = wx.flightCategory || "VFR";
    catEl.className = `flt-cat mono cat-${wx.flightCategory || "VFR"}`;
    document.getElementById(`wx-${prefix}-stats`).textContent =
      `${wx.tempC}°C / ${wx.dewpointC}°C · QNH ${Math.round(wx.qnhHpa)} · DA ${wx.densityAltFt.toLocaleString("pt-BR")} ft`;
    document.getElementById(`wx-${prefix}-metar`).textContent = wx.rawMetar;
  }

  function setStatusPill(id, label, isWarn) {
    const node = document.getElementById(id);
    node.textContent = label;
    node.className = `status-pill ${isWarn ? "status-warn" : "status-nominal"}`;
  }

  function renderWeightBar(prefix, actual, max) {
    const pct = Math.min(100, Math.round((actual / max) * 100));
    document.getElementById(`${prefix}-text`).textContent =
      `${actual.toLocaleString("pt-BR")} / ${max.toLocaleString("pt-BR")} kg (${pct}%)`;
    const bar = document.getElementById(`${prefix}-bar`);
    bar.style.width = `${pct}%`;
    bar.className = `bar-fill ${actual > max ? "bar-danger" : pct >= 92 ? "bar-warn" : ""}`;
  }

  function updateTodButtonsUI() {
    document.querySelectorAll(".tod-btn").forEach((btn) => {
      btn.classList.toggle(
        "active",
        Number(btn.dataset.alt) === selectedApproachAltFt && !el.todCustomAlt.value
      );
    });
  }

  function recalcTODClient() {
    if (!currentBriefing) return;
    const fl = currentBriefing.route.cruise.finalFL;
    const cruiseAlt = fl * 100;
    const delta = Math.max(0, cruiseAlt - selectedApproachAltFt);
    const baseNM = Math.round((delta / 1000) * 3);
    const windCorr = Math.round((currentBriefing.cruiseWind.componentKt * 0.5) / 10);
    const withDecel = Math.max(10, baseNM + windCorr + 10);
    const vs = Math.round((currentBriefing.route.cruise.groundSpeed * 5) / 100) * 100;

    currentBriefing.tod = {
      cruiseFL: fl,
      cruiseAltFt: cruiseAlt,
      targetAltFt: selectedApproachAltFt,
      deltaFt: delta,
      baseTodNM: baseNM,
      windCorrectionNM: windCorr,
      withDecelNM: withDecel,
      descentRateFpm: vs
    };
    renderTOD(currentBriefing.tod);
  }

  function renderTOD(tod) {
    document.getElementById("out-tod-base").textContent = `${tod.baseTodNM} NM`;
    document.getElementById("out-tod-formula").textContent = `(${(tod.deltaFt / 1000).toFixed(1)} × 3)`;
    const sign = tod.windCorrectionNM > 0 ? "+" : "";
    document.getElementById("out-tod-wind").textContent = `${sign}${tod.windCorrectionNM} NM`;
    document.getElementById("out-tod-decel").textContent = `${tod.withDecelNM} NM`;
    document.getElementById("out-tod-vs").textContent = `-${tod.descentRateFpm.toLocaleString("pt-BR")} fpm`;
    document.getElementById("out-tod-fl").textContent =
      `FL${tod.cruiseFL} → ${tod.targetAltFt.toLocaleString("pt-BR")} ft`;
  }

  // History persistence
  function loadHistory() {
    try {
      const raw = localStorage.getItem(HISTORY_KEY);
      historyItems = raw ? JSON.parse(raw) : [];
      if (!Array.isArray(historyItems)) historyItems = [];
    } catch {
      historyItems = [];
    }
    renderHistory();
  }

  function saveHistory() {
    try {
      localStorage.setItem(HISTORY_KEY, JSON.stringify(historyItems));
    } catch {
      // ignore
    }
  }

  function addToHistory(briefing) {
    historyItems.unshift(briefing);
    if (historyItems.length > MAX_HISTORY) {
      historyItems = historyItems.slice(0, MAX_HISTORY);
    }
    saveHistory();
    renderHistory();
  }

  function renderHistory() {
    el.historyCard.hidden = historyItems.length === 0;
    if (historyItems.length === 0) return;

    el.historyList.innerHTML = historyItems
      .map((item) => {
        const isActive = currentBriefing && currentBriefing.id === item.id;
        const airlinePart = item.airline ? ` · ${escapeHtml(item.airline)}` : "";
        return `
          <div class="history-item ${isActive ? "active" : ""}" data-id="${escapeHtml(item.id)}" role="button" tabindex="0">
            <div class="history-main">
              <span class="history-route mono">${escapeHtml(item.origin.icao)} → ${escapeHtml(item.destination.icao)}</span>
              <span class="history-meta">${escapeHtml(item.aircraft.id)}${airlinePart} · ${item.route.distanceNM.toLocaleString("pt-BR")} NM</span>
            </div>
            <button type="button" class="history-del" data-del="${escapeHtml(item.id)}" title="Remover" aria-label="Remover">×</button>
          </div>
        `;
      })
      .join("");

    el.historyList.querySelectorAll(".history-item").forEach((node) => {
      node.addEventListener("click", (e) => {
        if (e.target.closest(".history-del")) return;
        const found = historyItems.find((h) => h.id === node.dataset.id);
        if (!found) return;
        currentBriefing = found;
        el.originInput.value = found.origin.icao;
        el.destInput.value = found.destination.icao;
        el.aircraftSelect.value = found.aircraft.id;
        el.airlineInput.value = found.airline || "";
        updateAirportHints();
        renderBriefing(found);
        setMode("dispatched");
        renderHistory();
      });
    });

    el.historyList.querySelectorAll(".history-del").forEach((btn) => {
      btn.addEventListener("click", (e) => {
        e.stopPropagation();
        historyItems = historyItems.filter((h) => h.id !== btn.dataset.del);
        saveHistory();
        renderHistory();
      });
    });
  }

  let toastTimer = null;
  function showToast(msg) {
    el.toast.textContent = msg;
    el.toast.hidden = false;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
      el.toast.hidden = true;
    }, 2400);
  }

  function escapeHtml(str) {
    return String(str)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  document.addEventListener("DOMContentLoaded", init);
})();
