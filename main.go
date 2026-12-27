package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/pvmarcon/planner/internal/aviation"
)

type metaResponse struct {
	Airports []aviation.Airport  `json:"airports"`
	Aircraft []aviation.Aircraft `json:"aircraft"`
	Airlines []string            `json:"airlines"`
}

func main() {
	defaultPort := os.Getenv("PORT")
	if defaultPort == "" {
		defaultPort = "47381"
	}
	port := flag.String("port", defaultPort, "HTTP API port")
	flag.Parse()

	wxClient := aviation.NewWeatherClient()
	mux := http.NewServeMux()

	// GET /api/meta -> returns airport catalog, aircraft profiles, and airlines
	mux.HandleFunc("GET /api/meta", func(w http.ResponseWriter, r *http.Request) {
		airports := make([]aviation.Airport, 0, len(aviation.Airports))
		for _, a := range aviation.Airports {
			airports = append(airports, a)
		}
		sort.Slice(airports, func(i, j int) bool { return airports[i].ICAO < airports[j].ICAO })

		aircraft := make([]aviation.Aircraft, 0, len(aviation.AircraftProfiles))
		for _, ac := range aviation.AircraftProfiles {
			aircraft = append(aircraft, ac)
		}
		sort.Slice(aircraft, func(i, j int) bool {
			if aircraft[i].Category != aircraft[j].Category {
				return aircraft[i].Category < aircraft[j].Category
			}
			return aircraft[i].ID < aircraft[j].ID
		})

		writeJSON(w, http.StatusOK, metaResponse{
			Airports: airports,
			Aircraft: aircraft,
			Airlines: aviation.Airlines,
		})
	})

	// GET /api/briefing?origin=...&destination=...&aircraft=... (idempotent read/compute)
	mux.HandleFunc("GET /api/briefing", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		req := aviation.BriefingRequest{
			Origin:      q.Get("origin"),
			Destination: q.Get("destination"),
			Aircraft:    q.Get("aircraft"),
			Airline:     q.Get("airline"),
		}
		if v := q.Get("manualWindDir"); v != "" {
			if n, err := parseIntQuery(v); err == nil {
				req.ManualWindDir = &n
			}
		}
		if v := q.Get("manualWindSpeed"); v != "" {
			if n, err := parseIntQuery(v); err == nil {
				req.ManualWindSpeed = &n
			}
		}
		if v := q.Get("targetApproachAltFt"); v != "" {
			if n, err := parseIntQuery(v); err == nil {
				req.TargetApproachAltFt = n
			}
		}

		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		defer cancel()

		briefing, err := aviation.GenerateBriefing(ctx, wxClient, req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, briefing)
	})

	// POST /api/briefing -> fetches live NOAA METAR/TAF + Open-Meteo 250 hPa winds and computes OFP
	mux.HandleFunc("POST /api/briefing", func(w http.ResponseWriter, r *http.Request) {
		var req aviation.BriefingRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload JSON inválido."})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		defer cancel()

		briefing, err := aviation.GenerateBriefing(ctx, wxClient, req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, briefing)
	})

	// GET /api/health
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "engine": "rfs-dispatch-go"})
	})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})

	addr := ":" + *port
	log.Printf("RFS Dispatch Go API listening on http://localhost%s", addr)
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func parseIntQuery(s string) (int, error) {
	return strconv.Atoi(s)
}
