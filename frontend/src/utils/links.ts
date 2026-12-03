/**
 * Links attached to projects and meetings: web pages, documents and videos.
 * A link is a web address, or a file in this Drive written as a path
 * ("/Documents/plan.pdf"). Only http(s) addresses and Drive paths are kept,
 * so a pasted "javascript:" address can never be stored.
 */

export type LinkKind = "web" | "doc" | "video";

export interface AttachedLink {
  id: string;
  name: string;
  /** http(s) address, or a Drive route such as /files/Documents/plan.pdf */
  url: string;
  kind: LinkKind;
  at: number;
}

const VIDEO_EXT = /\.(mp4|m4v|mov|mkv|webm|avi|m3u8)$/i;
const DOC_EXT = /\.(pdf|docx?|xlsx?|pptx?|csv|txt|md|rtf|odt|ods|odp)$/i;
const VIDEO_HOST = /(^|\.)(youtube\.com|youtu\.be|vimeo\.com|loom\.com|twitch\.tv|wistia\.com)$/i;
const DOC_HOST = /^(docs|drive|sheets|slides)\.google\.com$|(^|\.)(sharepoint\.com|onedrive\.live\.com|dropbox\.com|notion\.so|box\.com)$/i;

export const KIND_LABEL: Record<LinkKind, string> = { web: "Web link", doc: "Document", video: "Video" };
export const KIND_ICON: Record<LinkKind, string> = { web: "🔗", doc: "📄", video: "🎬" };

/** Guess what a link points at from its address. */
export function linkKind(url: string): LinkKind {
  let host = "";
  let path = url;
  try {
    const u = new URL(url, "https://drive.invalid");
    host = u.hostname;
    path = decodeURIComponent(u.pathname);
  } catch (e) {
    /* keep the raw text */
  }
  if (VIDEO_EXT.test(path) || VIDEO_HOST.test(host)) return "video";
  if (DOC_EXT.test(path) || DOC_HOST.test(host)) return "doc";
  return "web";
}

/** Reads what a person typed or pasted. Returns null when it is not a usable link. */
export function parseLink(raw: string, name = "", kind?: LinkKind): Omit<AttachedLink, "id" | "at"> | null {
  const text = (raw || "").trim();
  if (!text || text.length > 2000 || /[\u0000-\u001f]/.test(text)) return null;
  if (text.startsWith("//") || text.includes("\\")) return null;
  let url: string;
  if (/^(drive:)?\/(?!\/)/i.test(text) || /^drive:/i.test(text)) {
    // A file in this Drive, written as a path.
    const path = text.replace(/^drive:/i, "").replace(/^\/+/, "");
    if (!path || path.split("/").some((s) => s === ".." || s === ".")) return null;
    url = "/files/" + path.split("/").map((s) => encodeURIComponent(decodeSafe(s))).join("/");
  } else {
    const withScheme = /^[a-z][a-z0-9+.-]*:\/\//i.test(text) ? text : "https://" + text;
    try {
      const u = new URL(withScheme);
      if (u.protocol !== "http:" && u.protocol !== "https:") return null;
      if (!u.hostname.includes(".") && u.hostname !== "localhost") return null;
      url = u.href;
    } catch (e) {
      return null;
    }
  }
  const label = name.trim().slice(0, 120) || defaultName(url);
  return { name: label, url, kind: kind || linkKind(url) };
}

function decodeSafe(s: string): string {
  try {
    return decodeURIComponent(s);
  } catch (e) {
    return s;
  }
}

function defaultName(url: string): string {
  if (url.startsWith("/files/")) return decodeSafe(url.split("/").filter(Boolean).pop() || "Drive file");
  try {
    const u = new URL(url);
    const last = decodeSafe(u.pathname.split("/").filter(Boolean).pop() || "");
    return DOC_EXT.test(last) || VIDEO_EXT.test(last) ? last : u.hostname.replace(/^www\./, "");
  } catch (e) {
    return url;
  }
}

/** Is this one of this Drive's own files (opened inside the app)? */
export const isDriveLink = (url: string) => url.startsWith("/files/");

/** Reads a stored list, dropping anything unusable. Old project links (no kind) get one. */
export function normalizeLinks(raw: unknown): AttachedLink[] {
  if (!Array.isArray(raw)) return [];
  const out: AttachedLink[] = [];
  raw.forEach((r: any, n: number) => {
    const url = typeof r?.url === "string" ? r.url : "";
    const ok = isDriveLink(url) || /^https?:\/\//i.test(url);
    if (!ok) return;
    const kind: LinkKind = r.kind === "doc" || r.kind === "video" || r.kind === "web" ? r.kind : linkKind(url);
    out.push({
      id: typeof r.id === "string" && r.id ? r.id : `l${n}`,
      name: (typeof r.name === "string" && r.name.trim()) || defaultName(url),
      url,
      kind,
      at: typeof r.at === "number" ? r.at : 0,
    });
  });
  return out;
}

/** Same links, no duplicates by address, first one kept. */
export function mergeLinks(a: AttachedLink[], b: AttachedLink[]): AttachedLink[] {
  const seen = new Set(a.map((l) => l.url));
  return [...a, ...b.filter((l) => !seen.has(l.url) && seen.add(l.url))];
}
