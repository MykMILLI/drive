import { fetchURL } from "./utils";

/** Video meetings (self-hosted Jitsi, joined only through Drive). */

export interface Call {
  id: string;
  title: string;
  host: string;
  invitees: string[];
  start: string;
  end: string;
  instant: boolean;
  notes?: string;
  isHost: boolean;
}

export async function list(): Promise<Call[]> {
  const res = await fetchURL("/api/calls", {});
  return (await res.json()) as Call[];
}

export async function create(input: {
  title: string;
  instant?: boolean;
  start?: string;
  minutes?: number;
  invitees?: string[];
  notes?: string;
}): Promise<Call> {
  const res = await fetchURL("/api/calls", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
  return (await res.json()) as Call;
}

export async function remove(id: string): Promise<void> {
  await fetchURL(`/api/calls/${id}`, { method: "DELETE" });
}

/** The address that opens the meeting for this person (or why not yet). */
export async function join(
  id: string
): Promise<{ url?: string; error?: string }> {
  const res = await fetchURL(`/api/calls/${id}/join`, { method: "POST" });
  return (await res.json()) as { url?: string; error?: string };
}

export async function guestLink(
  id: string
): Promise<{ path: string; expires: string }> {
  const res = await fetchURL(`/api/calls/${id}/guest-link`, {
    method: "POST",
  });
  return (await res.json()) as { path: string; expires: string };
}

/** Public: what a guest link is for (no sign-in). */
export async function guestInfo(
  token: string
): Promise<{ title?: string; start?: string; host?: string; error?: string }> {
  const res = await fetch(`/api/calls/guest/${encodeURIComponent(token)}`);
  return (await res.json()) as { title?: string; error?: string };
}

/** Public: a guest gives a name and gets their address into the meeting. */
export async function guestJoin(
  token: string,
  name: string
): Promise<{ url?: string; error?: string }> {
  const res = await fetch(`/api/calls/guest/${encodeURIComponent(token)}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name }),
  });
  return (await res.json()) as { url?: string; error?: string };
}
