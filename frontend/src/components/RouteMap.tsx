"use client";

import { useEffect, useRef } from "react";
import L from "leaflet";
import "leaflet/dist/leaflet.css";
import type { BriefingResponse } from "@/types/aviation";

interface RouteMapProps {
  briefing: BriefingResponse;
  todNM: number;
}

function toRad(deg: number) {
  return (deg * Math.PI) / 180;
}
function toDeg(rad: number) {
  return (rad * 180) / Math.PI;
}

/**
 * Sample N points along the true spherical Great-Circle path between two lat/lon coords.
 */
function sampleGreatCircle(
  lat1: number,
  lon1: number,
  lat2: number,
  lon2: number,
  segments = 64
): [number, number][] {
  const p1 = toRad(lat1);
  const l1 = toRad(lon1);
  const p2 = toRad(lat2);
  const l2 = toRad(lon2);

  const d =
    2 *
    Math.asin(
      Math.sqrt(
        Math.sin((p2 - p1) / 2) ** 2 +
          Math.cos(p1) * Math.cos(p2) * Math.sin((l2 - l1) / 2) ** 2
      )
    );

  if (d < 1e-6) return [[lat1, lon1], [lat2, lon2]];

  const pts: [number, number][] = [];
  for (let i = 0; i <= segments; i++) {
    const f = i / segments;
    const A = Math.sin((1 - f) * d) / Math.sin(d);
    const B = Math.sin(f * d) / Math.sin(d);
    const x = A * Math.cos(p1) * Math.cos(l1) + B * Math.cos(p2) * Math.cos(l2);
    const y = A * Math.cos(p1) * Math.sin(l1) + B * Math.cos(p2) * Math.sin(l2);
    const z = A * Math.sin(p1) + B * Math.sin(p2);
    const lat = toDeg(Math.atan2(z, Math.sqrt(x * x + y * y)));
    const lon = toDeg(Math.atan2(y, x));
    pts.push([lat, lon]);
  }
  return pts;
}

export default function RouteMap({ briefing, todNM }: RouteMapProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const mapRef = useRef<L.Map | null>(null);

  useEffect(() => {
    if (!containerRef.current) return;

    if (mapRef.current) {
      mapRef.current.remove();
      mapRef.current = null;
    }

    const { origin, destination, route, cruiseWind } = briefing;
    const gcPoints = sampleGreatCircle(origin.lat, origin.lon, destination.lat, destination.lon, 64);

    const map = L.map(containerRef.current, {
      zoomControl: true,
      attributionControl: false,
      scrollWheelZoom: true,
      wheelPxPerZoomLevel: 80,
      wheelDebounceTime: 40,
    });
    mapRef.current = map;

    L.tileLayer(
      "https://server.arcgisonline.com/ArcGIS/rest/services/Canvas/World_Dark_Gray_Base/MapServer/tile/{z}/{y}/{x}",
      {
        maxZoom: 14,
        minZoom: 2,
      }
    ).addTo(map);

    L.tileLayer(
      "https://server.arcgisonline.com/ArcGIS/rest/services/Canvas/World_Dark_Gray_Reference/MapServer/tile/{z}/{y}/{x}",
      {
        maxZoom: 14,
        minZoom: 2,
        opacity: 0.72,
      }
    ).addTo(map);

    // Subtle outer glow casing + crisp SimBrief cyan flight path
    L.polyline(gcPoints, {
      color: "#0a84ff",
      weight: 6,
      opacity: 0.22,
      lineCap: "round",
    }).addTo(map);

    L.polyline(gcPoints, {
      color: "#38bdf8",
      weight: 2.5,
      opacity: 0.95,
      dashArray: "7 5",
      lineCap: "round",
    }).addTo(map);

    // Helper for SimBrief-style map badges
    const makeBadge = (html: string, className: string) =>
      L.divIcon({
        className: `simbrief-map-pin ${className}`,
        html,
        iconSize: [0, 0],
      });

    // Origin DEP Marker
    L.marker([origin.lat, origin.lon], {
      icon: makeBadge(
        `<div class="pin-dot pin-dep"></div><div class="pin-label"><span class="pin-code">${origin.icao}</span><span class="pin-sub">DEP · ${origin.iata}</span></div>`,
        "pin-wrap"
      ),
    }).addTo(map);

    // Destination ARR Marker
    L.marker([destination.lat, destination.lon], {
      icon: makeBadge(
        `<div class="pin-dot pin-arr"></div><div class="pin-label"><span class="pin-code">${destination.icao}</span><span class="pin-sub">ARR · ${destination.iata}</span></div>`,
        "pin-wrap"
      ),
    }).addTo(map);

    // TOC Marker (~14% along route)
    const tocIdx = Math.max(2, Math.min(gcPoints.length - 4, Math.round(gcPoints.length * 0.15)));
    L.marker(gcPoints[tocIdx], {
      icon: makeBadge(
        `<div class="pin-wpt"></div><div class="pin-mini">TOC · FL${route.cruise.initialFL}</div>`,
        "pin-wrap-mini"
      ),
    }).addTo(map);

    // TOD Marker (exact todNM before destination along geodesic)
    const todFrac = Math.max(0.06, Math.min(0.45, todNM / Math.max(1, route.distanceNM)));
    const todIdx = Math.max(
      tocIdx + 2,
      Math.min(gcPoints.length - 2, Math.round(gcPoints.length * (1 - todFrac)))
    );
    L.marker(gcPoints[todIdx], {
      icon: makeBadge(
        `<div class="pin-wpt pin-wpt-tod"></div><div class="pin-mini pin-mini-tod">TOD · ${todNM} NM</div>`,
        "pin-wrap-mini"
      ),
    }).addTo(map);

    // Midpoint Wind Marker
    const midIdx = Math.floor(gcPoints.length / 2);
    L.marker(gcPoints[midIdx], {
      icon: makeBadge(
        `<div class="pin-wind"><span>${String(cruiseWind.windDirDeg).padStart(3, "0")}°/${cruiseWind.windSpeedKt}kt</span></div>`,
        "pin-wrap-wind"
      ),
    }).addTo(map);

    const bounds = L.latLngBounds(gcPoints);
    map.fitBounds(bounds, { padding: [52, 52], maxZoom: 7 });

    return () => {
      map.remove();
      mapRef.current = null;
    };
  }, [briefing, todNM]);

  return (
    <div className="route-map-shell">
      <div ref={containerRef} className="route-map-canvas" />
      <div className="route-map-legend mono">
        <span className="legend-item">
          <i className="leg-dot leg-dep" /> DEP {briefing.origin.icao}
        </span>
        <span className="legend-item">
          <i className="leg-dot leg-toc" /> TOC FL{briefing.route.cruise.initialFL}
        </span>
        <span className="legend-item">
          <i className="leg-dot leg-tod" /> TOD {todNM} NM
        </span>
        <span className="legend-item">
          <i className="leg-dot leg-arr" /> ARR {briefing.destination.icao}
        </span>
      </div>
    </div>
  );
}
