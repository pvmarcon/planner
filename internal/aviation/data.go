package aviation

type Runway struct {
	ID        string `json:"id"`
	Heading   int    `json:"heading"`
	LengthM   int    `json:"lengthM"`
	Preferred bool   `json:"preferred"`
}

type Airport struct {
	ICAO        string   `json:"icao"`
	IATA        string   `json:"iata"`
	Name        string   `json:"name"`
	City        string   `json:"city"`
	Country     string   `json:"country"`
	Lat         float64  `json:"lat"`
	Lon         float64  `json:"lon"`
	ElevationFt int      `json:"elevationFt"`
	ShortRunway bool     `json:"shortRunway"`
	Notes       string   `json:"notes"`
	Runways     []Runway `json:"runways"`
}

type FLPair struct {
	Odd        int `json:"odd"`
	Even       int `json:"even"`
	StepToOdd  int `json:"stepToOdd,omitempty"`
	StepToEven int `json:"stepToEven,omitempty"`
}

type PreferredFLs struct {
	Short  FLPair `json:"short"`
	Medium FLPair `json:"medium"`
	Long   FLPair `json:"long"`
}

type TakeoffFlapConfig struct {
	Position string `json:"position"`
	VRBaseKt int    `json:"vrBaseKt"`
	Notes    string `json:"notes"`
}

type RetractionStep struct {
	IAS  string `json:"ias"`
	Flap string `json:"flap"`
	Note string `json:"note"`
}

type TakeoffProfile struct {
	Normal      TakeoffFlapConfig `json:"normal"`
	ShortRunway TakeoffFlapConfig `json:"shortRunway"`
	Retraction  []RetractionStep  `json:"retraction"`
}

type ApproachStep struct {
	DistNM string `json:"distNM"`
	IAS    string `json:"ias"`
	Flap   string `json:"flap"`
	Gear   string `json:"gear"`
	Note   string `json:"note"`
}

type ApproachProfile struct {
	VrefBaseNormalKt int            `json:"vrefBaseNormalKt"`
	VrefBaseShortKt  int            `json:"vrefBaseShortKt"`
	AutobrakeNormal  string         `json:"autobrakeNormal"`
	AutobrakeWet     string         `json:"autobrakeWet"`
	AutobrakeShort   string         `json:"autobrakeShort"`
	ReverseNormal    string         `json:"reverseNormal"`
	ReverseShort     string         `json:"reverseShort"`
	Steps            []ApproachStep `json:"steps"`
}

type Aircraft struct {
	ID                     string          `json:"id"`
	Name                   string          `json:"name"`
	Manufacturer           string          `json:"manufacturer"`
	Category               string          `json:"category"`
	CruiseSpeedKts         int             `json:"cruiseSpeedKts"`
	CruiseMach             string          `json:"cruiseMach"`
	MaxRangeNM             int             `json:"maxRangeNM"`
	MinRunwayM             int             `json:"minRunwayM"`
	MaxPax                 int             `json:"maxPax"`
	LoadFactorMin          float64         `json:"loadFactorMin"`
	LoadFactorMax          float64         `json:"loadFactorMax"`
	ShortRunwayPaxFactor   float64         `json:"shortRunwayPaxFactor"`
	CargoMinKg             int             `json:"cargoMinKg"`
	CargoMaxKg             int             `json:"cargoMaxKg"`
	ShortRunwayCargoFactor float64         `json:"shortRunwayCargoFactor"`
	OEWKg                  int             `json:"oewKg"`
	MZFWKg                 int             `json:"mzfwKg"`
	MTOWKg                 int             `json:"mtowKg"`
	MLWKg                  int             `json:"mlwKg"`
	MaxFuelKg              int             `json:"maxFuelKg"`
	TaxiFuelKg             int             `json:"taxiFuelKg"`
	FuelBurnKgPerHr        int             `json:"fuelBurnKgPerHr"`
	CeilingFL              int             `json:"ceilingFL"`
	PreferredFL            PreferredFLs    `json:"preferredFL"`
	TakeoffFlaps           TakeoffProfile  `json:"takeoffFlaps"`
	Approach               ApproachProfile `json:"approach"`
}

var Airlines = []string{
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
	"SKY Airline",
}

