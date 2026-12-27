package aviation

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"time"
)

const earthRadiusNM = 3440.065

type BriefingRequest struct {
	Origin              string `json:"origin"`
	Destination         string `json:"destination"`
	Aircraft            string `json:"aircraft"`
	Airline             string `json:"airline"`
	ManualWindDir       *int   `json:"manualWindDir,omitempty"`
	ManualWindSpeed     *int   `json:"manualWindSpeed,omitempty"`
	TargetApproachAltFt int    `json:"targetApproachAltFt"`
}

type RunwaySelection struct {
	Runway      Runway `json:"runway"`
	HeadwindKt  int    `json:"headwindKt"`
	CrosswindKt int    `json:"crosswindKt"`
	Reason      string `json:"reason"`
	Source      string `json:"source"` // "METAR" or "Manual" or "Calm"
}

type CruisePlan struct {
	InitialFL    int    `json:"initialFL"`
	FinalFL      int    `json:"finalFL"`
	HasStepClimb bool   `json:"hasStepClimb"`
	Display      string `json:"display"`
	Detail       string `json:"detail"`
	ParityLabel  string `json:"parityLabel"`
	TAS          int    `json:"tas"`
	GroundSpeed  int    `json:"groundSpeed"`
}

type RouteSummary struct {
	DistanceNM        int             `json:"distanceNM"`
	BearingDeg        int             `json:"bearingDeg"`
	DurationHrs       float64         `json:"durationHrs"`
	DurationFormatted string          `json:"durationFormatted"`
	DepRunway         RunwaySelection `json:"depRunway"`
	ArrRunway         RunwaySelection `json:"arrRunway"`
	Cruise            CruisePlan      `json:"cruise"`
}

type FuelBreakdown struct {
	TaxiKg              int     `json:"taxiKg"`
	TripKg              int     `json:"tripKg"`
	ContingencyKg       int     `json:"contingencyKg"`
	AlternateKg         int     `json:"alternateKg"`
	FinalReserveKg      int     `json:"finalReserveKg"`
	ExtraWxKg           int     `json:"extraWxKg"`
	ExtraWxReason       string  `json:"extraWxReason,omitempty"`
	BlockFuelKg         int     `json:"blockFuelKg"`
	BlockFuelHrs        float64 `json:"blockFuelHrs"`
	BlockFuelFormatted  string  `json:"blockFuelFormatted"`
	ReserveTotalKg      int     `json:"reserveTotalKg"`
	ReserveFormatted    string  `json:"reserveFormatted"`
}

type WeightSummary struct {
	OEWKg     int `json:"oewKg"`
	PayloadKg int `json:"payloadKg"`
	ZFWKg     int `json:"zfwKg"`
	MZFWKg    int `json:"mzfwKg"`
	TOWKg     int `json:"towKg"`
	MTOWKg    int `json:"mtowKg"`
	LWKg      int `json:"lwKg"`
	MLWKg     int `json:"mlwKg"`
}

type PayloadPlan struct {
	Pax                int           `json:"pax"`
	MaxPax             int           `json:"maxPax"`
	OccupancyPct       int           `json:"occupancyPct"`
	CargoKg            int           `json:"cargoKg"`
	IsWeightRestricted bool          `json:"isWeightRestricted"`
	RestrictionReason  string        `json:"restrictionReason,omitempty"`
	MealsCount         int           `json:"mealsCount"`
	MealsLabel         string        `json:"mealsLabel"`
	Fuel               FuelBreakdown `json:"fuel"`
	Weights            WeightSummary `json:"weights"`
}

type TakeoffPlan struct {
	IsShortOrWet   bool             `json:"isShortOrWet"`
	ConditionLabel string           `json:"conditionLabel"`
	FlapPosition   string           `json:"flapPosition"`
	V1Kt           int              `json:"v1Kt"`
	VRKt           int              `json:"vrKt"`
	V2Kt           int              `json:"v2Kt"`
	ThrustSetting  string           `json:"thrustSetting"`
	Notes          string           `json:"notes"`
	Retraction     []RetractionStep `json:"retraction"`
}

type LandingPlan struct {
	IsShortOrWet   bool           `json:"isShortOrWet"`
	ConditionLabel string         `json:"conditionLabel"`
	VrefKt         int            `json:"vrefKt"`
	VappKt         int            `json:"vappKt"`
	WindAddKt      int            `json:"windAddKt"`
	Autobrake      string         `json:"autobrake"`
	Reverse        string         `json:"reverse"`
	Steps          []ApproachStep `json:"steps"`
}

type TODPlan struct {
	CruiseFL        int `json:"cruiseFL"`
	CruiseAltFt     int `json:"cruiseAltFt"`
	TargetAltFt     int `json:"targetAltFt"`
	DeltaFt         int `json:"deltaFt"`
	BaseTodNM       int `json:"baseTodNM"`
	WindCorrectionNM int `json:"windCorrectionNM"`
	WithDecelNM     int `json:"withDecelNM"`
	DescentRateFpm  int `json:"descentRateFpm"`
}

