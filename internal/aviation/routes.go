package aviation

import (
	"fmt"
	"strings"
)

type OperationalTip struct {
	Category string `json:"category"` // "Rota" | "Clima" | "Aeronave" | "Pista"
	Title    string `json:"title"`
	Text     string `json:"text"`
}

type CommercialSuggestion struct {
	Summary             string   `json:"summary"`
	RecommendedAircraft []string `json:"recommendedAircraft"`
	OperatingAirlines   []string `json:"operatingAirlines"`
}

type knownRoute struct {
	Airlines []string
	Aircraft []string
	Summary  string
}

func routeKey(a, b string) string {
	if a < b {
		return a + "-" + b
	}
	return b + "-" + a
}

var commercialRouteDB = map[string]knownRoute{
	routeKey("SBSP", "SBRJ"): {
		Airlines: []string{"GOL", "LATAM", "Azul"},
		Aircraft: []string{"B737-700", "B737-800", "A319", "E195-E2"},
		Summary:  "Ponte Aérea Rio–São Paulo: operada com jatos configurados para pista curta (pacote SFP no 737, A319 e Embraer E2).",
	},
	routeKey("SBGR", "SCEL"): {
		Airlines: []string{"LATAM", "SKY Airline", "GOL", "JetSMART"},
		Aircraft: []string{"B787-9", "A320neo", "A321neo", "B737 MAX 8"},
		Summary:  "Rota transandina de alta demanda entre São Paulo e Santiago, combinando narrowbodies modernos e widebodies da LATAM.",
	},
	routeKey("SBGR", "LPPT"): {
		Airlines: []string{"TAP Air Portugal", "LATAM"},
		Aircraft: []string{"A330-900neo", "B787-9", "B777-300ER"},
		Summary:  "Principal corredor Brasil–Portugal, operado diariamente por widebodies de longo curso.",
	},
	routeKey("SBKP", "KMCO"): {
		Airlines: []string{"Azul"},
		Aircraft: []string{"A330-900neo"},
		Summary:  "Rota direta da Azul ligando o hub de Viracopos a Orlando com o Airbus A330-900neo.",
	},
	routeKey("SBKP", "KFLL"): {
		Airlines: []string{"Azul"},
		Aircraft: []string{"A330-900neo"},
		Summary:  "Ligação direta da Azul entre Viracopos e Fort Lauderdale operada pelo A330-900neo.",
	},
	routeKey("SBGR", "KMIA"): {
		Airlines: []string{"American Airlines", "LATAM"},
		Aircraft: []string{"B777-300ER", "B787-9"},
		Summary:  "Um dos corredores mais movimentados entre Brasil e EUA, operado por B777-300ER e B787-9.",
	},
	routeKey("SBGR", "KJFK"): {
		Airlines: []string{"LATAM", "American Airlines"},
		Aircraft: []string{"B787-9", "B777-300ER"},
		Summary:  "Rota intercontinental noturna para Nova York com Boeing 787-9 e 777-300ER.",
	},
	routeKey("SBGR", "OTHH"): {
		Airlines: []string{"Qatar Airways"},
		Aircraft: []string{"B777-300ER", "A350-1000"},
		Summary:  "Voo ultra-longo da Qatar Airways (~14h) conectando São Paulo a Doha.",
	},
	routeKey("SBGR", "OMDB"): {
		Airlines: []string{"Emirates"},
		Aircraft: []string{"B777-300ER"},
		Summary:  "Rota ultra-longa da Emirates entre Guarulhos e Dubai.",
	},
	routeKey("SBGR", "LEMD"): {
		Airlines: []string{"Iberia", "LATAM"},
		Aircraft: []string{"A350-1000", "B787-9", "B777-300ER"},
		Summary:  "Corredor direto São Paulo–Madri operado por A350 e Boeing 787/777.",
	},
	routeKey("SBGR", "LFPG"): {
		Airlines: []string{"Air France", "LATAM"},
		Aircraft: []string{"A350-1000", "B777-300ER", "B787-9"},
		Summary:  "Ligação direta São Paulo–Paris CDG operada por Air France e LATAM.",
	},
	routeKey("SBGR", "EGLL"): {
		Airlines: []string{"British Airways", "LATAM"},
		Aircraft: []string{"A350-1000", "B787-9", "B777-300ER"},
		Summary:  "Rota direta para Londres Heathrow com aeronaves widebody de longo alcance.",
	},
	routeKey("SBGR", "EDDF"): {
		Airlines: []string{"Lufthansa", "LATAM"},
		Aircraft: []string{"B787-9", "B777-300ER"},
		Summary:  "Rota executiva diária ligando São Paulo a Frankfurt.",
	},
	routeKey("SBGR", "EHAM"): {
		Airlines: []string{"KLM"},
		Aircraft: []string{"B777-300ER", "B787-9"},
		Summary:  "Voo direto diário da KLM ligando Guarulhos a Amsterdã Schiphol.",
	},
	routeKey("SBGR", "SAEZ"): {
		Airlines: []string{"Aerolíneas Argentinas", "LATAM", "GOL", "Turkish Airlines"},
		Aircraft: []string{"B737 MAX 8", "A320neo", "B737-800", "A350-1000"},
		Summary:  "Principal rota Brasil–Argentina, com alta frequência de narrowbodies e extensões widebody.",
	},
	routeKey("SBGR", "SABE"): {
		Airlines: []string{"Aerolíneas Argentinas", "GOL", "LATAM"},
		Aircraft: []string{"B737-800", "B737 MAX 8", "A320neo"},
		Summary:  "Conexão direta ao Aeroparque central de Buenos Aires com narrowbodies.",
	},
	routeKey("SBGR", "SPJC"): {
		Airlines: []string{"LATAM"},
		Aircraft: []string{"A320neo", "A321neo", "B767-300ER", "B787-9"},
		Summary:  "Conexão entre os dois grandes hubs sul-americanos da LATAM (GRU e LIM).",
	},
	routeKey("SBGR", "SKBO"): {
		Airlines: []string{"Avianca", "LATAM"},
		Aircraft: []string{"A320neo", "B787-9"},
		Summary:  "Ligação direta São Paulo–Bogotá operada por Avianca e LATAM.",
	},
	routeKey("SBBR", "KMCO"): {
		Airlines: []string{"GOL"},
		Aircraft: []string{"B737 MAX 8"},
		Summary:  "Rota internacional direta da GOL saindo de Brasília para Orlando com o Boeing 737 MAX 8.",
	},
	routeKey("SBRF", "LPPT"): {
		Airlines: []string{"TAP Air Portugal", "Azul"},
		Aircraft: []string{"A330-900neo", "A321neo"},
		Summary:  "Rota transatlântica mais curta saindo do Nordeste para Lisboa.",
	},
	routeKey("SBFZ", "LFPG"): {
		Airlines: []string{"Air France"},
		Aircraft: []string{"A350-1000", "B787-9"},
		Summary:  "Ligação direta da Air France conectando Fortaleza a Paris.",
	},
	routeKey("SBRF", "SBFN"): {
		Airlines: []string{"Azul", "GOL"},
		Aircraft: []string{"ATR72-600", "E195-E2", "B737-700"},
		Summary:  "Rota insular para Fernando de Noronha operada por turboélices e jatos regionais/curtos.",
	},
}