var Airports = map[string]Airport{
	"SBSP": {
		ICAO: "SBSP", IATA: "CGH", Name: "São Paulo / Congonhas", City: "São Paulo", Country: "Brasil",
		Lat: -23.6261, Lon: -46.6564, ElevationFt: 2631, ShortRunway: true,
		Notes: "Pista curta (1.940 m). Usar apenas principal 17R/35L (evitar auxiliar 17L/35R).",
		Runways: []Runway{
			{ID: "17R", Heading: 169, LengthM: 1940, Preferred: true},
			{ID: "35L", Heading: 349, LengthM: 1940, Preferred: false},
		},
	},
	"SBRJ": {
		ICAO: "SBRJ", IATA: "SDU", Name: "Rio de Janeiro / Santos Dumont", City: "Rio de Janeiro", Country: "Brasil",
		Lat: -22.9105, Lon: -43.1631, ElevationFt: 11, ShortRunway: true,
		Notes: "Pista muito curta (1.323 m). Usar apenas 02R/20L (evitar auxiliar 02L/20R). Peso reduzido obrigatório.",
		Runways: []Runway{
			{ID: "02R", Heading: 23, LengthM: 1323, Preferred: true},
			{ID: "20L", Heading: 203, LengthM: 1323, Preferred: false},
		},
	},
	"SBGR": {
		ICAO: "SBGR", IATA: "GRU", Name: "São Paulo / Guarulhos", City: "Guarulhos", Country: "Brasil",
		Lat: -23.4356, Lon: -46.4731, ElevationFt: 2461, ShortRunway: false,
		Notes: "Hub internacional. Pistas longas adequadas para widebodies em MTOW.",
		Runways: []Runway{
			{ID: "09L", Heading: 93, LengthM: 3700, Preferred: true},
			{ID: "27R", Heading: 273, LengthM: 3700, Preferred: false},
			{ID: "09R", Heading: 93, LengthM: 3000, Preferred: false},
			{ID: "27L", Heading: 273, LengthM: 3000, Preferred: false},
		},
	},
	"SBGL": {
		ICAO: "SBGL", IATA: "GIG", Name: "Rio de Janeiro / Galeão", City: "Rio de Janeiro", Country: "Brasil",
		Lat: -22.8099, Lon: -43.2506, ElevationFt: 28, ShortRunway: false,
		Notes: "Pista 10/28 com 4.000 m ideal para voos intercontinentais.",
		Runways: []Runway{
			{ID: "10", Heading: 100, LengthM: 4000, Preferred: true},
			{ID: "28", Heading: 280, LengthM: 4000, Preferred: false},
			{ID: "15", Heading: 149, LengthM: 3180, Preferred: false},
			{ID: "33", Heading: 329, LengthM: 3180, Preferred: false},
		},
	},
	"SBKP": {
		ICAO: "SBKP", IATA: "VCP", Name: "Campinas / Viracopos", City: "Campinas", Country: "Brasil",
		Lat: -23.0074, Lon: -47.1345, ElevationFt: 2170, ShortRunway: false,
		Notes: "Pista única longa (3.240 m), operação sem restrições de comprimento.",
		Runways: []Runway{
			{ID: "15", Heading: 147, LengthM: 3240, Preferred: true},
			{ID: "33", Heading: 327, LengthM: 3240, Preferred: false},
		},
	},
	"SBBR": {
		ICAO: "SBBR", IATA: "BSB", Name: "Brasília / Pres. Juscelino Kubitschek", City: "Brasília", Country: "Brasil",
		Lat: -15.8711, Lon: -47.9186, ElevationFt: 3497, ShortRunway: false,
		Notes: "Elevação moderada (3.497 ft); atenção à altitude densidade em dias quentes.",
		Runways: []Runway{
			{ID: "11L", Heading: 108, LengthM: 3200, Preferred: true},
			{ID: "29R", Heading: 288, LengthM: 3200, Preferred: false},
			{ID: "11R", Heading: 108, LengthM: 3300, Preferred: false},
			{ID: "29L", Heading: 288, LengthM: 3300, Preferred: false},
		},
	},
	"SBSV": {
		ICAO: "SBSV", IATA: "SSA", Name: "Salvador / Dep. Luís Eduardo Magalhães", City: "Salvador", Country: "Brasil",
		Lat: -12.9086, Lon: -38.3225, ElevationFt: 64, ShortRunway: false,
		Notes: "Usar pista principal 10/28 (3.003 m); evitar auxiliar 17/35 (1.518 m).",
		Runways: []Runway{
			{ID: "10", Heading: 102, LengthM: 3003, Preferred: true},
			{ID: "28", Heading: 282, LengthM: 3003, Preferred: false},
		},
	},
	"SBPS": {
		ICAO: "SBPS", IATA: "BPS", Name: "Porto Seguro", City: "Porto Seguro", Country: "Brasil",
		Lat: -16.4386, Lon: -39.0809, ElevationFt: 168, ShortRunway: false,
		Notes: "Pista de 2.000 m adequada para narrowbodies; restrita para widebodies pesados.",
		Runways: []Runway{
			{ID: "10", Heading: 100, LengthM: 2000, Preferred: true},
			{ID: "28", Heading: 280, LengthM: 2000, Preferred: false},
		},
	},
	"KMCO": {
		ICAO: "KMCO", IATA: "MCO", Name: "Orlando International", City: "Orlando", Country: "EUA",
		Lat: 28.4294, Lon: -81.3089, ElevationFt: 96, ShortRunway: false,
		Notes: "Pistas paralelas norte/sul longas (até 3.659 m).",
		Runways: []Runway{
			{ID: "18R", Heading: 184, LengthM: 3659, Preferred: true},
			{ID: "36L", Heading: 4, LengthM: 3659, Preferred: false},
			{ID: "18L", Heading: 184, LengthM: 3659, Preferred: false},
			{ID: "36R", Heading: 4, LengthM: 3659, Preferred: false},
			{ID: "17R", Heading: 184, LengthM: 3048, Preferred: false},
			{ID: "35L", Heading: 4, LengthM: 3048, Preferred: false},
		},
	},
	"KMIA": {
		ICAO: "KMIA", IATA: "MIA", Name: "Miami International", City: "Miami", Country: "EUA",
		Lat: 25.7959, Lon: -80.2870, ElevationFt: 9, ShortRunway: false,
		Notes: "Pista 09/27 (3.962 m) preferencial para pesados.",
		Runways: []Runway{
			{ID: "09", Heading: 92, LengthM: 3962, Preferred: true},
			{ID: "27", Heading: 272, LengthM: 3962, Preferred: false},
			{ID: "08R", Heading: 92, LengthM: 3202, Preferred: false},
			{ID: "26L", Heading: 272, LengthM: 3202, Preferred: false},
			{ID: "12", Heading: 121, LengthM: 2851, Preferred: false},
			{ID: "30", Heading: 301, LengthM: 2851, Preferred: false},
		},
	},
	"KFLL": {
		ICAO: "KFLL", IATA: "FLL", Name: "Fort Lauderdale-Hollywood", City: "Fort Lauderdale", Country: "EUA",
		Lat: 26.0726, Lon: -80.1527, ElevationFt: 9, ShortRunway: false,
		Notes: "Pista 10L/28R (2.743 m) é a principal para jatos comerciais.",
		Runways: []Runway{
			{ID: "10L", Heading: 98, LengthM: 2743, Preferred: true},
			{ID: "28R", Heading: 278, LengthM: 2743, Preferred: false},
			{ID: "10R", Heading: 98, LengthM: 2438, Preferred: false},
			{ID: "28L", Heading: 278, LengthM: 2438, Preferred: false},
		},
	},
	"KJFK": {
		ICAO: "KJFK", IATA: "JFK", Name: "New York / John F. Kennedy", City: "Nova York", Country: "EUA",
		Lat: 40.6413, Lon: -73.7781, ElevationFt: 13, ShortRunway: false,
		Notes: "Pista 13R/31L (4.423 m) suporta decolagens de ultra-longo alcance.",
		Runways: []Runway{
			{ID: "13R", Heading: 134, LengthM: 4423, Preferred: true},
			{ID: "31L", Heading: 314, LengthM: 4423, Preferred: false},
			{ID: "04L", Heading: 44, LengthM: 3682, Preferred: false},
			{ID: "22R", Heading: 224, LengthM: 3682, Preferred: false},
			{ID: "13L", Heading: 134, LengthM: 3048, Preferred: false},
			{ID: "31R", Heading: 314, LengthM: 3048, Preferred: false},
		},
	},
	"LEMD": {
		ICAO: "LEMD", IATA: "MAD", Name: "Madrid-Barajas Adolfo Suárez", City: "Madri", Country: "Espanha",
		Lat: 40.4719, Lon: -3.5626, ElevationFt: 2000, ShortRunway: false,
		Notes: "Elevação 2.000 ft; pistas 18R/36L e 14R/32L acima de 4.100 m.",
		Runways: []Runway{
			{ID: "18R", Heading: 181, LengthM: 4179, Preferred: true},
			{ID: "36L", Heading: 1, LengthM: 4179, Preferred: false},
			{ID: "14R", Heading: 143, LengthM: 4100, Preferred: false},
			{ID: "32L", Heading: 323, LengthM: 4100, Preferred: false},
			{ID: "18L", Heading: 181, LengthM: 3500, Preferred: false},
			{ID: "36R", Heading: 1, LengthM: 3500, Preferred: false},
		},
	},
	"OTHH": {
		ICAO: "OTHH", IATA: "DOH", Name: "Doha / Hamad International", City: "Doha", Country: "Catar",
		Lat: 25.2731, Lon: 51.6081, ElevationFt: 13, ShortRunway: false,
		Notes: "Pista 16L/34R com 4.850 m; atenção a temperaturas elevadas no verão.",
		Runways: []Runway{
			{ID: "34R", Heading: 337, LengthM: 4850, Preferred: true},
			{ID: "16L", Heading: 157, LengthM: 4850, Preferred: false},
			{ID: "34L", Heading: 337, LengthM: 4250, Preferred: false},
			{ID: "16R", Heading: 157, LengthM: 4250, Preferred: false},
		},
	},
	"SAEZ": {
		ICAO: "SAEZ", IATA: "EZE", Name: "Buenos Aires / Ezeiza", City: "Buenos Aires", Country: "Argentina",
		Lat: -34.8222, Lon: -58.5358, ElevationFt: 67, ShortRunway: false,
		Notes: "Principal aeroporto internacional de Buenos Aires.",
		Runways: []Runway{
			{ID: "11", Heading: 112, LengthM: 3300, Preferred: true},
			{ID: "29", Heading: 292, LengthM: 3300, Preferred: false},
			{ID: "17", Heading: 171, LengthM: 3105, Preferred: false},
			{ID: "35", Heading: 351, LengthM: 3105, Preferred: false},
		},
	},
	"SABE": {
		ICAO: "SABE", IATA: "AEP", Name: "Buenos Aires / Aeroparque Jorge Newbery", City: "Buenos Aires", Country: "Argentina",
		Lat: -34.5592, Lon: -58.4156, ElevationFt: 18, ShortRunway: false,
		Notes: "Aeroporto urbano à beira do Rio da Prata (pista 13/31 com 2.690 m).",
		Runways: []Runway{
			{ID: "13", Heading: 133, LengthM: 2690, Preferred: true},
			{ID: "31", Heading: 313, LengthM: 2690, Preferred: false},
		},
	},
	"SUMU": {
		ICAO: "SUMU", IATA: "MVD", Name: "Montevidéu / Carrasco", City: "Montevidéu", Country: "Uruguai",
		Lat: -34.8384, Lon: -56.0308, ElevationFt: 105, ShortRunway: false,
		Notes: "Pista principal 06/24 (3.200 m).",
		Runways: []Runway{
			{ID: "24", Heading: 243, LengthM: 3200, Preferred: true},
			{ID: "06", Heading: 63, LengthM: 3200, Preferred: false},
			{ID: "19", Heading: 193, LengthM: 2250, Preferred: false},
			{ID: "01", Heading: 13, LengthM: 2250, Preferred: false},
		},
	},
	"SCEL": {
		ICAO: "SCEL", IATA: "SCL", Name: "Santiago / Arturo Merino Benítez", City: "Santiago", Country: "Chile",
		Lat: -33.3930, Lon: -70.7858, ElevationFt: 1555, ShortRunway: false,
		Notes: "Atenção à Cordilheira dos Andes a leste (MSA elevada na descida).",
		Runways: []Runway{
			{ID: "17L", Heading: 174, LengthM: 3750, Preferred: true},
			{ID: "35R", Heading: 354, LengthM: 3750, Preferred: false},
			{ID: "17R", Heading: 174, LengthM: 3800, Preferred: false},
			{ID: "35L", Heading: 354, LengthM: 3800, Preferred: false},
		},
	},
}

