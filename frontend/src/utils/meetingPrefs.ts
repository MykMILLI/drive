import type { MeetingTheme } from "@/types/meetings";

// Per-person conveniences only; the page works the same without storage.
export function readPref(key: string, fallback: string): string {
  try {
    return localStorage.getItem(key) || fallback;
  } catch {
    return fallback;
  }
}

export function writePref(key: string, value: string) {
  try {
    localStorage.setItem(key, value);
  } catch {
    /* private mode */
  }
}

export const THEMES: { id: MeetingTheme; label: string }[] = [
  { id: "millitop", label: "MILLITOP" },
  { id: "cdm", label: "CDM" },
  { id: "light", label: "Light" },
];

export function readTheme(): MeetingTheme {
  const t = readPref("mr-theme", "millitop");
  return t === "cdm" || t === "light" ? t : "millitop";
}
