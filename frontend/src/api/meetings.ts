import * as files from "./files";
import { fetchURL, StatusError } from "./utils";
import type { Contact, Meeting } from "@/types/meetings";
import { mavaeBrief, normalizeMeeting } from "@/utils/meetingLogic";

// Meetings are plain JSON files in the person's own Drive, so they are theirs
// to keep, back up and share, and Mavae can read them like any other file.
const DIR = "/Meetings/";
const CONTACTS = `${DIR}contacts.json`;

const isMissing = (e: unknown) =>
  e instanceof StatusError && (e.status === 404 || e.status === 409);

let dirReady = false;

async function ensureDir() {
  if (dirReady) return;
  try {
    await files.post(DIR);
  } catch (e) {
    // Already there is fine. (The upload helper reports it as Error("409").)
    const already = e instanceof Error && /409|exist/i.test(e.message);
    if (!already && !isMissing(e)) throw e;
  }
  dirReady = true;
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
  const blob = new Blob([JSON.stringify(value, null, 2)], {
    type: "application/json",
  });
  await files.post(path, blob, true);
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
  const all = await Promise.all(names.map((n) => readJSON<unknown>(`${DIR}${n}`)));
  return all
    .map((raw) => normalizeMeeting(raw))
    .filter((m): m is Meeting => !!m)
    .sort((a, b) => b.updatedAt - a.updatedAt);
}

export async function get(id: string): Promise<Meeting | null> {
  return normalizeMeeting(await readJSON<unknown>(`${DIR}${id}.json`));
}

export async function save(m: Meeting): Promise<void> {
  m.updatedAt = Date.now();
  await writeJSON(`${DIR}${m.id}.json`, m);
  // A small plain summary for Mavae (no email addresses). Best effort: the
  // meeting itself is already saved, so a failure here must not fail the save.
  try {
    await ensureDir();
    const brief = new Blob([JSON.stringify(mavaeBrief(m))], { type: "text/plain" });
    await files.post(`${DIR}${m.id}.brief.txt`, brief, true);
  } catch {
    /* Mavae just won't see this change until the next save */
  }
}

export async function remove(id: string): Promise<void> {
  await files.remove(`${DIR}${id}.json`);
  try {
    await files.remove(`${DIR}${id}.brief.txt`);
  } catch {
    /* no summary to remove */
  }
}

export async function loadContacts(): Promise<Contact[]> {
  const c = await readJSON<Contact[]>(CONTACTS);
  return Array.isArray(c) ? c : [];
}

export async function saveContacts(book: Contact[]): Promise<void> {
  await writeJSON(CONTACTS, book);
}