type OperationalAlert struct {
	Level string `json:"level"` // "info", "warning", "danger"
	Text  string `json:"text"`
}

type BriefingResponse struct {
	ID                   string               `json:"id"`
	GeneratedAt          string               `json:"generatedAt"`
	Origin               Airport              `json:"origin"`
	Destination          Airport              `json:"destination"`
	Aircraft             Aircraft             `json:"aircraft"`
	Airline              string               `json:"airline"`
	OriginWeather        StationWeather       `json:"originWeather"`
	DestWeather          StationWeather       `json:"destWeather"`
	CruiseWind           CruiseWind           `json:"cruiseWind"`
	Route                RouteSummary         `json:"route"`
	Payload              PayloadPlan          `json:"payload"`
	Takeoff              TakeoffPlan          `json:"takeoff"`
	Landing              LandingPlan          `json:"landing"`
	TOD                  TODPlan              `json:"tod"`
	Alerts               []OperationalAlert   `json:"alerts"`
	OperationalTips      []OperationalTip     `json:"operationalTips"`
	CommercialSuggestion CommercialSuggestion `json:"commercialSuggestion"`
	Markdown             string               `json:"markdown"`
}

func toRad(d float64) float64 { return d * math.Pi / 180.0 }
func toDeg(r float64) float64 { return r * 180.0 / math.Pi }

