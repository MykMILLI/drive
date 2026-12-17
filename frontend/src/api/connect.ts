import { fetchJSON, fetchURL } from "./utils";

/** Settings > Connect apps: other apps reaching Drive, and other calendars reaching in. */

export type PasswordScope = "files" | "calendar" | "all";

export interface AppPassword {
  id: string;
  name: string;
  scope: PasswordScope;
  createdAt: string;
  lastUsed?: string;
}

export interface LinkedAccount {
  id: string;
  name: string;
  url: string;
  username: string;
  color: string;
  calendars: string[];
}

export interface ConnectInfo {
  /** The name to type into the app. */
  username: string;
  webdav: string;
  caldav: string;
  passwords: AppPassword[];
  accounts: LinkedAccount[];
  feed: { createdAt: string } | null;
}

export function info() {
  return fetchJSON<ConnectInfo>("/api/connect");
}

/** The secret is shown once; Drive keeps only a digest of it. */
export function createPassword(name: string, scope: PasswordScope) {
  return fetchJSON<{ secret?: string; password?: AppPassword; error?: string }>(
    "/api/connect/passwords",
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name, scope }),
    }
  );
}

export async function revokePassword(id: string) {
  await fetchURL(`/api/connect/passwords/${encodeURIComponent(id)}`, {
    method: "DELETE",
  });
}

export function createSubscription() {
  return fetchJSON<{ url: string; webcal: string }>(
    "/api/connect/subscription",
    { method: "POST" }
  );
}

export async function removeSubscription() {
  await fetchURL("/api/connect/subscription", { method: "DELETE" });
}

export function addAccount(input: {
  name: string;
  url: string;
  username: string;
  password: string;
  color?: string;
}) {
  return fetchJSON<{ account?: LinkedAccount; error?: string }>(
    "/api/connect/accounts",
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input),
    }
  );
}

export async function removeAccount(id: string) {
  await fetchURL(`/api/connect/accounts/${encodeURIComponent(id)}`, {
    method: "DELETE",
  });
}