func BuildCommercialSuggestion(orig, dest Airport, distNM int) CommercialSuggestion {
	if known, ok := commercialRouteDB[routeKey(orig.ICAO, dest.ICAO)]; ok {
		return CommercialSuggestion{
			Summary:             known.Summary,
			RecommendedAircraft: known.Aircraft,
			OperatingAirlines:   known.Airlines,
		}
	}

	// Smart regional/distance-based commercial aviation fallback
	bothBrazil := orig.Country == "Brasil" && dest.Country == "Brasil"
	if bothBrazil {
		if orig.ShortRunway || dest.ShortRunway {
			return CommercialSuggestion{
				Summary:             "Rota doméstica com pista curta: normalmente operada no Brasil por B737-700/800, A319/A320neo, Embraer E195-E2 ou ATR 72-600.",
				RecommendedAircraft: []string{"B737-700", "A319", "E195-E2", "ATR72-600"},
				OperatingAirlines:   []string{"GOL", "LATAM", "Azul"},
			}
		}
		if distNM < 320 {
			return CommercialSuggestion{
				Summary:             "Trecho doméstico curto: na aviação comercial brasileira costuma ser feito com turboélices (ATR 72-600), Embraer E195-E2 ou narrowbodies.",
				RecommendedAircraft: []string{"ATR72-600", "E195-E2", "A320neo", "B737-800"},
				OperatingAirlines:   []string{"Azul", "GOL", "LATAM"},
			}
		}
		return CommercialSuggestion{
			Summary:             "Rota troncal doméstica brasileira: operada principalmente por narrowbodies (A320neo, A321neo, B737-800/MAX 8 e Embraer E195-E2).",
			RecommendedAircraft: []string{"A320neo", "B737 MAX 8", "E195-E2", "A321neo"},
			OperatingAirlines:   []string{"LATAM", "GOL", "Azul"},
		}
	}

	// South America regional international
	if distNM < 2300 {
		return CommercialSuggestion{
			Summary:             "Rota internacional sul-americana: normalmente coberta por A320neo, B737 MAX 8 e Embraer E195-E2.",
			RecommendedAircraft: []string{"A320neo", "B737 MAX 8", "E195-E2", "A321neo"},
			OperatingAirlines:   []string{"LATAM", "GOL", "Aerolíneas Argentinas", "SKY Airline"},
		}
	}

	// Long-haul intercontinental
	return CommercialSuggestion{
		Summary:             "Rota intercontinental de longo curso: requer widebodies de alta autonomia (B787-9, A330-900neo, A350-1000 ou B777-300ER).",
		RecommendedAircraft: []string{"B787-9", "A330-900neo", "A350-1000", "B777-300ER"},
		OperatingAirlines:   []string{"LATAM", "TAP Air Portugal", "Azul", "Air France"},
	}
}

