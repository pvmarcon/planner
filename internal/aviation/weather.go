package aviation

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"
)

type StationWeather struct {
	ICAO             string  `json:"icao"`
	Source           string  `json:"source"`
	RawMETAR         string  `json:"rawMetar"`
	RawTAF           string  `json:"rawTaf,omitempty"`
	FlightCategory   string  `json:"flightCategory"` // VFR, MVFR, IFR, LIFR
	TempC            float64 `json:"tempC"`
	DewpointC        float64 `json:"dewpointC"`
	QNHhPa           float64 `json:"qnhHpa"`
	WindDirDeg       int     `json:"windDirDeg"`
	WindVariable     bool    `json:"windVariable"`
	WindSpeedKt      int     `json:"windSpeedKt"`
	WindGustKt       int     `json:"windGustKt"`
	Visibility       string  `json:"visibility"`
	WeatherPhenomena string  `json:"weatherPhenomena"`
	IsWet            bool    `json:"isWet"`
	IsConvective     bool    `json:"isConvective"`
	DensityAltFt     int     `json:"densityAltFt"`
	ISADevC          int     `json:"isaDevC"`
	ObservedAt       string  `json:"observedAt"`
}

type CruiseWind struct {
	Source         string  `json:"source"`
	MidLat         float64 `json:"midLat"`
	MidLon         float64 `json:"midLon"`
	WindDirDeg     int     `json:"windDirDeg"`
	WindSpeedKt    int     `json:"windSpeedKt"`
	TempC          float64 `json:"tempC"`
	ComponentKt    int     `json:"componentKt"`    // + tailwind, - headwind
	ComponentLabel string  `json:"componentLabel"` // e.g. "+24 kt Tailwind"
}

type WeatherClient struct {
	httpClient *http.Client
	mu         sync.RWMutex
	metarCache map[string]cachedStation
	aloftCache map[string]cachedAloft
}

type cachedStation struct {
	data      StationWeather
	expiresAt time.Time
}

type cachedAloft struct {
	data      CruiseWind
	expiresAt time.Time
}

func NewWeatherClient() *WeatherClient {
	return &WeatherClient{
		httpClient: &http.Client{Timeout: 8 * time.Second},
		metarCache: make(map[string]cachedStation),
		aloftCache: make(map[string]cachedAloft),
	}
}

// NOAA AWC JSON METAR shape
type awcMetar struct {
	ICAOId     string  `json:"icaoId"`
	ReportTime string  `json:"reportTime"`
	Temp       float64 `json:"temp"`
	Dewp       float64 `json:"dewp"`
	Wdir       any     `json:"wdir"` // can be int or "VRB"
	Wspd       int     `json:"wspd"`
	Wgst       int     `json:"wgst"`
	Visib      any     `json:"visib"`
	Altim      float64 `json:"altim"`
	WxString   string  `json:"wxString"`
	RawOb      string  `json:"rawOb"`
	FltCat     string  `json:"fltCat"`
}

type awcTaf struct {
	ICAOId string `json:"icaoId"`
	RawTAF string `json:"rawTAF"`
}

// Open-Meteo fallback & upper-air response
type openMeteoResp struct {
	Current struct {
		Time          string  `json:"time"`
		Temp2m        float64 `json:"temperature_2m"`
		PressureMSL   float64 `json:"pressure_msl"`
		WindSpeed10m  float64 `json:"wind_speed_10m"`
		WindDir10m    float64 `json:"wind_direction_10m"`
		WeatherCode   int     `json:"weather_code"`
		RelativeHum2m float64 `json:"relative_humidity_2m"`
	} `json:"current"`
	Hourly struct {
		Time        []string  `json:"time"`
		WindSpd250  []float64 `json:"wind_speed_250hPa"`
		WindDir250  []float64 `json:"wind_direction_250hPa"`
		Temp250     []float64 `json:"temperature_250hPa"`
	} `json:"hourly"`
}

// FetchRouteWeather fetches live METAR/TAF for origin & destination and 250 hPa winds aloft concurrently.
func (c *WeatherClient) FetchRouteWeather(ctx context.Context, origin, dest Airport) (StationWeather, StationWeather, CruiseWind) {
	var origWx, destWx StationWeather
	var cruiseWx CruiseWind
	var wg sync.WaitGroup

	wg.Add(3)
	go func() {
		defer wg.Done()
		origWx = c.fetchStation(ctx, origin)
	}()
	go func() {
		defer wg.Done()
		destWx = c.fetchStation(ctx, dest)
	}()
	go func() {
		defer wg.Done()
		midLat, midLon := GreatCircleMidpoint(origin.Lat, origin.Lon, dest.Lat, dest.Lon)
		cruiseWx = c.fetchCruiseWind(ctx, midLat, midLon)
	}()

	wg.Wait()
	return origWx, destWx, cruiseWx
}

