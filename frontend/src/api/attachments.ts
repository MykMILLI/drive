import * as files from "./files";
import { createURL, fetchURL, StatusError } from "./utils";
import { safeName, uniqueName } from "@/utils/attachNames";

export { linkFor, sizeLabel } from "@/utils/attachNames";

/**
 * Files attached to meetings and projects live in the person's own Drive, in a
 * folder named for the meeting or project, so they can be browsed, shared and
 * found by Mavae like any other file.
 */

export interface DriveEntry {
  name: string;
  path: string;
  isDir: boolean;
  size: number;
  modified: string;
}

const clean = (p: string) => ("/" + p.replace(/^\/+/, "")).replace(/\/{2,}/g, "/");
const asDir = (p: string) => clean(p).replace(/\/*$/, "/");

/** Folders and files in a Drive folder, folders first. */
export async function listDir(path: string): Promise<DriveEntry[]> {
  const res = await files.fetch(asDir(path));
  const base = asDir(path);
  return (res.items || [])
    .map((i: any) => ({
      name: i.name as string,
      path: clean(i.path || `${base}${i.name}`),
      isDir: !!i.isDir,
      size: Number(i.size) || 0,
      modified: String(i.modified || ""),
    }))
    .sort((a: DriveEntry, b: DriveEntry) => Number(b.isDir) - Number(a.isDir) || a.name.localeCompare(b.name, undefined, { numeric: true }));
}

/** Makes the folder (and its parents) if it is not there yet. */
export async function ensureDir(path: string) {
  const parts = clean(path).split("/").filter(Boolean);
  let cur = "";
  for (const p of parts) {
    cur += "/" + p;
    try {
      await files.post(cur + "/");
    } catch (e) {
      const already = e instanceof Error && /409|exist/i.test(e.message);
      if (!already && !(e instanceof StatusError && (e.status === 409 || e.status === 404))) throw e;
    }
  }
}

async function takenIn(dir: string): Promise<string[]> {
  try {
    return (await listDir(dir)).map((e) => e.name);
  } catch (e) {
    return [];
  }
}

/** Saves a file into a Drive folder, never replacing one that is there. Returns the Drive path. */
export async function upload(dir: string, file: File | Blob, name?: string): Promise<string> {
  await ensureDir(dir);
  const wanted = safeName(name || (file as File).name || "file");
  const finalName = uniqueName(wanted, await takenIn(dir));
  const path = asDir(dir) + finalName;
  await files.post(path, file, false);
  return path;
}

/** Writes a new note or text file. Returns the Drive path. */
export async function createText(dir: string, title: string, text: string): Promise<string> {
  const base = safeName(title);
  const name = /\.[a-z0-9]{1,5}$/i.test(base) ? base : `${base}.md`;
  return upload(dir, new Blob([text], { type: "text/plain" }), name);
}

export function rawUrl(path: string, inline = true): string {
  return createURL("api/raw" + clean(path), inline ? { inline: "true" } : {});
}

export async function readBuffer(path: string): Promise<ArrayBuffer> {
  const res = await fetchURL(`/api/raw${encodeURI(clean(path))}`, {});
  return res.arrayBuffer();
}

export async function readText(path: string, max = 400_000): Promise<{ text: string; truncated: boolean }> {
  const buf = await readBuffer(path);
  const bytes = new Uint8Array(buf);
  const truncated = bytes.length > max;
  return { text: new TextDecoder("utf-8").decode(truncated ? bytes.subarray(0, max) : bytes), truncated };
}

