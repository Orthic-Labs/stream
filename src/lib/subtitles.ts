// Netflix-grade subtitle preferences, language matching, and presentation presets.
import type { ExternalSubtitle, Track } from "./api";

export type SubtitleSize = "small" | "medium" | "large" | "xlarge";
export type SubtitleStyle = "drop-shadow" | "translucent-box" | "high-contrast-box";
export type SubtitlePosition = "low" | "standard" | "raised";

export const SUBTITLE_SIZES: { id: SubtitleSize; label: string; scale: number }[] = [
  { id: "small", label: "S", scale: 0.85 },
  { id: "medium", label: "M", scale: 1.15 },
  { id: "large", label: "L", scale: 1.45 },
  { id: "xlarge", label: "XL", scale: 1.85 },
];

export const SUBTITLE_STYLES: { id: SubtitleStyle; label: string }[] = [
  { id: "drop-shadow", label: "Shadow" },
  { id: "translucent-box", label: "Box" },
  { id: "high-contrast-box", label: "High" },
];

export const SUBTITLE_POSITIONS: { id: SubtitlePosition; label: string; pos: number }[] = [
  { id: "low", label: "Low", pos: 97 },
  { id: "standard", label: "Standard", pos: 91 },
  { id: "raised", label: "Raised", pos: 82 },
];

export const scaleForSize = (size: SubtitleSize): number =>
  SUBTITLE_SIZES.find((s) => s.id === size)?.scale ?? 1.15;

export const posForPosition = (position: SubtitlePosition): number =>
  SUBTITLE_POSITIONS.find((p) => p.id === position)?.pos ?? 91;

const ISO3_TO_ISO2: Record<string, string> = {
  eng: "en",
  spa: "es",
  fre: "fr",
  fra: "fr",
  ger: "de",
  deu: "de",
  hin: "hi",
  jpn: "ja",
  kor: "ko",
  por: "pt",
  pob: "pt",
  ita: "it",
  ara: "ar",
  zho: "zh",
  chi: "zh",
  rus: "ru",
  nld: "nl",
  dut: "nl",
  pol: "pl",
  tur: "tr",
  swe: "sv",
  tam: "ta",
  tel: "te",
  mal: "ml",
  ben: "bn",
};

/** Normalize 2-letter, 3-letter, or BCP-47 language codes (e.g. `eng`, `en-US`) to a canonical base tag. */
export function normalizeLang(code?: string | null): string {
  if (!code) return "";
  const base = code.trim().toLowerCase().split(/[-_]/)[0] ?? "";
  if (!base || base === "und" || base === "unknown") return "";
  return ISO3_TO_ISO2[base] ?? base;
}

const DISPLAY_LANG = new Intl.DisplayNames(["en"], { type: "language" });

export function languageLabel(code?: string | null): string {
  const norm = normalizeLang(code);
  if (!norm) return code?.trim() || "Unknown";
  try {
    return DISPLAY_LANG.of(norm) ?? norm;
  } catch {
    return norm;
  }
}

export type SubtitlePick =
  | { kind: "off" }
  | { kind: "embedded"; track: Track }
  | { kind: "external"; subtitle: ExternalSubtitle };

/**
 * Pick the best subtitle track for `prefLang`:
 * - `"off"` or empty explicitly keeps subtitles off.
 * - Otherwise prefers a matching embedded track first, then the first matching external add-on subtitle.
 * - Returns `null` when nothing matches `prefLang`.
 */
export function pickPreferredSubtitle(
  prefLang: string,
  embedded: readonly Track[],
  external: readonly ExternalSubtitle[],
): SubtitlePick | null {
  const wanted = prefLang.trim().toLowerCase();
  if (!wanted || wanted === "off") return { kind: "off" };
  const normWanted = normalizeLang(wanted);
  if (!normWanted) return null;

  const emb = embedded.find((t) => normalizeLang(t.lang) === normWanted);
  if (emb) return { kind: "embedded", track: emb };

  const ext = external.find((s) => normalizeLang(s.lang) === normWanted);
  if (ext) return { kind: "external", subtitle: ext };

  return null;
}

export function formatDelay(seconds: number): string {
  const rounded = Math.round(seconds * 10) / 10;
  if (Object.is(rounded, -0) || rounded === 0) return "0.0 s";
  return `${rounded > 0 ? "+" : ""}${rounded.toFixed(1)} s`;
}