func BuildOperationalTips(
	orig, dest Airport,
	origWx, destWx StationWeather,
	ac Aircraft,
	depRwy, arrRwy RunwaySelection,
	distNM int,
) []OperationalTip {
	tips := []OperationalTip{}

	// 1. Airport-specific & terrain/approach tips
	if orig.ICAO == "SBRJ" || dest.ICAO == "SBRJ" {
		if dest.ICAO == "SBRJ" && destWx.IsWet {
			tips = append(tips, OperationalTip{
				Category: "Pista & Clima",
				Title:    "Pouso firme obrigatório em SBRJ com chuva",
				Text:     "Santos Dumont tem apenas 1.323 m. Em pista molhada, evite flutuar no arredondamento — faça um toque firme na zona de toque para romper a película d'água, evitar aquaplanagem e aplique reverso máximo + Autobrake imediatamente.",
			})
		} else {
			tips = append(tips, OperationalTip{
				Category: "Pista Curta",
				Title:    "Operação restrita em Santos Dumont (SBRJ)",
				Text:     "Pista de 1.323 m cercada pela Baía de Guanabara. Mantenha aproximação estabilizada na VAPP, toque na marca dos 300 m sem flutuar e evite a pista auxiliar 02L/20R.",
			})
		}
	}

	if orig.ICAO == "SBSP" || dest.ICAO == "SBSP" {
		wetExtra := ""
		if (dest.ICAO == "SBSP" && destWx.IsWet) || (orig.ICAO == "SBSP" && origWx.IsWet) {
			wetExtra = " Com pista molhada hoje, faça um toque mais firme e acione freios/reverso logo após o contato."
		}
		tips = append(tips, OperationalTip{
			Category: "Pista Curta",
			Title:    "Atenção às cabeceiras de Congonhas (SBSP)",
			Text:     "Pista principal 17R/35L tem 1.940 m sem áreas longas de escape. Controle rigorosamente a velocidade na final e nunca pouse longo." + wetExtra,
		})
	}

	if orig.ICAO == "SCEL" || dest.ICAO == "SCEL" || orig.ICAO == "SAME" || dest.ICAO == "SAME" {
		tips = append(tips, OperationalTip{
			Category: "Relevo / Andes",
			Title:    "Travessia da Cordilheira dos Andes",
			Text:     "Os picos andinos ultrapassam 22.000 ft próximos à rota. Não inicie a descida antes do ponto seguro após cruzar a cordilheira e espere possível turbulência orográfica perto do nível de cruzeiro.",
		})
	}

	if orig.ElevationFt >= 5000 || dest.ElevationFt >= 5000 {
		highAp := orig
		if dest.ElevationFt > orig.ElevationFt {
			highAp = dest
		}
		tips = append(tips, OperationalTip{
			Category: "Alta Elevação",
			Title:    fmt.Sprintf("Aeroporto de grande altitude (%s — %d ft)", highAp.ICAO, highAp.ElevationFt),
			Text:     "O ar mais rarefeito reduz o empuxo dos motores e aumenta a velocidade real em relação ao solo no pouso. Antecipe a desaceleração e espere corrida de decolagem mais longa.",
		})
	}

	if destWx.IsWet && dest.ICAO != "SBRJ" && dest.ICAO != "SBSP" {
		tips = append(tips, OperationalTip{
			Category: "Clima",
			Title:    fmt.Sprintf("Pista molhada no destino (%s)", dest.ICAO),
			Text:     "Chuva reportada no METAR atual. Prefira um toque positivo (sem buscar pouso suave demais) para evitar aquaplanagem e mantenha o Autobrake elevado armado.",
		})
	}

	if arrRwy.CrosswindKt >= 14 || destWx.WindGustKt >= 20 {
		tips = append(tips, OperationalTip{
			Category: "Vento",
			Title:    fmt.Sprintf("Vento forte / rajadas em %s", dest.ICAO),
			Text:     fmt.Sprintf("Vento de través de %d kt (rajadas %d kt). Mantenha a velocidade VAPP corrigida até cruzar a cabeceira e alinhe o nariz com o eixo da pista no toque (técnica de decrab).", arrRwy.CrosswindKt, destWx.WindGustKt),
		})
	}

	// 2. Aircraft-specific tips
	switch {
	case ac.Category == "Geral / Executiva" && ac.CeilingFL <= 150:
		tips = append(tips, OperationalTip{
			Category: "Aeronave",
			Title:    fmt.Sprintf("Operação em baixa altitude (%s)", ac.ID),
			Text:     "Aeronave não pressurizada: mantenha o cruzeiro abaixo de FL120, monitore o relevo da rota (especialmente serras) e reduza velocidade cedo na aproximação.",
		})
	case ac.ID == "ATR72-600":
		tips = append(tips, OperationalTip{
			Category: "Aeronave",
			Title:    "Perfil turboélice do ATR 72-600",
			Text:     "As hélices geram grande arrasto quando a manete é reduzida, permitindo descidas precisas. Atenção ao limite de velocidade de flaps (185 kt p/ Flap 15) e pouso firme sem flutuar.",
		})
	case strings.HasPrefix(ac.ID, "E195") || ac.ID == "E175":
		tips = append(tips, OperationalTip{
			Category: "Aeronave",
			Title:    fmt.Sprintf("Eficiência aerodinâmica (%s)", ac.Name),
			Text:     "Os jatos Embraer têm asa muito limpa e demoram mais para perder velocidade em descida. Comece a reduzir para 250 kt antes de cruzar 10.000 ft.",
		})
	case ac.ID == "B777-300ER" || ac.ID == "A321neo" || ac.ID == "A350-1000":
		tips = append(tips, OperationalTip{
			Category: "Aeronave",
			Title:    fmt.Sprintf("Fuselagem longa — cuidado com tailstrike (%s)", ac.ID),
			Text:     "Na decolagem, puxe o manche de forma suave (~2,5°/s) na VR sem exceder 10° antes de sair do chão. No pouso, evite levantar demais o nariz no arredondamento.",
		})
	case distNM >= 2500:
		tips = append(tips, OperationalTip{
			Category: "Longo Curso",
			Title:    "Gerenciamento de Step Climb em voo longo",
			Text:     "Conforme o avião queima combustível e fica mais leve, subir +2.000 ft (Step Climb) economiza combustível e melhora a autonomia até o destino.",
		})
	}

	return tips
}