func (c *WeatherClient) fetchStation(ctx context.Context, ap Airport) StationWeather {
	c.mu.RLock()
	if item, ok := c.metarCache[ap.ICAO]; ok && time.Now().Before(item.expiresAt) {
		c.mu.RUnlock()
		return item.data
	}
	c.mu.RUnlock()

	wx, err := c.fetchAWCMetar(ctx, ap)
	if err != nil {
		wx = c.fetchOpenMeteoSurface(ctx, ap)
	} else {
		if taf, errTaf := c.fetchAWCTaf(ctx, ap.ICAO); errTaf == nil {
			wx.RawTAF = taf
		}
	}

	c.mu.Lock()
	c.metarCache[ap.ICAO] = cachedStation{data: wx, expiresAt: time.Now().Add(5 * time.Minute)}
	c.mu.Unlock()
	return wx
}

func (c *WeatherClient) fetchAWCMetar(ctx context.Context, ap Airport) (StationWeather, error) {
	url := fmt.Sprintf("https://aviationweather.gov/api/data/metar?ids=%s&format=json", ap.ICAO)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return StationWeather{}, err
	}
	req.Header.Set("User-Agent", "RFS-Dispatch-Go/2.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return StationWeather{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return StationWeather{}, fmt.Errorf("awc status %d", resp.StatusCode)
	}

	var list []awcMetar
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil || len(list) == 0 {
		return StationWeather{}, fmt.Errorf("no metar for %s", ap.ICAO)
	}

	m := list[0]
	wdir := 0
	wvar := false
	switch v := m.Wdir.(type) {
	case float64:
		wdir = int(math.Round(v))
	case string:
		if strings.EqualFold(v, "VRB") {
			wvar = true
		}
	}

	qnh := m.Altim
	if qnh < 500 {
		// Safety fallback if altimeter is missing
		qnh = 1013.25
	}

	visStr := fmt.Sprintf("%v", m.Visib)
	if visStr == "" || visStr == "<nil>" {
		visStr = "10+ km"
	}

	fltCat := m.FltCat
	if fltCat == "" {
		fltCat = "VFR"
	}

	wxUpper := strings.ToUpper(strings.TrimSpace(m.WxString))
	isWet := containsAny(wxUpper, "RA", "DZ", "SH", "TS", "SN", "GR", "GS", "PL", "UP")
	isConv := containsAny(wxUpper, "TS", "SQ") || containsAny(strings.ToUpper(m.RawOb), " CB", " TCU")

	da, isaDev := computeDensityAltitude(ap.ElevationFt, m.Temp, qnh)

	return StationWeather{
		ICAO:             ap.ICAO,
		Source:           "NOAA AWC METAR",
		RawMETAR:         m.RawOb,
		FlightCategory:   fltCat,
		TempC:            math.Round(m.Temp*10) / 10,
		DewpointC:        math.Round(m.Dewp*10) / 10,
		QNHhPa:           math.Round(qnh*10) / 10,
		WindDirDeg:       wdir,
		WindVariable:     wvar,
		WindSpeedKt:      m.Wspd,
		WindGustKt:       m.Wgst,
		Visibility:       visStr,
		WeatherPhenomena: strings.TrimSpace(m.WxString),
		IsWet:            isWet,
		IsConvective:     isConv,
		DensityAltFt:     da,
		ISADevC:          isaDev,
		ObservedAt:       m.ReportTime,
	}, nil
}

func (c *WeatherClient) fetchAWCTaf(ctx context.Context, icao string) (string, error) {
	url := fmt.Sprintf("https://aviationweather.gov/api/data/taf?ids=%s&format=json", icao)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "RFS-Dispatch-Go/2.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("taf status %d", resp.StatusCode)
	}
	var list []awcTaf
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil || len(list) == 0 {
		return "", fmt.Errorf("no taf")
	}
	return list[0].RawTAF, nil
}

