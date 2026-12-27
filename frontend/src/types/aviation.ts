export interface Runway {
  id: string;
  heading: number;
  lengthM: number;
  preferred: boolean;
}

export interface Airport {
  icao: string;
  iata: string;
  name: string;
  city: string;
  country: string;
  lat: number;
  lon: number;
  elevationFt: number;
  shortRunway: boolean;
  notes: string;
  runways: Runway[];
}

export interface Aircraft {
  id: string;
  name: string;
  manufacturer: string;
  category: "Narrowbody" | "Widebody" | string;
  cruiseSpeedKts: number;
  cruiseMach: string;
  maxRangeNM: number;
  minRunwayM: number;
  maxPax: number;
  oewKg: number;
  mzfwKg: number;
  mtowKg: number;
  mlwKg: number;
}

export interface MetaResponse {
  airports: Airport[];
  aircraft: Aircraft[];
  airlines: string[];
}

export interface StationWeather {
  icao: string;
  source: string;
  rawMetar: string;
  rawTaf?: string;
  flightCategory: "VFR" | "MVFR" | "IFR" | "LIFR" | string;
  tempC: number;
  dewpointC: number;
  qnhHpa: number;
  windDirDeg: number;
  windVariable: boolean;
  windSpeedKt: number;
  windGustKt: number;
  visibility: string;
  weatherPhenomena: string;
  isWet: boolean;
  isConvective: boolean;
  densityAltFt: number;
  isaDevC: number;
  observedAt: string;
}

export interface CruiseWind {
  source: string;
  midLat: number;
  midLon: number;
  windDirDeg: number;
  windSpeedKt: number;
  tempC: number;
  componentKt: number;
  componentLabel: string;
}

export interface RunwaySelection {
  runway: Runway;
  headwindKt: number;
  crosswindKt: number;
  reason: string;
  source: string;
}

export interface CruisePlan {
  initialFL: number;
  finalFL: number;
  hasStepClimb: boolean;
  display: string;
  detail: string;
  parityLabel: string;
  tas: number;
  groundSpeed: number;
}

export interface RouteSummary {
  distanceNM: number;
  bearingDeg: number;
  durationHrs: number;
  durationFormatted: string;
  depRunway: RunwaySelection;
  arrRunway: RunwaySelection;
  cruise: CruisePlan;
}

export interface FuelBreakdown {
  taxiKg: number;
  tripKg: number;
  contingencyKg: number;
  alternateKg: number;
  finalReserveKg: number;
  extraWxKg: number;
  extraWxReason?: string;
  blockFuelKg: number;
  blockFuelHrs: number;
  blockFuelFormatted: string;
  reserveTotalKg: number;
  reserveFormatted: string;
}

export interface WeightSummary {
  oewKg: number;
  payloadKg: number;
  zfwKg: number;
  mzfwKg: number;
  towKg: number;
  mtowKg: number;
  lwKg: number;
  mlwKg: number;
}

export interface PayloadPlan {
  pax: number;
  maxPax: number;
  occupancyPct: number;
  cargoKg: number;
  isWeightRestricted: boolean;
  restrictionReason?: string;
  mealsCount: number;
  mealsLabel: string;
  fuel: FuelBreakdown;
  weights: WeightSummary;
}

export interface RetractionStep {
  ias: string;
  flap: string;
  note: string;
}

export interface TakeoffPlan {
  isShortOrWet: boolean;
  conditionLabel: string;
  flapPosition: string;
  v1Kt: number;
  vrKt: number;
  v2Kt: number;
  thrustSetting: string;
  notes: string;
  retraction: RetractionStep[];
}

export interface ApproachStep {
  distNM: string;
  ias: string;
  flap: string;
  gear: string;
  note: string;
}

export interface LandingPlan {
  isShortOrWet: boolean;
  conditionLabel: string;
  vrefKt: number;
  vappKt: number;
  windAddKt: number;
  autobrake: string;
  reverse: string;
  steps: ApproachStep[];
}

export interface TODPlan {
  cruiseFL: number;
  cruiseAltFt: number;
  targetAltFt: number;
  deltaFt: number;
  baseTodNM: number;
  windCorrectionNM: number;
  withDecelNM: number;
  descentRateFpm: number;
}

export interface OperationalAlert {
  level: "info" | "warning" | "danger";
  text: string;
}

export interface OperationalTip {
  category: string;
  title: string;
  text: string;
}

export interface CommercialSuggestion {
  summary: string;
  recommendedAircraft: string[];
  operatingAirlines: string[];
}

export interface BriefingResponse {
  id: string;
  generatedAt: string;
  origin: Airport;
  destination: Airport;
  aircraft: Aircraft;
  airline: string;
  originWeather: StationWeather;
  destWeather: StationWeather;
  cruiseWind: CruiseWind;
  route: RouteSummary;
  payload: PayloadPlan;
  takeoff: TakeoffPlan;
  landing: LandingPlan;
  tod: TODPlan;
  alerts: OperationalAlert[];
  operationalTips?: OperationalTip[];
  commercialSuggestion?: CommercialSuggestion;
  markdown: string;
}
