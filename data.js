/**
 * RFS Quick Flight Briefing — Embedded Aviation Database
 * Contains major airports (with main runways excluding short auxiliary strips)
 * and aircraft performance / flap / approach profiles.
 */

window.RFS_DATA = {
  airlines: [
    "GOL",
    "LATAM",
    "Azul",
    "Qatar Airways",
    "American Airlines",
    "United Airlines",
    "Delta Air Lines",
    "Iberia",
    "Aerolíneas Argentinas",
    "TAP Air Portugal",
    "Emirates",
    "Air France",
    "Lufthansa",
    "Copa Airlines",
    "SKY Airline"
  ],

  airports: {
    SBSP: {
      icao: "SBSP",
      iata: "CGH",
      name: "São Paulo / Congonhas",
      city: "São Paulo",
      country: "Brasil",
      lat: -23.6261,
      lon: -46.6564,
      elevationFt: 2631,
      shortRunway: true,
      notes: "Pista curta (1.940 m). Usar apenas pista principal 17R/35L (evitar auxiliar 17L/35R).",
      runways: [
        { id: "17R", heading: 169, lengthM: 1940, preferred: true },
        { id: "35L", heading: 349, lengthM: 1940, preferred: false }
      ]
    },
    SBRJ: {
      icao: "SBRJ",
      iata: "SDU",
      name: "Rio de Janeiro / Santos Dumont",
      city: "Rio de Janeiro",
      country: "Brasil",
      lat: -22.9105,
      lon: -43.1631,
      elevationFt: 11,
      shortRunway: true,
      notes: "Pista muito curta (1.323 m). Usar apenas 02R/20L (evitar auxiliar 02L/20R). Peso reduzido e flap máximo de decolagem obrigatórios.",
      runways: [
        { id: "02R", heading: 23, lengthM: 1323, preferred: true },
        { id: "20L", heading: 203, lengthM: 1323, preferred: false }
      ]
    },
    SBGR: {
      icao: "SBGR",
      iata: "GRU",
      name: "São Paulo / Guarulhos",
      city: "Guarulhos",
      country: "Brasil",
      lat: -23.4356,
      lon: -46.4731,
      elevationFt: 2461,
      shortRunway: false,
      notes: "Hub internacional. Pistas longas adequadas para todos os widebodies.",
      runways: [
        { id: "09L", heading: 93, lengthM: 3700, preferred: true },
        { id: "27R", heading: 273, lengthM: 3700, preferred: false },
        { id: "09R", heading: 93, lengthM: 3000, preferred: false },
        { id: "27L", heading: 273, lengthM: 3000, preferred: false }
      ]
    },
    SBGL: {
      icao: "SBGL",
      iata: "GIG",
      name: "Rio de Janeiro / Galeão",
      city: "Rio de Janeiro",
      country: "Brasil",
      lat: -22.8099,
      lon: -43.2506,
      elevationFt: 28,
      shortRunway: false,
      notes: "Pista 10/28 com 4.000 m ideal para voos intercontinentais.",
      runways: [
        { id: "10", heading: 100, lengthM: 4000, preferred: true },
        { id: "28", heading: 280, lengthM: 4000, preferred: false },
        { id: "15", heading: 149, lengthM: 3180, preferred: false },
        { id: "33", heading: 329, lengthM: 3180, preferred: false }
      ]
    },
    SBKP: {
      icao: "SBKP",
      iata: "VCP",
      name: "Campinas / Viracopos",
      city: "Campinas",
      country: "Brasil",
      lat: -23.0074,
      lon: -47.1345,
      elevationFt: 2170,
      shortRunway: false,
      notes: "Pista única longa (3.240 m), operação sem restrições de comprimento.",
      runways: [
        { id: "15", heading: 147, lengthM: 3240, preferred: true },
        { id: "33", heading: 327, lengthM: 3240, preferred: false }
      ]
    },
    SBBR: {
      icao: "SBBR",
      iata: "BSB",
      name: "Brasília / Pres. Juscelino Kubitschek",
      city: "Brasília",
      country: "Brasil",
      lat: -15.8711,
      lon: -47.9186,
      elevationFt: 3497,
      shortRunway: false,
      notes: "Elevação moderada (3.497 ft); pistas paralelas longas.",
      runways: [
        { id: "11L", heading: 108, lengthM: 3200, preferred: true },
        { id: "29R", heading: 288, lengthM: 3200, preferred: false },
        { id: "11R", heading: 108, lengthM: 3300, preferred: false },
        { id: "29L", heading: 288, lengthM: 3300, preferred: false }
      ]
    },
    SBSV: {
      icao: "SBSV",
      iata: "SSA",
      name: "Salvador / Dep. Luís Eduardo Magalhães",
      city: "Salvador",
      country: "Brasil",
      lat: -12.9086,
      lon: -38.3225,
      elevationFt: 64,
      shortRunway: false,
      notes: "Usar pista principal 10/28 (3.003 m); evitar auxiliar 17/35 (1.518 m).",
      runways: [
        { id: "10", heading: 102, lengthM: 3003, preferred: true },
        { id: "28", heading: 282, lengthM: 3003, preferred: false }
      ]
    },
    SBPS: {
      icao: "SBPS",
      iata: "BPS",
      name: "Porto Seguro",
      city: "Porto Seguro",
      country: "Brasil",
      lat: -16.4386,
      lon: -39.0809,
      elevationFt: 168,
      shortRunway: false,
      notes: "Pista de 2.000 m adequada para narrowbodies; restrita para widebodies pesados.",
      runways: [
        { id: "10", heading: 100, lengthM: 2000, preferred: true },
        { id: "28", heading: 280, lengthM: 2000, preferred: false }
      ]
    },
    KMCO: {
      icao: "KMCO",
      iata: "MCO",
      name: "Orlando International",
      city: "Orlando",
      country: "EUA",
      lat: 28.4294,
      lon: -81.3089,
      elevationFt: 96,
      shortRunway: false,
      notes: "Pistas paralelas norte/sul longas (até 3.659 m).",
      runways: [
        { id: "18R", heading: 184, lengthM: 3659, preferred: true },
        { id: "36L", heading: 4, lengthM: 3659, preferred: false },
        { id: "18L", heading: 184, lengthM: 3659, preferred: false },
        { id: "36R", heading: 4, lengthM: 3659, preferred: false },
        { id: "17R", heading: 184, lengthM: 3048, preferred: false },
        { id: "35L", heading: 4, lengthM: 3048, preferred: false }
      ]
    },
    KMIA: {
      icao: "KMIA",
      iata: "MIA",
      name: "Miami International",
      city: "Miami",
      country: "EUA",
      lat: 25.7959,
      lon: -80.2870,
      elevationFt: 9,
      shortRunway: false,
      notes: "Pista 09/27 (3.962 m) preferencial para pesados.",
      runways: [
        { id: "09", heading: 92, lengthM: 3962, preferred: true },
        { id: "27", heading: 272, lengthM: 3962, preferred: false },
        { id: "08R", heading: 92, lengthM: 3202, preferred: false },
        { id: "26L", heading: 272, lengthM: 3202, preferred: false },
        { id: "12", heading: 121, lengthM: 2851, preferred: false },
        { id: "30", heading: 301, lengthM: 2851, preferred: false }
      ]
    },
    KFLL: {
      icao: "KFLL",
      iata: "FLL",
      name: "Fort Lauderdale-Hollywood",
      city: "Fort Lauderdale",
      country: "EUA",
      lat: 26.0726,
      lon: -80.1527,
      elevationFt: 9,
      shortRunway: false,
      notes: "Pista 10L/28R (2.743 m) é a principal para jatos comerciais.",
      runways: [
        { id: "10L", heading: 98, lengthM: 2743, preferred: true },
        { id: "28R", heading: 278, lengthM: 2743, preferred: false },
        { id: "10R", heading: 98, lengthM: 2438, preferred: false },
        { id: "28L", heading: 278, lengthM: 2438, preferred: false }
      ]
    },
    KJFK: {
      icao: "KJFK",
      iata: "JFK",
      name: "New York / John F. Kennedy",
      city: "Nova York",
      country: "EUA",
      lat: 40.6413,
      lon: -73.7781,
      elevationFt: 13,
      shortRunway: false,
      notes: "Pista 13R/31L (4.423 m) suporta decolagens de ultra-longo alcance.",
      runways: [
        { id: "13R", heading: 134, lengthM: 4423, preferred: true },
        { id: "31L", heading: 314, lengthM: 4423, preferred: false },
        { id: "04L", heading: 44, lengthM: 3682, preferred: false },
        { id: "22R", heading: 224, lengthM: 3682, preferred: false },
        { id: "13L", heading: 134, lengthM: 3048, preferred: false },
        { id: "31R", heading: 314, lengthM: 3048, preferred: false }
      ]
    },
    LEMD: {
      icao: "LEMD",
      iata: "MAD",
      name: "Madrid-Barajas Adolfo Suárez",
      city: "Madri",
      country: "Espanha",
      lat: 40.4719,
      lon: -3.5626,
      elevationFt: 2000,
      shortRunway: false,
      notes: "Pistas 18R/36L e 14R/32L acima de 4.100 m.",
      runways: [
        { id: "18R", heading: 181, lengthM: 4179, preferred: true },
        { id: "36L", heading: 1, lengthM: 4179, preferred: false },
        { id: "14R", heading: 143, lengthM: 4100, preferred: false },
        { id: "32L", heading: 323, lengthM: 4100, preferred: false },
        { id: "18L", heading: 181, lengthM: 3500, preferred: false },
        { id: "36R", heading: 1, lengthM: 3500, preferred: false }
      ]
    },
    OTHH: {
      icao: "OTHH",
      iata: "DOH",
      name: "Doha / Hamad International",
      city: "Doha",
      country: "Catar",
      lat: 25.2731,
      lon: 51.6081,
      elevationFt: 13,
      shortRunway: false,
      notes: "Uma das pistas mais longas do mundo (16L/34R com 4.850 m).",
      runways: [
        { id: "34R", heading: 337, lengthM: 4850, preferred: true },
        { id: "16L", heading: 157, lengthM: 4850, preferred: false },
        { id: "34L", heading: 337, lengthM: 4250, preferred: false },
        { id: "16R", heading: 157, lengthM: 4250, preferred: false }
      ]
    },
    SAEZ: {
      icao: "SAEZ",
      iata: "EZE",
      name: "Buenos Aires / Ezeiza",
      city: "Buenos Aires",
      country: "Argentina",
      lat: -34.8222,
      lon: -58.5358,
      elevationFt: 67,
      shortRunway: false,
      notes: "Principal aeroporto internacional de Buenos Aires.",
      runways: [
        { id: "11", heading: 112, lengthM: 3300, preferred: true },
        { id: "29", heading: 292, lengthM: 3300, preferred: false },
        { id: "17", heading: 171, lengthM: 3105, preferred: false },
        { id: "35", heading: 351, lengthM: 3105, preferred: false }
      ]
    },
    SABE: {
      icao: "SABE",
      iata: "AEP",
      name: "Buenos Aires / Aeroparque Jorge Newbery",
      city: "Buenos Aires",
      country: "Argentina",
      lat: -34.5592,
      lon: -58.4156,
      elevationFt: 18,
      shortRunway: false,
      notes: "Aeroporto urbano à beira do Rio da Prata (pista 13/31 com 2.690 m).",
      runways: [
        { id: "13", heading: 133, lengthM: 2690, preferred: true },
        { id: "31", heading: 313, lengthM: 2690, preferred: false }
      ]
    },
    SUMU: {
      icao: "SUMU",
      iata: "MVD",
      name: "Montevidéu / Carrasco",
      city: "Montevidéu",
      country: "Uruguai",
      lat: -34.8384,
      lon: -56.0308,
      elevationFt: 105,
      shortRunway: false,
      notes: "Pista principal 06/24 (3.200 m).",
      runways: [
        { id: "24", heading: 243, lengthM: 3200, preferred: true },
        { id: "06", heading: 63, lengthM: 3200, preferred: false },
        { id: "19", heading: 193, lengthM: 2250, preferred: false },
        { id: "01", heading: 13, lengthM: 2250, preferred: false }
      ]
    },
    SCEL: {
      icao: "SCEL",
      iata: "SCL",
      name: "Santiago / Arturo Merino Benítez",
      city: "Santiago",
      country: "Chile",
      lat: -33.3930,
      lon: -70.7858,
      elevationFt: 1555,
      shortRunway: false,
      notes: "Atenção à Cordilheira dos Andes a leste (MSA elevada na descida).",
      runways: [
        { id: "17L", heading: 174, lengthM: 3750, preferred: true },
        { id: "35R", heading: 354, lengthM: 3750, preferred: false },
        { id: "17R", heading: 174, lengthM: 3800, preferred: false },
        { id: "35L", heading: 354, lengthM: 3800, preferred: false }
      ]
    }
  },

  aircraft: {
    "B737-800": {
      id: "B737-800",
      name: "Boeing 737-800",
      manufacturer: "Boeing",
      category: "Narrowbody",
      cruiseSpeedKts: 450,
      cruiseMach: "M 0.785",
      maxRangeNM: 2935,
      minRunwayM: 1300,
      maxPax: 186,
      loadFactor: [0.76, 0.94],
      shortRunwayPaxFactor: 0.78,
      cargoRangeKg: [1800, 4500],
      shortRunwayCargoFactor: 0.6,
      fuelBurnKgPerHr: 2550,
      reserveHours: 1.25,
      ceilingFL: 410,
      preferredFL: {
        short: { odd: 330, even: 320 },
        medium: { odd: 370, even: 360 },
        long: { odd: 370, even: 380, stepToOdd: 390, stepToEven: 400 }
      },
      takeoffFlaps: {
        normal: {
          position: "Flaps 5",
          vrKts: "142–148 kt",
          notes: "Configuração padrão Boeing 737 NG para pistas >= 2.000 m."
        },
        shortRunway: {
          position: "Flaps 15",
          vrKts: "132–138 kt",
          notes: "Pista curta (ex: SBRJ/SBSP): usar Flaps 15 + potência TOGA total e peso reduzido."
        },
        retraction: [
          { ias: "Positiva → GEAR UP", flap: "Manter Flap T/O", note: "Acelerar mantendo pitch ~15° até 1.000 ft AGL" },
          { ias: "165–175 kt", flap: "Flaps 5 (se T/O 15)", note: "Passar de Flaps 15 para Flaps 5 em aceleração" },
          { ias: "185–195 kt", flap: "Flaps 1", note: "Recolher para Flaps 1 ao cruzar V2+25 / marca '5'" },
          { ias: "210–215 kt", flap: "Flaps UP (0)", note: "Aeronave limpa; acelerar para 250 kt abaixo de FL100" }
        ]
      },
      approach: {
        vrefNormal: "138–144 kt",
        vrefShort: "132–138 kt",
        autobrakeNormal: "AUTOBRAKE 2",
        autobrakeShort: "AUTOBRAKE 3 ou MAX",
        reverseNormal: "Idle Reverse / Reverse moderado até 70 kt",
        reverseShort: "Full Reverse imediatamente no toque até 60 kt",
        steps: [
          { distNM: "20 NM", ias: "220 kt", flap: "Flaps 1", gear: "UP", note: "Iniciar desaceleração para interceptação do localizador" },
          { distNM: "15 NM", ias: "190 kt", flap: "Flaps 5", gear: "UP", note: "Configuração de base / interceptação do ILS" },
          { distNM: "10 NM", ias: "170 kt", flap: "Flaps 15", gear: "GEAR DOWN", note: "Baixar trem de pouso ao capturar Glide Slope" },
          { distNM: "7 NM", ias: "155 kt", flap: "Flaps 30", gear: "DOWN", note: "Aproximação estabilizada (pista normal)" },
          { distNM: "5 NM (Final)", ias: "VREF + 5 (~145 kt)", flap: "Flaps 30 / 40*", gear: "DOWN", note: "*Usar Flaps 40 em pista curta (SBRJ/SBSP); checar Spoilers Armed" }
        ]
      }
    },

    "B737 MAX 8": {
      id: "B737 MAX 8",
      name: "Boeing 737 MAX 8",
      manufacturer: "Boeing",
      category: "Narrowbody",
      cruiseSpeedKts: 455,
      cruiseMach: "M 0.79",
      maxRangeNM: 3550,
      minRunwayM: 1300,
      maxPax: 186,
      loadFactor: [0.78, 0.95],
      shortRunwayPaxFactor: 0.80,
      cargoRangeKg: [2000, 4800],
      shortRunwayCargoFactor: 0.65,
      fuelBurnKgPerHr: 2200,
      reserveHours: 1.25,
      ceilingFL: 410,
      preferredFL: {
        short: { odd: 330, even: 340 },
        medium: { odd: 370, even: 360 },
        long: { odd: 370, even: 380, stepToOdd: 390, stepToEven: 400 }
      },
      takeoffFlaps: {
        normal: {
          position: "Flaps 5",
          vrKts: "144–150 kt",
          notes: "Configuração padrão MAX 8; excelente razão de subida inicial."
        },
        shortRunway: {
          position: "Flaps 15",
          vrKts: "134–140 kt",
          notes: "Pista curta: Flaps 15 com empuxo máximo (TOGA) e redução de payload."
        },
        retraction: [
          { ias: "Positiva → GEAR UP", flap: "Manter Flap T/O", note: "Subida inicial estável até 1.000 ft AGL" },
          { ias: "170 kt", flap: "Flaps 5 (se T/O 15)", note: "Reduzir de 15 para 5 em aceleração" },
          { ias: "190 kt", flap: "Flaps 1", note: "Recolher para Flaps 1 ao cruzar marca '5'" },
          { ias: "215 kt", flap: "Flaps UP (0)", note: "Asa limpa; acelerar para 250 kt abaixo de FL100" }
        ]
      },
      approach: {
        vrefNormal: "140–146 kt",
        vrefShort: "134–140 kt",
        autobrakeNormal: "AUTOBRAKE 2",
        autobrakeShort: "AUTOBRAKE 3 ou MAX",
        reverseNormal: "Reverse moderado até 70 kt",
        reverseShort: "Full Reverse no toque até 60 kt",
        steps: [
          { distNM: "20 NM", ias: "220 kt", flap: "Flaps 1", gear: "UP", note: "Desaceleração inicial em aproximação" },
          { distNM: "15 NM", ias: "190 kt", flap: "Flaps 5", gear: "UP", note: "Alinhamento com eixo da pista / localizador" },
          { distNM: "10 NM", ias: "170 kt", flap: "Flaps 15", gear: "GEAR DOWN", note: "Trem embaixo na captura do Glide Slope" },
          { distNM: "7 NM", ias: "155 kt", flap: "Flaps 30", gear: "DOWN", note: "Estabilizar razão de descida (~700 fpm)" },
          { distNM: "5 NM (Final)", ias: "VREF + 5 (~147 kt)", flap: "Flaps 30 / 40*", gear: "DOWN", note: "*Flaps 40 recomendado em pista curta; Spoilers Armed" }
        ]
      }
    },

    "A320neo": {
      id: "A320neo",
      name: "Airbus A320neo",
      manufacturer: "Airbus",
      category: "Narrowbody",
      cruiseSpeedKts: 450,
      cruiseMach: "M 0.78",
      maxRangeNM: 3400,
      minRunwayM: 1300,
      maxPax: 180,
      loadFactor: [0.76, 0.94],
      shortRunwayPaxFactor: 0.80,
      cargoRangeKg: [1600, 4200],
      shortRunwayCargoFactor: 0.62,
      fuelBurnKgPerHr: 2150,
      reserveHours: 1.25,
      ceilingFL: 390,
      preferredFL: {
        short: { odd: 330, even: 320 },
        medium: { odd: 370, even: 360 },
        long: { odd: 370, even: 360, stepToOdd: 390, stepToEven: 380 }
      },
      takeoffFlaps: {
        normal: {
          position: "CONF 1+F",
          vrKts: "138–145 kt",
          notes: "Configuração padrão Airbus para pista normal (FLEX ou TOGA)."
        },
        shortRunway: {
          position: "CONF 2 (ou CONF 3)",
          vrKts: "128–135 kt",
          notes: "Pista curta (SBRJ/SBSP): usar CONF 2 ou CONF 3 + empuxo TOGA e peso reduzido."
        },
        retraction: [
          { ias: "Positiva → GEAR UP", flap: "Manter CONF T/O", note: "Reduzir manetes para CL (Climb) na Thrust Reduction Alt (~1.500 ft)" },
          { ias: "175 kt (F-Speed)", flap: "CONF 1 (se T/O 2/3)", note: "Recolher para Flaps 1 mantendo slats estendidos" },
          { ias: "205–210 kt (S-Speed)", flap: "CONF 0 (UP)", note: "Recolher slats/flaps completamente; acelerar para 250 kt" }
        ]
      },
      approach: {
        vrefNormal: "132–138 kt",
        vrefShort: "126–132 kt",
        autobrakeNormal: "AUTOBRAKE LOW",
        autobrakeShort: "AUTOBRAKE MED",
        reverseNormal: "Idle Reverse / Reverse suave até 70 kt",
        reverseShort: "Max Reverse imediato no toque até 60 kt",
        steps: [
          { distNM: "20 NM", ias: "210 kt", flap: "CONF 1", gear: "UP", note: "Reduzir para Green Dot e estender slats" },
          { distNM: "14 NM", ias: "180 kt", flap: "CONF 2", gear: "UP", note: "Interceptação do localizador" },
          { distNM: "10 NM", ias: "160 kt", flap: "CONF 2", gear: "GEAR DOWN", note: "Baixar trem de pouso antes do Glide Slope" },
          { distNM: "7 NM", ias: "148 kt", flap: "CONF 3", gear: "DOWN", note: "Confirmar Ground Spoilers Armed" },
          { distNM: "5 NM (Final)", ias: "VAPP (~138 kt)", flap: "CONF FULL", gear: "DOWN", note: "Aproximação estabilizada até o flare (30 ft)" }
        ]
      }
    },

    "B787-9": {
      id: "B787-9",
      name: "Boeing 787-9 Dreamliner",
      manufacturer: "Boeing",
      category: "Widebody",
      cruiseSpeedKts: 490,
      cruiseMach: "M 0.85",
      maxRangeNM: 7565,
      minRunwayM: 2500,
      maxPax: 296,
      loadFactor: [0.78, 0.93],
      shortRunwayPaxFactor: 0.65,
      cargoRangeKg: [8000, 18000],
      shortRunwayCargoFactor: 0.45,
      fuelBurnKgPerHr: 5400,
      reserveHours: 1.35,
      ceilingFL: 430,
      preferredFL: {
        short: { odd: 370, even: 360 },
        medium: { odd: 390, even: 380 },
        long: { odd: 370, even: 360, stepToOdd: 410, stepToEven: 400 }
      },
      takeoffFlaps: {
        normal: {
          position: "Flaps 5",
          vrKts: "152–162 kt",
          notes: "Configuração padrão Dreamliner para pista longa."
        },
        shortRunway: {
          position: "Flaps 15",
          vrKts: "142–150 kt",
          notes: "Pista restrita para widebody: Flaps 15, TOGA total e redução severa de carga/combustível."
        },
        retraction: [
          { ias: "Positiva → GEAR UP", flap: "Manter Flap T/O", note: "Manter V2+15 até 1.000 ft AGL" },
          { ias: "175 kt", flap: "Flaps 5 (se T/O 15)", note: "Transição inicial após aceleração" },
          { ias: "195 kt", flap: "Flaps 1", note: "Recolher ao cruzar marca de Flap 5" },
          { ias: "220 kt", flap: "Flaps UP (0)", note: "Asa limpa; acelerar para 250 kt abaixo de FL100" }
        ]
      },
      approach: {
        vrefNormal: "142–150 kt",
        vrefShort: "138–144 kt",
        autobrakeNormal: "AUTOBRAKE 2",
        autobrakeShort: "AUTOBRAKE 3 ou 4",
        reverseNormal: "Reverse moderado até 80 kt",
        reverseShort: "Full Reverse no toque até 60 kt",
        steps: [
          { distNM: "22 NM", ias: "220 kt", flap: "Flaps 1", gear: "UP", note: "Iniciar perfil de desaceleração" },
          { distNM: "16 NM", ias: "195 kt", flap: "Flaps 5", gear: "UP", note: "Preparar captura do localizador" },
          { distNM: "11 NM", ias: "175 kt", flap: "Flaps 15", gear: "GEAR DOWN", note: "Trem embaixo na captura do Glide Slope" },
          { distNM: "8 NM", ias: "160 kt", flap: "Flaps 20", gear: "DOWN", note: "Estabilizar velocidade intermediária" },
          { distNM: "5 NM (Final)", ias: "VREF + 5 (~150 kt)", flap: "Flaps 30", gear: "DOWN", note: "Configuração final de pouso; Speedbrake Armed" }
        ]
      }
    },

    "B777-300ER": {
      id: "B777-300ER",
      name: "Boeing 777-300ER",
      manufacturer: "Boeing",
      category: "Widebody",
      cruiseSpeedKts: 490,
      cruiseMach: "M 0.84",
      maxRangeNM: 7370,
      minRunwayM: 2800,
      maxPax: 396,
      loadFactor: [0.76, 0.92],
      shortRunwayPaxFactor: 0.60,
      cargoRangeKg: [12000, 26000],
      shortRunwayCargoFactor: 0.40,
      fuelBurnKgPerHr: 7500,
      reserveHours: 1.4,
      ceilingFL: 430,
      preferredFL: {
        short: { odd: 350, even: 340 },
        medium: { odd: 350, even: 360 },
        long: { odd: 330, even: 320, stepToOdd: 370, stepToEven: 360 }
      },
      takeoffFlaps: {
        normal: {
          position: "Flaps 5 (ou 15 se pesado)",
          vrKts: "158–172 kt",
          notes: "Usar Flaps 5 em voos médios e Flaps 15 próximo ao MTOW."
        },
        shortRunway: {
          position: "Flaps 20",
          vrKts: "148–158 kt",
          notes: "Atenção: B777-300ER requer >= 2.800 m para operação regular. Em pistas menores, limitar fortemente o peso."
        },
        retraction: [
          { ias: "Positiva → GEAR UP", flap: "Manter Flap T/O", note: "Atenção ao tailstrike: rotação suave (~2.5°/s)" },
          { ias: "185 kt", flap: "Flaps 5 (se T/O 15/20)", note: "Recolher gradualmente em aceleração" },
          { ias: "205 kt", flap: "Flaps 1", note: "Acelerar passando marca '5'" },
          { ias: "230 kt", flap: "Flaps UP (0)", note: "Asa limpa; acelerar para 250 kt abaixo de FL100" }
        ]
      },
      approach: {
        vrefNormal: "146–156 kt",
        vrefShort: "142–148 kt",
        autobrakeNormal: "AUTOBRAKE 2 ou 3",
        autobrakeShort: "AUTOBRAKE 4 ou MAX",
        reverseNormal: "Reverse moderado até 80 kt",
        reverseShort: "Full Reverse imediato até 60 kt",
        steps: [
          { distNM: "24 NM", ias: "225 kt", flap: "Flaps 1", gear: "UP", note: "Inércia alta — antecipar redução de velocidade" },
          { distNM: "17 NM", ias: "200 kt", flap: "Flaps 5", gear: "UP", note: "Interceptação do localizador" },
          { distNM: "12 NM", ias: "180 kt", flap: "Flaps 15 / 20", gear: "GEAR DOWN", note: "Baixar trem de pouso para aumentar arrasto" },
          { distNM: "8 NM", ias: "162 kt", flap: "Flaps 25", gear: "DOWN", note: "Estabilizar no Glide Slope" },
          { distNM: "5 NM (Final)", ias: "VREF + 5 (~154 kt)", flap: "Flaps 30", gear: "DOWN", note: "Configuração final; Speedbrake Armed; cuidado com flare excessivo" }
        ]
      }
    },

    "A330-900neo": {
      id: "A330-900neo",
      name: "Airbus A330-900neo",
      manufacturer: "Airbus",
      category: "Widebody",
      cruiseSpeedKts: 475,
      cruiseMach: "M 0.82",
      maxRangeNM: 7200,
      minRunwayM: 2500,
      maxPax: 298,
      loadFactor: [0.77, 0.93],
      shortRunwayPaxFactor: 0.65,
      cargoRangeKg: [8000, 19000],
      shortRunwayCargoFactor: 0.45,
      fuelBurnKgPerHr: 5300,
      reserveHours: 1.35,
      ceilingFL: 410,
      preferredFL: {
        short: { odd: 350, even: 360 },
        medium: { odd: 370, even: 380 },
        long: { odd: 350, even: 360, stepToOdd: 390, stepToEven: 400 }
      },
      takeoffFlaps: {
        normal: {
          position: "CONF 1+F (ou CONF 2)",
          vrKts: "146–156 kt",
          notes: "CONF 1+F padrão em pistas longas; CONF 2 quando pesado."
        },
        shortRunway: {
          position: "CONF 3",
          vrKts: "138–146 kt",
          notes: "Pista curta/restrita: CONF 3 + TOGA total e redução de peso."
        },
        retraction: [
          { ias: "Positiva → GEAR UP", flap: "Manter CONF T/O", note: "Reduzir manetes para CL na Thrust Reduction Alt" },
          { ias: "180 kt (F-Speed)", flap: "CONF 1 (se T/O 2/3)", note: "Recolher flaps mantendo slats" },
          { ias: "210–215 kt (S-Speed)", flap: "CONF 0 (UP)", note: "Asa limpa; acelerar para 250 kt abaixo de FL100" }
        ]
      },
      approach: {
        vrefNormal: "138–145 kt",
        vrefShort: "134–140 kt",
        autobrakeNormal: "AUTOBRAKE LOW / MED",
        autobrakeShort: "AUTOBRAKE MED",
        reverseNormal: "Reverse moderado até 70 kt",
        reverseShort: "Max Reverse no toque até 60 kt",
        steps: [
          { distNM: "22 NM", ias: "215 kt", flap: "CONF 1", gear: "UP", note: "Reduzir para Green Dot e estender slats" },
          { distNM: "16 NM", ias: "185 kt", flap: "CONF 2", gear: "UP", note: "Interceptação do eixo de aproximação" },
          { distNM: "11 NM", ias: "168 kt", flap: "CONF 2", gear: "GEAR DOWN", note: "Trem embaixo na captura do Glide Slope" },
          { distNM: "7 NM", ias: "152 kt", flap: "CONF 3", gear: "DOWN", note: "Spoilers Armed e checagem de pouso" },
          { distNM: "5 NM (Final)", ias: "VAPP (~144 kt)", flap: "CONF FULL", gear: "DOWN", note: "Aproximação estabilizada até o toque" }
        ]
      }
    },

    "A350-1000": {
      id: "A350-1000",
      name: "Airbus A350-1000",
      manufacturer: "Airbus",
      category: "Widebody",
      cruiseSpeedKts: 495,
      cruiseMach: "M 0.85",
      maxRangeNM: 8700,
      minRunwayM: 2700,
      maxPax: 366,
      loadFactor: [0.78, 0.94],
      shortRunwayPaxFactor: 0.62,
      cargoRangeKg: [11000, 24000],
      shortRunwayCargoFactor: 0.42,
      fuelBurnKgPerHr: 6400,
      reserveHours: 1.4,
      ceilingFL: 430,
      preferredFL: {
        short: { odd: 370, even: 360 },
        medium: { odd: 390, even: 380 },
        long: { odd: 350, even: 360, stepToOdd: 410, stepToEven: 400 }
      },
      takeoffFlaps: {
        normal: {
          position: "CONF 1+F (ou CONF 2)",
          vrKts: "154–165 kt",
          notes: "CONF 2 recomendado para decolagens long-haul com tanque cheio."
        },
        shortRunway: {
          position: "CONF 3",
          vrKts: "145–152 kt",
          notes: "Atenção: A350-1000 exige >= 2.700 m para operação regular. Reduzir drasticamente peso em pistas menores."
        },
        retraction: [
          { ias: "Positiva → GEAR UP", flap: "Manter CONF T/O", note: "Acelerar suavemente após 1.000 ft AGL; CL detent" },
          { ias: "185 kt (F-Speed)", flap: "CONF 1 (se T/O 2/3)", note: "Recolher flaps para CONF 1" },
          { ias: "215–220 kt (S-Speed)", flap: "CONF 0 (UP)", note: "Asa limpa; acelerar para 250 kt abaixo de FL100" }
        ]
      },
      approach: {
        vrefNormal: "142–150 kt",
        vrefShort: "138–144 kt",
        autobrakeNormal: "AUTOBRAKE LOW / BTV",
        autobrakeShort: "AUTOBRAKE MED",
        reverseNormal: "Reverse moderado até 70 kt",
        reverseShort: "Max Reverse no toque até 60 kt",
        steps: [
          { distNM: "24 NM", ias: "220 kt", flap: "CONF 1", gear: "UP", note: "Iniciar desaceleração antecipada (asa limpa eficiente)" },
          { distNM: "17 NM", ias: "190 kt", flap: "CONF 2", gear: "UP", note: "Interceptar localizador" },
          { distNM: "11 NM", ias: "172 kt", flap: "CONF 2", gear: "GEAR DOWN", note: "Baixar trem de pouso no Glide Slope" },
          { distNM: "7 NM", ias: "156 kt", flap: "CONF 3", gear: "DOWN", note: "Confirmar Spoilers Armed e Autobrake" },
          { distNM: "5 NM (Final)", ias: "VAPP (~148 kt)", flap: "CONF FULL", gear: "DOWN", note: "Aproximação estabilizada; flare suave a 30 ft" }
        ]
      }
    }
  }
};
