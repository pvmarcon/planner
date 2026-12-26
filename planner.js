/**
 * RFS Quick Flight Briefing — Calculation Engine
 * Implements Haversine distance, initial bearing, wind-based runway selection,
 * RVSM odd/even FL & step climb, payload/fuel/meals, flap schedules, TOD (3x rule),
 * and Markdown export.
 */

window.RFSPlanner = (function () {
  const EARTH_RADIUS_NM = 3440.065;

  function toRad(deg) {
    return (deg * Math.PI) / 180;
  }

  function toDeg(rad) {
    return (rad * 180) / Math.PI;
  }

  /**
   * Haversine great-circle distance in Nautical Miles (NM)
   */
  function haversineNM(lat1, lon1, lat2, lon2) {
    const dLat = toRad(lat2 - lat1);
    const dLon = toRad(lon2 - lon1);
    const a =
      Math.sin(dLat / 2) * Math.sin(dLat / 2) +
      Math.cos(toRad(lat1)) *
        Math.cos(toRad(lat2)) *
        Math.sin(dLon / 2) *
        Math.sin(dLon / 2);
    const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
    return EARTH_RADIUS_NM * c;
  }

  /**
   * Initial true bearing from origin to destination (0-359 deg)
   */
  function initialBearing(lat1, lon1, lat2, lon2) {
    const phi1 = toRad(lat1);
    const phi2 = toRad(lat2);
    const dLambda = toRad(lon2 - lon1);
    const y = Math.sin(dLambda) * Math.cos(phi2);
    const x =
      Math.cos(phi1) * Math.sin(phi2) -
      Math.sin(phi1) * Math.cos(phi2) * Math.cos(dLambda);
    const theta = Math.atan2(y, x);
    return (Math.round(toDeg(theta)) + 360) % 360;
  }

  /**
   * Pick best main runway based on wind direction (deg) and speed (kt).
   * If wind is omitted, falls back to airport's preferred main runway.
   */
  function selectRunway(airport, windDirDeg, windSpeedKt) {
    const runways = airport.runways;
    const hasWindDir =
      windDirDeg !== null &&
      windDirDeg !== undefined &&
      windDirDeg !== "" &&
      !Number.isNaN(Number(windDirDeg));

    if (!hasWindDir) {
      const pref = runways.find((r) => r.preferred) || runways[0];
      return {
        runway: pref,
        reason: "Vento calmo / não informado (pista preferencial)",
        headwindKt: 0,
        crosswindKt: 0,
        usedWind: false
      };
    }

    const wDir = ((Number(windDirDeg) % 360) + 360) % 360;
    const wSpd =
      windSpeedKt !== null &&
      windSpeedKt !== undefined &&
      windSpeedKt !== "" &&
      !Number.isNaN(Number(windSpeedKt))
        ? Math.max(0, Number(windSpeedKt))
        : 10; // assume 10 kt for alignment scoring if only direction was given

    let best = null;
    let bestScore = -Infinity;

    for (const rwy of runways) {
      const angleDiffRad = toRad(wDir - rwy.heading);
      const headwind = Math.cos(angleDiffRad) * wSpd;
      const crosswind = Math.abs(Math.sin(angleDiffRad) * wSpd);
      // Favor headwind strongly, break ties with runway length & preferred flag
      const score = headwind * 10 + rwy.lengthM * 0.001 + (rwy.preferred ? 0.5 : 0);

      if (score > bestScore) {
        bestScore = score;
        best = {
          runway: rwy,
          headwindKt: Math.round(headwind),
          crosswindKt: Math.round(crosswind),
          usedWind: true,
          windSpeedProvided:
            windSpeedKt !== null && windSpeedKt !== undefined && windSpeedKt !== ""
        };
      }
    }

    const dirText = String(Math.round(wDir)).padStart(3, "0") + "°";
    if (best.windSpeedProvided) {
      const hwLabel =
        best.headwindKt >= 0
          ? `${best.headwindKt} kt proa`
          : `${Math.abs(best.headwindKt)} kt cauda`;
      best.reason = `Vento ${dirText}/${wSpd} kt (${hwLabel}, ${best.crosswindKt} kt través)`;
    } else {
      best.reason = `Alinhada ao vento de ${dirText}`;
    }

    return best;
  }

  /**
   * Format decimal hours into "XXh YYm"
   */
  function formatHours(decimalHours) {
    const totalMinutes = Math.round(decimalHours * 60);
    const hrs = Math.floor(totalMinutes / 60);
    const mins = totalMinutes % 60;
    return `${String(hrs).padStart(2, "0")}h ${String(mins).padStart(2, "0")}m`;
  }

  /**
   * Compute cruise Flight Level (FL) and Step Climb using RVSM semicircular rule:
   * 000°–179° (Eastbound) = ODD FL (FL310, FL330, FL350, FL370, FL390, FL410)
   * 180°–359° (Westbound) = EVEN FL (FL300, FL320, FL340, FL360, FL380, FL400)
   */
  function computeCruiseLevel(distanceNM, durationHrs, bearingDeg, aircraft) {
    const isEastbound = bearingDeg >= 0 && bearingDeg < 180;
    const parityLabel = isEastbound
      ? "Ímpar (Rumo Leste 000°–179°)"
      : "Par (Rumo Oeste 180°–359°)";

    // Very short flights (e.g., Ponte Aérea SBSP-SBRJ ~197 NM)
    if (distanceNM < 260) {
      const fl = isEastbound ? 270 : 280;
      return {
        initialFL: fl,
        finalFL: fl,
        hasStepClimb: false,
        display: `FL${fl}`,
        detail: `Voo curto (< 260 NM) — Regra ${parityLabel}`,
        parityLabel
      };
    }

    if (distanceNM < 600) {
      const fl = isEastbound
        ? aircraft.preferredFL.short.odd
        : aircraft.preferredFL.short.even;
      return {
        initialFL: fl,
        finalFL: fl,
        hasStepClimb: false,
        display: `FL${fl}`,
        detail: `Regra ${parityLabel}`,
        parityLabel
      };
    }

    // Long-haul flight: recommend Step Climb
    if (durationHrs >= 5.0 || distanceNM >= 2200) {
      const initFL = isEastbound
        ? aircraft.preferredFL.long.odd
        : aircraft.preferredFL.long.even;
      const stepFL = isEastbound
        ? aircraft.preferredFL.long.stepToOdd
        : aircraft.preferredFL.long.stepToEven;

      if (stepFL && stepFL > initFL) {
        const midFL = stepFL - initFL >= 40 ? initFL + 20 : null;
        const sequence = midFL
          ? `FL${initFL} → FL${midFL} → FL${stepFL}`
          : `FL${initFL} → FL${stepFL}`;
        return {
          initialFL: initFL,
          finalFL: stepFL,
          hasStepClimb: true,
          display: sequence,
          detail: `Step Climb após ~45% da rota (alívio de combustível) — Regra ${parityLabel}`,
          parityLabel
        };
      }
    }

    // Medium flight
    const fl = isEastbound
      ? aircraft.preferredFL.medium.odd
      : aircraft.preferredFL.medium.even;
    return {
      initialFL: fl,
      finalFL: fl,
      hasStepClimb: false,
      display: `FL${fl}`,
      detail: `Regra ${parityLabel}`,
      parityLabel
    };
  }

  /**
   * Calculate Manual TOD using the 3x rule:
   * TOD (NM) = ((Cruise Alt - Target Approach Alt) / 1000) * 3
   */
  function calculateTOD(cruiseFL, targetAltFt, cruiseSpeedKts) {
    const cruiseAltFt = cruiseFL * 100;
    const deltaFt = Math.max(0, cruiseAltFt - targetAltFt);
    const deltaThousands = deltaFt / 1000;
    const baseTodNM = Math.round(deltaThousands * 3);
    const withDecelNM = baseTodNM + 10;
    // Standard 3-degree descent rate ~ GS * 5
    const descentRateFpm = Math.round((cruiseSpeedKts * 5) / 100) * 100;

    return {
      cruiseFL,
      cruiseAltFt,
      targetAltFt,
      deltaFt,
      baseTodNM,
      withDecelNM,
      descentRateFpm
    };
  }

  function randomBetween(min, max) {
    return min + Math.random() * (max - min);
  }

  /**
   * Generate a complete Flight Briefing object
   */
  function generateBriefing(params) {
    const data = window.RFS_DATA;
    const originCode = (params.origin || "").trim().toUpperCase();
    const destCode = (params.destination || "").trim().toUpperCase();
    const aircraftId = params.aircraft;
    const airline = (params.airline || "").trim();
    const windDir = params.windDir;
    const windSpeed = params.windSpeed;
    const targetApproachAltFt = Number(params.targetApproachAltFt) || 3000;

    const origin = data.airports[originCode];
    const destination = data.airports[destCode];
    const aircraft = data.aircraft[aircraftId];

    if (!origin) {
      return { error: `Aeroporto de origem "${originCode}" não encontrado na base de dados.` };
    }
    if (!destination) {
      return { error: `Aeroporto de destino "${destCode}" não encontrado na base de dados.` };
    }
    if (origin.icao === destination.icao) {
      return { error: "Aeroporto de origem e destino devem ser diferentes." };
    }
    if (!aircraft) {
      return { error: `Aeronave "${aircraftId}" não encontrada na base de dados.` };
    }

    // Distance & Bearing
    const distanceNM = Math.round(
      haversineNM(origin.lat, origin.lon, destination.lat, destination.lon)
    );
    const bearingDeg = initialBearing(
      origin.lat,
      origin.lon,
      destination.lat,
      destination.lon
    );

    // Duration (cruise + terminal climb/descent overhead)
    const terminalOverheadHrs = distanceNM < 300 ? 0.25 : 0.35;
    const durationHrs = distanceNM / aircraft.cruiseSpeedKts + terminalOverheadHrs;

    // Runways
    const depRunway = selectRunway(origin, windDir, windSpeed);
    const arrRunway = selectRunway(destination, windDir, windSpeed);

    // Short runway evaluation
    const isShortTakeoff =
      origin.shortRunway || depRunway.runway.lengthM < aircraft.minRunwayM;
    const isShortLanding =
      destination.shortRunway || arrRunway.runway.lengthM < aircraft.minRunwayM;
    const isWeightRestricted = isShortTakeoff || isShortLanding;

    // Cruise FL & Step Climb
    const cruise = computeCruiseLevel(distanceNM, durationHrs, bearingDeg, aircraft);

    // Payload (PAX & Cargo)
    let loadFactor = randomBetween(aircraft.loadFactor[0], aircraft.loadFactor[1]);
    if (isWeightRestricted) {
      loadFactor = Math.min(loadFactor, aircraft.shortRunwayPaxFactor);
    }
    const pax = Math.max(10, Math.round(aircraft.maxPax * loadFactor));
    const occupancyPct = Math.round((pax / aircraft.maxPax) * 100);

    let cargoKg = randomBetween(aircraft.cargoRangeKg[0], aircraft.cargoRangeKg[1]);
    if (isWeightRestricted) {
      cargoKg *= aircraft.shortRunwayCargoFactor;
    }
    cargoKg = Math.round(cargoKg / 100) * 100;

    // Meals rule: < 5h -> 1 service, >= 5h -> 2 services
    const mealsCount = durationHrs < 5 ? 1 : 2;
    const mealsLabel =
      mealsCount === 1
        ? "1 serviço (voo < 5h)"
        : "2 serviços (voo ≥ 5h)";

    // Fuel calculation (Trip + 1h15–1h25 reserve)
    const tripFuelKg = Math.round((durationHrs * aircraft.fuelBurnKgPerHr) / 100) * 100;
    const reserveFuelKg =
      Math.round((aircraft.reserveHours * aircraft.fuelBurnKgPerHr) / 100) * 100;
    const totalFuelKg = tripFuelKg + reserveFuelKg;
    const totalFuelHrs = durationHrs + aircraft.reserveHours;

    // Operational alerts
    const alerts = [];
    if (origin.shortRunway) {
      alerts.push({
        level: "warning",
        text: `Decolagem em pista curta (${origin.icao} — ${depRunway.runway.lengthM} m): flap de decolagem aumentado e peso reduzido aplicados.`
      });
    }
    if (destination.shortRunway) {
      alerts.push({
        level: "warning",
        text: `Pouso em pista curta (${destination.icao} — ${arrRunway.runway.lengthM} m): usar Autobrake elevado, Full Reverse e flap máximo.`
      });
    }
    if (depRunway.runway.lengthM < aircraft.minRunwayM) {
      alerts.push({
        level: "danger",
        text: `${aircraft.name} exige idealmente ≥ ${aircraft.minRunwayM.toLocaleString("pt-BR")} m, mas ${origin.icao} RWY ${depRunway.runway.id} tem ${depRunway.runway.lengthM.toLocaleString("pt-BR")} m.`
      });
    }
    if (arrRunway.runway.lengthM < aircraft.minRunwayM) {
      alerts.push({
        level: "danger",
        text: `${aircraft.name} exige idealmente ≥ ${aircraft.minRunwayM.toLocaleString("pt-BR")} m, mas ${destination.icao} RWY ${arrRunway.runway.id} tem ${arrRunway.runway.lengthM.toLocaleString("pt-BR")} m.`
      });
    }
    if (distanceNM > aircraft.maxRangeNM) {
      alerts.push({
        level: "danger",
        text: `Distância (${distanceNM.toLocaleString("pt-BR")} NM) excede o alcance máximo do ${aircraft.id} (${aircraft.maxRangeNM.toLocaleString("pt-BR")} NM). Considere um widebody ou escala técnica.`
      });
    }

    // Takeoff & Landing profiles
    const takeoffConfig = isShortTakeoff
      ? aircraft.takeoffFlaps.shortRunway
      : aircraft.takeoffFlaps.normal;

    const tod = calculateTOD(
      cruise.finalFL,
      targetApproachAltFt,
      aircraft.cruiseSpeedKts
    );

    return {
      id: `${Date.now()}-${origin.icao}-${destination.icao}`,
      generatedAt: new Date().toISOString(),
      inputs: {
        origin: origin.icao,
        destination: destination.icao,
        aircraft: aircraft.id,
        airline,
        windDir: windDir !== undefined && windDir !== null ? String(windDir) : "",
        windSpeed: windSpeed !== undefined && windSpeed !== null ? String(windSpeed) : "",
        targetApproachAltFt
      },
      origin,
      destination,
      aircraft,
      airline,
      route: {
        distanceNM,
        bearingDeg,
        durationHrs,
        durationFormatted: formatHours(durationHrs),
        depRunway,
        arrRunway,
        cruise
      },
      payload: {
        pax,
        maxPax: aircraft.maxPax,
        occupancyPct,
        cargoKg,
        isWeightRestricted,
        mealsCount,
        mealsLabel,
        tripFuelKg,
        reserveFuelKg,
        reserveFormatted: formatHours(aircraft.reserveHours),
        totalFuelKg,
        totalFuelHrs,
        totalFuelFormatted: formatHours(totalFuelHrs)
      },
      takeoff: {
        isShortRunway: isShortTakeoff,
        config: takeoffConfig,
        retraction: aircraft.takeoffFlaps.retraction
      },
      landing: {
        isShortRunway: isShortLanding,
        vref: isShortLanding
          ? aircraft.approach.vrefShort
          : aircraft.approach.vrefNormal,
        autobrake: isShortLanding
          ? aircraft.approach.autobrakeShort
          : aircraft.approach.autobrakeNormal,
        reverse: isShortLanding
          ? aircraft.approach.reverseShort
          : aircraft.approach.reverseNormal,
        steps: aircraft.approach.steps
      },
      tod,
      alerts
    };
  }

  /**
   * Render full briefing as clean Markdown for clipboard copy
   */
  function formatBriefingMarkdown(b) {
    const headerTitle = b.airline
      ? `# RFS Flight Briefing — ${b.airline} | ${b.origin.icao} → ${b.destination.icao}`
      : `# RFS Flight Briefing — ${b.origin.icao} → ${b.destination.icao}`;

    const lines = [
      headerTitle,
      `**Aeronave:** ${b.aircraft.name} (${b.aircraft.category}) | **Velocidade de Cruzeiro:** ${b.aircraft.cruiseSpeedKts} kt (${b.aircraft.cruiseMach})`,
      ""
    ];

    if (b.alerts.length > 0) {
      lines.push("## Alertas Operacionais");
      b.alerts.forEach((a) => lines.push(`- ${a.text}`));
      lines.push("");
    }

    lines.push(
      "## 1. Resumo da Rota",
      `- **Origem:** ${b.origin.icao} (${b.origin.name}) — RWY **${b.route.depRunway.runway.id}** (${b.route.depRunway.runway.lengthM} m) | ${b.route.depRunway.reason}`,
      `- **Destino:** ${b.destination.icao} (${b.destination.name}) — RWY **${b.route.arrRunway.runway.id}** (${b.route.arrRunway.runway.lengthM} m) | ${b.route.arrRunway.reason}`,
      `- **Distância:** ${b.route.distanceNM.toLocaleString("pt-BR")} NM (Proa ${String(b.route.bearingDeg).padStart(3, "0")}°)`,
      `- **Duração Estimada:** ${b.route.durationFormatted}`,
      `- **Nível de Cruzeiro:** **${b.route.cruise.display}** (${b.route.cruise.detail})`,
      "",
      "## 2. Cargas e Combustível (Gate)",
      `- **PAX:** ${b.payload.pax} / ${b.payload.maxPax} (${b.payload.occupancyPct}%)${b.payload.isWeightRestricted ? " — *Reduzido para pista curta*" : ""}`,
      `- **CARGO:** ${b.payload.cargoKg.toLocaleString("pt-BR")} kg`,
      `- **MEALS:** ${b.payload.mealsLabel}`,
      `- **FUEL:** **${b.payload.totalFuelFormatted}** (**${b.payload.totalFuelKg.toLocaleString("pt-BR")} kg**) — Trip: ${b.payload.tripFuelKg.toLocaleString("pt-BR")} kg + Reserva (${b.payload.reserveFormatted}): ${b.payload.reserveFuelKg.toLocaleString("pt-BR")} kg`,
      "",
      `## 3. Sequência de Flaps na Decolagem (${b.takeoff.isShortRunway ? "Pista Curta" : "Pista Normal"})`,
      `- **Solo / Alinhamento:** **${b.takeoff.config.position}** (VR aprox. ${b.takeoff.config.vrKts}) — ${b.takeoff.config.notes}`
    );

    b.takeoff.retraction.forEach((step) => {
      lines.push(`- **${step.ias}:** ${step.flap} — ${step.note}`);
    });

    lines.push(
      "",
      `## 4. Sequência de Aproximação e Pouso (${b.landing.isShortRunway ? "Pista Curta" : "Pista Normal"})`,
      `- **VREF:** ${b.landing.vref} | **AUTOBRAKE:** ${b.landing.autobrake} | **REVERSO:** ${b.landing.reverse}`
    );

    b.landing.steps.forEach((step) => {
      lines.push(
        `- **${step.distNM}** | ${step.ias} | **${step.flap}** | Gear: ${step.gear} — ${step.note}`
      );
    });

    lines.push(
      "",
      "## 5. Cálculo Manual de TOD (Regra dos 3x)",
      `- **Descida:** FL${b.tod.cruiseFL} (${b.tod.cruiseAltFt.toLocaleString("pt-BR")} ft) → ${b.tod.targetAltFt.toLocaleString("pt-BR")} ft (Δ ${b.tod.deltaFt.toLocaleString("pt-BR")} ft)`,
      `- **TOD Exato (3x):** **${b.tod.baseTodNM} NM** do ponto de aproximação`,
      `- **TOD Recomendado (+10 NM desaceleração):** **${b.tod.withDecelNM} NM**`,
      `- **Razão de Descida Sugerida (VS):** ~-${b.tod.descentRateFpm.toLocaleString("pt-BR")} ft/min`
    );

    return lines.join("\n");
  }

  return {
    haversineNM,
    initialBearing,
    selectRunway,
    formatHours,
    computeCruiseLevel,
    calculateTOD,
    generateBriefing,
    formatBriefingMarkdown
  };
})();