func HaversineNM(lat1, lon1, lat2, lon2 float64) float64 {
	dLat := toRad(lat2 - lat1)
	dLon := toRad(lon2 - lon1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusNM * c
}

func InitialBearing(lat1, lon1, lat2, lon2 float64) int {
	p1, p2 := toRad(lat1), toRad(lat2)
	dL := toRad(lon2 - lon1)
	y := math.Sin(dL) * math.Cos(p2)
	x := math.Cos(p1)*math.Sin(p2) - math.Sin(p1)*math.Cos(p2)*math.Cos(dL)
	return (int(math.Round(toDeg(math.Atan2(y, x)))) + 360) % 360
}

func GreatCircleMidpoint(lat1, lon1, lat2, lon2 float64) (float64, float64) {
	p1, l1 := toRad(lat1), toRad(lon1)
	p2, l2 := toRad(lat2), toRad(lon2)
	bx := math.Cos(p2) * math.Cos(l2-l1)
	by := math.Cos(p2) * math.Sin(l2-l1)
	lat3 := math.Atan2(math.Sin(p1)+math.Sin(p2), math.Sqrt((math.Cos(p1)+bx)*(math.Cos(p1)+bx)+by*by))
	lon3 := l1 + math.Atan2(by, math.Cos(p1)+bx)
	return toDeg(lat3), toDeg(lon3)
}

func FormatHours(decimalHrs float64) string {
	totalMin := int(math.Round(decimalHrs * 60))
	if totalMin < 0 {
		totalMin = 0
	}
	return fmt.Sprintf("%02dh %02dm", totalMin/60, totalMin%60)
}

func roundTo100(v float64) int {
	return int(math.Round(v/100.0)) * 100
}

func selectRunway(ap Airport, wx StationWeather, manualDir, manualSpd *int) RunwaySelection {
	useManual := manualDir != nil
	var wDir, wSpd int
	var source string

	if useManual {
		wDir = ((*manualDir % 360) + 360) % 360
		if manualSpd != nil && *manualSpd >= 0 {
			wSpd = *manualSpd
		} else {
			wSpd = 10
		}
		source = "Manual"
	} else if !wx.WindVariable && wx.WindSpeedKt > 0 {
		wDir = wx.WindDirDeg
		wSpd = wx.WindSpeedKt
		source = "METAR"
	} else {
		pref := ap.Runways[0]
		for _, r := range ap.Runways {
			if r.Preferred {
				pref = r
				break
			}
		}
		reason := "Vento calmo/variável no METAR (pista preferencial)"
		if wx.WindVariable && wx.WindSpeedKt > 0 {
			reason = fmt.Sprintf("Vento variável %d kt no METAR (pista preferencial)", wx.WindSpeedKt)
		}
		return RunwaySelection{
			Runway: pref,
			Reason: reason,
			Source: "METAR",
		}
	}

	bestIdx := 0
	bestScore := math.Inf(-1)
	bestHW, bestXW := 0, 0

	for i, r := range ap.Runways {
		diff := toRad(float64(wDir - r.Heading))
		hw := math.Cos(diff) * float64(wSpd)
		xw := math.Abs(math.Sin(diff) * float64(wSpd))
		prefBonus := 0.0
		if r.Preferred {
			prefBonus = 0.5
		}
		score := hw*10.0 + float64(r.LengthM)*0.001 + prefBonus
		if score > bestScore {
			bestScore = score
			bestIdx = i
			bestHW = int(math.Round(hw))
			bestXW = int(math.Round(xw))
		}
	}

	hwText := fmt.Sprintf("%d kt proa", bestHW)
	if bestHW < 0 {
		hwText = fmt.Sprintf("%d kt cauda", -bestHW)
	}
	gustPart := ""
	if !useManual && wx.WindGustKt > wx.WindSpeedKt {
		gustPart = fmt.Sprintf("G%d", wx.WindGustKt)
	}
	reason := fmt.Sprintf("%s %03d°/%d%s kt (%s, %d kt través)", source, wDir, wSpd, gustPart, hwText, bestXW)

	return RunwaySelection{
		Runway:      ap.Runways[bestIdx],
		HeadwindKt:  bestHW,
		CrosswindKt: bestXW,
		Reason:      reason,
		Source:      source,
	}
}

func computeCruise(distNM int, bearingDeg int, ac Aircraft, cruiseWx *CruiseWind) (CruisePlan, float64) {
	// Wind component along track: tailwind is positive when wind blows WITH the track
	// Wind direction is WHERE wind comes FROM. Track is WHERE we go TO.
	// Headwind = spd * cos(windDir - track); Tailwind = -Headwind
	angleRad := toRad(float64(cruiseWx.WindDirDeg - bearingDeg))
	tailwind := int(math.Round(-math.Cos(angleRad) * float64(cruiseWx.WindSpeedKt)))
	cruiseWx.ComponentKt = tailwind
	if tailwind >= 0 {
		cruiseWx.ComponentLabel = fmt.Sprintf("+%d kt Tailwind", tailwind)
	} else {
		cruiseWx.ComponentLabel = fmt.Sprintf("%d kt Headwind", tailwind)
	}

	gs := ac.CruiseSpeedKts + tailwind
	minGS := int(math.Max(65, float64(ac.CruiseSpeedKts)*0.65))
	if gs < minGS {
		gs = minGS
	}

	overheadHrs := 0.32
	if distNM < 300 {
		overheadHrs = 0.22
	}
	if ac.CeilingFL <= 180 {
		overheadHrs = 0.15
	}
	durationHrs := float64(distNM)/float64(gs) + overheadHrs

	isEast := bearingDeg >= 0 && bearingDeg < 180
	parity := "Ímpar (Rumo Leste 000°–179°)"
	if !isEast {
		parity = "Par (Rumo Oeste 180°–359°)"
	}

	var initFL, finalFL int
	hasStep := false
	display := ""
	detail := ""

	if distNM < 260 {
		if ac.CeilingFL <= 250 {
			if isEast {
				initFL = ac.PreferredFL.Short.Odd
			} else {
				initFL = ac.PreferredFL.Short.Even
			}
		} else if isEast {
			initFL = 270
		} else {
			initFL = 280
		}
		finalFL = initFL
		display = fmt.Sprintf("FL%03d", initFL)
		detail = fmt.Sprintf("Voo curto (< 260 NM) · Regra %s", parity)
	} else if distNM < 600 {
		if isEast {
			initFL = ac.PreferredFL.Short.Odd
		} else {
			initFL = ac.PreferredFL.Short.Even
		}
		finalFL = initFL
		display = fmt.Sprintf("FL%03d", initFL)
		detail = fmt.Sprintf("Regra %s", parity)
	} else if durationHrs >= 5.0 || distNM >= 2200 {
		if isEast {
			initFL = ac.PreferredFL.Long.Odd
			finalFL = ac.PreferredFL.Long.StepToOdd
		} else {
			initFL = ac.PreferredFL.Long.Even
			finalFL = ac.PreferredFL.Long.StepToEven
		}
		if finalFL > initFL {
			hasStep = true
			if finalFL-initFL >= 40 {
				display = fmt.Sprintf("FL%d → FL%d → FL%d", initFL, initFL+20, finalFL)
			} else {
				display = fmt.Sprintf("FL%d → FL%d", initFL, finalFL)
			}
			detail = fmt.Sprintf("Step Climb após ~45%% da rota · Regra %s", parity)
		} else {
			finalFL = initFL
			display = fmt.Sprintf("FL%03d", initFL)
			detail = fmt.Sprintf("Regra %s", parity)
		}
	} else {
		if isEast {
			initFL = ac.PreferredFL.Medium.Odd
		} else {
			initFL = ac.PreferredFL.Medium.Even
		}
		finalFL = initFL
		display = fmt.Sprintf("FL%03d", initFL)
		detail = fmt.Sprintf("Regra %s", parity)
	}

	return CruisePlan{
		InitialFL:    initFL,
		FinalFL:      finalFL,
		HasStepClimb: hasStep,
		Display:      display,
		Detail:       detail,
		ParityLabel:  parity,
		TAS:          ac.CruiseSpeedKts,
		GroundSpeed:  gs,
	}, durationHrs
}

func CalculateTOD(cruiseFL, targetAltFt, groundSpeedKt, windCompKt int) TODPlan {
	cruiseAlt := cruiseFL * 100
	delta := cruiseAlt - targetAltFt
	if delta < 0 {
		delta = 0
	}
	baseNM := int(math.Round(float64(delta) / 1000.0 * 3.0))
	// Real aviation wind correction: +1 NM per 10 kt tailwind, -1 NM per 10 kt headwind (damped in descent)
	windCorr := int(math.Round(float64(windCompKt) * 0.5 / 10.0))
	withDecel := baseNM + windCorr + 10
	if withDecel < 10 {
		withDecel = 10
	}
	vs := int(math.Round(float64(groundSpeedKt)*5.0/100.0)) * 100

	return TODPlan{
		CruiseFL:         cruiseFL,
		CruiseAltFt:      cruiseAlt,
		TargetAltFt:      targetAltFt,
		DeltaFt:          delta,
		BaseTodNM:        baseNM,
		WindCorrectionNM: windCorr,
		WithDecelNM:      withDecel,
		DescentRateFpm:   vs,
	}
}

func GenerateBriefing(ctx context.Context, wxClient *WeatherClient, req BriefingRequest) (BriefingResponse, error) {
	origCode := strings.ToUpper(strings.TrimSpace(req.Origin))
	destCode := strings.ToUpper(strings.TrimSpace(req.Destination))
	airline := strings.TrimSpace(req.Airline)

	origin, ok := Airports[origCode]
	if !ok {
		return BriefingResponse{}, fmt.Errorf("aeroporto de origem %q não encontrado na base de dados", origCode)
	}
	dest, ok := Airports[destCode]
	if !ok {
		return BriefingResponse{}, fmt.Errorf("aeroporto de destino %q não encontrado na base de dados", destCode)
	}
	if origin.ICAO == dest.ICAO {
		return BriefingResponse{}, fmt.Errorf("aeroporto de origem e destino devem ser diferentes")
	}
	ac, ok := AircraftProfiles[req.Aircraft]
	if !ok {
		return BriefingResponse{}, fmt.Errorf("aeronave %q não encontrada na base de dados", req.Aircraft)
	}

	targetAlt := req.TargetApproachAltFt
	if targetAlt < 1000 || targetAlt > 15000 {
		targetAlt = 3000
	}

	// Fetch live NOAA METAR/TAF + Open-Meteo 250 hPa cruise winds concurrently
	origWx, destWx, cruiseWx := wxClient.FetchRouteWeather(ctx, origin, dest)

	distNM := int(math.Round(HaversineNM(origin.Lat, origin.Lon, dest.Lat, dest.Lon)))
	bearing := InitialBearing(origin.Lat, origin.Lon, dest.Lat, dest.Lon)

	cruise, durationHrs := computeCruise(distNM, bearing, ac, &cruiseWx)

	depRwy := selectRunway(origin, origWx, req.ManualWindDir, req.ManualWindSpeed)
	arrRwy := selectRunway(dest, destWx, req.ManualWindDir, req.ManualWindSpeed)

	// Dynamic operational conditions from real weather + runway geometry
	highDepDA := origWx.DensityAltFt >= 4200 || origWx.ISADevC >= 15
	isShortTakeoff := origin.ShortRunway || depRwy.Runway.LengthM < ac.MinRunwayM
	isRestrictedTakeoff := isShortTakeoff || (origWx.IsWet && depRwy.Runway.LengthM < ac.MinRunwayM+700) || (highDepDA && depRwy.Runway.LengthM < ac.MinRunwayM+600)

	isShortLanding := dest.ShortRunway || arrRwy.Runway.LengthM < ac.MinRunwayM
	isWetLanding := destWx.IsWet

	// Payload (PAX + Cargo) adapted to runway length, wetness, and high Density Altitude
	lf := ac.LoadFactorMin + rand.Float64()*(ac.LoadFactorMax-ac.LoadFactorMin)
	restrictionReasons := []string{}
	if isShortTakeoff || isShortLanding {
		lf = math.Min(lf, ac.ShortRunwayPaxFactor)
		restrictionReasons = append(restrictionReasons, "Pista curta")
	}
	if highDepDA && (origin.ShortRunway || depRwy.Runway.LengthM < 2500) {
		lf = math.Min(lf, 0.78)
		restrictionReasons = append(restrictionReasons, fmt.Sprintf("Alta DA (%d ft)", origWx.DensityAltFt))
	}
	if origWx.IsWet && origin.ShortRunway {
		lf = math.Min(lf, 0.74)
		restrictionReasons = append(restrictionReasons, "Pista molhada na origem")
	}

	pax := int(math.Round(float64(ac.MaxPax) * lf))
	if pax < 1 {
		pax = 1
	}
	if pax > ac.MaxPax {
		pax = ac.MaxPax
	}
	occPct := int(math.Round(float64(pax) / float64(ac.MaxPax) * 100.0))

	cargoFloat := float64(ac.CargoMinKg) + rand.Float64()*float64(ac.CargoMaxKg-ac.CargoMinKg)
	if len(restrictionReasons) > 0 {
		cargoFloat *= ac.ShortRunwayCargoFactor
	}
	var cargoKg int
	if ac.CargoMaxKg <= 500 {
		cargoKg = int(math.Round(cargoFloat/5.0)) * 5
	} else {
		cargoKg = roundTo100(cargoFloat)
	}

	// ICAO Fuel Policy (Taxi + Trip + 5% Contingency + Alternate 30m + Final Reserve 30m + Extra Wx)
	burnRate := float64(ac.FuelBurnKgPerHr)
	roundFuel := func(v float64) int {
		if ac.FuelBurnKgPerHr < 300 {
			return int(math.Round(v/5.0)) * 5
		}
		return roundTo100(v)
	}
	tripKg := roundFuel(durationHrs * burnRate)
	if tripKg < 10 {
		tripKg = 10
	}
	contKg := roundFuel(math.Max(float64(tripKg)*0.05, (5.0/60.0)*burnRate))
	altKg := roundFuel(0.50 * burnRate)
	finResKg := roundFuel(0.50 * burnRate * 0.85) // 30 min holding at 1500 ft

	extraWxKg := 0
	extraWxReason := ""
	if destWx.IsConvective || destWx.FlightCategory == "LIFR" {
		extraWxKg = roundFuel(0.40 * burnRate) // +24 min holding
		extraWxReason = fmt.Sprintf("+24 min extra (%s / convectivo em %s)", destWx.FlightCategory, dest.ICAO)
	} else if destWx.FlightCategory == "IFR" || destWx.IsWet {
		extraWxKg = roundFuel(0.25 * burnRate) // +15 min holding
		extraWxReason = fmt.Sprintf("+15 min extra (%s / pista molhada em %s)", destWx.FlightCategory, dest.ICAO)
	}

	taxiKg := ac.TaxiFuelKg
	blockFuelKg := taxiKg + tripKg + contKg + altKg + finResKg + extraWxKg
	reserveTotalKg := contKg + altKg + finResKg + extraWxKg
	blockFuelHrs := float64(blockFuelKg) / burnRate
	reserveHrs := float64(reserveTotalKg) / burnRate

	// Weight & Balance (95 kg per PAX standard ICAO passenger + cabin/checked bag)
	payloadKg := pax*95 + cargoKg
	zfwKg := ac.OEWKg + payloadKg
	if zfwKg > ac.MZFWKg {
		excess := zfwKg - ac.MZFWKg
		cargoKg = int(math.Max(0, float64(cargoKg-excess)))
		payloadKg = pax*95 + cargoKg
		zfwKg = ac.OEWKg + payloadKg
	}
	towKg := zfwKg + blockFuelKg - taxiKg
	lwKg := towKg - tripKg

	// Meals rule (< 5h -> 1 service, >= 5h -> 2 services)
	mealsCount := 1
	mealsLabel := "1 serviço (voo < 5h)"
	if durationHrs >= 5.0 {
		mealsCount = 2
		mealsLabel = "2 serviços (voo ≥ 5h)"
	}

	// Dynamic Takeoff V-Speeds based on weight ratio + Density Altitude
	weightRatio := float64(towKg-ac.OEWKg) / float64(ac.MTOWKg-ac.OEWKg)
	toCfg := ac.TakeoffFlaps.Normal
	toCond := "Pista Seca / Normal"
	thrust := "FLEX / Assumed Temp (Derate)"
	if isRestrictedTakeoff {
		toCfg = ac.TakeoffFlaps.ShortRunway
		thrust = "TOGA (Empuxo Máximo)"
		if isShortTakeoff && origWx.IsWet {
			toCond = "Pista Curta & Molhada"
		} else if isShortTakeoff {
			toCond = "Pista Curta"
		} else if origWx.IsWet {
			toCond = "Pista Molhada"
		} else {
			toCond = "Alta Altitude Densidade"
		}
	} else if origWx.IsWet {
		toCond = "Pista Molhada (WET)"
		thrust = "TOGA / Derate Reduzido"
	}

	vrKt := toCfg.VRBaseKt + int(math.Round((weightRatio-0.55)*16.0))
	if highDepDA {
		vrKt += 3
	}
	v1Kt := vrKt - 4
	if origWx.IsWet || isShortTakeoff {
		v1Kt = vrKt - 7 // lower V1 on wet/short runway for stop margin
	}
	v2Kt := vrKt + 8

	// Dynamic Landing VREF / VAPP (real gust additive: +1/2 steady headwind + full gust, min +5, max +15)
	lwRatio := float64(lwKg-ac.OEWKg) / float64(ac.MLWKg-ac.OEWKg)
	vrefBase := ac.Approach.VrefBaseNormalKt
	autobrake := ac.Approach.AutobrakeNormal
	reverse := ac.Approach.ReverseNormal
	ldgCond := "Pista Seca / Normal"

	if isShortLanding {
		vrefBase = ac.Approach.VrefBaseShortKt
		autobrake = ac.Approach.AutobrakeShort
		reverse = ac.Approach.ReverseShort
		if isWetLanding {
			ldgCond = "Pista Curta & Molhada"
		} else {
			ldgCond = "Pista Curta"
		}
	} else if isWetLanding {
		autobrake = ac.Approach.AutobrakeWet
		reverse = ac.Approach.ReverseShort
		ldgCond = "Pista Molhada (WET)"
	}

	vrefKt := vrefBase + int(math.Round((lwRatio-0.55)*12.0))
	steadyHW := arrRwy.HeadwindKt
	if steadyHW < 0 {
		steadyHW = 0
	}
	gustDelta := 0
	if destWx.WindGustKt > destWx.WindSpeedKt {
		gustDelta = destWx.WindGustKt - destWx.WindSpeedKt
	}
	windAdd := int(math.Round(float64(steadyHW)*0.5)) + gustDelta
	if windAdd < 5 {
		windAdd = 5
	}
	if windAdd > 15 {
		windAdd = 15
	}
	vappKt := vrefKt + windAdd

	// Copy approach steps and inject live calculated VAPP on final step
	ldgSteps := make([]ApproachStep, len(ac.Approach.Steps))
	copy(ldgSteps, ac.Approach.Steps)
	for i := range ldgSteps {
		if ldgSteps[i].IAS == "VAPP" {
			ldgSteps[i].IAS = fmt.Sprintf("%d kt (VREF+%d)", vappKt, windAdd)
		}
	}

	// Operational Alerts
	alerts := []OperationalAlert{}
	if isShortTakeoff {
		alerts = append(alerts, OperationalAlert{
			Level: "warning",
			Text:  fmt.Sprintf("Decolagem em pista curta (%s RWY %s — %d m): %s, empuxo %s e payload ajustado.", origin.ICAO, depRwy.Runway.ID, depRwy.Runway.LengthM, toCfg.Position, thrust),
		})
	}
	if origWx.IsWet {
		alerts = append(alerts, OperationalAlert{
			Level: "warning",
			Text:  fmt.Sprintf("Pista molhada reportada no METAR de %s (%s): V1 reduzida para margem de frenagem.", origin.ICAO, origWx.WeatherPhenomena),
		})
	}
	if highDepDA {
		alerts = append(alerts, OperationalAlert{
			Level: "info",
			Text:  fmt.Sprintf("Alta Altitude Densidade na origem (%s): DA %d ft (ISA %+d°C, OAT %.0f°C, QNH %.0f hPa).", origin.ICAO, origWx.DensityAltFt, origWx.ISADevC, origWx.TempC, origWx.QNHhPa),
		})
	}
	if isShortLanding || isWetLanding {
		alerts = append(alerts, OperationalAlert{
			Level: "warning",
			Text:  fmt.Sprintf("Condição de pouso em %s (%s): %s + %s.", dest.ICAO, ldgCond, autobrake, reverse),
		})
	}
	if destWx.WindGustKt > 0 || arrRwy.CrosswindKt >= 15 {
		alerts = append(alerts, OperationalAlert{
			Level: "warning",
			Text:  fmt.Sprintf("Vento significativo no destino (%s): rajada %d kt / través %d kt — VAPP corrigida para %d kt.", dest.ICAO, destWx.WindGustKt, arrRwy.CrosswindKt, vappKt),
		})
	}
	if depRwy.Runway.LengthM < ac.MinRunwayM || arrRwy.Runway.LengthM < ac.MinRunwayM {
		alerts = append(alerts, OperationalAlert{
			Level: "danger",
			Text:  fmt.Sprintf("%s requer idealmente ≥ %d m de pista para operação regular.", ac.Name, ac.MinRunwayM),
		})
	}
	if distNM > ac.MaxRangeNM {
		alerts = append(alerts, OperationalAlert{
			Level: "danger",
			Text:  fmt.Sprintf("Distância (%d NM) excede o alcance máximo do %s (%d NM).", distNM, ac.ID, ac.MaxRangeNM),
		})
	}
	if towKg > ac.MTOWKg {
		alerts = append(alerts, OperationalAlert{
			Level: "danger",
			Text:  fmt.Sprintf("TOW estimado (%d kg) acima do MTOW (%d kg) — reduza carga ou faça escala.", towKg, ac.MTOWKg),
		})
	}

	tod := CalculateTOD(cruise.FinalFL, targetAlt, cruise.GroundSpeed, cruiseWx.ComponentKt)

	resp := BriefingResponse{
		ID:            fmt.Sprintf("%d-%s-%s", time.Now().UnixMilli(), origin.ICAO, dest.ICAO),
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		Origin:        origin,
		Destination:   dest,
		Aircraft:      ac,
		Airline:       airline,
		OriginWeather: origWx,
		DestWeather:   destWx,
		CruiseWind:    cruiseWx,
		Route: RouteSummary{
			DistanceNM:        distNM,
			BearingDeg:        bearing,
			DurationHrs:       durationHrs,
			DurationFormatted: FormatHours(durationHrs),
			DepRunway:         depRwy,
			ArrRunway:         arrRwy,
			Cruise:            cruise,
		},
		Payload: PayloadPlan{
			Pax:                pax,
			MaxPax:             ac.MaxPax,
			OccupancyPct:       occPct,
			CargoKg:            cargoKg,
			IsWeightRestricted: len(restrictionReasons) > 0,
			RestrictionReason:  strings.Join(restrictionReasons, " + "),
			MealsCount:         mealsCount,
			MealsLabel:         mealsLabel,
			Fuel: FuelBreakdown{
				TaxiKg:             taxiKg,
				TripKg:             tripKg,
				ContingencyKg:      contKg,
				AlternateKg:        altKg,
				FinalReserveKg:     finResKg,
				ExtraWxKg:          extraWxKg,
				ExtraWxReason:      extraWxReason,
				BlockFuelKg:        blockFuelKg,
				BlockFuelHrs:       blockFuelHrs,
				BlockFuelFormatted: FormatHours(blockFuelHrs),
				ReserveTotalKg:     reserveTotalKg,
				ReserveFormatted:   FormatHours(reserveHrs),
			},
			Weights: WeightSummary{
				OEWKg:     ac.OEWKg,
				PayloadKg: payloadKg,
				ZFWKg:     zfwKg,
				MZFWKg:    ac.MZFWKg,
				TOWKg:     towKg,
				MTOWKg:    ac.MTOWKg,
				LWKg:      lwKg,
				MLWKg:     ac.MLWKg,
			},
		},
		Takeoff: TakeoffPlan{
			IsShortOrWet:   isRestrictedTakeoff || origWx.IsWet,
			ConditionLabel: toCond,
			FlapPosition:   toCfg.Position,
			V1Kt:           v1Kt,
			VRKt:           vrKt,
			V2Kt:           v2Kt,
			ThrustSetting:  thrust,
			Notes:          toCfg.Notes,
			Retraction:     ac.TakeoffFlaps.Retraction,
		},
		Landing: LandingPlan{
			IsShortOrWet:   isShortLanding || isWetLanding,
			ConditionLabel: ldgCond,
			VrefKt:         vrefKt,
			VappKt:         vappKt,
			WindAddKt:      windAdd,
			Autobrake:      autobrake,
			Reverse:        reverse,
			Steps:          ldgSteps,
		},
		TOD:                  tod,
		Alerts:               alerts,
		OperationalTips:      BuildOperationalTips(origin, dest, origWx, destWx, ac, depRwy, arrRwy, distNM),
		CommercialSuggestion: BuildCommercialSuggestion(origin, dest, distNM),
	}

	resp.Markdown = FormatBriefingMarkdown(resp)
	return resp, nil
}

func FormatBriefingMarkdown(b BriefingResponse) string {
	var sb strings.Builder
	if b.Airline != "" {
		sb.WriteString(fmt.Sprintf("# RFS Operational Flight Plan — %s | %s → %s\n", b.Airline, b.Origin.ICAO, b.Destination.ICAO))
	} else {
		sb.WriteString(fmt.Sprintf("# RFS Operational Flight Plan — %s → %s\n", b.Origin.ICAO, b.Destination.ICAO))
	}
	sb.WriteString(fmt.Sprintf("**Aeronave:** %s (%s) | **TAS:** %d kt (%s) | **GS Médio:** %d kt (%s)\n\n",
		b.Aircraft.Name, b.Aircraft.Category, b.Route.Cruise.TAS, b.Aircraft.CruiseMach, b.Route.Cruise.GroundSpeed, b.CruiseWind.ComponentLabel))

	sb.WriteString("## Meteorologia Ao Vivo (METAR & Ventos em Altitude)\n")
	sb.WriteString(fmt.Sprintf("- **Origem (%s · %s):** `%s` (DA: %d ft, QNH %.0f hPa)\n", b.Origin.ICAO, b.OriginWeather.FlightCategory, b.OriginWeather.RawMETAR, b.OriginWeather.DensityAltFt, b.OriginWeather.QNHhPa))
	sb.WriteString(fmt.Sprintf("- **Destino (%s · %s):** `%s` (DA: %d ft, QNH %.0f hPa)\n", b.Destination.ICAO, b.DestWeather.FlightCategory, b.DestWeather.RawMETAR, b.DestWeather.DensityAltFt, b.DestWeather.QNHhPa))
	sb.WriteString(fmt.Sprintf("- **Cruzeiro (%s):** %03d°/%d kt | Temp %.0f°C | %s\n\n", b.CruiseWind.Source, b.CruiseWind.WindDirDeg, b.CruiseWind.WindSpeedKt, b.CruiseWind.TempC, b.CruiseWind.ComponentLabel))

	sb.WriteString("## 1. Resumo da Rota\n")
	sb.WriteString(fmt.Sprintf("- **Distância:** %d NM (Proa %03d°) | **ETE:** %s\n", b.Route.DistanceNM, b.Route.BearingDeg, b.Route.DurationFormatted))
	sb.WriteString(fmt.Sprintf("- **Decolagem:** %s RWY **%s** (%d m) — %s\n", b.Origin.ICAO, b.Route.DepRunway.Runway.ID, b.Route.DepRunway.Runway.LengthM, b.Route.DepRunway.Reason))
	sb.WriteString(fmt.Sprintf("- **Pouso:** %s RWY **%s** (%d m) — %s\n", b.Destination.ICAO, b.Route.ArrRunway.Runway.ID, b.Route.ArrRunway.Runway.LengthM, b.Route.ArrRunway.Reason))
	sb.WriteString(fmt.Sprintf("- **Nível de Cruzeiro:** **%s** (%s)\n\n", b.Route.Cruise.Display, b.Route.Cruise.Detail))

	sb.WriteString("## 2. Cargas, Pesos (O&B) e Combustível ICAO\n")
	sb.WriteString(fmt.Sprintf("- **PAX:** %d / %d (%d%%) | **CARGO:** %d kg | **MEALS:** %s\n", b.Payload.Pax, b.Payload.MaxPax, b.Payload.OccupancyPct, b.Payload.CargoKg, b.Payload.MealsLabel))
	sb.WriteString(fmt.Sprintf("- **BLOCK FUEL:** **%s** (**%d kg**) — Taxi %d + Trip %d + Cont 5%% %d + Alt %d + Final Res %d",
		b.Payload.Fuel.BlockFuelFormatted, b.Payload.Fuel.BlockFuelKg, b.Payload.Fuel.TaxiKg, b.Payload.Fuel.TripKg, b.Payload.Fuel.ContingencyKg, b.Payload.Fuel.AlternateKg, b.Payload.Fuel.FinalReserveKg))
	if b.Payload.Fuel.ExtraWxKg > 0 {
		sb.WriteString(fmt.Sprintf(" + Extra Wx %d", b.Payload.Fuel.ExtraWxKg))
	}
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf("- **Pesos:** ZFW %d kg (Max %d) | TOW %d kg (Max %d) | LW %d kg (Max %d)\n\n",
		b.Payload.Weights.ZFWKg, b.Payload.Weights.MZFWKg, b.Payload.Weights.TOWKg, b.Payload.Weights.MTOWKg, b.Payload.Weights.LWKg, b.Payload.Weights.MLWKg))

	sb.WriteString(fmt.Sprintf("## 3. Decolagem e Recolhimento de Flaps (%s)\n", b.Takeoff.ConditionLabel))
	sb.WriteString(fmt.Sprintf("- **Configuração:** **%s** | **Empuxo:** %s | **V1:** %d kt · **VR:** %d kt · **V2:** %d kt\n",
		b.Takeoff.FlapPosition, b.Takeoff.ThrustSetting, b.Takeoff.V1Kt, b.Takeoff.VRKt, b.Takeoff.V2Kt))
	for _, s := range b.Takeoff.Retraction {
		sb.WriteString(fmt.Sprintf("- **%s:** %s — %s\n", s.IAS, s.Flap, s.Note))
	}
	sb.WriteString("\n")

	sb.WriteString(fmt.Sprintf("## 4. Aproximação e Pouso (%s)\n", b.Landing.ConditionLabel))
	sb.WriteString(fmt.Sprintf("- **VREF:** %d kt | **VAPP:** %d kt (+%d kt vento/rajada) | **AUTOBRAKE:** %s | **REVERSO:** %s\n",
		b.Landing.VrefKt, b.Landing.VappKt, b.Landing.WindAddKt, b.Landing.Autobrake, b.Landing.Reverse))
	for _, s := range b.Landing.Steps {
		sb.WriteString(fmt.Sprintf("- **%s** | %s | **%s** | Gear: %s — %s\n", s.DistNM, s.IAS, s.Flap, s.Gear, s.Note))
	}
	sb.WriteString("\n")

	sb.WriteString("## 5. Cálculo Manual de TOD (Regra dos 3x + Vento)\n")
	sb.WriteString(fmt.Sprintf("- **Descida:** FL%d (%d ft) → %d ft (Δ %d ft)\n", b.TOD.CruiseFL, b.TOD.CruiseAltFt, b.TOD.TargetAltFt, b.TOD.DeltaFt))
	sb.WriteString(fmt.Sprintf("- **TOD Exato (3x):** **%d NM** | **Correção Vento:** %+d NM | **TOD Recomendado (+10 NM decel):** **%d NM**\n",
		b.TOD.BaseTodNM, b.TOD.WindCorrectionNM, b.TOD.WithDecelNM))
	sb.WriteString(fmt.Sprintf("- **Razão de Descida (VS ≈ GS×5):** ~-%d ft/min\n", b.TOD.DescentRateFpm))

	return sb.String()
}
