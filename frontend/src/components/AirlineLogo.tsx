"use client";

interface AirlineBrand {
  bg: string;
  fg: string;
  accent: string;
  code: string;
}

const AIRLINE_BRANDS: Record<string, AirlineBrand> = {
  gol: { bg: "#FF5A00", fg: "#FFFFFF", accent: "#FFB380", code: "G3" },
  latam: { bg: "#1B0088", fg: "#FFFFFF", accent: "#E8114B", code: "LA" },
  azul: { bg: "#0072CE", fg: "#FFFFFF", accent: "#5BC2E7", code: "AD" },
  "tap air portugal": { bg: "#007A33", fg: "#FFFFFF", accent: "#DA291C", code: "TP" },
  "american airlines": { bg: "#0078D2", fg: "#FFFFFF", accent: "#C8102E", code: "AA" },
  "united airlines": { bg: "#005DAA", fg: "#FFFFFF", accent: "#66B2FF", code: "UA" },
  "delta air lines": { bg: "#003366", fg: "#FFFFFF", accent: "#E01933", code: "DL" },
  iberia: { bg: "#D7192D", fg: "#FFFFFF", accent: "#F9B000", code: "IB" },
  "air france": { bg: "#002157", fg: "#FFFFFF", accent: "#ED2939", code: "AF" },
  klm: { bg: "#00A1DE", fg: "#FFFFFF", accent: "#FFFFFF", code: "KL" },
  lufthansa: { bg: "#05164D", fg: "#FFB900", accent: "#FFB900", code: "LH" },
  "british airways": { bg: "#075AAA", fg: "#FFFFFF", accent: "#EB2226", code: "BA" },
  swiss: { bg: "#DC0018", fg: "#FFFFFF", accent: "#FFFFFF", code: "LX" },
  "ita airways": { bg: "#00338D", fg: "#FFFFFF", accent: "#009246", code: "AZ" },
  "qatar airways": { bg: "#5C0632", fg: "#FFFFFF", accent: "#D4AF37", code: "QR" },
  emirates: { bg: "#D71921", fg: "#FFFFFF", accent: "#F5D08A", code: "EK" },
  "turkish airlines": { bg: "#C70A0C", fg: "#FFFFFF", accent: "#FFFFFF", code: "TK" },
  "aerolíneas argentinas": { bg: "#0081C6", fg: "#FFFFFF", accent: "#74ACDF", code: "AR" },
  "aerolineas argentinas": { bg: "#0081C6", fg: "#FFFFFF", accent: "#74ACDF", code: "AR" },
  "copa airlines": { bg: "#00529B", fg: "#FFFFFF", accent: "#F2A900", code: "CM" },
  avianca: { bg: "#DA291C", fg: "#FFFFFF", accent: "#FF8A80", code: "AV" },
  "sky airline": { bg: "#009B93", fg: "#FFFFFF", accent: "#76E5DC", code: "H2" },
  jetsmart: { bg: "#003865", fg: "#FFFFFF", accent: "#E4002B", code: "JA" },
};

function resolveBrand(airline: string): AirlineBrand {
  const key = airline.trim().toLowerCase();
  if (AIRLINE_BRANDS[key]) return AIRLINE_BRANDS[key];
  for (const [k, v] of Object.entries(AIRLINE_BRANDS)) {
    if (key.includes(k) || k.includes(key)) return v;
  }
  const letters = airline
    .trim()
    .replace(/[^a-zA-Z0-9]/g, "")
    .slice(0, 2)
    .toUpperCase();
  return { bg: "#232730", fg: "#F4F5F7", accent: "#38BDF8", code: letters || "AI" };
}

interface AirlineLogoProps {
  airline: string;
  size?: number;
}

/**
 * Stylized airline tailfin/emblem badge for visual polish next to airline names.
 */
export function AirlineLogo({ airline, size = 20 }: AirlineLogoProps) {
  if (!airline.trim()) return null;
  const brand = resolveBrand(airline);
  const key = airline.trim().toLowerCase();

  return (
    <span
      className="airline-logo-badge"
      title={airline}
      aria-hidden="true"
      style={{
        width: size,
        height: size,
        backgroundColor: brand.bg,
        borderRadius: Math.max(4, Math.round(size * 0.24)),
      }}
    >
      <svg viewBox="0 0 24 24" width={size} height={size}>
        {/* Stylized tailfin / emblem motif per carrier */}
        {key.includes("swiss") ? (
          <>
            <rect x="10" y="5" width="4" height="14" rx="0.8" fill={brand.fg} />
            <rect x="5" y="10" width="14" height="4" rx="0.8" fill={brand.fg} />
          </>
        ) : key.includes("delta") ? (
          <>
            <polygon points="12,4 20,19 4,19" fill={brand.accent} />
            <polygon points="12,11 16.5,19 7.5,19" fill={brand.fg} opacity="0.25" />
          </>
        ) : key.includes("gol") ? (
          <>
            <circle cx="9.5" cy="12" r="4.5" fill="none" stroke={brand.fg} strokeWidth="2.4" />
            <circle cx="15" cy="12" r="4.5" fill="none" stroke={brand.accent} strokeWidth="2.2" />
          </>
        ) : key.includes("latam") ? (
          <>
            <polygon points="5,18 11,5 15,5 9,18" fill={brand.fg} />
            <polygon points="12,18 16,9 20,9 16,18" fill={brand.accent} />
          </>
        ) : key.includes("azul") ? (
          <>
            <rect x="5" y="6" width="5" height="5" rx="1" fill={brand.accent} />
            <rect x="11" y="6" width="8" height="5" rx="1" fill={brand.fg} />
            <rect x="8" y="12.5" width="6" height="5.5" rx="1" fill={brand.fg} opacity="0.85" />
            <rect x="15" y="12.5" width="4" height="4" rx="1" fill="#30D158" />
          </>
        ) : key.includes("tap") ? (
          <>
            <polygon points="4,18 11,5 14,5 9,18" fill={brand.fg} />
            <polygon points="12,18 16,8 20,8 17,18" fill={brand.accent} />
          </>
        ) : key.includes("air france") ? (
          <>
            <polygon points="10,18 16,5 20,5 14,18" fill={brand.accent} />
            <polygon points="5,18 9,10 11.5,10 7.5,18" fill={brand.fg} opacity="0.85" />
          </>
        ) : key.includes("lufthansa") ? (
          <>
            <circle cx="12" cy="12" r="7.5" fill="none" stroke={brand.fg} strokeWidth="1.8" />
            <path d="M7 13.5 L17 9.5 L12 13 L15 15 Z" fill={brand.fg} />
          </>
        ) : (
          <>
            <path d="M4 18 L18 6 L20 6 L12 18 Z" fill={brand.accent} opacity="0.35" />
            <text
              x="12"
              y="15.5"
              textAnchor="middle"
              fill={brand.fg}
              fontSize="9.5"
              fontWeight="700"
              fontFamily="ui-monospace, SFMono-Regular, monospace"
            >
              {brand.code}
            </text>
          </>
        )}
      </svg>
    </span>
  );
}
