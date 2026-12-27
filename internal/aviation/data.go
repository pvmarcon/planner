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
	Region      string   `json:"region"` // "Brasil" | "América do Sul" | "América do Norte" | "Europa" | "Oriente Médio & África"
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
	"TAP Air Portugal",
	"American Airlines",
	"United Airlines",
	"Delta Air Lines",
	"Iberia",
	"Air France",
	"KLM",
	"Lufthansa",
	"British Airways",
	"SWISS",
	"ITA Airways",
	"Qatar Airways",
	"Emirates",
	"Turkish Airlines",
	"Aerolíneas Argentinas",
	"Copa Airlines",
	"Avianca",
	"SKY Airline",
	"JetSMART",
}

// Airports: 31 major Brazilian airports + 35 international airports with direct flights to/from Brazil
var Airports = map[string]Airport{
	// ===================== BRASIL — SUDESTE =====================
	"SBGR": {
		ICAO: "SBGR", IATA: "GRU", Name: "São Paulo / Guarulhos", City: "Guarulhos", Country: "Brasil", Region: "Brasil",
		Lat: -23.4356, Lon: -46.4731, ElevationFt: 2461, ShortRunway: false,
		Notes: "Principal hub internacional do Brasil. Pistas longas para qualquer aeronave.",
		Runways: []Runway{
			{ID: "09L", Heading: 93, LengthM: 3700, Preferred: true},
			{ID: "27R", Heading: 273, LengthM: 3700, Preferred: false},
			{ID: "09R", Heading: 93, LengthM: 3000, Preferred: false},
			{ID: "27L", Heading: 273, LengthM: 3000, Preferred: false},
		},
	},
	"SBSP": {
		ICAO: "SBSP", IATA: "CGH", Name: "São Paulo / Congonhas", City: "São Paulo", Country: "Brasil", Region: "Brasil",
		Lat: -23.6261, Lon: -46.6564, ElevationFt: 2631, ShortRunway: true,
		Notes: "Pista curta (1.940 m). Usar apenas principal 17R/35L (evitar auxiliar 17L/35R).",
		Runways: []Runway{
			{ID: "17R", Heading: 169, LengthM: 1940, Preferred: true},
			{ID: "35L", Heading: 349, LengthM: 1940, Preferred: false},
		},
	},
	"SBKP": {
		ICAO: "SBKP", IATA: "VCP", Name: "Campinas / Viracopos", City: "Campinas", Country: "Brasil", Region: "Brasil",
		Lat: -23.0074, Lon: -47.1345, ElevationFt: 2170, ShortRunway: false,
		Notes: "Hub da Azul e grande aeroporto cargueiro. Pista única longa (3.240 m).",
		Runways: []Runway{
			{ID: "15", Heading: 147, LengthM: 3240, Preferred: true},
			{ID: "33", Heading: 327, LengthM: 3240, Preferred: false},
		},
	},
	"SBRJ": {
		ICAO: "SBRJ", IATA: "SDU", Name: "Rio de Janeiro / Santos Dumont", City: "Rio de Janeiro", Country: "Brasil", Region: "Brasil",
		Lat: -22.9105, Lon: -43.1631, ElevationFt: 11, ShortRunway: true,
		Notes: "Pista muito curta (1.323 m) na Baía de Guanabara. Usar apenas 02R/20L com peso reduzido.",
		Runways: []Runway{
			{ID: "02R", Heading: 23, LengthM: 1323, Preferred: true},
			{ID: "20L", Heading: 203, LengthM: 1323, Preferred: false},
		},
	},
	"SBGL": {
		ICAO: "SBGL", IATA: "GIG", Name: "Rio de Janeiro / Galeão", City: "Rio de Janeiro", Country: "Brasil", Region: "Brasil",
		Lat: -22.8099, Lon: -43.2506, ElevationFt: 28, ShortRunway: false,
		Notes: "Pista 10/28 com 4.000 m, maior pista comercial do Brasil.",
		Runways: []Runway{
			{ID: "10", Heading: 100, LengthM: 4000, Preferred: true},
			{ID: "28", Heading: 280, LengthM: 4000, Preferred: false},
			{ID: "15", Heading: 149, LengthM: 3180, Preferred: false},
			{ID: "33", Heading: 329, LengthM: 3180, Preferred: false},
		},
	},
	"SBCF": {
		ICAO: "SBCF", IATA: "CNF", Name: "Belo Horizonte / Confins", City: "Belo Horizonte", Country: "Brasil", Region: "Brasil",
		Lat: -19.6244, Lon: -43.9719, ElevationFt: 2715, ShortRunway: false,
		Notes: "Hub regional e internacional de Minas Gerais (pista 16/34 com 3.600 m).",
		Runways: []Runway{
			{ID: "16", Heading: 162, LengthM: 3600, Preferred: true},
			{ID: "34", Heading: 342, LengthM: 3600, Preferred: false},
		},
	},
	"SBVT": {
		ICAO: "SBVT", IATA: "VIX", Name: "Vitória / Eurico de Aguiar Salles", City: "Vitória", Country: "Brasil", Region: "Brasil",
		Lat: -20.2581, Lon: -40.2864, ElevationFt: 11, ShortRunway: false,
		Notes: "Pista principal 02/20 (2.058 m) adequada para narrowbodies.",
		Runways: []Runway{
			{ID: "02", Heading: 21, LengthM: 2058, Preferred: true},
			{ID: "20", Heading: 201, LengthM: 2058, Preferred: false},
		},
	},
	"SBRP": {
		ICAO: "SBRP", IATA: "RAO", Name: "Ribeirão Preto / Leite Lopes", City: "Ribeirão Preto", Country: "Brasil", Region: "Brasil",
		Lat: -21.1364, Lon: -47.7767, ElevationFt: 1805, ShortRunway: false,
		Notes: "Aeroporto regional do interior paulista (pista 18/36 com 2.100 m).",
		Runways: []Runway{
			{ID: "18", Heading: 180, LengthM: 2100, Preferred: true},
			{ID: "36", Heading: 360, LengthM: 2100, Preferred: false},
		},
	},

	// ===================== BRASIL — SUL =====================
	"SBPA": {
		ICAO: "SBPA", IATA: "POA", Name: "Porto Alegre / Salgado Filho", City: "Porto Alegre", Country: "Brasil", Region: "Brasil",
		Lat: -29.9944, Lon: -51.1714, ElevationFt: 11, ShortRunway: false,
		Notes: "Pista 11/29 ampliada para 3.200 m, recebe widebodies internacionais.",
		Runways: []Runway{
			{ID: "11", Heading: 110, LengthM: 3200, Preferred: true},
			{ID: "29", Heading: 290, LengthM: 3200, Preferred: false},
		},
	},
	"SBCT": {
		ICAO: "SBCT", IATA: "CWB", Name: "Curitiba / Afonso Pena", City: "Curitiba", Country: "Brasil", Region: "Brasil",
		Lat: -25.5285, Lon: -49.1758, ElevationFt: 2988, ShortRunway: false,
		Notes: "Elevação de quase 3.000 ft; frequente nevoeiro matinal (atenção ao METAR).",
		Runways: []Runway{
			{ID: "15", Heading: 152, LengthM: 2218, Preferred: true},
			{ID: "33", Heading: 332, LengthM: 2218, Preferred: false},
		},
	},
	"SBFL": {
		ICAO: "SBFL", IATA: "FLN", Name: "Florianópolis / Hercílio Luz", City: "Florianópolis", Country: "Brasil", Region: "Brasil",
		Lat: -27.6703, Lon: -48.5525, ElevationFt: 16, ShortRunway: false,
		Notes: "Usar pista principal 14/32 (2.400 m); evitar pista curta 03/21.",
		Runways: []Runway{
			{ID: "14", Heading: 140, LengthM: 2400, Preferred: true},
			{ID: "32", Heading: 320, LengthM: 2400, Preferred: false},
		},
	},
	"SBNF": {
		ICAO: "SBNF", IATA: "NVT", Name: "Navegantes / Min. Victor Konder", City: "Navegantes", Country: "Brasil", Region: "Brasil",
		Lat: -26.8799, Lon: -48.6514, ElevationFt: 18, ShortRunway: true,
		Notes: "Pista curta (1.701 m) atendendo Balneário Camboriú e Vale do Itajaí.",
		Runways: []Runway{
			{ID: "07", Heading: 70, LengthM: 1701, Preferred: true},
			{ID: "25", Heading: 250, LengthM: 1701, Preferred: false},
		},
	},
	"SBFI": {
		ICAO: "SBFI", IATA: "IGU", Name: "Foz do Iguaçu / Cataratas", City: "Foz do Iguaçu", Country: "Brasil", Region: "Brasil",
		Lat: -25.6003, Lon: -54.4850, ElevationFt: 787, ShortRunway: false,
		Notes: "Pista 14/32 ampliada para 2.795 m.",
		Runways: []Runway{
			{ID: "14", Heading: 141, LengthM: 2795, Preferred: true},
			{ID: "32", Heading: 321, LengthM: 2795, Preferred: false},
		},
	},
	"SBLO": {
		ICAO: "SBLO", IATA: "LDB", Name: "Londrina / Gov. José Richa", City: "Londrina", Country: "Brasil", Region: "Brasil",
		Lat: -23.3336, Lon: -51.1301, ElevationFt: 1867, ShortRunway: false,
		Notes: "Pista 13/31 com 2.100 m.",
		Runways: []Runway{
			{ID: "13", Heading: 130, LengthM: 2100, Preferred: true},
			{ID: "31", Heading: 310, LengthM: 2100, Preferred: false},
		},
	},

	// ===================== BRASIL — CENTRO-OESTE =====================
	"SBBR": {
		ICAO: "SBBR", IATA: "BSB", Name: "Brasília / Pres. Juscelino Kubitschek", City: "Brasília", Country: "Brasil", Region: "Brasil",
		Lat: -15.8711, Lon: -47.9186, ElevationFt: 3497, ShortRunway: false,
		Notes: "Elevação alta (3.497 ft); pistas paralelas longas ideais para hub central.",
		Runways: []Runway{
			{ID: "11L", Heading: 108, LengthM: 3200, Preferred: true},
			{ID: "29R", Heading: 288, LengthM: 3200, Preferred: false},
			{ID: "11R", Heading: 108, LengthM: 3300, Preferred: false},
			{ID: "29L", Heading: 288, LengthM: 3300, Preferred: false},
		},
	},
	"SBGO": {
		ICAO: "SBGO", IATA: "GYN", Name: "Goiânia / Santa Genoveva", City: "Goiânia", Country: "Brasil", Region: "Brasil",
		Lat: -16.6320, Lon: -49.2207, ElevationFt: 2450, ShortRunway: false,
		Notes: "Pista 14/32 com 2.501 m.",
		Runways: []Runway{
			{ID: "14", Heading: 140, LengthM: 2501, Preferred: true},
			{ID: "32", Heading: 320, LengthM: 2501, Preferred: false},
		},
	},
	"SBCY": {
		ICAO: "SBCY", IATA: "CGB", Name: "Cuiabá / Marechal Rondon", City: "Cuiabá", Country: "Brasil", Region: "Brasil",
		Lat: -15.6529, Lon: -56.1167, ElevationFt: 617, ShortRunway: false,
		Notes: "Temperaturas frequentemente acima de 35°C; observar Altitude Densidade.",
		Runways: []Runway{
			{ID: "17", Heading: 170, LengthM: 2300, Preferred: true},
			{ID: "35", Heading: 350, LengthM: 2300, Preferred: false},
		},
	},
	"SBCG": {
		ICAO: "SBCG", IATA: "CGR", Name: "Campo Grande", City: "Campo Grande", Country: "Brasil", Region: "Brasil",
		Lat: -20.4687, Lon: -54.6725, ElevationFt: 1833, ShortRunway: false,
		Notes: "Pista 06/24 com 2.600 m.",
		Runways: []Runway{
			{ID: "06", Heading: 58, LengthM: 2600, Preferred: true},
			{ID: "24", Heading: 238, LengthM: 2600, Preferred: false},
		},
	},

	// ===================== BRASIL — NORDESTE =====================
	"SBSV": {
		ICAO: "SBSV", IATA: "SSA", Name: "Salvador / Dep. Luís Eduardo Magalhães", City: "Salvador", Country: "Brasil", Region: "Brasil",
		Lat: -12.9086, Lon: -38.3225, ElevationFt: 64, ShortRunway: false,
		Notes: "Usar pista principal 10/28 (3.003 m); evitar auxiliar 17/35 (1.518 m).",
		Runways: []Runway{
			{ID: "10", Heading: 102, LengthM: 3003, Preferred: true},
			{ID: "28", Heading: 282, LengthM: 3003, Preferred: false},
		},
	},
	"SBRF": {
		ICAO: "SBRF", IATA: "REC", Name: "Recife / Guararapes-Gilberto Freyre", City: "Recife", Country: "Brasil", Region: "Brasil",
		Lat: -8.1265, Lon: -34.9236, ElevationFt: 33, ShortRunway: false,
		Notes: "Principal hub do Nordeste com voos diretos para Europa e EUA (pista 3.007 m).",
		Runways: []Runway{
			{ID: "18", Heading: 182, LengthM: 3007, Preferred: true},
			{ID: "36", Heading: 2, LengthM: 3007, Preferred: false},
		},
	},
	"SBFZ": {
		ICAO: "SBFZ", IATA: "FOR", Name: "Fortaleza / Pinto Martins", City: "Fortaleza", Country: "Brasil", Region: "Brasil",
		Lat: -3.7763, Lon: -38.5326, ElevationFt: 82, ShortRunway: false,
		Notes: "Hub estratégico para Europa e EUA com pista de 2.755 m.",
		Runways: []Runway{
			{ID: "13", Heading: 130, LengthM: 2755, Preferred: true},
			{ID: "31", Heading: 310, LengthM: 2755, Preferred: false},
		},
	},
	"SBPS": {
		ICAO: "SBPS", IATA: "BPS", Name: "Porto Seguro", City: "Porto Seguro", Country: "Brasil", Region: "Brasil",
		Lat: -16.4386, Lon: -39.0809, ElevationFt: 168, ShortRunway: false,
		Notes: "Pista de 2.000 m adequada para narrowbodies; restrita para widebodies pesados.",
		Runways: []Runway{
			{ID: "10", Heading: 100, LengthM: 2000, Preferred: true},
			{ID: "28", Heading: 280, LengthM: 2000, Preferred: false},
		},
	},
	"SBMO": {
		ICAO: "SBMO", IATA: "MCZ", Name: "Maceió / Zumbi dos Palmares", City: "Maceió", Country: "Brasil", Region: "Brasil",
		Lat: -9.5108, Lon: -35.7917, ElevationFt: 387, ShortRunway: false,
		Notes: "Pista 12/30 com 2.602 m.",
		Runways: []Runway{
			{ID: "12", Heading: 118, LengthM: 2602, Preferred: true},
			{ID: "30", Heading: 298, LengthM: 2602, Preferred: false},
		},
	},
	"SBSG": {
		ICAO: "SBSG", IATA: "NAT", Name: "Natal / São Gonçalo do Amarante", City: "Natal", Country: "Brasil", Region: "Brasil",
		Lat: -5.7681, Lon: -35.3761, ElevationFt: 272, ShortRunway: false,
		Notes: "Pista longa de 3.000 m com voos diretos para Europa.",
		Runways: []Runway{
			{ID: "12", Heading: 120, LengthM: 3000, Preferred: true},
			{ID: "30", Heading: 300, LengthM: 3000, Preferred: false},
		},
	},
	"SBJP": {
		ICAO: "SBJP", IATA: "JPA", Name: "João Pessoa / Pres. Castro Pinto", City: "João Pessoa", Country: "Brasil", Region: "Brasil",
		Lat: -7.1458, Lon: -34.9486, ElevationFt: 215, ShortRunway: false,
		Notes: "Pista 16/34 com 2.515 m.",
		Runways: []Runway{
			{ID: "16", Heading: 160, LengthM: 2515, Preferred: true},
			{ID: "34", Heading: 340, LengthM: 2515, Preferred: false},
		},
	},
	"SBTE": {
		ICAO: "SBTE", IATA: "THE", Name: "Teresina / Sen. Petrônio Portella", City: "Teresina", Country: "Brasil", Region: "Brasil",
		Lat: -5.0599, Lon: -42.8235, ElevationFt: 219, ShortRunway: false,
		Notes: "Pista 02/20 com 2.200 m; calor intenso durante o dia.",
		Runways: []Runway{
			{ID: "02", Heading: 20, LengthM: 2200, Preferred: true},
			{ID: "20", Heading: 200, LengthM: 2200, Preferred: false},
		},
	},
	"SBSL": {
		ICAO: "SBSL", IATA: "SLZ", Name: "São Luís / Marechal Cunha Machado", City: "São Luís", Country: "Brasil", Region: "Brasil",
		Lat: -2.5854, Lon: -44.2341, ElevationFt: 178, ShortRunway: false,
		Notes: "Usar pista principal 06/24 (2.385 m).",
		Runways: []Runway{
			{ID: "06", Heading: 60, LengthM: 2385, Preferred: true},
			{ID: "24", Heading: 240, LengthM: 2385, Preferred: false},
		},
	},
	"SBAR": {
		ICAO: "SBAR", IATA: "AJU", Name: "Aracaju / Santa Maria", City: "Aracaju", Country: "Brasil", Region: "Brasil",
		Lat: -10.9840, Lon: -37.0703, ElevationFt: 23, ShortRunway: false,
		Notes: "Pista 12/30 com 2.200 m.",
		Runways: []Runway{
			{ID: "12", Heading: 118, LengthM: 2200, Preferred: true},
			{ID: "30", Heading: 298, LengthM: 2200, Preferred: false},
		},
	},

	// ===================== BRASIL — NORTE =====================
	"SBEG": {
		ICAO: "SBEG", IATA: "MAO", Name: "Manaus / Eduardo Gomes", City: "Manaus", Country: "Brasil", Region: "Brasil",
		Lat: -3.0386, Lon: -60.0497, ElevationFt: 264, ShortRunway: false,
		Notes: "Principal hub da Amazônia (pista 11/29 com 2.700 m; voos diretos para EUA/Panamá).",
		Runways: []Runway{
			{ID: "11", Heading: 108, LengthM: 2700, Preferred: true},
			{ID: "29", Heading: 288, LengthM: 2700, Preferred: false},
		},
	},
	"SBBE": {
		ICAO: "SBBE", IATA: "BEL", Name: "Belém / Val-de-Cans", City: "Belém", Country: "Brasil", Region: "Brasil",
		Lat: -1.3792, Lon: -48.4763, ElevationFt: 54, ShortRunway: false,
		Notes: "Pista principal 06/24 (2.800 m) com voos internacionais diretos.",
		Runways: []Runway{
			{ID: "06", Heading: 61, LengthM: 2800, Preferred: true},
			{ID: "24", Heading: 241, LengthM: 2800, Preferred: false},
		},
	},
	"SBFN": {
		ICAO: "SBFN", IATA: "FEN", Name: "Fernando de Noronha", City: "Fernando de Noronha", Country: "Brasil", Region: "Brasil",
		Lat: -3.8549, Lon: -32.4233, ElevationFt: 193, ShortRunway: true,
		Notes: "Pista curta insular (1.845 m) com ventos alísios constantes; operação restrita a narrowbodies.",
		Runways: []Runway{
			{ID: "12", Heading: 120, LengthM: 1845, Preferred: true},
			{ID: "30", Heading: 300, LengthM: 1845, Preferred: false},
		},
	},

	// ===================== AMÉRICA DO SUL (VOOS DIRETO BRASIL) =====================
	"SAEZ": {
		ICAO: "SAEZ", IATA: "EZE", Name: "Buenos Aires / Ezeiza", City: "Buenos Aires", Country: "Argentina", Region: "América do Sul",
		Lat: -34.8222, Lon: -58.5358, ElevationFt: 67, ShortRunway: false,
		Notes: "Principal hub internacional argentino com alta frequência para o Brasil.",
		Runways: []Runway{
			{ID: "11", Heading: 112, LengthM: 3300, Preferred: true},
			{ID: "29", Heading: 292, LengthM: 3300, Preferred: false},
			{ID: "17", Heading: 171, LengthM: 3105, Preferred: false},
			{ID: "35", Heading: 351, LengthM: 3105, Preferred: false},
		},
	},
	"SABE": {
		ICAO: "SABE", IATA: "AEP", Name: "Buenos Aires / Aeroparque", City: "Buenos Aires", Country: "Argentina", Region: "América do Sul",
		Lat: -34.5592, Lon: -58.4156, ElevationFt: 18, ShortRunway: false,
		Notes: "Aeroporto urbano à beira do Rio da Prata (pista 13/31 com 2.690 m).",
		Runways: []Runway{
			{ID: "13", Heading: 133, LengthM: 2690, Preferred: true},
			{ID: "31", Heading: 313, LengthM: 2690, Preferred: false},
		},
	},
	"SACO": {
		ICAO: "SACO", IATA: "COR", Name: "Córdoba / Ing. Ambrosio Taravella", City: "Córdoba", Country: "Argentina", Region: "América do Sul",
		Lat: -31.3236, Lon: -64.2080, ElevationFt: 1604, ShortRunway: false,
		Notes: "Voos diretos para SP, RJ e Nordeste (pista 18/36 com 3.200 m).",
		Runways: []Runway{
			{ID: "18", Heading: 182, LengthM: 3200, Preferred: true},
			{ID: "36", Heading: 2, LengthM: 3200, Preferred: false},
		},
	},
	"SAME": {
		ICAO: "SAME", IATA: "MDZ", Name: "Mendoza / El Plumerillo", City: "Mendoza", Country: "Argentina", Region: "América do Sul",
		Lat: -32.8317, Lon: -68.7929, ElevationFt: 2310, ShortRunway: false,
		Notes: "Atenção à proximidade da Cordilheira dos Andes a oeste.",
		Runways: []Runway{
			{ID: "18", Heading: 180, LengthM: 2835, Preferred: true},
			{ID: "36", Heading: 360, LengthM: 2835, Preferred: false},
		},
	},
	"SCEL": {
		ICAO: "SCEL", IATA: "SCL", Name: "Santiago / Arturo Merino Benítez", City: "Santiago", Country: "Chile", Region: "América do Sul",
		Lat: -33.3930, Lon: -70.7858, ElevationFt: 1555, ShortRunway: false,
		Notes: "Atenção à Cordilheira dos Andes a leste (MSA elevada na descida).",
		Runways: []Runway{
			{ID: "17L", Heading: 174, LengthM: 3750, Preferred: true},
			{ID: "35R", Heading: 354, LengthM: 3750, Preferred: false},
			{ID: "17R", Heading: 174, LengthM: 3800, Preferred: false},
			{ID: "35L", Heading: 354, LengthM: 3800, Preferred: false},
		},
	},
	"SUMU": {
		ICAO: "SUMU", IATA: "MVD", Name: "Montevidéu / Carrasco", City: "Montevidéu", Country: "Uruguai", Region: "América do Sul",
		Lat: -34.8384, Lon: -56.0308, ElevationFt: 105, ShortRunway: false,
		Notes: "Pista principal 06/24 (3.200 m).",
		Runways: []Runway{
			{ID: "24", Heading: 243, LengthM: 3200, Preferred: true},
			{ID: "06", Heading: 63, LengthM: 3200, Preferred: false},
		},
	},
	"SGAS": {
		ICAO: "SGAS", IATA: "ASU", Name: "Assunção / Silvio Pettirossi", City: "Assunção", Country: "Paraguai", Region: "América do Sul",
		Lat: -25.2400, Lon: -57.5191, ElevationFt: 292, ShortRunway: false,
		Notes: "Pista longa de 3.353 m com ligações diretas para Guarulhos e Campinas.",
		Runways: []Runway{
			{ID: "02", Heading: 20, LengthM: 3353, Preferred: true},
			{ID: "20", Heading: 200, LengthM: 3353, Preferred: false},
		},
	},
	"SPJC": {
		ICAO: "SPJC", IATA: "LIM", Name: "Lima / Jorge Chávez", City: "Lima", Country: "Peru", Region: "América do Sul",
		Lat: -12.0219, Lon: -77.1143, ElevationFt: 113, ShortRunway: false,
		Notes: "Hub LATAM na costa do Pacífico; pistas paralelas longas (3.507 m).",
		Runways: []Runway{
			{ID: "16L", Heading: 158, LengthM: 3507, Preferred: true},
			{ID: "34R", Heading: 338, LengthM: 3507, Preferred: false},
		},
	},
	"SKBO": {
		ICAO: "SKBO", IATA: "BOG", Name: "Bogotá / El Dorado", City: "Bogotá", Country: "Colômbia", Region: "América do Sul",
		Lat: 4.7016, Lon: -74.1469, ElevationFt: 8361, ShortRunway: false,
		Notes: "Elevação muito alta (8.361 ft)! Atenção à Altitude Densidade e velocidades TAS elevadas.",
		Runways: []Runway{
			{ID: "14L", Heading: 137, LengthM: 3800, Preferred: true},
			{ID: "32R", Heading: 317, LengthM: 3800, Preferred: false},
			{ID: "14R", Heading: 137, LengthM: 3800, Preferred: false},
			{ID: "32L", Heading: 317, LengthM: 3800, Preferred: false},
		},
	},
	"SLVR": {
		ICAO: "SLVR", IATA: "VVI", Name: "Santa Cruz / Viru Viru", City: "Santa Cruz", Country: "Bolívia", Region: "América do Sul",
		Lat: -17.6448, Lon: -63.1354, ElevationFt: 1224, ShortRunway: false,
		Notes: "Pista 16/34 com 3.500 m; voos diretos para Guarulhos.",
		Runways: []Runway{
			{ID: "16", Heading: 161, LengthM: 3500, Preferred: true},
			{ID: "34", Heading: 341, LengthM: 3500, Preferred: false},
		},
	},
	"MPTO": {
		ICAO: "MPTO", IATA: "PTY", Name: "Panamá / Tocumen", City: "Cidade do Panamá", Country: "Panamá", Region: "América do Sul",
		Lat: 9.0714, Lon: -79.3835, ElevationFt: 135, ShortRunway: false,
		Notes: "Hub da Copa Airlines conectando diversas capitais brasileiras.",
		Runways: []Runway{
			{ID: "03R", Heading: 33, LengthM: 3050, Preferred: true},
			{ID: "21L", Heading: 213, LengthM: 3050, Preferred: false},
		},
	},

	// ===================== AMÉRICA DO NORTE (VOOS DIRETO BRASIL) =====================
	"KMIA": {
		ICAO: "KMIA", IATA: "MIA", Name: "Miami International", City: "Miami", Country: "EUA", Region: "América do Norte",
		Lat: 25.7959, Lon: -80.2870, ElevationFt: 9, ShortRunway: false,
		Notes: "Principal porta de entrada dos EUA para voos do Brasil (pista 09/27 — 3.962 m).",
		Runways: []Runway{
			{ID: "09", Heading: 92, LengthM: 3962, Preferred: true},
			{ID: "27", Heading: 272, LengthM: 3962, Preferred: false},
			{ID: "08R", Heading: 92, LengthM: 3202, Preferred: false},
			{ID: "26L", Heading: 272, LengthM: 3202, Preferred: false},
		},
	},
	"KMCO": {
		ICAO: "KMCO", IATA: "MCO", Name: "Orlando International", City: "Orlando", Country: "EUA", Region: "América do Norte",
		Lat: 28.4294, Lon: -81.3089, ElevationFt: 96, ShortRunway: false,
		Notes: "Destino direto de GRU, VCP, BSB e REC. Pistas paralelas longas (3.659 m).",
		Runways: []Runway{
			{ID: "18R", Heading: 184, LengthM: 3659, Preferred: true},
			{ID: "36L", Heading: 4, LengthM: 3659, Preferred: false},
			{ID: "18L", Heading: 184, LengthM: 3659, Preferred: false},
			{ID: "36R", Heading: 4, LengthM: 3659, Preferred: false},
		},
	},
	"KFLL": {
		ICAO: "KFLL", IATA: "FLL", Name: "Fort Lauderdale-Hollywood", City: "Fort Lauderdale", Country: "EUA", Region: "América do Norte",
		Lat: 26.0726, Lon: -80.1527, ElevationFt: 9, ShortRunway: false,
		Notes: "Base da Azul na Flórida (pista 10L/28R — 2.743 m).",
		Runways: []Runway{
			{ID: "10L", Heading: 98, LengthM: 2743, Preferred: true},
			{ID: "28R", Heading: 278, LengthM: 2743, Preferred: false},
		},
	},
	"KJFK": {
		ICAO: "KJFK", IATA: "JFK", Name: "New York / John F. Kennedy", City: "Nova York", Country: "EUA", Region: "América do Norte",
		Lat: 40.6413, Lon: -73.7781, ElevationFt: 13, ShortRunway: false,
		Notes: "Pista 13R/31L (4.423 m) suporta decolagens de ultra-longo alcance.",
		Runways: []Runway{
			{ID: "13R", Heading: 134, LengthM: 4423, Preferred: true},
			{ID: "31L", Heading: 314, LengthM: 4423, Preferred: false},
			{ID: "04L", Heading: 44, LengthM: 3682, Preferred: false},
			{ID: "22R", Heading: 224, LengthM: 3682, Preferred: false},
		},
	},
	"KATL": {
		ICAO: "KATL", IATA: "ATL", Name: "Atlanta / Hartsfield-Jackson", City: "Atlanta", Country: "EUA", Region: "América do Norte",
		Lat: 33.6407, Lon: -84.4277, ElevationFt: 1026, ShortRunway: false,
		Notes: "Hub Delta com voos diretos diários para GRU e GIG.",
		Runways: []Runway{
			{ID: "09L", Heading: 95, LengthM: 3776, Preferred: true},
			{ID: "27R", Heading: 275, LengthM: 3776, Preferred: false},
			{ID: "08R", Heading: 95, LengthM: 3048, Preferred: false},
			{ID: "26L", Heading: 275, LengthM: 3048, Preferred: false},
		},
	},
	"KIAH": {
		ICAO: "KIAH", IATA: "IAH", Name: "Houston / George Bush Intercontinental", City: "Houston", Country: "EUA", Region: "América do Norte",
		Lat: 29.9902, Lon: -95.3368, ElevationFt: 97, ShortRunway: false,
		Notes: "Hub United com voos diretos para GRU e GIG.",
		Runways: []Runway{
			{ID: "15L", Heading: 152, LengthM: 3658, Preferred: true},
			{ID: "33R", Heading: 332, LengthM: 3658, Preferred: false},
			{ID: "09", Heading: 90, LengthM: 3048, Preferred: false},
			{ID: "27", Heading: 270, LengthM: 3048, Preferred: false},
		},
	},
	"KDFW": {
		ICAO: "KDFW", IATA: "DFW", Name: "Dallas / Fort Worth", City: "Dallas", Country: "EUA", Region: "América do Norte",
		Lat: 32.8998, Lon: -97.0403, ElevationFt: 607, ShortRunway: false,
		Notes: "Hub American Airlines com voos diretos para Guarulhos.",
		Runways: []Runway{
			{ID: "18R", Heading: 176, LengthM: 4085, Preferred: true},
			{ID: "36L", Heading: 356, LengthM: 4085, Preferred: false},
		},
	},
	"KORD": {
		ICAO: "KORD", IATA: "ORD", Name: "Chicago / O'Hare", City: "Chicago", Country: "EUA", Region: "América do Norte",
		Lat: 41.9742, Lon: -87.9073, ElevationFt: 680, ShortRunway: false,
		Notes: "Voos diretos United para Guarulhos (pista 10L/28R — 3.962 m).",
		Runways: []Runway{
			{ID: "10L", Heading: 93, LengthM: 3962, Preferred: true},
			{ID: "28R", Heading: 273, LengthM: 3962, Preferred: false},
		},
	},
	"CYYZ": {
		ICAO: "CYYZ", IATA: "YYZ", Name: "Toronto / Pearson", City: "Toronto", Country: "Canadá", Region: "América do Norte",
		Lat: 43.6777, Lon: -79.6248, ElevationFt: 569, ShortRunway: false,
		Notes: "Ligação direta Air Canada para Guarulhos.",
		Runways: []Runway{
			{ID: "05", Heading: 57, LengthM: 3389, Preferred: true},
			{ID: "23", Heading: 237, LengthM: 3389, Preferred: false},
		},
	},
	"MMMX": {
		ICAO: "MMMX", IATA: "MEX", Name: "Cidade do México / Benito Juárez", City: "Cidade do México", Country: "México", Region: "América do Norte",
		Lat: 19.4363, Lon: -99.0721, ElevationFt: 7316, ShortRunway: false,
		Notes: "Elevação muito alta (7.316 ft)! Atenção à Altitude Densidade na decolagem.",
		Runways: []Runway{
			{ID: "05R", Heading: 53, LengthM: 3952, Preferred: true},
			{ID: "23L", Heading: 233, LengthM: 3952, Preferred: false},
		},
	},

	// ===================== EUROPA (VOOS DIRETO BRASIL) =====================
	"LPPT": {
		ICAO: "LPPT", IATA: "LIS", Name: "Lisboa / Humberto Delgado", City: "Lisboa", Country: "Portugal", Region: "Europa",
		Lat: 38.7742, Lon: -9.1342, ElevationFt: 374, ShortRunway: false,
		Notes: "Principal porta de entrada da Europa para o Brasil (TAP/LATAM/Azul).",
		Runways: []Runway{
			{ID: "02", Heading: 26, LengthM: 3705, Preferred: true},
			{ID: "20", Heading: 206, LengthM: 3705, Preferred: false},
		},
	},
	"LPPR": {
		ICAO: "LPPR", IATA: "OPO", Name: "Porto / Francisco Sá Carneiro", City: "Porto", Country: "Portugal", Region: "Europa",
		Lat: 41.2481, Lon: -8.6814, ElevationFt: 228, ShortRunway: false,
		Notes: "Voos diretos para SP, RJ e Recife (pista 17/35 — 3.480 m).",
		Runways: []Runway{
			{ID: "17", Heading: 171, LengthM: 3480, Preferred: true},
			{ID: "35", Heading: 351, LengthM: 3480, Preferred: false},
		},
	},
	"LEMD": {
		ICAO: "LEMD", IATA: "MAD", Name: "Madrid-Barajas Adolfo Suárez", City: "Madri", Country: "Espanha", Region: "Europa",
		Lat: 40.4719, Lon: -3.5626, ElevationFt: 2000, ShortRunway: false,
		Notes: "Hub Iberia/LATAM com pistas acima de 4.100 m.",
		Runways: []Runway{
			{ID: "18R", Heading: 181, LengthM: 4179, Preferred: true},
			{ID: "36L", Heading: 1, LengthM: 4179, Preferred: false},
			{ID: "14R", Heading: 143, LengthM: 4100, Preferred: false},
			{ID: "32L", Heading: 323, LengthM: 4100, Preferred: false},
		},
	},
	"LEBL": {
		ICAO: "LEBL", IATA: "BCN", Name: "Barcelona / El Prat", City: "Barcelona", Country: "Espanha", Region: "Europa",
		Lat: 41.2974, Lon: 2.0833, ElevationFt: 12, ShortRunway: false,
		Notes: "Voos diretos LATAM para Guarulhos.",
		Runways: []Runway{
			{ID: "24R", Heading: 245, LengthM: 3352, Preferred: true},
			{ID: "06L", Heading: 65, LengthM: 3352, Preferred: false},
		},
	},
	"LFPG": {
		ICAO: "LFPG", IATA: "CDG", Name: "Paris / Charles de Gaulle", City: "Paris", Country: "França", Region: "Europa",
		Lat: 49.0097, Lon: 2.5479, ElevationFt: 392, ShortRunway: false,
		Notes: "Hub Air France com voos diretos para GRU, GIG, FOR e SSA.",
		Runways: []Runway{
			{ID: "08L", Heading: 85, LengthM: 4215, Preferred: true},
			{ID: "26R", Heading: 265, LengthM: 4215, Preferred: false},
			{ID: "09R", Heading: 85, LengthM: 4200, Preferred: false},
			{ID: "27L", Heading: 265, LengthM: 4200, Preferred: false},
		},
	},
	"EGLL": {
		ICAO: "EGLL", IATA: "LHR", Name: "Londres / Heathrow", City: "Londres", Country: "Reino Unido", Region: "Europa",
		Lat: 51.4700, Lon: -0.4543, ElevationFt: 83, ShortRunway: false,
		Notes: "Voos diretos British Airways e LATAM para GRU e GIG.",
		Runways: []Runway{
			{ID: "27R", Heading: 270, LengthM: 3902, Preferred: true},
			{ID: "09L", Heading: 90, LengthM: 3902, Preferred: false},
			{ID: "27L", Heading: 270, LengthM: 3660, Preferred: false},
			{ID: "09R", Heading: 90, LengthM: 3660, Preferred: false},
		},
	},
	"EDDF": {
		ICAO: "EDDF", IATA: "FRA", Name: "Frankfurt am Main", City: "Frankfurt", Country: "Alemanha", Region: "Europa",
		Lat: 50.0379, Lon: 8.5622, ElevationFt: 364, ShortRunway: false,
		Notes: "Hub Lufthansa com voos diretos diários para Guarulhos.",
		Runways: []Runway{
			{ID: "25C", Heading: 248, LengthM: 4000, Preferred: true},
			{ID: "07C", Heading: 68, LengthM: 4000, Preferred: false},
			{ID: "18", Heading: 178, LengthM: 4000, Preferred: false},
		},
	},
	"EHAM": {
		ICAO: "EHAM", IATA: "AMS", Name: "Amsterdã / Schiphol", City: "Amsterdã", Country: "Países Baixos", Region: "Europa",
		Lat: 52.3105, Lon: 4.7683, ElevationFt: -11, ShortRunway: false,
		Notes: "Abaixo do nível do mar (-11 ft)! Hub KLM com voos para GRU e GIG.",
		Runways: []Runway{
			{ID: "18R", Heading: 183, LengthM: 3800, Preferred: true},
			{ID: "36L", Heading: 3, LengthM: 3800, Preferred: false},
			{ID: "06", Heading: 58, LengthM: 3500, Preferred: false},
			{ID: "24", Heading: 238, LengthM: 3500, Preferred: false},
		},
	},
	"LIRF": {
		ICAO: "LIRF", IATA: "FCO", Name: "Roma / Fiumicino", City: "Roma", Country: "Itália", Region: "Europa",
		Lat: 41.8003, Lon: 12.2389, ElevationFt: 15, ShortRunway: false,
		Notes: "Hub ITA Airways com voos diretos para GRU e GIG.",
		Runways: []Runway{
			{ID: "16R", Heading: 161, LengthM: 3900, Preferred: true},
			{ID: "34L", Heading: 341, LengthM: 3900, Preferred: false},
		},
	},
	"LSZH": {
		ICAO: "LSZH", IATA: "ZRH", Name: "Zurique / Kloten", City: "Zurique", Country: "Suíça", Region: "Europa",
		Lat: 47.4582, Lon: 8.5555, ElevationFt: 1416, ShortRunway: false,
		Notes: "Voos diretos SWISS para Guarulhos.",
		Runways: []Runway{
			{ID: "16", Heading: 155, LengthM: 3700, Preferred: true},
			{ID: "34", Heading: 335, LengthM: 3700, Preferred: false},
			{ID: "14", Heading: 136, LengthM: 3300, Preferred: false},
			{ID: "32", Heading: 316, LengthM: 3300, Preferred: false},
		},
	},

	// ===================== ORIENTE MÉDIO & ÁFRICA (VOOS DIRETO BRASIL) =====================
	"OTHH": {
		ICAO: "OTHH", IATA: "DOH", Name: "Doha / Hamad International", City: "Doha", Country: "Catar", Region: "Oriente Médio & África",
		Lat: 25.2731, Lon: 51.6081, ElevationFt: 13, ShortRunway: false,
		Notes: "Hub Qatar Airways com voos ultra-longos para GRU (pista 4.850 m).",
		Runways: []Runway{
			{ID: "34R", Heading: 337, LengthM: 4850, Preferred: true},
			{ID: "16L", Heading: 157, LengthM: 4850, Preferred: false},
		},
	},
	"OMDB": {
		ICAO: "OMDB", IATA: "DXB", Name: "Dubai International", City: "Dubai", Country: "Emirados Árabes", Region: "Oriente Médio & África",
		Lat: 25.2532, Lon: 55.3657, ElevationFt: 62, ShortRunway: false,
		Notes: "Hub Emirates com voos diretos para GRU e GIG (pistas 4.447 m).",
		Runways: []Runway{
			{ID: "30R", Heading: 300, LengthM: 4447, Preferred: true},
			{ID: "12L", Heading: 120, LengthM: 4447, Preferred: false},
		},
	},
	"LTFM": {
		ICAO: "LTFM", IATA: "IST", Name: "Istambul Airport", City: "Istambul", Country: "Turquia", Region: "Oriente Médio & África",
		Lat: 41.2753, Lon: 28.7519, ElevationFt: 325, ShortRunway: false,
		Notes: "Hub Turkish Airlines com voos diretos diários para Guarulhos.",
		Runways: []Runway{
			{ID: "16R", Heading: 165, LengthM: 4100, Preferred: true},
			{ID: "34L", Heading: 345, LengthM: 4100, Preferred: false},
		},
	},
	"FAOR": {
		ICAO: "FAOR", IATA: "JNB", Name: "Joanesburgo / O. R. Tambo", City: "Joanesburgo", Country: "África do Sul", Region: "Oriente Médio & África",
		Lat: -26.1392, Lon: 28.2460, ElevationFt: 5558, ShortRunway: false,
		Notes: "Elevação alta (5.558 ft)! Voos diretos LATAM/SAA sobre o Atlântico Sul.",
		Runways: []Runway{
			{ID: "03L", Heading: 32, LengthM: 4418, Preferred: true},
			{ID: "21R", Heading: 212, LengthM: 4418, Preferred: false},
		},
	},
	"HAAB": {
		ICAO: "HAAB", IATA: "ADD", Name: "Adis Abeba / Bole", City: "Adis Abeba", Country: "Etiópia", Region: "Oriente Médio & África",
		Lat: 8.9779, Lon: 38.7993, ElevationFt: 7625, ShortRunway: false,
		Notes: "Elevação muito alta (7.625 ft)! Voos diretos Ethiopian para Guarulhos.",
		Runways: []Runway{
			{ID: "07R", Heading: 71, LengthM: 3800, Preferred: true},
			{ID: "25L", Heading: 251, LengthM: 3800, Preferred: false},
		},
	},
}

