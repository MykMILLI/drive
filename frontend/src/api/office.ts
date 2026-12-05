import { fetchURL, removePrefix } from "./utils";

/** Word, Excel and PowerPoint in Drive (Collabora Online behind Drive). */

export interface OfficeSession {
  url: string;
  access_token: string;
  access_token_ttl: number;
  can_write: boolean;
  name: string;
}

export const OFFICE_EXTENSIONS = [
  ".docx",
  ".doc",
  ".odt",
  ".rtf",
  ".dotx",
  ".xlsx",
  ".xls",
  ".ods",
  ".xlsm",
  ".pptx",
  ".ppt",
  ".odp",
  ".ppsx",
];

export function isOfficeFile(name: string): boolean {
  const dot = name.lastIndexOf(".");
  return dot >= 0 && OFFICE_EXTENSIONS.includes(name.slice(dot).toLowerCase());
}

/** A blank document; `filesPath` is the /files/... address of the new file. Returns its path. */
export async function newDocument(
  filesPath: string,
  kind: "docx" | "xlsx" | "pptx"
): Promise<string> {
  const p = decodeURIComponent(removePrefix(filesPath));
  const res = await fetchURL(
    `/api/office/new?${new URLSearchParams({ path: p, kind })}`,
    { method: "POST" }
  );
  return ((await res.json()) as { path: string }).path;
}

export async function openDocument(filesPath: string): Promise<OfficeSession> {
  const p = decodeURIComponent(removePrefix(filesPath));
  const res = await fetchURL(
    `/api/office/open?${new URLSearchParams({ path: p })}`,
    {}
  );
  return (await res.json()) as OfficeSession;
}
