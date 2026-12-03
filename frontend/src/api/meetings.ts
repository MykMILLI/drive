import * as files from "./files";
import { fetchURL, StatusError } from "./utils";
import type { Contact, Meeting } from "@/types/meetings";

// Meetings are plain JSON files in the person's own Drive, so they are theirs
// to keep, back up and share, and Mavae can read them like any other file.
const DIR = "/Meetings/";
const CONTACTS = `${DIR}contacts.json`;

const isMissing = (e: unknown) =>
  e instanceof StatusError && (e.status === 404 || e.status === 409);

async function ensureDir() {
  try {
    await files.post(DIR);
  } catch (e) {
    // Already there (409) is fine.
    if (!isMissing(e)) throw e;
  }
}

async function readJSON<T>(path: string): Promise<T | null> {
  try {
    const res = await fetchURL(`/api/raw${encodeURI(path)}`, {});
    return JSON.parse(await res.text()) as T;
  } catch (e) {
    if (isMissing(e) || e instanceof SyntaxError) return null;
    throw e;
  }
}

async function writeJSON(path: string, value: unknown) {
  await ensureDir();
  await files.post(path, JSON.stringify(value, null, 2), true);
}

export async function list(): Promise<Meeting[]> {
  let names: string[] = [];
  try {
    const res = await fetchURL(`/api/resources${DIR}`, {});
    const dir = (await res.json()) as { items?: { name: string; isDir: boolean }[] };
    names = (dir.items || [])
      .filter((i) => !i.isDir && i.name.endsWith(".json") && i.name !== "contacts.json")
      .map((i) => i.name);
  } catch (e) {
    if (isMissing(e)) return [];
    throw e;
  }
  const all = await Promise.all(names.map((n) => readJSON<Meeting>(`${DIR}${n}`)));
  return all
    .filter((m): m is Meeting => !!m && typeof m.id === "string" && Array.isArray(m.items))
    .sort((a, b) => (b.date || "").localeCompare(a.date || "") || b.updatedAt - a.updatedAt);
}

export async function get(id: string): Promise<Meeting | null> {
  return readJSON<Meeting>(`${DIR}${id}.json`);
}

export async function save(m: Meeting): Promise<void> {
  m.updatedAt = Date.now();
  await writeJSON(`${DIR}${m.id}.json`, m);
}

export async function remove(id: string): Promise<void> {
  await files.remove(`${DIR}${id}.json`);
}

export async function loadContacts(): Promise<Contact[]> {
  const c = await readJSON<Contact[]>(CONTACTS);
  return Array.isArray(c) ? c : [];
}

export async function saveContacts(book: Contact[]): Promise<void> {
  await writeJSON(CONTACTS, book);
}