var AircraftProfiles = map[string]Aircraft{
	// ===================== AVIAÇÃO GERAL / EXECUTIVA (CESSNA) =====================
	"C172S": {
		ID: "C172S", Name: "Cessna 172S Skyhawk", Manufacturer: "Cessna", Category: "Geral / Executiva",
		CruiseSpeedKts: 122, CruiseMach: "122 KTAS", MaxRangeNM: 640, MinRunwayM: 550,
		MaxPax: 3, LoadFactorMin: 0.34, LoadFactorMax: 1.0, ShortRunwayPaxFactor: 0.67,
		CargoMinKg: 10, CargoMaxKg: 55, ShortRunwayCargoFactor: 0.5,
		OEWKg: 767, MZFWKg: 1050, MTOWKg: 1157, MLWKg: 1157, MaxFuelKg: 152,
		TaxiFuelKg: 5, FuelBurnKgPerHr: 32, CeilingFL: 140,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 75, Even: 65},
			Medium: FLPair{Odd: 95, Even: 85},
			Long:   FLPair{Odd: 115, Even: 105},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "Flaps 0° (UP)", VRBaseKt: 55, Notes: "Decolagem normal com asa limpa; rotação suave a 55 kt."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 10°", VRBaseKt: 51, Notes: "Pista curta: Flaps 10° e potência máxima mantendo freios até estabilizar RPM."},
			Retraction: []RetractionStep{
				{IAS: "65 kt (Obstáculo livre)", Flap: "Flaps 0° (UP)", Note: "Recolher Flaps 10° acima de 300 ft AGL e acelerar para 74 kt (Vy)"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 62, VrefBaseShortKt: 58,
			AutobrakeNormal: "Freio Manual Suave", AutobrakeWet: "Freio Manual Progressivo", AutobrakeShort: "Freio Manual Firme + Flap 0° no solo",
			ReverseNormal: "Sem reverso (motor a pistão)", ReverseShort: "Sem reverso — recolher flaps após toque p/ maior frenagem",
			Steps: []ApproachStep{
				{DistNM: "8 NM", IAS: "95 kt", Flap: "Flaps 0°", Gear: "FIXO", Note: "Entrar no circuito de tráfego a 1.000 ft AGL"},
				{DistNM: "4 NM (Perna do Vento)", IAS: "80 kt", Flap: "Flaps 10°", Gear: "FIXO", Note: "Reduzir potência para ~1.600 RPM"},
				{DistNM: "2 NM (Base)", IAS: "70 kt", Flap: "Flaps 20°", Gear: "FIXO", Note: "Estabilizar rampa de descida"},
				{DistNM: "1 NM (Final)", IAS: "VAPP", Flap: "Flaps 30°", Gear: "FIXO", Note: "Manter 60–65 kt até o arredondamento suave"},
			},
		},
	},
	"C208B": {
		ID: "C208B", Name: "Cessna 208B Grand Caravan", Manufacturer: "Cessna", Category: "Geral / Executiva",
		CruiseSpeedKts: 175, CruiseMach: "175 KTAS", MaxRangeNM: 1070, MinRunwayM: 750,
		MaxPax: 12, LoadFactorMin: 0.65, LoadFactorMax: 0.92, ShortRunwayPaxFactor: 0.75,
		CargoMinKg: 100, CargoMaxKg: 450, ShortRunwayCargoFactor: 0.6,
		OEWKg: 2145, MZFWKg: 3500, MTOWKg: 3969, MLWKg: 3856, MaxFuelKg: 1009,
		TaxiFuelKg: 20, FuelBurnKgPerHr: 145, CeilingFL: 180,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 90, Even: 80},
			Medium: FLPair{Odd: 110, Even: 100},
			Long:   FLPair{Odd: 130, Even: 120},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "Flaps 10° (ou 20°)", VRBaseKt: 72, Notes: "Turboélice utilitário; Flaps 10° padrão em pistas asfaltadas."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 20°", VRBaseKt: 66, Notes: "Pista curta: Flaps 20° e torque máximo na decolagem."},
			Retraction: []RetractionStep{
				{IAS: "85 kt", Flap: "Flaps 10° (se T/O 20°)", Note: "Recolher acima de 400 ft AGL"},
				{IAS: "95–100 kt", Flap: "Flaps 0° (UP)", Note: "Acelerar para 110–120 kt de subida de cruzeiro"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 78, VrefBaseShortKt: 73,
			AutobrakeNormal: "Freio Manual + Beta", AutobrakeWet: "Beta / Reverso de Hélice", AutobrakeShort: "Reverso de Hélice + Freio Firme",
			ReverseNormal: "Beta / Reverso suave de hélice", ReverseShort: "Full Reverse de hélice imediatamente no toque",
			Steps: []ApproachStep{
				{DistNM: "12 NM", IAS: "135 kt", Flap: "Flaps 0°", Gear: "FIXO", Note: "Iniciar desaceleração para entrada na terminal"},
				{DistNM: "7 NM", IAS: "110 kt", Flap: "Flaps 10°", Gear: "FIXO", Note: "Alinhar com o eixo da pista"},
				{DistNM: "4 NM", IAS: "95 kt", Flap: "Flaps 20°", Gear: "FIXO", Note: "Configuração intermediária na rampa"},
				{DistNM: "2 NM (Final)", IAS: "VAPP", Flap: "Flaps 30°", Gear: "FIXO", Note: "Estabilizado; atenção à potência mínima do turboélice"},
			},
		},
	},
	"C525C": {
		ID: "C525C", Name: "Cessna Citation CJ4", Manufacturer: "Cessna", Category: "Geral / Executiva",
		CruiseSpeedKts: 435, CruiseMach: "M 0.77", MaxRangeNM: 2165, MinRunwayM: 1050,
		MaxPax: 9, LoadFactorMin: 0.45, LoadFactorMax: 0.89, ShortRunwayPaxFactor: 0.78,
		CargoMinKg: 60, CargoMaxKg: 260, ShortRunwayCargoFactor: 0.65,
		OEWKg: 4660, MZFWKg: 5670, MTOWKg: 7761, MLWKg: 7103, MaxFuelKg: 2644,
		TaxiFuelKg: 50, FuelBurnKgPerHr: 580, CeilingFL: 450,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 350, Even: 340},
			Medium: FLPair{Odd: 410, Even: 400},
			Long:   FLPair{Odd: 430, Even: 420, StepToOdd: 450, StepToEven: 440},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "Flaps 15° (T/O & APR)", VRBaseKt: 112, Notes: "Jato executivo ágil; excelente razão de subida direto para FL410+."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 15° (TOGA)", VRBaseKt: 106, Notes: "Pista curta: empuxo TOGA total com peso reduzido."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flaps 15°", Note: "Subida inicial vigorosa até 1.000 ft AGL"},
				{IAS: "155 kt", Flap: "Flaps 0° (UP)", Note: "Acelerar para 240–250 kt abaixo de FL100"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 110, VrefBaseShortKt: 105,
			AutobrakeNormal: "Freio Manual + Ground Spoilers", AutobrakeWet: "Freio Firme + Spoilers", AutobrakeShort: "Freio Máximo + Spoilers",
			ReverseNormal: "Sem reversor (usar Ground Spoilers)", ReverseShort: "Ground Spoilers imediatos no toque + frenagem firme",
			Steps: []ApproachStep{
				{DistNM: "15 NM", IAS: "190 kt", Flap: "Flaps 0°", Gear: "UP", Note: "Desaceleração inicial (jato leve perde velocidade devagar)"},
				{DistNM: "10 NM", IAS: "160 kt", Flap: "Flaps 15°", Gear: "GEAR DOWN", Note: "Baixar trem de pouso para captura do Glide Slope"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 35° (LAND)", Gear: "DOWN", Note: "Aproximação estabilizada; checar Spoilers"},
			},
		},
	},

	// ===================== REGIONAL / TURBOÉLICE (ATR & EMBRAER) =====================
	"ATR72-600": {
		ID: "ATR72-600", Name: "ATR 72-600", Manufacturer: "ATR", Category: "Regional / Turboélice",
		CruiseSpeedKts: 275, CruiseMach: "275 KTAS", MaxRangeNM: 825, MinRunwayM: 1200,
		MaxPax: 70, LoadFactorMin: 0.72, LoadFactorMax: 0.94, ShortRunwayPaxFactor: 0.85,
		CargoMinKg: 350, CargoMaxKg: 1200, ShortRunwayCargoFactor: 0.7,
		OEWKg: 13500, MZFWKg: 21000, MTOWKg: 23000, MLWKg: 22350, MaxFuelKg: 5000,
		TaxiFuelKg: 70, FuelBurnKgPerHr: 620, CeilingFL: 250,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 170, Even: 160},
			Medium: FLPair{Odd: 210, Even: 200},
			Long:   FLPair{Odd: 230, Even: 220},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "Flaps 15°", VRBaseKt: 108, Notes: "Configuração padrão ATR 72-600 em pistas regionais e curtas."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 15° (TOGA)", VRBaseKt: 103, Notes: "Ótimo desempenho em pistas curtas (SBRJ/SBNF/SBFN) com potência máxima."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flaps 15°", Note: "Manter velocidade de subida inicial (~120 kt)"},
				{IAS: "145–150 kt", Flap: "Flaps 0° (UP)", Note: "Recolher flaps ao cruzar marca branca e acelerar para 170 kt"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 108, VrefBaseShortKt: 103,
			AutobrakeNormal: "Freio Manual + Reverso Hélice", AutobrakeWet: "Reverso de Hélice + Freio Moderado", AutobrakeShort: "Full Reverse de Hélice + Freio Firme",
			ReverseNormal: "Ground Idle / Reverso leve até 50 kt", ReverseShort: "Reverso máximo das hélices no toque até 40 kt",
			Steps: []ApproachStep{
				{DistNM: "15 NM", IAS: "180 kt", Flap: "Flaps 0°", Gear: "UP", Note: "Desaceleração inicial (limite Flap 15 é 185 kt)"},
				{DistNM: "10 NM", IAS: "155 kt", Flap: "Flaps 15°", Gear: "GEAR DOWN", Note: "Baixar trem de pouso na captura do eixo"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 30°", Gear: "DOWN", Note: "Manter potência controlada — evitar arredondamento longo"},
			},
		},
	},
	"E175": {
		ID: "E175", Name: "Embraer E175", Manufacturer: "Embraer", Category: "Regional / Turboélice",
		CruiseSpeedKts: 445, CruiseMach: "M 0.78", MaxRangeNM: 2200, MinRunwayM: 1300,
		MaxPax: 88, LoadFactorMin: 0.74, LoadFactorMax: 0.93, ShortRunwayPaxFactor: 0.82,
		CargoMinKg: 600, CargoMaxKg: 1800, ShortRunwayCargoFactor: 0.65,
		OEWKg: 21890, MZFWKg: 31700, MTOWKg: 40370, MLWKg: 34100, MaxFuelKg: 9428,
		TaxiFuelKg: 150, FuelBurnKgPerHr: 1450, CeilingFL: 410,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 330, Even: 320},
			Medium: FLPair{Odd: 370, Even: 360},
			Long:   FLPair{Odd: 370, Even: 380, StepToOdd: 390, StepToEven: 400},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "Flaps 2", VRBaseKt: 132, Notes: "Configuração padrão Embraer E-Jet para pistas normais."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 4", VRBaseKt: 124, Notes: "Pista curta: Flaps 4 + empuxo TOGA total."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flap T/O", Note: "Acelerar suavemente após 1.000 ft AGL"},
				{IAS: "165 kt", Flap: "Flaps 1", Note: "Recolher intermediário em aceleração"},
				{IAS: "195 kt", Flap: "Flaps 0 (UP)", Note: "Asa limpa; acelerar para 250 kt abaixo de FL100"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 128, VrefBaseShortKt: 123,
			AutobrakeNormal: "AUTOBRAKE LOW", AutobrakeWet: "AUTOBRAKE MED", AutobrakeShort: "AUTOBRAKE HI",
			ReverseNormal: "Reverso moderado até 60 kt", ReverseShort: "Full Reverse no toque até 50 kt",
			Steps: []ApproachStep{
				{DistNM: "18 NM", IAS: "210 kt", Flap: "Flaps 1", Gear: "UP", Note: "Antecipar redução — asa Embraer tem baixo arrasto"},
				{DistNM: "12 NM", IAS: "180 kt", Flap: "Flaps 2 / 3", Gear: "UP", Note: "Interceptar localizador"},
				{DistNM: "9 NM", IAS: "160 kt", Flap: "Flaps 4", Gear: "GEAR DOWN", Note: "Baixar trem de pouso no Glide Slope"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 5 / FULL", Gear: "DOWN", Note: "Usar Flaps FULL em pista curta/molhada"},
			},
		},
	},
	"E195": {
		ID: "E195", Name: "Embraer E195", Manufacturer: "Embraer", Category: "Regional / Turboélice",
		CruiseSpeedKts: 455, CruiseMach: "M 0.78", MaxRangeNM: 2300, MinRunwayM: 1320,
		MaxPax: 118, LoadFactorMin: 0.75, LoadFactorMax: 0.94, ShortRunwayPaxFactor: 0.80,
		CargoMinKg: 900, CargoMaxKg: 2600, ShortRunwayCargoFactor: 0.65,
		OEWKg: 28970, MZFWKg: 42500, MTOWKg: 52290, MLWKg: 45800, MaxFuelKg: 12971,
		TaxiFuelKg: 180, FuelBurnKgPerHr: 1750, CeilingFL: 410,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 330, Even: 320},
			Medium: FLPair{Odd: 370, Even: 360},
			Long:   FLPair{Odd: 370, Even: 380, StepToOdd: 390, StepToEven: 400},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "Flaps 2", VRBaseKt: 138, Notes: "Configuração padrão Embraer E195 em pistas ≥ 1.800 m."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 4", VRBaseKt: 129, Notes: "Pista curta (SBRJ/SBSP): Flaps 4 + TOGA total."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flap T/O", Note: "Subida estável até 1.000 ft AGL"},
				{IAS: "170 kt", Flap: "Flaps 1", Note: "Recolher ao ganhar velocidade"},
				{IAS: "200 kt", Flap: "Flaps 0 (UP)", Note: "Asa limpa; acelerar para 250 kt abaixo de FL100"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 134, VrefBaseShortKt: 128,
			AutobrakeNormal: "AUTOBRAKE LOW", AutobrakeWet: "AUTOBRAKE MED", AutobrakeShort: "AUTOBRAKE HI",
			ReverseNormal: "Reverso moderado até 60 kt", ReverseShort: "Full Reverse no toque até 50 kt",
			Steps: []ApproachStep{
				{DistNM: "18 NM", IAS: "210 kt", Flap: "Flaps 1", Gear: "UP", Note: "Iniciar desaceleração cedo"},
				{DistNM: "12 NM", IAS: "180 kt", Flap: "Flaps 2 / 3", Gear: "UP", Note: "Alinhar com o eixo da pista"},
				{DistNM: "9 NM", IAS: "162 kt", Flap: "Flaps 4", Gear: "GEAR DOWN", Note: "Trem embaixo na captura da rampa"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 5 / FULL", Gear: "DOWN", Note: "Flaps FULL em pista curta ou molhada"},
			},
		},
	},
	"E195-E2": {
		ID: "E195-E2", Name: "Embraer E195-E2", Manufacturer: "Embraer", Category: "Regional / Turboélice",
		CruiseSpeedKts: 465, CruiseMach: "M 0.80", MaxRangeNM: 2600, MinRunwayM: 1300,
		MaxPax: 136, LoadFactorMin: 0.76, LoadFactorMax: 0.95, ShortRunwayPaxFactor: 0.82,
		CargoMinKg: 1100, CargoMaxKg: 3000, ShortRunwayCargoFactor: 0.65,
		OEWKg: 35700, MZFWKg: 51850, MTOWKg: 61500, MLWKg: 54000, MaxFuelKg: 13690,
		TaxiFuelKg: 170, FuelBurnKgPerHr: 1550, CeilingFL: 410,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 350, Even: 340},
			Medium: FLPair{Odd: 390, Even: 380},
			Long:   FLPair{Odd: 390, Even: 380, StepToOdd: 410, StepToEven: 400},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "Flaps 2", VRBaseKt: 139, Notes: "E2 tem asa super eficiente e baixíssimo consumo (usado pela Azul)."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 4", VRBaseKt: 130, Notes: "Pista curta (SBRJ/SBSP): Flaps 4 + TOGA com excelente performance."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flap T/O", Note: "Subida limpa até 1.000 ft AGL"},
				{IAS: "172 kt", Flap: "Flaps 1", Note: "Recolher flaps intermediários"},
				{IAS: "205 kt", Flap: "Flaps 0 (UP)", Note: "Asa limpa; acelerar para 250 kt abaixo de FL100"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 134, VrefBaseShortKt: 129,
			AutobrakeNormal: "AUTOBRAKE LOW", AutobrakeWet: "AUTOBRAKE MED", AutobrakeShort: "AUTOBRAKE HI",
			ReverseNormal: "Reverso moderado até 60 kt", ReverseShort: "Full Reverse no toque até 50 kt",
			Steps: []ApproachStep{
				{DistNM: "20 NM", IAS: "215 kt", Flap: "Flaps 1", Gear: "UP", Note: "Asa de alto alongamento — antecipar redução"},
				{DistNM: "13 NM", IAS: "182 kt", Flap: "Flaps 2 / 3", Gear: "UP", Note: "Alinhar com o eixo da pista"},
				{DistNM: "9 NM", IAS: "162 kt", Flap: "Flaps 4", Gear: "GEAR DOWN", Note: "Trem embaixo na captura da rampa"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 5 / FULL", Gear: "DOWN", Note: "Flaps FULL recomendado em pista curta/molhada"},
			},
		},
	},

	// ===================== NARROWBODY (BOEING & AIRBUS) =====================
	"B737-700": {
		ID: "B737-700", Name: "Boeing 737-700 (SFP)", Manufacturer: "Boeing", Category: "Narrowbody",
		CruiseSpeedKts: 445, CruiseMach: "M 0.78", MaxRangeNM: 3010, MinRunwayM: 1280,
		MaxPax: 138, LoadFactorMin: 0.76, LoadFactorMax: 0.94, ShortRunwayPaxFactor: 0.86,
		CargoMinKg: 1200, CargoMaxKg: 3200, ShortRunwayCargoFactor: 0.70,
		OEWKg: 37648, MZFWKg: 55202, MTOWKg: 70080, MLWKg: 58604, MaxFuelKg: 20894,
		TaxiFuelKg: 220, FuelBurnKgPerHr: 2300, CeilingFL: 410,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 330, Even: 320},
			Medium: FLPair{Odd: 370, Even: 360},
			Long:   FLPair{Odd: 390, Even: 380, StepToOdd: 410, StepToEven: 400},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "Flaps 5", VRBaseKt: 138, Notes: "Versão mais leve do 737 NG; clássico da Ponte Aérea."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 15", VRBaseKt: 128, Notes: "Pacote SFP ideal para SBRJ (1.323 m) e SBSP: Flaps 15 + TOGA."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flap T/O", Note: "Acelerar mantendo pitch ~15° até 1.000 ft AGL"},
				{IAS: "160–170 kt", Flap: "Flaps 5 (se T/O 15)", Note: "Passar para Flaps 5 em aceleração"},
				{IAS: "180–190 kt", Flap: "Flaps 1", Note: "Recolher ao cruzar marca '5'"},
				{IAS: "205–210 kt", Flap: "Flaps UP (0)", Note: "Asa limpa; acelerar para 250 kt abaixo de 10.000 ft"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 134, VrefBaseShortKt: 128,
			AutobrakeNormal: "AUTOBRAKE 2", AutobrakeWet: "AUTOBRAKE 3", AutobrakeShort: "AUTOBRAKE 3 / MAX",
			ReverseNormal: "Reverso moderado até 70 kt", ReverseShort: "Full Reverse no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "18 NM", IAS: "215 kt", Flap: "Flaps 1", Gear: "UP", Note: "Iniciar desaceleração"},
				{DistNM: "14 NM", IAS: "185 kt", Flap: "Flaps 5", Gear: "UP", Note: "Interceptação do eixo da pista"},
				{DistNM: "10 NM", IAS: "165 kt", Flap: "Flaps 15", Gear: "GEAR DOWN", Note: "Trem embaixo na rampa"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 30 / 40*", Gear: "DOWN", Note: "*Flaps 40 em SBRJ/SBSP; Speedbrake armado"},
			},
		},
	},
	"A319": {
		ID: "A319", Name: "Airbus A319", Manufacturer: "Airbus", Category: "Narrowbody",
		CruiseSpeedKts: 445, CruiseMach: "M 0.78", MaxRangeNM: 3700, MinRunwayM: 1280,
		MaxPax: 144, LoadFactorMin: 0.75, LoadFactorMax: 0.94, ShortRunwayPaxFactor: 0.85,
		CargoMinKg: 1200, CargoMaxKg: 3400, ShortRunwayCargoFactor: 0.68,
		OEWKg: 40800, MZFWKg: 58500, MTOWKg: 75500, MLWKg: 62500, MaxFuelKg: 19150,
		TaxiFuelKg: 210, FuelBurnKgPerHr: 2250, CeilingFL: 390,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 330, Even: 320},
			Medium: FLPair{Odd: 370, Even: 360},
			Long:   FLPair{Odd: 370, Even: 360, StepToOdd: 390, StepToEven: 380},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "CONF 1+F", VRBaseKt: 136, Notes: "Configuração padrão Airbus para pista normal."},
			ShortRunway: TakeoffFlapConfig{Position: "CONF 2 (ou CONF 3)", VRBaseKt: 126, Notes: "Clássico da LATAM em Santos Dumont (SBRJ): excelente performance curta."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter CONF T/O", Note: "Reduzir manetes para CL a ~1.500 ft"},
				{IAS: "170 kt (F-Speed)", Flap: "CONF 1 (se T/O 2/3)", Note: "Recolher flaps mantendo slats"},
				{IAS: "200 kt (S-Speed)", Flap: "CONF 0 (UP)", Note: "Asa limpa; acelerar para 250 kt abaixo de FL100"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 130, VrefBaseShortKt: 124,
			AutobrakeNormal: "AUTOBRAKE LOW", AutobrakeWet: "AUTOBRAKE MED", AutobrakeShort: "AUTOBRAKE MED",
			ReverseNormal: "Reverso suave até 70 kt", ReverseShort: "Reverso máximo imediato até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "18 NM", IAS: "210 kt", Flap: "CONF 1", Gear: "UP", Note: "Reduzir velocidade e abrir slats"},
				{DistNM: "13 NM", IAS: "175 kt", Flap: "CONF 2", Gear: "UP", Note: "Alinhar com o eixo da pista"},
				{DistNM: "9 NM", IAS: "155 kt", Flap: "CONF 2", Gear: "GEAR DOWN", Note: "Trem embaixo antes da rampa"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "CONF FULL", Gear: "DOWN", Note: "Estabilizado até o arredondamento"},
			},
		},
	},
	"A321neo": {
		ID: "A321neo", Name: "Airbus A321neo", Manufacturer: "Airbus", Category: "Narrowbody",
		CruiseSpeedKts: 455, CruiseMach: "M 0.78", MaxRangeNM: 4000, MinRunwayM: 1900,
		MaxPax: 220, LoadFactorMin: 0.78, LoadFactorMax: 0.95, ShortRunwayPaxFactor: 0.72,
		CargoMinKg: 2200, CargoMaxKg: 5800, ShortRunwayCargoFactor: 0.55,
		OEWKg: 50100, MZFWKg: 75600, MTOWKg: 97000, MLWKg: 79200, MaxFuelKg: 26400,
		TaxiFuelKg: 250, FuelBurnKgPerHr: 2450, CeilingFL: 390,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 330, Even: 320},
			Medium: FLPair{Odd: 350, Even: 360},
			Long:   FLPair{Odd: 350, Even: 360, StepToOdd: 390, StepToEven: 380},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "CONF 1+F (ou CONF 2)", VRBaseKt: 149, Notes: "Narrowbody de alta capacidade; atenção à rotação suave (tailstrike)."},
			ShortRunway: TakeoffFlapConfig{Position: "CONF 3", VRBaseKt: 140, Notes: "Pista curta/molhada: CONF 3 + TOGA total e peso reduzido."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter CONF T/O", Note: "Rotação suave (~2,5°/s); CL detent a 1.500 ft"},
				{IAS: "182 kt (F-Speed)", Flap: "CONF 1 (se T/O 2/3)", Note: "Recolher flaps mantendo slats"},
				{IAS: "212 kt (S-Speed)", Flap: "CONF 0 (UP)", Note: "Asa limpa; acelerar para 250 kt abaixo de FL100"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 142, VrefBaseShortKt: 136,
			AutobrakeNormal: "AUTOBRAKE LOW", AutobrakeWet: "AUTOBRAKE MED", AutobrakeShort: "AUTOBRAKE MED",
			ReverseNormal: "Reverso moderado até 70 kt", ReverseShort: "Reverso máximo imediato até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "20 NM", IAS: "215 kt", Flap: "CONF 1", Gear: "UP", Note: "Desaceleração inicial"},
				{DistNM: "15 NM", IAS: "185 kt", Flap: "CONF 2", Gear: "UP", Note: "Interceptação do localizador"},
				{DistNM: "10 NM", IAS: "165 kt", Flap: "CONF 2", Gear: "GEAR DOWN", Note: "Baixar trem de pouso"},
				{DistNM: "7 NM", IAS: "152 kt", Flap: "CONF 3", Gear: "DOWN", Note: "Spoilers armados"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "CONF FULL", Gear: "DOWN", Note: "Estabilizado; cuidado com flare excessivo"},
			},
		},
	},
	"B767-300ER": {
		ID: "B767-300ER", Name: "Boeing 767-300ER", Manufacturer: "Boeing", Category: "Widebody",
		CruiseSpeedKts: 470, CruiseMach: "M 0.80", MaxRangeNM: 5980, MinRunwayM: 2400,
		MaxPax: 238, LoadFactorMin: 0.76, LoadFactorMax: 0.92, ShortRunwayPaxFactor: 0.68,
		CargoMinKg: 6500, CargoMaxKg: 15000, ShortRunwayCargoFactor: 0.48,
		OEWKg: 90011, MZFWKg: 133810, MTOWKg: 186880, MLWKg: 145150, MaxFuelKg: 73600,
		TaxiFuelKg: 420, FuelBurnKgPerHr: 4800, CeilingFL: 430,
		PreferredFL: PreferredFLs{
			Short:  FLPair{Odd: 350, Even: 340},
			Medium: FLPair{Odd: 370, Even: 360},
			Long:   FLPair{Odd: 350, Even: 360, StepToOdd: 390, StepToEven: 400},
		},
		TakeoffFlaps: TakeoffProfile{
			Normal:      TakeoffFlapConfig{Position: "Flaps 5 (ou 15)", VRBaseKt: 150, Notes: "Clássico widebody médio muito usado em rotas América do Sul ↔ EUA."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 15", VRBaseKt: 142, Notes: "Pista restrita: Flaps 15 + TOGA total."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flap T/O", Note: "Subida estável até 1.000 ft AGL"},
				{IAS: "175 kt", Flap: "Flaps 5 (se T/O 15)", Note: "Transição inicial"},
				{IAS: "195 kt", Flap: "Flaps 1", Note: "Recolher ao cruzar marca '5'"},
				{IAS: "215 kt", Flap: "Flaps UP (0)", Note: "Asa limpa; acelerar para 250 kt abaixo de FL100"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 140, VrefBaseShortKt: 135,
			AutobrakeNormal: "AUTOBRAKE 2", AutobrakeWet: "AUTOBRAKE 3", AutobrakeShort: "AUTOBRAKE 4",
			ReverseNormal: "Reverso moderado até 70 kt", ReverseShort: "Full Reverse no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "20 NM", IAS: "215 kt", Flap: "Flaps 1", Gear: "UP", Note: "Iniciar desaceleração"},
				{DistNM: "15 NM", IAS: "190 kt", Flap: "Flaps 5", Gear: "UP", Note: "Alinhar com o eixo da pista"},
				{DistNM: "11 NM", IAS: "172 kt", Flap: "Flaps 15 / 20", Gear: "GEAR DOWN", Note: "Trem embaixo na captura da rampa"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 30", Gear: "DOWN", Note: "Configuração final; Speedbrake armado"},
			},
		},
	},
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
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flap T/O", Note: "Acelerar mantendo nariz ~15° até 1.000 ft de altura"},
				{IAS: "165–175 kt", Flap: "Flaps 5 (se T/O 15)", Note: "Passar de Flaps 15 para Flaps 5 ao ganhar velocidade"},
				{IAS: "185–195 kt", Flap: "Flaps 1", Note: "Recolher para Flaps 1 ao cruzar marca '5' no velocímetro"},
				{IAS: "210–215 kt", Flap: "Flaps UP (0)", Note: "Asa limpa; acelerar para 250 kt abaixo de 10.000 ft"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 141, VrefBaseShortKt: 135,
			AutobrakeNormal: "AUTOBRAKE 2", AutobrakeWet: "AUTOBRAKE 3", AutobrakeShort: "AUTOBRAKE 3 / MAX",
			ReverseNormal: "Reverso moderado até 70 kt",
			ReverseShort:  "Reverso máximo (Full Reverse) no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "20 NM", IAS: "220 kt", Flap: "Flaps 1", Gear: "UP", Note: "Iniciar desaceleração preparando alinhamento"},
				{DistNM: "15 NM", IAS: "190 kt", Flap: "Flaps 5", Gear: "UP", Note: "Alinhar com o eixo da pista (localizador ILS)"},
				{DistNM: "10 NM", IAS: "170 kt", Flap: "Flaps 15", Gear: "GEAR DOWN", Note: "Baixar trem de pouso ao iniciar a rampa de descida"},
				{DistNM: "7 NM", IAS: "155 kt", Flap: "Flaps 30", Gear: "DOWN", Note: "Aproximação estabilizada em pista normal"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 30 / 40*", Gear: "DOWN", Note: "*Usar Flaps 40 em pista curta/molhada; Speedbrake armado"},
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
			Normal:      TakeoffFlapConfig{Position: "Flaps 5", VRBaseKt: 146, Notes: "Configuração padrão MAX 8; subida eficiente e econômica."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 15", VRBaseKt: 136, Notes: "Pista curta/molhada: Flaps 15 com potência máxima (TOGA)."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flap T/O", Note: "Subida inicial estável até 1.000 ft de altura"},
				{IAS: "170 kt", Flap: "Flaps 5 (se T/O 15)", Note: "Reduzir de 15 para 5 em aceleração"},
				{IAS: "190 kt", Flap: "Flaps 1", Note: "Recolher para Flaps 1 ao cruzar marca '5'"},
				{IAS: "215 kt", Flap: "Flaps UP (0)", Note: "Asa limpa; acelerar para 250 kt abaixo de 10.000 ft"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 143, VrefBaseShortKt: 137,
			AutobrakeNormal: "AUTOBRAKE 2", AutobrakeWet: "AUTOBRAKE 3", AutobrakeShort: "AUTOBRAKE 3 / MAX",
			ReverseNormal: "Reverso moderado até 70 kt",
			ReverseShort:  "Reverso máximo no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "20 NM", IAS: "220 kt", Flap: "Flaps 1", Gear: "UP", Note: "Desaceleração inicial em aproximação"},
				{DistNM: "15 NM", IAS: "190 kt", Flap: "Flaps 5", Gear: "UP", Note: "Alinhamento com o eixo da pista"},
				{DistNM: "10 NM", IAS: "170 kt", Flap: "Flaps 15", Gear: "GEAR DOWN", Note: "Trem de pouso embaixo na captura da rampa"},
				{DistNM: "7 NM", IAS: "155 kt", Flap: "Flaps 30", Gear: "DOWN", Note: "Estabilizar descida (~700 pés/min)"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 30 / 40*", Gear: "DOWN", Note: "*Flaps 40 em pista curta/molhada; Spoilers armados"},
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
			ShortRunway: TakeoffFlapConfig{Position: "CONF 2 (ou CONF 3)", VRBaseKt: 131, Notes: "Pista curta/molhada: usar CONF 2/3 + potência máxima TOGA."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter CONF T/O", Note: "Reduzir manetes para CL (Climb) a ~1.500 ft"},
				{IAS: "175 kt (F-Speed)", Flap: "CONF 1 (se T/O 2/3)", Note: "Recolher flaps mantendo slats abertos"},
				{IAS: "205–210 kt (S-Speed)", Flap: "CONF 0 (UP)", Note: "Recolher tudo; acelerar para 250 kt abaixo de 10.000 ft"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 135, VrefBaseShortKt: 129,
			AutobrakeNormal: "AUTOBRAKE LOW", AutobrakeWet: "AUTOBRAKE MED", AutobrakeShort: "AUTOBRAKE MED",
			ReverseNormal: "Reverso suave até 70 kt",
			ReverseShort:  "Reverso máximo imediato no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "20 NM", IAS: "210 kt", Flap: "CONF 1", Gear: "UP", Note: "Reduzir velocidade e abrir slats"},
				{DistNM: "14 NM", IAS: "180 kt", Flap: "CONF 2", Gear: "UP", Note: "Alinhar com o eixo da pista"},
				{DistNM: "10 NM", IAS: "160 kt", Flap: "CONF 2", Gear: "GEAR DOWN", Note: "Baixar trem de pouso antes da rampa final"},
				{DistNM: "7 NM", IAS: "148 kt", Flap: "CONF 3", Gear: "DOWN", Note: "Confirmar freios aerodinâmicos armados"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "CONF FULL", Gear: "DOWN", Note: "Estabilizado até o arredondamento (30 ft)"},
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
			Normal:      TakeoffFlapConfig{Position: "Flaps 5", VRBaseKt: 156, Notes: "Configuração padrão Dreamliner para pistas longas."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 15", VRBaseKt: 146, Notes: "Pista restrita/molhada: Flaps 15, TOGA total e carga reduzida."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flap T/O", Note: "Manter V2+15 até 1.000 ft de altura"},
				{IAS: "175 kt", Flap: "Flaps 5 (se T/O 15)", Note: "Transição inicial após ganhar velocidade"},
				{IAS: "195 kt", Flap: "Flaps 1", Note: "Recolher ao cruzar marca de Flap 5"},
				{IAS: "220 kt", Flap: "Flaps UP (0)", Note: "Asa limpa; acelerar para 250 kt abaixo de 10.000 ft"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 146, VrefBaseShortKt: 141,
			AutobrakeNormal: "AUTOBRAKE 2", AutobrakeWet: "AUTOBRAKE 3", AutobrakeShort: "AUTOBRAKE 4",
			ReverseNormal: "Reverso moderado até 80 kt",
			ReverseShort:  "Reverso máximo no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "22 NM", IAS: "220 kt", Flap: "Flaps 1", Gear: "UP", Note: "Iniciar perfil de desaceleração"},
				{DistNM: "16 NM", IAS: "195 kt", Flap: "Flaps 5", Gear: "UP", Note: "Preparar captura do eixo da pista"},
				{DistNM: "11 NM", IAS: "175 kt", Flap: "Flaps 15", Gear: "GEAR DOWN", Note: "Trem embaixo na captura da rampa"},
				{DistNM: "8 NM", IAS: "160 kt", Flap: "Flaps 20", Gear: "DOWN", Note: "Estabilizar velocidade intermediária"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 30", Gear: "DOWN", Note: "Configuração final de pouso; Speedbrake armado"},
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
			Normal:      TakeoffFlapConfig{Position: "Flaps 5 (ou 15 se pesado)", VRBaseKt: 164, Notes: "Flaps 5 em voos médios; Flaps 15 quando próximo ao peso máximo."},
			ShortRunway: TakeoffFlapConfig{Position: "Flaps 20", VRBaseKt: 152, Notes: "B777-300ER exige ≥ 2.800 m regular. Limitar fortemente o peso."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter Flap T/O", Note: "Rotação suave (~2.5°/s) para evitar toque de cauda"},
				{IAS: "185 kt", Flap: "Flaps 5 (se T/O 15/20)", Note: "Recolher gradualmente em aceleração"},
				{IAS: "205 kt", Flap: "Flaps 1", Note: "Acelerar passando marca '5'"},
				{IAS: "230 kt", Flap: "Flaps UP (0)", Note: "Asa limpa; acelerar para 250 kt abaixo de 10.000 ft"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 151, VrefBaseShortKt: 145,
			AutobrakeNormal: "AUTOBRAKE 2 / 3", AutobrakeWet: "AUTOBRAKE 3 / 4", AutobrakeShort: "AUTOBRAKE 4 / MAX",
			ReverseNormal: "Reverso moderado até 80 kt",
			ReverseShort:  "Reverso máximo imediato até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "24 NM", IAS: "225 kt", Flap: "Flaps 1", Gear: "UP", Note: "Aeronave pesada — antecipar desaceleração"},
				{DistNM: "17 NM", IAS: "200 kt", Flap: "Flaps 5", Gear: "UP", Note: "Alinhamento com o eixo da pista"},
				{DistNM: "12 NM", IAS: "180 kt", Flap: "Flaps 15 / 20", Gear: "GEAR DOWN", Note: "Baixar trem de pouso para ajudar a frear no ar"},
				{DistNM: "8 NM", IAS: "162 kt", Flap: "Flaps 25", Gear: "DOWN", Note: "Estabilizar na rampa final"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "Flaps 30", Gear: "DOWN", Note: "Configuração final; Speedbrake armado"},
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
			ShortRunway: TakeoffFlapConfig{Position: "CONF 3", VRBaseKt: 141, Notes: "Pista curta/molhada: CONF 3 + potência máxima TOGA."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter CONF T/O", Note: "Reduzir manetes para CL na altitude de aceleração"},
				{IAS: "180 kt (F-Speed)", Flap: "CONF 1 (se T/O 2/3)", Note: "Recolher flaps mantendo slats"},
				{IAS: "210–215 kt (S-Speed)", Flap: "CONF 0 (UP)", Note: "Asa limpa; acelerar para 250 kt abaixo de 10.000 ft"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 141, VrefBaseShortKt: 137,
			AutobrakeNormal: "AUTOBRAKE LOW", AutobrakeWet: "AUTOBRAKE MED", AutobrakeShort: "AUTOBRAKE MED",
			ReverseNormal: "Reverso moderado até 70 kt",
			ReverseShort:  "Reverso máximo no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "22 NM", IAS: "215 kt", Flap: "CONF 1", Gear: "UP", Note: "Reduzir velocidade e abrir slats"},
				{DistNM: "16 NM", IAS: "185 kt", Flap: "CONF 2", Gear: "UP", Note: "Alinhamento com o eixo da pista"},
				{DistNM: "11 NM", IAS: "168 kt", Flap: "CONF 2", Gear: "GEAR DOWN", Note: "Trem embaixo na captura da rampa"},
				{DistNM: "7 NM", IAS: "152 kt", Flap: "CONF 3", Gear: "DOWN", Note: "Spoilers armados e checagem final"},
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
			Normal:      TakeoffFlapConfig{Position: "CONF 1+F (ou CONF 2)", VRBaseKt: 158, Notes: "CONF 2 recomendado para voos intercontinentais pesados."},
			ShortRunway: TakeoffFlapConfig{Position: "CONF 3", VRBaseKt: 148, Notes: "A350-1000 exige ≥ 2.700 m regular. Reduzir peso em pistas menores."},
			Retraction: []RetractionStep{
				{IAS: "Positiva → GEAR UP", Flap: "Manter CONF T/O", Note: "Acelerar suavemente após 1.000 ft; manetes em CL"},
				{IAS: "185 kt (F-Speed)", Flap: "CONF 1 (se T/O 2/3)", Note: "Recolher flaps para CONF 1"},
				{IAS: "215–220 kt (S-Speed)", Flap: "CONF 0 (UP)", Note: "Asa limpa; acelerar para 250 kt abaixo de 10.000 ft"},
			},
		},
		Approach: ApproachProfile{
			VrefBaseNormalKt: 146, VrefBaseShortKt: 141,
			AutobrakeNormal: "AUTOBRAKE LOW / BTV", AutobrakeWet: "AUTOBRAKE MED / BTV", AutobrakeShort: "AUTOBRAKE MED",
			ReverseNormal: "Reverso moderado até 70 kt",
			ReverseShort:  "Reverso máximo no toque até 60 kt",
			Steps: []ApproachStep{
				{DistNM: "24 NM", IAS: "220 kt", Flap: "CONF 1", Gear: "UP", Note: "Asa muito eficiente — antecipar redução de velocidade"},
				{DistNM: "17 NM", IAS: "190 kt", Flap: "CONF 2", Gear: "UP", Note: "Alinhar com o eixo da pista"},
				{DistNM: "11 NM", IAS: "172 kt", Flap: "CONF 2", Gear: "GEAR DOWN", Note: "Baixar trem de pouso na rampa"},
				{DistNM: "7 NM", IAS: "156 kt", Flap: "CONF 3", Gear: "DOWN", Note: "Confirmar Spoilers armados e Autobrake"},
				{DistNM: "5 NM (Final)", IAS: "VAPP", Flap: "CONF FULL", Gear: "DOWN", Note: "Estabilizado; arredondamento suave a 30 ft"},
			},
		},
	},
}
