import { fetchURL } from "./utils";

/** The Drive calendar: video meetings, Home Hub, and calendars added by link. */

export interface CalEvent {
  id: string;
  title: string;
  start: string;
  end: string;
  allDay: boolean;
  source: string;
  color: string;
  location?: string;
  callId?: string;
  hosting?: boolean;
}
export interface CalFeed {
  id: string;
  name: string;
  url: string;
  color: string;
}
export interface CalSources {
  hub: boolean;
  feeds: CalFeed[];
}

/** Dates are YYYY-MM-DD (inclusive). */
export async function events(
  start: string,
  end: string
): Promise<{ events: CalEvent[]; notes: string[] }> {
  const res = await fetchURL(
    `/api/calendar/events?${new URLSearchParams({ start, end })}`,
    {}
  );
  return (await res.json()) as { events: CalEvent[]; notes: string[] };
}

export async function sources(): Promise<CalSources> {
  return (await (
    await fetchURL("/api/calendar/sources", {})
  ).json()) as CalSources;
}

export async function setHub(hub: boolean): Promise<CalSources> {
  const res = await fetchURL("/api/calendar/hub", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ hub }),
  });
  return (await res.json()) as CalSources;
}

export async function addFeed(input: {
  name: string;
  url: string;
  color?: string;
}): Promise<CalSources & { error?: string }> {
  const res = await fetchURL("/api/calendar/feeds", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
  return (await res.json()) as CalSources & { error?: string };
}

export async function removeFeed(id: string): Promise<CalSources> {
  const res = await fetchURL(`/api/calendar/feeds/${id}`, {
    method: "DELETE",
  });
  return (await res.json()) as CalSources;
}