var AircraftProfiles = map[string]Aircraft{
	"B737-800": {
		ID: "B737-800", Name: "Boeing 737-800", Manufacturer: "Boeing", Category: "Narrowbody",
		CruiseSpeedKts: 450, CruiseMach: "M 0.785", MaxRangeNM: 2935, MinRunwayM: 1300,
		MaxPax: 186, LoadFactorMin: 0.76, LoadFactorMax: 0.94, ShortRunwayPaxFactor: 0.78,
		CargoMinKg: 1800, CargoMaxKg: 4500, ShortRunwayCargoFactor: 0.60,
		OEWKg: 41413, MZFWKg: 62732, MTOWKg: 79016, MLWKg: 66361, MaxFuelKg: 20894,
		TaxiFuelKg: 250, FuelBurnKgPerHr: 2550, CeilingFL: 410,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 330, Even: 320},
			Medium: FLPair{Odd: 370, Even: 360},
			Long:   FLPair{Odd: 370, Even: 380, StepToOdd: 390, StepToEven: 400},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "Flaps 5", VRBaseKt: 144, Notes: "Configuração padrão Boeing 737 NG para pistas ≥ 2.000 m."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 15", VRBaseKt: 134, Notes: "Pista curta/molhada ou alta DA: Flaps 15 + potência TOGA total."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flap T/O", Note: "Acelerar mantendo pitch ~15° até 1.000 ft AGL"},
				{IAS: "165–175 kt", Flap: "Flaps 5 (se T/O 15)", Note: "Passar de Flaps 15 para Flaps 5 em aceleração"},
				{IAS: "185–195 kt", Flap: "Flaps 1", Note: "Recolher para Flaps 1 ao cruzar V2+25 / marca '5'"},
				{IAS: "210–215 kt", Flap: "Flaps UP (0)", Note: "Aeronave limpa; acelerar para 250 kt abaixo de FL100"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 141, VrefBaseShortKt: 135,
			AutobrakeNormal: "AUTOBRAKE 2", AutobrakeWet: "AUTOBRAKE 3", AutobrakeShort: "AUTOBRAKE 3 / MAX",
			ReverseNormal: "Idle Reverse / Reverse moderado até 70 kt",
			ReverseShort:  "Full Reverse imediatamente no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "20 NM", IAS: "220 kt", Flap: "Flaps 1", Gear: "UP", Note: "Iniciar desaceleração para interceptação do localizador"},
				{DistNM: "15 NM", IAS: "190 kt", Flap: "Flaps 5", Gear: "UP", Note: "Configuração de base / interceptação do ILS"},
				{DistNM: "10 NM", IAS: "170 kt", Flap: "Flaps 15", Gear: "GEAR DOWN", Note: "Baixar trem de pouso ao capturar Glide Slope"},
				{DistNM: "7 NM", IAS: "155 kt", Flap: "Flaps 30", Gear: "DOWN", Note: "Aproximação estabilizada (pista normal)"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 30 / 40*", Gear: "DOWN", Note: "*Usar Flaps 40 em pista curta/molhada; Speedbrake Armed"},
			},
		},
	},
	"B737 MAX 8": {
		ID: "B737 MAX 8", Name: "Boeing 737 MAX 8", Manufacturer: "Boeing", Category: "Narrowbody",
		CruiseSpeedKts: 455, CruiseMach: "M 0.79", MaxRangeNM: 3550, MinRunwayM: 1300,
		MaxPax: 186, LoadFactorMin: 0.78, LoadFactorMax: 0.95, ShortRunwayPaxFactor: 0.80,
		CargoMinKg: 2000, CargoMaxKg: 4800, ShortRunwayCargoFactor: 0.65,
		OEWKg: 45070, MZFWKg: 65952, MTOWKg: 82191, MLWKg: 69309, MaxFuelKg: 20730,
		TaxiFuelKg: 230, FuelBurnKgPerHr: 2200, CeilingFL: 410,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 330, Even: 340},
			Medium: FLPair{Odd: 370, Even: 360},
			Long:   FLPair{Odd: 370, Even: 380, StepToOdd: 390, StepToEven: 400},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "Flaps 5", VRBaseKt: 146, Notes: "Configuração padrão MAX 8; excelente razão de subida inicial."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 15", VRBaseKt: 136, Notes: "Pista curta/molhada: Flaps 15 com empuxo máximo (TOGA)."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flap T/O", Note: "Subida inicial estável até 1.000 ft AGL"},
				{IAS: "170 kt", Flap: "Flaps 5 (se T/O 15)", Note: "Reduzir de 15 para 5 em aceleração"},
				{IAS: "190 kt", Flap: "Flaps 1", Note: "Recolher para Flaps 1 ao cruzar marca '5'"},
				{IAS: "215 kt", Flap: "Flaps UP (0)", Note: "Asa limpa; acelerar para 250 kt abaixo de FL100"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 143, VrefBaseShortKt: 137,
			AutobrakeNormal: "AUTOBRAKE 2", AutobrakeWet: "AUTOBRAKE 3", AutobrakeShort: "AUTOBRAKE 3 / MAX",
			ReverseNormal: "Reverse moderado até 70 kt",
			ReverseShort:  "Full Reverse no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "20 NM", IAS: "220 kt", Flap: "Flaps 1", Gear: "UP", Note: "Desaceleração inicial em aproximação"},
				{DistNM: "15 NM", IAS: "190 kt", Flap: "Flaps 5", Gear: "UP", Note: "Alinhamento com eixo da pista / localizador"},
				{DistNM: "10 NM", IAS: "170 kt", Flap: "Flaps 15", Gear: "GEAR DOWN", Note: "Trem embaixo na captura do Glide Slope"},
				{DistNM: "7 NM", IAS: "155 kt", Flap: "Flaps 30", Gear: "DOWN", Note: "Estabilizar razão de descida (~700 fpm)"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 30 / 40*", Gear: "DOWN", Note: "*Flaps 40 recomendado em pista curta/molhada; Spoilers Armed"},
			},
		},
	},
	"A320neo": {
		ID: "A320neo", Name: "Airbus A320neo", Manufacturer: "Airbus", Category: "Narrowbody",
		CruiseSpeedKts: 450, CruiseMach: "M 0.78", MaxRangeNM: 3400, MinRunwayM: 1300,
		MaxPax: 180, LoadFactorMin: 0.76, LoadFactorMax: 0.94, ShortRunwayPaxFactor: 0.80,
		CargoMinKg: 1600, CargoMaxKg: 4200, ShortRunwayCargoFactor: 0.62,
		OEWKg: 44300, MZFWKg: 64300, MTOWKg: 79000, MLWKg: 67400, MaxFuelKg: 21000,
		TaxiFuelKg: 220, FuelBurnKgPerHr: 2150, CeilingFL: 390,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 330, Even: 320},
			Medium: FLPair{Odd: 370, Even: 360},
			Long:   FLPair{Odd: 370, Even: 360, StepToOdd: 390, StepToEven: 380},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "CONF 1+F", VRBaseKt: 141, Notes: "Configuração padrão Airbus para pista normal (FLEX ou TOGA)."},
			ShortRunway: TakeoffFlapConfig{Position: "CONF 2 (ou CONF 3)", VRBaseKt: 131, Notes: "Pista curta/molhada: usar CONF 2/3 + empuxo TOGA."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter CONF T/O", Note: "Reduzir manetes para CL na Thrust Reduction Alt (~1.500 ft)"},
				{IAS: "175 kt (F-Speed)", Flap: "CONF 1 (se T/O 2/3)", Note: "Recolher flaps mantendo slats estendidos"},
				{IAS: "205–210 kt (S-Speed)", Flap: "CONF 0 (UP)", Note: "Recolher slats/flaps completamente; acelerar para 250 kt"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 135, VrefBaseShortKt: 129,
			AutobrakeNormal: "AUTOBRAKE LOW", AutobrakeWet: "AUTOBRAKE MED", AutobrakeShort: "AUTOBRAKE MED",
			ReverseNormal: "Idle Reverse / Reverse suave até 70 kt",
			ReverseShort:  "Max Reverse imediato no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "20 NM", IAS: "210 kt", Flap: "CONF 1", Gear: "UP", Note: "Reduzir para Green Dot e estender slats"},
				{DistNM: "14 NM", IAS: "180 kt", Flap: "CONF 2", Gear: "UP", Note: "Interceptação do localizador"},
				{DistNM: "10 NM", IAS: "160 kt", Flap: "CONF 2", Gear: "GEAR DOWN", Note: "Baixar trem de pouso antes do Glide Slope"},
				{DistNM: "7 NM", IAS: "148 kt", Flap: "CONF 3", Gear: "DOWN", Note: "Confirmar Ground Spoilers Armed"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "CONF FULL", Gear: "DOWN", Note: "Aproximação estabilizada até o flare (30 ft)"},
			},
		},
	},
	"B787-9": {
		ID: "B787-9", Name: "Boeing 787-9 Dreamliner", Manufacturer: "Boeing", Category: "Widebody",
		CruiseSpeedKts: 490, CruiseMach: "M 0.85", MaxRangeNM: 7565, MinRunwayM: 2500,
		MaxPax: 296, LoadFactorMin: 0.78, LoadFactorMax: 0.93, ShortRunwayPaxFactor: 0.65,
		CargoMinKg: 8000, CargoMaxKg: 18000, ShortRunwayCargoFactor: 0.45,
		OEWKg: 128850, MZFWKg: 181437, MTOWKg: 254011, MLWKg: 192777, MaxFuelKg: 101456,
		TaxiFuelKg: 500, FuelBurnKgPerHr: 5400, CeilingFL: 430,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 370, Even: 360},
			Medium: FLPair{Odd: 390, Even: 380},
			Long:   FLPair{Odd: 370, Even: 360, StepToOdd: 410, StepToEven: 400},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "Flaps 5", VRBaseKt: 156, Notes: "Configuração padrão Dreamliner para pista longa."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 15", VRBaseKt: 146, Notes: "Pista restrita/molhada: Flaps 15, TOGA total e redução de carga."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flap T/O", Note: "Manter V2+15 até 1.000 ft AGL"},
				{IAS: "175 kt", Flap: "Flaps 5 (se T/O 15)", Note: "Transição inicial após aceleração"},
				{IAS: "195 kt", Flap: "Flaps 1", Note: "Recolher ao cruzar marca de Flap 5"},
				{IAS: "220 kt", Flap: "Flaps UP (0)", Note: "Asa limpa; acelerar para 250 kt abaixo de FL100"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 146, VrefBaseShortKt: 141,
			AutobrakeNormal: "AUTOBRAKE 2", AutobrakeWet: "AUTOBRAKE 3", AutobrakeShort: "AUTOBRAKE 4",
			ReverseNormal: "Reverse moderado até 80 kt",
			ReverseShort:  "Full Reverse no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "22 NM", IAS: "220 kt", Flap: "Flaps 1", Gear: "UP", Note: "Iniciar perfil de desaceleração"},
				{DistNM: "16 NM", IAS: "195 kt", Flap: "Flaps 5", Gear: "UP", Note: "Preparar captura do localizador"},
				{DistNM: "11 NM", IAS: "175 kt", Flap: "Flaps 15", Gear: "GEAR DOWN", Note: "Trem embaixo na captura do Glide Slope"},
				{DistNM: "8 NM", IAS: "160 kt", Flap: "Flaps 20", Gear: "DOWN", Note: "Estabilizar velocidade intermediária"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 30", Gear: "DOWN", Note: "Configuração final de pouso; Speedbrake Armed"},
			},
		},
	},
	"B777-300ER": {
		ID: "B777-300ER", Name: "Boeing 777-300ER", Manufacturer: "Boeing", Category: "Widebody",
		CruiseSpeedKts: 490, CruiseMach: "M 0.84", MaxRangeNM: 7370, MinRunwayM: 2800,
		MaxPax: 396, LoadFactorMin: 0.76, LoadFactorMax: 0.92, ShortRunwayPaxFactor: 0.60,
		CargoMinKg: 12000, CargoMaxKg: 26000, ShortRunwayCargoFactor: 0.40,
		OEWKg: 167829, MZFWKg: 237682, MTOWKg: 351534, MLWKg: 251290, MaxFuelKg: 145538,
		TaxiFuelKg: 650, FuelBurnKgPerHr: 7500, CeilingFL: 430,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 350, Even: 340},
			Medium: FLPair{Odd: 350, Even: 360},
			Long:   FLPair{Odd: 330, Even: 320, StepToOdd: 370, StepToEven: 360},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "Flaps 5 (ou 15 se pesado)", VRBaseKt: 164, Notes: "Flaps 5 em voos médios; Flaps 15 próximo ao MTOW."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 20", VRBaseKt: 152, Notes: "B777-300ER exige ≥ 2.800 m regular. Limitar fortemente peso."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flap T/O", Note: "Atenção ao tailstrike: rotação suave (~2.5°/s)"},
				{IAS: "185 kt", Flap: "Flaps 5 (se T/O 15/20)", Note: "Recolher gradualmente em aceleração"},
				{IAS: "205 kt", Flap: "Flaps 1", Note: "Acelerar passando marca '5'"},
				{IAS: "230 kt", Flap: "Flaps UP (0)", Note: "Asa limpa; acelerar para 250 kt abaixo de FL100"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 151, VrefBaseShortKt: 145,
			AutobrakeNormal: "AUTOBRAKE 2 / 3", AutobrakeWet: "AUTOBRAKE 3 / 4", AutobrakeShort: "AUTOBRAKE 4 / MAX",
			ReverseNormal: "Reverse moderado até 80 kt",
			ReverseShort:  "Full Reverse imediato até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "24 NM", IAS: "225 kt", Flap: "Flaps 1", Gear: "UP", Note: "Inércia alta — antecipar redução de velocidade"},
				{DistNM: "17 NM", IAS: "200 kt", Flap: "Flaps 5", Gear: "UP", Note: "Interceptação do localizador"},
				{DistNM: "12 NM", IAS: "180 kt", Flap: "Flaps 15 / 20", Gear: "GEAR DOWN", Note: "Baixar trem de pouso para aumentar arrasto"},
				{DistNM: "8 NM", IAS: "162 kt", Flap: "Flaps 25", Gear: "DOWN", Note: "Estabilizar no Glide Slope"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 30", Gear: "DOWN", Note: "Configuração final; Speedbrake Armed; cuidado com flare"},
			},
		},
	},
	"A330-900neo": {
		ID: "A330-900neo", Name: "Airbus A330-900neo", Manufacturer: "Airbus", Category: "Widebody",
		CruiseSpeedKts: 475, CruiseMach: "M 0.82", MaxRangeNM: 7200, MinRunwayM: 2500,
		MaxPax: 298, LoadFactorMin: 0.77, LoadFactorMax: 0.93, ShortRunwayPaxFactor: 0.65,
		CargoMinKg: 8000, CargoMaxKg: 19000, ShortRunwayCargoFactor: 0.45,
		OEWKg: 132000, MZFWKg: 181000, MTOWKg: 251000, MLWKg: 191000, MaxFuelKg: 111270,
		TaxiFuelKg: 480, FuelBurnKgPerHr: 5300, CeilingFL: 410,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 350, Even: 360},
			Medium: FLPair{Odd: 370, Even: 380},
			Long:   FLPair{Odd: 350, Even: 360, StepToOdd: 390, StepToEven: 400},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "CONF 1+F (ou CONF 2)", VRBaseKt: 150, Notes: "CONF 1+F padrão em pistas longas; CONF 2 quando pesado."},
			ShortRunway: TakeoffFlapConfig{Position: "CONF 3", VRBaseKt: 141, Notes: "Pista curta/molhada: CONF 3 + TOGA total."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter CONF T/O", Note: "Reduzir manetes para CL na Thrust Reduction Alt"},
				{IAS: "180 kt (F-Speed)", Flap: "CONF 1 (se T/O 2/3)", Note: "Recolher flaps mantendo slats"},
				{IAS: "210–215 kt (S-Speed)", Flap: "CONF 0 (UP)", Note: "Asa limpa; acelerar para 250 kt abaixo de FL100"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 141, VrefBaseShortKt: 137,
			AutobrakeNormal: "AUTOBRAKE LOW", AutobrakeWet: "AUTOBRAKE MED", AutobrakeShort: "AUTOBRAKE MED",
			ReverseNormal: "Reverse moderado até 70 kt",
			ReverseShort:  "Max Reverse no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "22 NM", IAS: "215 kt", Flap: "CONF 1", Gear: "UP", Note: "Reduzir para Green Dot e estender slats"},
				{DistNM: "16 NM", IAS: "185 kt", Flap: "CONF 2", Gear: "UP", Note: "Interceptação do eixo de aproximação"},
				{DistNM: "11 NM", IAS: "168 kt", Flap: "CONF 2", Gear: "GEAR DOWN", Note: "Trem embaixo na captura do Glide Slope"},
				{DistNM: "7 NM", IAS: "152 kt", Flap: "CONF 3", Gear: "DOWN", Note: "Spoilers Armed e checagem de pouso"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "CONF FULL", Gear: "DOWN", Note: "Aproximação estabilizada até o toque"},
			},
		},
	},
	"A350-1000": {
		ID: "A350-1000", Name: "Airbus A350-1000", Manufacturer: "Airbus", Category: "Widebody",
		CruiseSpeedKts: 495, CruiseMach: "M 0.85", MaxRangeNM: 8700, MinRunwayM: 2700,
		MaxPax: 366, LoadFactorMin: 0.78, LoadFactorMax: 0.94, ShortRunwayPaxFactor: 0.62,
		CargoMinKg: 11000, CargoMaxKg: 24000, ShortRunwayCargoFactor: 0.42,
		OEWKg: 155000, MZFWKg: 223000, MTOWKg: 319000, MLWKg: 236000, MaxFuelKg: 127000,
		TaxiFuelKg: 560, FuelBurnKgPerHr: 6400, CeilingFL: 430,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 370, Even: 360},
			Medium: FLPair{Odd: 390, Even: 380},
			Long:   FLPair{Odd: 350, Even: 360, StepToOdd: 410, StepToEven: 400},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "CONF 1+F (ou CONF 2)", VRBaseKt: 158, Notes: "CONF 2 recomendado para decolagens long-haul pesadas."},
			ShortRunway: TakeoffFlapConfig{Position: "CONF 3", VRBaseKt: 148, Notes: "A350-1000 exige ≥ 2.700 m regular. Reduzir peso em pistas menores."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter CONF T/O", Note: "Acelerar suavemente após 1.000 ft AGL; CL detent"},
				{IAS: "185 kt (F-Speed)", Flap: "CONF 1 (se T/O 2/3)", Note: "Recolher flaps para CONF 1"},
				{IAS: "215–220 kt (S-Speed)", Flap: "CONF 0 (UP)", Note: "Asa limpa; acelerar para 250 kt abaixo de FL100"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 146, VrefBaseShortKt: 141,
			AutobrakeNormal: "AUTOBRAKE LOW / BTV", AutobrakeWet: "AUTOBRAKE MED / BTV", AutobrakeShort: "AUTOBRAKE MED",
			ReverseNormal: "Reverse moderado até 70 kt",
			ReverseShort:  "Max Reverse no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "24 NM", IAS: "220 kt", Flap: "CONF 1", Gear: "UP", Note: "Iniciar desaceleração antecipada (asa limpa eficiente)"},
				{DistNM: "17 NM", IAS: "190 kt", Flap: "CONF 2", Gear: "UP", Note: "Interceptar localizador"},
				{DistNM: "11 NM", IAS: "172 kt", Flap: "CONF 2", Gear: "GEAR DOWN", Note: "Baixar trem de pouso no Glide Slope"},
				{DistNM: "7 NM", IAS: "156 kt", Flap: "CONF 3", Gear: "DOWN", Note: "Confirmar Spoilers Armed e Autobrake"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "CONF FULL", Gear: "DOWN", Note: "Aproximação estabilizada; flare suave a 30 ft"},
			},
		},
	},
}
