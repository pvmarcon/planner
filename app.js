/**
 * RFS Quick Flight Briefing — UI Controller & localStorage History
 */

(function () {
  const HISTORY_KEY = "rfs_dispatch_history_v1";
  const MAX_HISTORY = 12;

  let currentBriefing = null;
  let historyItems = [];
  let selectedApproachAltFt = 3000;

  // DOM References
  const el = {
    zuluTime: document.getElementById("zulu-time"),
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
    airportsList: document.getElementById("airports-list"),
    airlinesList: document.getElementById("airlines-list"),
    formError: document.getElementById("form-error"),
    historyList: document.getElementById("history-list"),
    clearHistoryBtn: document.getElementById("clear-history-btn"),
    emptyState: document.getElementById("empty-state"),
    briefingOutput: document.getElementById("briefing-output"),
    rerollBtn: document.getElementById("reroll-payload-btn"),
    copyBtn: document.getElementById("copy-markdown-btn"),
    alertsContainer: document.getElementById("alerts-container"),
    todCustomAlt: document.getElementById("tod-custom-alt"),
    toast: document.getElementById("toast")
  };

  function init() {
    populateDatalistsAndSelect();
    startZuluClock();
    loadHistory();
    bindEvents();

    // Auto-load most recent history item if present, else pre-fill SBSP -> SBRJ
    if (historyItems.length > 0) {
      loadBriefingFromHistory(historyItems[0]);
    } else {
      el.originInput.value = "SBSP";
      el.destInput.value = "SBRJ";
      el.aircraftSelect.value = "B737-800";
      el.airlineInput.value = "GOL";
      updateAirportHints();
    }
  }

  function populateDatalistsAndSelect() {
    const { airports, aircraft, airlines } = window.RFS_DATA;

    // Airports datalist
    const airportCodes = Object.keys(airports).sort();
    el.airportsList.innerHTML = airportCodes
      .map((code) => {
        const a = airports[code];
        return `<option value="${a.icao}">${a.icao} — ${a.name} (${a.city})</option>`;
      })
      .join("");

    // Airlines datalist
    el.airlinesList.innerHTML = airlines
      .map((name) => `<option value="${name}"></option>`)
      .join("");

    // Aircraft select grouped by category
    const narrowbodies = [];
    const widebodies = [];
    Object.values(aircraft).forEach((ac) => {
      if (ac.category === "Narrowbody") narrowbodies.push(ac);
      else widebodies.push(ac);
    });

    const makeOptions = (list) =>
      list
        .map(
          (ac) =>
            `<option value="${ac.id}">${ac.id} — ${ac.name} (${ac.maxPax} PAX)</option>`
        )
        .join("");

    el.aircraftSelect.innerHTML = `
      <optgroup label="Narrowbody (Curto / Médio Alcance)">
        ${makeOptions(narrowbodies)}
      </optgroup>
      <optgroup label="Widebody (Médio / Longo Alcance)">
        ${makeOptions(widebodies)}
      </optgroup>
    `;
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

  function updateAirportHints() {
    const { airports } = window.RFS_DATA;
    const orig = airports[el.originInput.value.trim().toUpperCase()];
    const dest = airports[el.destInput.value.trim().toUpperCase()];

    el.originHint.textContent = orig
      ? `${orig.name}${orig.shortRunway ? " · Pista curta" : ""}`
      : "Ex: SBSP, SBGR, KMCO";
    el.destHint.textContent = dest
      ? `${dest.name}${dest.shortRunway ? " · Pista curta" : ""}`
      : "Ex: SBRJ, SBSV, KJFK";
  }

  function bindEvents() {
    el.originInput.addEventListener("input", updateAirportHints);
    el.destInput.addEventListener("input", updateAirportHints);

    el.swapBtn.addEventListener("click", () => {
      const temp = el.originInput.value;
      el.originInput.value = el.destInput.value;
      el.destInput.value = temp;
      updateAirportHints();
    });

    el.form.addEventListener("submit", (e) => {
      e.preventDefault();
      handleGenerate(true);
    });

    // Quick preset buttons
    document.querySelectorAll(".preset-btn").forEach((btn) => {
      btn.addEventListener("click", () => {
        el.originInput.value = btn.dataset.origin;
        el.destInput.value = btn.dataset.dest;
        el.aircraftSelect.value = btn.dataset.aircraft;
        el.airlineInput.value = btn.dataset.airline || "";
        el.windDirInput.value = "";
        el.windSpeedInput.value = "";
        updateAirportHints();
        handleGenerate(true);
      });
    });

    // Re-roll PAX & Cargo
    el.rerollBtn.addEventListener("click", () => {
      if (!currentBriefing) return;
      handleGenerate(false);
      showToast("Cargas (PAX/Cargo) atualizadas.");
    });

    // Copy Markdown
    el.copyBtn.addEventListener("click", async () => {
      if (!currentBriefing) return;
      const md = window.RFSPlanner.formatBriefingMarkdown(currentBriefing);
      try {
        await navigator.clipboard.writeText(md);
        showToast("Briefing copiado em Markdown!");
      } catch {
        // Fallback for file:// or restricted clipboard contexts
        const ta = document.createElement("textarea");
        ta.value = md;
        ta.style.position = "fixed";
        ta.style.opacity = "0";
        document.body.appendChild(ta);
        ta.select();
        document.execCommand("copy");
        document.body.removeChild(ta);
        showToast("Briefing copiado em Markdown!");
      }
    });

    // TOD Approach Altitude buttons
    document.querySelectorAll(".tod-alt-btn").forEach((btn) => {
      btn.addEventListener("click", () => {
        selectedApproachAltFt = Number(btn.dataset.alt);
        el.todCustomAlt.value = "";
        updateTodButtonsUI();
        recalculateAndRenderTOD();
      });
    });

    el.todCustomAlt.addEventListener("input", () => {
      const val = Number(el.todCustomAlt.value);
      if (val >= 500 && val <= 20000) {
        selectedApproachAltFt = val;
        document
          .querySelectorAll(".tod-alt-btn")
          .forEach((b) => b.classList.remove("active"));
        recalculateAndRenderTOD();
      }
    });

    // Clear History
    el.clearHistoryBtn.addEventListener("click", () => {
      historyItems = [];
      saveHistory();
      renderHistory();
      showToast("Histórico limpo.");
    });
  }

  function updateTodButtonsUI() {
    document.querySelectorAll(".tod-alt-btn").forEach((btn) => {
      btn.classList.toggle(
        "active",
        Number(btn.dataset.alt) === selectedApproachAltFt && !el.todCustomAlt.value
      );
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

  function handleGenerate(saveToHistory) {
    showError("");
    const result = window.RFSPlanner.generateBriefing({
      origin: el.originInput.value,
      destination: el.destInput.value,
      aircraft: el.aircraftSelect.value,
      airline: el.airlineInput.value,
      windDir: el.windDirInput.value,
      windSpeed: el.windSpeedInput.value,
      targetApproachAltFt: selectedApproachAltFt
    });

    if (result.error) {
      showError(result.error);
      return;
    }

    currentBriefing = result;
    renderBriefing(result);

    if (saveToHistory) {
      addToHistory(result);
    }
  }

  function recalculateAndRenderTOD() {
    if (!currentBriefing) return;
    currentBriefing.tod = window.RFSPlanner.calculateTOD(
      currentBriefing.route.cruise.finalFL,
      selectedApproachAltFt,
      currentBriefing.aircraft.cruiseSpeedKts
    );
    currentBriefing.inputs.targetApproachAltFt = selectedApproachAltFt;
    renderTOD(currentBriefing.tod);
  }

  function renderBriefing(b) {
    el.emptyState.hidden = true;
    el.briefingOutput.hidden = false;

    // Header
    document.getElementById("out-origin-icao").textContent = b.origin.icao;
    document.getElementById("out-dest-icao").textContent = b.destination.icao;

    const airlineBadge = document.getElementById("out-airline-badge");
    if (b.airline) {
      airlineBadge.textContent = b.airline;
      airlineBadge.hidden = false;
    } else {
      airlineBadge.hidden = true;
    }

    document.getElementById(
      "out-route-subtitle"
    ).textContent = `${b.origin.name} → ${b.destination.name} · ${b.aircraft.name}`;

    // Alerts
    if (b.alerts.length > 0) {
      el.alertsContainer.hidden = false;
      el.alertsContainer.innerHTML = b.alerts
        .map(
          (a) =>
            `<div class="alert-item alert-${a.level}"><span>${
              a.level === "danger" ? "▲" : "⚠"
            }</span><span>${escapeHtml(a.text)}</span></div>`
        )
        .join("");
    } else {
      el.alertsContainer.hidden = true;
      el.alertsContainer.innerHTML = "";
    }

    // Card 1: Route Summary
    document.getElementById(
      "out-acft-tag"
    ).textContent = `${b.aircraft.id} · ${b.aircraft.category}`;
    document.getElementById(
      "out-distance"
    ).textContent = `${b.route.distanceNM.toLocaleString("pt-BR")} NM`;
    document.getElementById("out-bearing").textContent = `Proa ${String(
      b.route.bearingDeg
    ).padStart(3, "0")}°`;
    document.getElementById("out-duration").textContent = b.route.durationFormatted;
    document.getElementById(
      "out-speed"
    ).textContent = `${b.aircraft.cruiseSpeedKts} kt (${b.aircraft.cruiseMach})`;
    document.getElementById("out-fl").textContent = b.route.cruise.display;
    document.getElementById("out-fl-detail").textContent = b.route.cruise.detail;

    // Departure Runway
    const depTag = document.getElementById("out-dep-tag");
    depTag.textContent = b.takeoff.isShortRunway ? "Pista Curta" : "Pista Normal";
    depTag.className = `pill ${
      b.takeoff.isShortRunway ? "pill-amber" : "pill-nominal"
    }`;
    document.getElementById(
      "out-dep-rwy"
    ).textContent = `RWY ${b.route.depRunway.runway.id}`;
    document.getElementById(
      "out-dep-len"
    ).textContent = `${b.route.depRunway.runway.lengthM.toLocaleString("pt-BR")} m`;
    document.getElementById("out-dep-reason").textContent = b.route.depRunway.reason;
    document.getElementById("out-dep-note").textContent = b.origin.notes || "";

    // Arrival Runway
    const arrTag = document.getElementById("out-arr-tag");
    arrTag.textContent = b.landing.isShortRunway ? "Pista Curta" : "Pista Normal";
    arrTag.className = `pill ${
      b.landing.isShortRunway ? "pill-amber" : "pill-nominal"
    }`;
    document.getElementById(
      "out-arr-rwy"
    ).textContent = `RWY ${b.route.arrRunway.runway.id}`;
    document.getElementById(
      "out-arr-len"
    ).textContent = `${b.route.arrRunway.runway.lengthM.toLocaleString("pt-BR")} m`;
    document.getElementById("out-arr-reason").textContent = b.route.arrRunway.reason;
    document.getElementById("out-arr-note").textContent = b.destination.notes || "";

    // Card 2: Payload & Fuel
    document.getElementById("out-weight-badge").hidden = !b.payload.isWeightRestricted;
    document.getElementById("out-pax").textContent = `${b.payload.pax}`;
    document.getElementById(
      "out-pax-sub"
    ).textContent = `de ${b.payload.maxPax} (${b.payload.occupancyPct}%)`;
    document.getElementById(
      "out-cargo"
    ).textContent = `${b.payload.cargoKg.toLocaleString("pt-BR")} kg`;
    document.getElementById("out-meals").textContent = `${b.payload.mealsCount}x`;
    document.getElementById("out-meals-sub").textContent = b.payload.mealsLabel;
    document.getElementById("out-fuel-time").textContent =
      b.payload.totalFuelFormatted;
    document.getElementById(
      "out-fuel-kg"
    ).textContent = `${b.payload.totalFuelKg.toLocaleString("pt-BR")} kg`;
    document.getElementById(
      "out-fuel-breakdown"
    ).textContent = `Trip Fuel: ${b.payload.tripFuelKg.toLocaleString(
      "pt-BR"
    )} kg (${b.route.durationFormatted}) + Reserva (${
      b.payload.reserveFormatted
    }): ${b.payload.reserveFuelKg.toLocaleString("pt-BR")} kg`;

    // Card 3: Takeoff Flaps
    const toMode = document.getElementById("out-to-mode");
    toMode.textContent = b.takeoff.isShortRunway ? "Pista Curta" : "Pista Normal";
    toMode.className = `pill ${
      b.takeoff.isShortRunway ? "pill-amber" : "pill-nominal"
    }`;
    document.getElementById("out-to-flap").textContent = b.takeoff.config.position;
    document.getElementById("out-to-vr").textContent = b.takeoff.config.vrKts;
    document.getElementById("out-to-notes").textContent = b.takeoff.config.notes;

    document.getElementById("out-to-retraction").innerHTML = b.takeoff.retraction
      .map(
        (step) => `
        <tr>
          <td class="mono">${escapeHtml(step.ias)}</td>
          <td class="mono"><strong>${escapeHtml(step.flap)}</strong></td>
          <td class="cell-muted">${escapeHtml(step.note)}</td>
        </tr>`
      )
      .join("");

    // Card 4: Approach & Landing Flaps
    const ldgMode = document.getElementById("out-ldg-mode");
    ldgMode.textContent = b.landing.isShortRunway ? "Pista Curta" : "Pista Normal";
    ldgMode.className = `pill ${
      b.landing.isShortRunway ? "pill-amber" : "pill-nominal"
    }`;
    document.getElementById("out-ldg-vref").textContent = b.landing.vref;
    document.getElementById("out-ldg-autobrake").textContent = b.landing.autobrake;
    document.getElementById("out-ldg-reverse").textContent = b.landing.reverse;

    document.getElementById("out-ldg-steps").innerHTML = b.landing.steps
      .map((step) => {
        const gearHtml =
          step.gear === "GEAR DOWN"
            ? `<span class="gear-down-tag mono">GEAR DOWN</span>`
            : `<span class="mono">${escapeHtml(step.gear)}</span>`;
        return `
        <tr>
          <td class="mono"><strong>${escapeHtml(step.distNM)}</strong></td>
          <td class="mono">${escapeHtml(step.ias)}</td>
          <td class="mono"><strong>${escapeHtml(step.flap)}</strong></td>
          <td>${gearHtml}</td>
          <td class="cell-muted">${escapeHtml(step.note)}</td>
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

  function renderTOD(tod) {
    document.getElementById("out-tod-base").textContent = `${tod.baseTodNM} NM`;
    document.getElementById("out-tod-formula").textContent = `(${(
      tod.deltaFt / 1000
    ).toFixed(1)} × 3)`;
    document.getElementById("out-tod-decel").textContent = `${tod.withDecelNM} NM`;
    document.getElementById(
      "out-tod-fl"
    ).textContent = `FL${tod.cruiseFL} → ${tod.targetAltFt.toLocaleString("pt-BR")} ft`;
    document.getElementById(
      "out-tod-vs"
    ).textContent = `~-${tod.descentRateFpm.toLocaleString("pt-BR")} fpm`;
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
      // Ignore quota errors
    }
  }

  function addToHistory(briefing) {
    // Keep most recent first, cap at MAX_HISTORY
    historyItems.unshift(briefing);
    if (historyItems.length > MAX_HISTORY) {
      historyItems = historyItems.slice(0, MAX_HISTORY);
    }
    saveHistory();
    renderHistory();
  }

  function loadBriefingFromHistory(item) {
    currentBriefing = item;
    el.originInput.value = item.inputs.origin;
    el.destInput.value = item.inputs.destination;
    el.aircraftSelect.value = item.inputs.aircraft;
    el.airlineInput.value = item.inputs.airline || "";
    el.windDirInput.value = item.inputs.windDir || "";
    el.windSpeedInput.value = item.inputs.windSpeed || "";
    updateAirportHints();
    renderBriefing(item);
    renderHistory();
  }

  function renderHistory() {
    el.clearHistoryBtn.hidden = historyItems.length === 0;
    if (historyItems.length === 0) {
      el.historyList.innerHTML =
        '<p class="empty-history">Nenhum plano gerado ainda.</p>';
      return;
    }

    el.historyList.innerHTML = historyItems
      .map((item) => {
        const isActive = currentBriefing && currentBriefing.id === item.id;
        const airlinePart = item.airline ? ` · ${escapeHtml(item.airline)}` : "";
        return `
          <div class="history-item ${isActive ? "active" : ""}" data-id="${escapeHtml(
          item.id
        )}" role="button" tabindex="0">
            <div class="history-main">
              <span class="history-route mono">${escapeHtml(
                item.origin.icao
              )} → ${escapeHtml(item.destination.icao)}</span>
              <span class="history-meta">${escapeHtml(
                item.aircraft.id
              )}${airlinePart} · ${item.route.distanceNM.toLocaleString(
          "pt-BR"
        )} NM</span>
            </div>
            <button type="button" class="history-del" data-del="${escapeHtml(
              item.id
            )}" title="Remover do histórico" aria-label="Remover do histórico">×</button>
          </div>
        `;
      })
      .join("");

    el.historyList.querySelectorAll(".history-item").forEach((node) => {
      const id = node.dataset.id;
      node.addEventListener("click", (e) => {
        if (e.target.closest(".history-del")) return;
        const found = historyItems.find((h) => h.id === id);
        if (found) loadBriefingFromHistory(found);
      });
      node.addEventListener("keydown", (e) => {
        if (e.key === "Enter" || e.key === " ") {
          e.preventDefault();
          const found = historyItems.find((h) => h.id === id);
          if (found) loadBriefingFromHistory(found);
        }
      });
    });

    el.historyList.querySelectorAll(".history-del").forEach((btn) => {
      btn.addEventListener("click", (e) => {
        e.stopPropagation();
        const id = btn.dataset.del;
        historyItems = historyItems.filter((h) => h.id !== id);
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