func (c *WeatherClient) fetchOpenMeteoSurface(ctx context.Context, ap Airport) StationWeather {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m,pressure_msl,wind_speed_10m,wind_direction_10m,weather_code,relative_humidity_2m&wind_speed_unit=kn",
		ap.Lat, ap.Lon,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err == nil {
		resp, errDo := c.httpClient.Do(req)
		if errDo == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var om openMeteoResp
				if json.NewDecoder(resp.Body).Decode(&om) == nil {
					qnh := om.Current.PressureMSL
					if qnh < 800 {
						qnh = 1013.25
					}
					wdir := int(math.Round(om.Current.WindDir10m))
					wspd := int(math.Round(om.Current.WindSpeed10m))
					isWet := om.Current.WeatherCode >= 51
					isConv := om.Current.WeatherCode >= 95
					fltCat := "VFR"
					if om.Current.WeatherCode >= 45 && om.Current.WeatherCode <= 48 {
						fltCat = "IFR"
					} else if isWet {
						fltCat = "MVFR"
					}
					dewp := om.Current.Temp2m - ((100.0 - om.Current.RelativeHum2m) / 5.0)
					da, isaDev := computeDensityAltitude(ap.ElevationFt, om.Current.Temp2m, qnh)
					raw := fmt.Sprintf("SYNTH %s %03d%02dKT %02d/%02d Q%04d (Open-Meteo)",
						ap.ICAO, wdir, wspd, int(math.Round(om.Current.Temp2m)), int(math.Round(dewp)), int(math.Round(qnh)))

					return StationWeather{
						ICAO:           ap.ICAO,
						Source:         "Open-Meteo Live",
						RawMETAR:       raw,
						FlightCategory: fltCat,
						TempC:          math.Round(om.Current.Temp2m*10) / 10,
						DewpointC:      math.Round(dewp*10) / 10,
						QNHhPa:         math.Round(qnh*10) / 10,
						WindDirDeg:     wdir,
						WindSpeedKt:    wspd,
						Visibility:     "10+ km",
						IsWet:          isWet,
						IsConvective:   isConv,
						DensityAltFt:   da,
						ISADevC:        isaDev,
						ObservedAt:     om.Current.Time,
					}
				}
			}
		}
	}

	// Offline ISA fallback
	da, isaDev := computeDensityAltitude(ap.ElevationFt, 15.0, 1013.25)
	return StationWeather{
		ICAO:           ap.ICAO,
		Source:         "ISA Fallback",
		RawMETAR:       fmt.Sprintf("%s ISA 15/10 Q1013 CALM", ap.ICAO),
		FlightCategory: "VFR",
		TempC:          15.0,
		DewpointC:      10.0,
		QNHhPa:         1013.25,
		WindDirDeg:     0,
		WindSpeedKt:    0,
		Visibility:     "10+ km",
		DensityAltFt:   da,
		ISADevC:        isaDev,
		ObservedAt:     time.Now().UTC().Format(time.RFC3339),
	}
}

func (c *WeatherClient) fetchCruiseWind(ctx context.Context, midLat, midLon float64) CruiseWind {
	key := fmt.Sprintf("%.1f,%.1f", midLat, midLon)
	c.mu.RLock()
	if item, ok := c.aloftCache[key]; ok && time.Now().Before(item.expiresAt) {
		c.mu.RUnlock()
		return item.data
	}
	c.mu.RUnlock()

	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&hourly=wind_speed_250hPa,wind_direction_250hPa,temperature_250hPa&forecast_days=1&wind_speed_unit=kn",
		midLat, midLon,
	)

	res := CruiseWind{
		Source:      "ISA Aloft Fallback",
		MidLat:      math.Round(midLat*100) / 100,
		MidLon:      math.Round(midLon*100) / 100,
		WindDirDeg:  270,
		WindSpeedKt: 25,
		TempC:       -52.0,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err == nil {
		resp, errDo := c.httpClient.Do(req)
		if errDo == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var om openMeteoResp
				if json.NewDecoder(resp.Body).Decode(&om) == nil && len(om.Hourly.WindSpd250) > 0 {
					hourIdx := time.Now().UTC().Hour()
					if hourIdx >= len(om.Hourly.WindSpd250) {
						hourIdx = 0
					}
					res.Source = "Open-Meteo 250 hPa (~FL340)"
					res.WindSpeedKt = int(math.Round(om.Hourly.WindSpd250[hourIdx]))
					if hourIdx < len(om.Hourly.WindDir250) {
						res.WindDirDeg = int(math.Round(om.Hourly.WindDir250[hourIdx]))
					}
					if hourIdx < len(om.Hourly.Temp250) {
						res.TempC = math.Round(om.Hourly.Temp250[hourIdx]*10) / 10
					}
				}
			}
		}
	}

	c.mu.Lock()
	c.aloftCache[key] = cachedAloft{data: res, expiresAt: time.Now().Add(10 * time.Minute)}
	c.mu.Unlock()
	return res
}

func computeDensityAltitude(elevFt int, tempC, qnhHpa float64) (int, int) {
	// Pressure Altitude = Field Elev + (1013.25 - QNH) * 30
	pa := float64(elevFt) + (1013.25-qnhHpa)*30.0
	// ISA Temp at elevation = 15 - 2 * (elevFt / 1000)
	isaTemp := 15.0 - 1.98*(float64(elevFt)/1000.0)
	isaDev := tempC - isaTemp
	// Density Altitude = PA + 120 * (OAT - ISA)
	da := pa + 120.0*isaDev
	return int(math.Round(da)), int(math.Round(isaDev))
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
