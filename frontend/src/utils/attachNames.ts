const clean = (p: string) => ("/" + p.replace(/^\/+/, "")).replace(/\/{2,}/g, "/");
/** Names and addresses for files attached to meetings and projects. Pure, so it is easy to test. */

const split = (name: string) => {
  const i = name.lastIndexOf(".");
  return i > 0 ? [name.slice(0, i), name.slice(i)] : [name, ""];
};

/** "plan.pdf" -> "plan (2).pdf" when a file of that name is already there. */
export function uniqueName(name: string, taken: string[]): string {
  const have = new Set(taken.map((t) => t.toLowerCase()));
  if (!have.has(name.toLowerCase())) return name;
  const [stem, ext] = split(name);
  for (let n = 2; n < 1000; n++) {
    const next = `${stem} (${n})${ext}`;
    if (!have.has(next.toLowerCase())) return next;
  }
  return `${stem} (${Date.now()})${ext}`;
}

/** Names that are safe as a Drive file name. */
export function safeName(name: string): string {
  const n = name.replace(/[\\/:*?"<>|\u0000-\u001f]/g, " ").replace(/\s+/g, " ").trim().replace(/^\.+/, "");
  return n.slice(0, 120) || "untitled";
}


/** A Drive file as a stored link address. */
export function linkFor(path: string): string {
  return "/files" + clean(path).split("/").map((s, i) => (i === 0 ? s : encodeURIComponent(s))).join("/");
}

export const sizeLabel = (n: number) =>
  n < 1024 ? `${n} B` : n < 1048576 ? `${(n / 1024).toFixed(n < 10240 ? 1 : 0)} KB` : `${(n / 1048576).toFixed(1)} MB`;
