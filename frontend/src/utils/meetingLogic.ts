import type {
  Contact,
  Meeting,
  MeetingFollowUp,
  MeetingItem,
  MeetingOption,
  MeetingPriority,
  MeetingSection,
} from "@/types/meetings";
import type { Project, Quad } from "@/types/projects";
import { drivePath, mergeLinks, normalizeLinks, parseLink, type AttachedLink, type LinkKind } from "./links";

export const PRIORITIES: MeetingPriority[] = ["H", "MH", "M", "ML", "L", "U"];
export const PRIORITY_LABEL: Record<MeetingPriority, string> = {
  H: "High",
  MH: "Med-High",
  M: "Medium",
  ML: "Med-Low",
  L: "Low",
  U: "None set",
};
export const PRIORITY_RANK: Record<MeetingPriority, number> = {
  H: 0,
  MH: 1,
  M: 2,
  ML: 3,
  L: 4,
  U: 5,
};
export const SECTIONS: { id: MeetingSection; label: string }[] = [
  { id: "priorities", label: "PRIORITIES" },
  { id: "wins", label: "WINS" },
  { id: "roadblocks", label: "ROADBLOCKS" },
  { id: "opportunities", label: "OPPORTUNITIES" },
  { id: "roadmap", label: "ROADMAP" },
];

export const DEFAULT_OPTIONS: MeetingOption[] = [
  { t: "Resolved", fu: false },
  { t: "Still blocked", fu: true },
  { t: "Need a decision", fu: true },
  { t: "Escalate", fu: true },
];

export function newId(prefix: string, taken: string[] = []): string {
  for (;;) {
    const id = `${prefix}-${Date.now().toString(36)}${Math.random()
      .toString(36)
      .slice(2, 6)}`;
    if (!taken.includes(id)) return id;
  }
}

/** Project quadrant to meeting priority. q4 (out of scope) is left out. */
export function priorityFromQuad(q: Quad): MeetingPriority | null {
  if (q === "q1") return "H";
  if (q === "q2") return "MH";
  if (q === "q3") return "M";
  return null;
}

/** Bold-first: High and Med-High, or anything with an open question. */
export function isMust(it: MeetingItem): boolean {
  return (
    it.section !== "priorities" ||
    PRIORITY_RANK[it.priority] <= 1 ||
    openQuestions(it).length > 0
  );
}

export function blankItem(
  name: string,
  office = "",
  priority: MeetingPriority = "M",
  lines: string[] = [],
  order = 0
): MeetingItem {
  return {
    id: newId("i"),
    name,
    section: "priorities",
    office: office.trim(),
    priority,
    due: "",
    status: "Not started",
    roadblock: "",
    lines: lines.map((t) => ({ t, d: false })),
    questions: [],
    needsFollowup: false,
    done: false,
    order,
    links: [],
  };
}

// ---------------------------------------------------------------- loading

const asStr = (v: unknown, d = ""): string => (typeof v === "string" ? v : d);
const asNum = (v: unknown, d = 0): number => (typeof v === "number" && isFinite(v) ? v : d);

/** Reads a saved meeting of any version and returns the current shape. */
/** Optional where/when fields of a follow-up, kept only when they look right. */
function placeFields(f: any): Pick<MeetingFollowUp, "place" | "date" | "time" | "calendar"> {
  const out: Pick<MeetingFollowUp, "place" | "date" | "time" | "calendar"> = {};
  const place = asStr(f?.place).trim().slice(0, 160);
  if (place) out.place = place;
  if (/^\d{4}-\d{2}-\d{2}$/.test(asStr(f?.date))) out.date = f.date;
  if (/^([01]\d|2[0-3]):[0-5]\d$/.test(asStr(f?.time))) out.time = f.time;
  if (f?.calendar === true) out.calendar = true;
  return out;
}

export function normalizeMeeting(raw: any): Meeting | null {
  if (!raw || typeof raw !== "object" || typeof raw.id !== "string" || !Array.isArray(raw.items)) {
    return null;
  }
  const legacy: Record<string, MeetingPriority> = { must: "H", should: "M", fyi: "L" };
  const items: MeetingItem[] = raw.items.map((r: any, i: number) => {
    const prio = asStr(r.priority);
    const priority: MeetingPriority =
      (PRIORITIES as string[]).includes(prio) ? (prio as MeetingPriority) : legacy[prio] || "U";
    const section = SECTIONS.some((s) => s.id === r.section) ? r.section : "priorities";
    const lines = Array.isArray(r.lines)
      ? r.lines.map((l: any) => ({ t: asStr(l?.t), d: !!l?.d }))
      : Array.isArray(r.points)
      ? r.points.map((t: unknown) => ({ t: asStr(t), d: false }))
      : [];
    const questions = (Array.isArray(r.questions) ? r.questions : []).map((q: any, n: number) => ({
      id: asStr(q?.id, `q${n}`),
      text: asStr(q?.text),
      options: (Array.isArray(q?.options) ? q.options : []).map((o: any) =>
        typeof o === "string" ? { t: o, fu: false } : { t: asStr(o?.t), fu: !!o?.fu }
      ),
      answer: typeof q?.answer === "string" && q.answer ? q.answer : null,
      at: typeof q?.at === "number" ? q.at : undefined,
    }));
    return {
      id: asStr(r.id, `i${i}`),
      name: asStr(r.name) || asStr(r.topic) || "Untitled",
      section,
      office: asStr(r.office) === "General" ? "" : asStr(r.office),
      priority,
      due: asStr(r.due),
      status: asStr(r.status),
      roadblock: asStr(r.roadblock),
      lines,
      questions,
      needsFollowup: !!(r.needsFollowup ?? r.followUp?.needed),
      done: !!(r.done ?? r.covered),
      order: asNum(r.order, i + 1),
      fromParentId: typeof r.fromParentId === "string" ? r.fromParentId : undefined,
      links: normalizeLinks(r.links),
    };
  });
  const followups: MeetingFollowUp[] = Array.isArray(raw.followups)
    ? raw.followups.map((f: any, n: number) => ({
        id: asStr(f?.id, `f${n}`),
        itemId: asStr(f?.itemId),
        from: asStr(f?.from),
        text: asStr(f?.text),
        owner: asStr(f?.owner),
        due: asStr(f?.due),
        done: !!f?.done,
        ts: asNum(f?.ts, n + 1),
        ...placeFields(f),
      }))
    : [];
  // A v1 follow-up lived on the item: carry it over as a real follow-up.
  raw.items.forEach((r: any) => {
    const f = r?.followUp;
    if (f && f.needed && !followups.some((x) => x.itemId === r.id)) {
      followups.push({
        id: `f-${r.id}`,
        itemId: r.id,
        from: asStr(r.topic) || asStr(r.name),
        text: asStr(f.text),
        owner: asStr(f.owner),
        due: asStr(f.due),
        done: false,
        ts: followups.length + 1,
      });
    }
  });
  return {
    id: raw.id,
    title: asStr(raw.title, "Meeting"),
    date: asStr(raw.date),
    time: asStr(raw.time),
    minutes: asNum(raw.minutes, 0),
    audience: asStr(raw.audience),
    projectId: asStr(raw.projectId),
    items,
    followups,
    recipients: Array.isArray(raw.recipients) ? raw.recipients.filter((e: unknown) => typeof e === "string") : [],
    links: normalizeLinks(raw.links),
    status: raw.status === "done" || raw.status === "running" ? raw.status : "draft",
    createdAt: asNum(raw.createdAt, Date.now()),
    updatedAt: asNum(raw.updatedAt, Date.now()),
  };
}

// ---------------------------------------------------------------- from a project

/** The meeting's runner, generated from a project: one item per in-scope parent. */
export function itemsFromProject(pr: Project): MeetingItem[] {
  const out: MeetingItem[] = [];
  for (const p of pr.parents) {
    const priority = priorityFromQuad(p.quad);
    if (!priority) continue;
    const lines: { t: string; d: boolean }[] = [];
    const open = p.tasks.filter((t) => t.st !== "done");
    const done = p.tasks.length - open.length;
    if (p.tasks.length) lines.push({ t: `${done} of ${p.tasks.length} tasks done.`, d: false });
    for (const t of open.slice(0, 6)) {
      lines.push({ t: t.date ? `${t.text} (due ${t.date}).` : `${t.text}.`, d: false });
    }
    if (open.length > 6) lines.push({ t: `${open.length - 6} more tasks are open.`, d: false });
    const questions = [] as MeetingItem["questions"];
    p.tasks.forEach((t) =>
      t.blockers.forEach((b, i) => {
        if (b.res) return;
        questions.push({
          id: `b-${t.id}-${i}`,
          text: b.owner ? `Roadblock: ${b.text} (${b.owner}). Where does it stand?` : `Roadblock: ${b.text}. Where does it stand?`,
          options: DEFAULT_OPTIONS.map((o) => ({ ...o })),
          answer: null,
        });
      })
    );
    const firstBlock = p.tasks.flatMap((t) => t.blockers).find((b) => !b.res);
    out.push({
      id: `p-${p.id}`,
      name: p.name,
      section: "priorities",
      office: p.owner.trim(),
      priority,
      due: p.target,
      status: open.length === 0 && p.tasks.length ? "Done" : p.tasks.length ? "In progress" : "Not started",
      roadblock: firstBlock ? firstBlock.text : "",
      lines,
      questions,
      needsFollowup: false,
      done: false,
      order: out.length + 1,
      fromParentId: p.id,
      links: normalizeLinks(p.links),
    });
  }
  return out;
}

/** Brings generated items up to date with the project, keeping what was done in the meeting. */
export function syncItemsWithProject(existing: MeetingItem[], pr: Project): MeetingItem[] {
  const fresh = itemsFromProject(pr);
  const byParent = new Map<string, MeetingItem>();
  existing.forEach((i) => i.fromParentId && byParent.set(i.fromParentId, i));
  const merged = fresh.map((f) => {
    const old = f.fromParentId ? byParent.get(f.fromParentId) : undefined;
    if (!old) return f;
    const ticks = new Map(old.lines.map((l) => [l.t, l.d]));
    const answers = new Map(old.questions.map((q) => [q.id, q]));
    return {
      ...f,
      id: old.id,
      done: old.done,
      needsFollowup: old.needsFollowup,
      links: mergeLinks(f.links, old.links),
      lines: f.lines.map((l) => ({ t: l.t, d: ticks.get(l.t) ?? false })),
      questions: f.questions.map((q) => {
        const prev = answers.get(q.id);
        return prev ? { ...q, answer: prev.answer, at: prev.at } : q;
      }),
    };
  });
  const manual = existing.filter((i) => !i.fromParentId);
  const stale = existing.filter(
    (i) => i.fromParentId && i.done && !fresh.some((f) => f.fromParentId === i.fromParentId)
  );
  return [...merged, ...stale, ...manual].map((it, n) => ({ ...it, order: n + 1 }));
}

// ---------------------------------------------------------------- the rules

export function openQuestions(it: MeetingItem) {
  return it.questions.filter((q) => !q.answer);
}

export function followUpsFor(m: Meeting, itemId: string): MeetingFollowUp[] {
  return m.followups.filter((f) => f.itemId === itemId);
}

/** Why an item cannot be crossed off yet, or null when it can. */
export function coverBlock(m: Meeting, it: MeetingItem): string | null {
  const n = openQuestions(it).length;
  if (n > 0) return n === 1 ? "Answer the question first" : `Answer ${n} questions first`;
  if (it.needsFollowup) {
    const fus = followUpsFor(m, it.id);
    if (!fus.some((f) => f.text.trim() && f.owner.trim())) {
      return "Add the follow-up (what, and who owns it) first";
    }
  }
  return null;
}

const swap = (m: Meeting, next: MeetingItem): Meeting => ({
  ...m,
  status: m.status === "draft" ? "running" : m.status,
  items: m.items.map((i) => (i.id === next.id ? next : i)),
});

/** Taps an item. Crossing off is refused while blocked; un-crossing always works. */
export function toggleDone(m: Meeting, id: string): { meeting: Meeting; why: string | null } {
  const it = m.items.find((i) => i.id === id);
  if (!it) return { meeting: m, why: null };
  if (it.done) return { meeting: swap(m, { ...it, done: false }), why: null };
  const why = coverBlock(m, it);
  if (why) return { meeting: m, why };
  return { meeting: swap(m, { ...it, done: true, lines: it.lines.map((l) => ({ ...l, d: true })) }), why: null };
}

/** Ticks one line of what you will say. */
export function toggleLine(m: Meeting, id: string, idx: number): Meeting {
  const it = m.items.find((i) => i.id === id);
  if (!it || !it.lines[idx]) return m;
  const lines = it.lines.map((l, i) => (i === idx ? { ...l, d: !l.d } : l));
  return swap(m, { ...it, lines, done: it.done && lines.every((l) => l.d) });
}

/** Pick an option, then Save. An option that needs a follow-up turns that on. */
export function saveAnswer(m: Meeting, id: string, qid: string, option: string, now = Date.now()): Meeting {
  const it = m.items.find((i) => i.id === id);
  if (!it) return m;
  const q = it.questions.find((x) => x.id === qid);
  const opt = q && q.options.find((o) => o.t === option);
  if (!q || !opt) return m;
  return swap(m, {
    ...it,
    needsFollowup: it.needsFollowup || opt.fu,
    questions: it.questions.map((x) => (x.id === qid ? { ...x, answer: opt.t, at: now } : x)),
  });
}

/** Reopens a saved answer so it can be changed. */
export function clearAnswer(m: Meeting, id: string, qid: string): Meeting {
  const it = m.items.find((i) => i.id === id);
  if (!it) return m;
  return swap(m, {
    ...it,
    done: false,
    questions: it.questions.map((x) => (x.id === qid ? { ...x, answer: null, at: undefined } : x)),
  });
}

export function setNeedsFollowup(m: Meeting, id: string, needs: boolean): Meeting {
  const it = m.items.find((i) => i.id === id);
  return it ? swap(m, { ...it, needsFollowup: needs }) : m;
}

export function addFollowUp(
  m: Meeting,
  itemId: string,
  f: { text: string; owner: string; due: string; place?: string; date?: string; time?: string; calendar?: boolean }
): Meeting {
  const it = m.items.find((i) => i.id === itemId);
  const next: MeetingFollowUp = {
    id: newId("f", m.followups.map((x) => x.id)),
    itemId,
    from: it ? it.name : "",
    text: f.text.trim(),
    owner: f.owner.trim(),
    due: f.due.trim(),
    done: false,
    ts: Math.max(0, ...m.followups.map((x) => x.ts)) + 1,
    ...placeFields(f),
  };
  const withItem = it ? swap(m, { ...it, needsFollowup: true }) : m;
  return { ...withItem, followups: [...withItem.followups, next] };
}

export function toggleFollowUp(m: Meeting, id: string): Meeting {
  return { ...m, followups: m.followups.map((f) => (f.id === id ? { ...f, done: !f.done } : f)) };
}

export function removeFollowUp(m: Meeting, id: string): Meeting {
  return { ...m, followups: m.followups.filter((f) => f.id !== id) };
}

export function progress(m: Meeting) {
  const total = m.items.length;
  const done = m.items.filter((i) => i.done).length;
  const openQs = m.items.reduce((n, i) => n + openQuestions(i).length, 0);
  const followUps = m.followups.filter((f) => !f.done).length;
  return { total, done, openQs, followUps };
}

// ---------------------------------------------------------------- views

export interface SheetGroup {
  label: string;
  items: MeetingItem[];
}

/** One-page sheet: priorities grouped by office or by priority, then the other sections. */
export function sheetGroups(m: Meeting, by: "office" | "priority", mustOnly: boolean): SheetGroup[] {
  const items = m.items.filter((i) => (mustOnly ? isMust(i) : true));
  const out: SheetGroup[] = [];
  const pri = items.filter((i) => i.section === "priorities");
  const map = new Map<string, MeetingItem[]>();
  pri.forEach((i) => {
    const key = by === "office" ? i.office || "Unassigned" : PRIORITY_LABEL[i.priority];
    map.set(key, [...(map.get(key) || []), i]);
  });
  const keys = [...map.keys()].sort((a, b) => {
    const rank = (k: string) => Math.min(...map.get(k)!.map((i) => PRIORITY_RANK[i.priority]));
    return rank(a) - rank(b) || a.localeCompare(b);
  });
  keys.forEach((k) =>
    out.push({
      label: k,
      items: map.get(k)!.sort((a, b) => PRIORITY_RANK[a.priority] - PRIORITY_RANK[b.priority] || a.order - b.order),
    })
  );
  SECTIONS.filter((s) => s.id !== "priorities").forEach((s) => {
    const rows = items.filter((i) => i.section === s.id).sort((a, b) => a.order - b.order);
    if (rows.length) out.push({ label: s.label, items: rows });
  });
  return out;
}

export type DashColumn = "H" | "MH" | "M" | "X";
export const DASH_COLUMNS: { id: DashColumn; label: string }[] = [
  { id: "H", label: "High" },
  { id: "MH", label: "Med-High" },
  { id: "M", label: "Medium" },
  { id: "X", label: "Lower / unset" },
];
export const dashColumn = (p: MeetingPriority): DashColumn =>
  p === "H" || p === "MH" || p === "M" ? p : "X";

export interface DashRow {
  office: string;
  cells: Record<DashColumn, MeetingItem[]>;
}

/** Offices as rows, priority as columns. Offices with the most urgent work come first. */
export function dashboardRows(m: Meeting): DashRow[] {
  const rows = new Map<string, DashRow>();
  m.items
    .filter((i) => i.section === "priorities")
    .forEach((i) => {
      const o = i.office || "Unassigned";
      if (!rows.has(o)) rows.set(o, { office: o, cells: { H: [], MH: [], M: [], X: [] } });
      rows.get(o)!.cells[dashColumn(i.priority)].push(i);
    });
  const best = (r: DashRow) =>
    Math.min(...Object.values(r.cells).flat().map((i) => PRIORITY_RANK[i.priority]));
  return [...rows.values()].sort((a, b) => best(a) - best(b) || a.office.localeCompare(b.office));
}

/** Everything that is not a priority (wins, opportunities, roadmap), for the dashboard strip. */
export function otherSections(m: Meeting): SheetGroup[] {
  return SECTIONS.filter((s) => s.id !== "priorities")
    .map((s) => ({ label: s.label, items: m.items.filter((i) => i.section === s.id) }))
    .filter((g) => g.items.length);
}

// ---------------------------------------------------------------- address book

export function isEmail(s: string): boolean {
  return /^[^\s@,;<>]+@[^\s@,;<>]+\.[^\s@,;<>]{2,}$/.test(s.trim());
}

/** Pulls emails out of pasted text ("Sam <sam@x.com>, lee@y.org"). Lowercased, deduplicated. */
export function parseEmails(text: string): string[] {
  const found = String(text || "").match(/[^\s@,;<>"]+@[^\s@,;<>"]+\.[^\s@,;<>"]{2,}/g) || [];
  return [...new Set(found.map((e) => e.toLowerCase()))];
}

/** Name guessed from an address: mykal.mills@x.net becomes "Mykal Mills". */
export function nameFromEmail(email: string): string {
  const local = email.split("@")[0] || email;
  return local
    .split(/[._-]+/)
    .filter(Boolean)
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
    .join(" ");
}

/** Adds or updates people after a recap is sent, so they come back first next time. */
export function rememberContacts(
  book: Contact[],
  picked: { email: string; name?: string }[],
  now = Date.now()
): Contact[] {
  const next = book.map((c) => ({ ...c }));
  for (const p of picked) {
    const email = p.email.trim().toLowerCase();
    if (!isEmail(email)) continue;
    const found = next.find((c) => c.email === email);
    if (found) {
      found.uses++;
      found.last = now;
      if (p.name && p.name.trim()) found.name = p.name.trim();
    } else {
      next.push({ email, name: (p.name || "").trim() || nameFromEmail(email), uses: 1, last: now });
    }
  }
  return next;
}

/** Adds a person to the book without counting a use (e.g. typed in but not sent yet). */
export function addContact(book: Contact[], email: string, name = ""): Contact[] {
  const e = email.trim().toLowerCase();
  if (!isEmail(e) || book.some((c) => c.email === e)) return book;
  return [...book, { email: e, name: name.trim() || nameFromEmail(e), uses: 0, last: 0 }];
}

export function removeContact(book: Contact[], email: string): Contact[] {
  return book.filter((c) => c.email !== email.toLowerCase());
}

/** Quick recall: matches start-of-word first, then most used, then most recent. */
export function suggestContacts(book: Contact[], query: string, limit = 8): Contact[] {
  const q = query.trim().toLowerCase();
  const score = (c: Contact): number => {
    if (!q) return 1;
    const name = c.name.toLowerCase();
    const mail = c.email.toLowerCase();
    if (name.startsWith(q) || mail.startsWith(q)) return 3;
    if (name.split(/\s+/).some((w) => w.startsWith(q))) return 2;
    if (name.includes(q) || mail.includes(q)) return 1;
    return 0;
  };
  return book
    .map((c) => ({ c, s: score(c) }))
    .filter((x) => x.s > 0)
    .sort((a, b) => b.s - a.s || b.c.uses - a.c.uses || b.c.last - a.c.last || a.c.name.localeCompare(b.c.name))
    .slice(0, limit)
    .map((x) => x.c);
}

// ---------------------------------------------------------------- recap

export function buildRecap(m: Meeting): { subject: string; body: string } {
  const done = m.items.filter((i) => i.done);
  const open = m.items.filter((i) => !i.done && i.section === "priorities");
  const lines: string[] = [`${m.title}${m.date ? ` · ${m.date}` : ""}`, ""];
  if (done.length) {
    lines.push("COVERED");
    done.forEach((i) => lines.push(`• ${i.name}${i.office ? ` (${i.office})` : ""}`));
    lines.push("");
  }
  const answers = m.items.flatMap((i) => i.questions.filter((q) => q.answer).map((q) => ({ i, q })));
  if (answers.length) {
    lines.push("DECISIONS AND ANSWERS");
    answers.forEach(({ i, q }) => lines.push(`• ${i.name}: ${q.text.replace(/\. Where does it stand\?$/, "")} → ${q.answer}`));
    lines.push("");
  }
  const fus = m.followups.filter((f) => !f.done);
  if (fus.length) {
    lines.push("FOLLOW-UPS");
    fus.forEach((f) => lines.push(`• ${f.text}${f.owner ? ` — ${f.owner}` : ""}${f.due ? ` (by ${f.due})` : ""}`));
    lines.push("");
  }
  if (open.length) {
    lines.push("NOT COVERED");
    open.forEach((i) => lines.push(`• ${i.name}`));
    lines.push("");
  }
  return { subject: `Recap: ${m.title}${m.date ? ` (${m.date})` : ""}`, body: lines.join("\n").trim() };
}

/** mailto: link; long bodies are trimmed (the full text is still copyable). */
export function mailtoLink(to: string[], subject: string, body: string, max = 1800): string {
  let b = body;
  const make = () =>
    `mailto:${to.map(encodeURIComponent).join(",")}?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(b)}`;
  let link = make();
  while (link.length > max && b.length > 80) {
    b = b.slice(0, Math.floor(b.length * 0.85)).replace(/\n[^\n]*$/, "") + "\n…(full recap copied)";
    link = make();
  }
  return link;
}

// ---------------------------------------------------------------- Mavae

export type MavaeAsk = "prep" | "questions" | "recap" | "math";

export const MAVAE_ASKS: { id: MavaeAsk; label: string }[] = [
  { id: "prep", label: "Prep me for this meeting" },
  { id: "questions", label: "What will they ask me?" },
  { id: "math", label: "Check the dates and numbers" },
  { id: "recap", label: "Draft the recap email" },
];

/** A compact brief of the meeting for Mavae. It never includes email addresses. */
export function meetingBrief(m: Meeting): string {
  const rows = m.items.map((i) => {
    const bits = [i.priority === "U" ? "" : PRIORITY_LABEL[i.priority], i.office, i.due && `due ${i.due}`, i.status].filter(Boolean);
    const qs = i.questions.map((q) => `${q.text}${q.answer ? ` [answered: ${q.answer}]` : " [open]"}`);
    return `- ${i.name} (${bits.join(", ")})${i.roadblock ? ` roadblock: ${i.roadblock}.` : ""}${i.done ? " [covered]" : ""}${qs.length ? ` Questions: ${qs.join(" | ")}` : ""}`;
  });
  const fus = m.followups.map((f) => `- ${f.text} (${f.owner || "no owner"}${f.due ? `, ${f.due}` : ""})${f.done ? " [done]" : ""}`);
  return [`Meeting: ${m.title}${m.date ? `, ${m.date}` : ""}${m.minutes ? `, ${m.minutes} minutes` : ""}.`, "Items:", ...rows, fus.length ? "Follow-ups:" : "", ...fus]
    .filter(Boolean)
    .join("\n");
}

export function mavaePrompt(m: Meeting, ask: MavaeAsk): string {
  const lead: Record<MavaeAsk, string> = {
    prep: "Help me prepare for this meeting. Tell me what to open with, what order to cover things in given my time, and what could derail it.",
    questions: "What are the hardest questions attendees are likely to ask about these items? Give me a short answer I can give to each, and flag anything I should check first.",
    math: "Check the dates, durations and any numbers in this meeting for mistakes or conflicts, and ask me for anything you need to be exact.",
    recap: "Draft a short, professional recap email for this meeting: what was covered, decisions, and follow-ups with owners and dates.",
  };
  return `${lead[ask]}\n\n${meetingBrief(m)}`;
}

// ---------------------------------------------------------------- import

/**
 * Builds items from pasted notes. A line is a topic; "Office > Topic" sets the
 * office; a trailing "!" means High and "~" means Low. Bullet lines
 * ("-", "•", "*") under a topic are what you will say.
 */
export function itemsFromText(text: string): MeetingItem[] {
  const items: MeetingItem[] = [];
  for (const raw of String(text || "").split(/\r?\n/)) {
    const line = raw.trim();
    if (!line) continue;
    const bullet = line.match(/^[-•*]\s+(.*)$/);
    if (bullet) {
      const last = items[items.length - 1];
      if (last && bullet[1].trim()) last.lines.push({ t: bullet[1].trim(), d: false });
      continue;
    }
    let office = "";
    let name = line;
    const split = line.split(">");
    if (split.length >= 2) {
      office = split[0].trim();
      name = split.slice(1).join(">").trim();
    }
    let priority: MeetingPriority = "M";
    if (/!\s*$/.test(name)) priority = "H";
    else if (/~\s*$/.test(name)) priority = "L";
    name = name.replace(/[!~]\s*$/, "").trim();
    if (name) items.push(blankItem(name, office, priority, [], items.length + 1));
  }
  return items;
}

// ---------------------------------------------------------------- editing an item

/** Puts an edited item back in the meeting (same place, same id). */
export function replaceItem(m: Meeting, next: MeetingItem): Meeting {
  return { ...m, items: m.items.map((i) => (i.id === next.id ? next : i)) };
}

/** Takes an item out, with the follow-ups that belonged to it. */
export function removeItem(m: Meeting, id: string): Meeting {
  return {
    ...m,
    items: m.items.filter((i) => i.id !== id).map((it, n) => ({ ...it, order: n + 1 })),
    followups: m.followups.filter((f) => f.itemId !== id),
  };
}

export function addLine(it: MeetingItem, text: string): MeetingItem {
  const t = text.trim();
  return t ? { ...it, lines: [...it.lines, { t, d: false }] } : it;
}

export function editLine(it: MeetingItem, idx: number, text: string): MeetingItem {
  return { ...it, lines: it.lines.map((l, i) => (i === idx ? { ...l, t: text } : l)) };
}

export function removeLine(it: MeetingItem, idx: number): MeetingItem {
  return { ...it, lines: it.lines.filter((_, i) => i !== idx) };
}

export function addQuestion(it: MeetingItem, text: string, options?: MeetingOption[]): MeetingItem {
  const t = text.trim();
  if (!t) return it;
  const opts = (options && options.length ? options : DEFAULT_OPTIONS).map((o) => ({ ...o }));
  const id = newId("q", it.questions.map((q) => q.id));
  return { ...it, questions: [...it.questions, { id, text: t, options: opts, answer: null }] };
}

const withQuestion = (it: MeetingItem, qid: string, fn: (q: MeetingItem["questions"][number]) => MeetingItem["questions"][number]) => ({
  ...it,
  questions: it.questions.map((q) => (q.id === qid ? fn(q) : q)),
});

export function editQuestion(it: MeetingItem, qid: string, text: string): MeetingItem {
  return withQuestion(it, qid, (q) => ({ ...q, text }));
}

export function removeQuestion(it: MeetingItem, qid: string): MeetingItem {
  return { ...it, questions: it.questions.filter((q) => q.id !== qid) };
}

export function addOption(it: MeetingItem, qid: string, text: string, fu = false): MeetingItem {
  const t = text.trim();
  if (!t) return it;
  return withQuestion(it, qid, (q) =>
    q.options.some((o) => o.t.toLowerCase() === t.toLowerCase()) ? q : { ...q, options: [...q.options, { t, fu }] }
  );
}

export function editOption(it: MeetingItem, qid: string, idx: number, patch: Partial<MeetingOption>): MeetingItem {
  return withQuestion(it, qid, (q) => {
    const old = q.options[idx];
    const options = q.options.map((o, i) => (i === idx ? { ...o, ...patch } : o));
    // A saved answer follows its option when the option is renamed.
    const answer = old && q.answer === old.t && typeof patch.t === "string" ? patch.t : q.answer;
    return { ...q, options, answer };
  });
}

export function removeOption(it: MeetingItem, qid: string, idx: number): MeetingItem {
  return withQuestion(it, qid, (q) => {
    const gone = q.options[idx];
    const options = q.options.filter((_, i) => i !== idx);
    return { ...q, options, answer: gone && q.answer === gone.t ? null : q.answer };
  });
}

// ---------------------------------------------------------------- Mavae's view

/**
 * A small, plain summary saved beside each meeting (`<id>.brief.txt`) so
 * Mavae can answer questions about it wherever she is. It holds the meeting's
 * points, decisions and follow-ups, never email addresses or recipients.
 */
export function mavaeBrief(m: Meeting) {
  const clip = (s: string, n: number) => String(s || "").slice(0, n);
  return {
    v: 1,
    id: m.id,
    title: clip(m.title, 120),
    date: clip(m.date, 60),
    status: m.status,
    updated: m.updatedAt,
    points: m.items.slice(0, 60).map((i) => ({
      name: clip(i.name, 120),
      office: clip(i.office, 60),
      priority: i.priority,
      due: clip(i.due, 40),
      status: clip(i.status, 60),
      done: i.done,
      roadblock: clip(i.roadblock, 200),
      openQuestions: i.questions.filter((q) => !q.answer).map((q) => clip(q.text, 200)).slice(0, 6),
    })),
    files: [
      ...m.links.map((l) => ({ name: clip(l.name, 120), kind: l.kind, ...(l.url.startsWith("/files/") ? { path: clip(drivePath(l.url), 240) } : {}) })),
      ...m.items.flatMap((i) =>
        i.links.map((l) => ({ point: clip(i.name, 120), name: clip(l.name, 120), kind: l.kind, ...(l.url.startsWith("/files/") ? { path: clip(drivePath(l.url), 240) } : {}) }))
      ),
    ].slice(0, 60),
    decisions: m.items
      .flatMap((i) => i.questions.filter((q) => q.answer).map((q) => ({ point: clip(i.name, 120), question: clip(q.text, 160), answer: clip(q.answer || "", 80) })))
      .slice(0, 40),
    followups: m.followups.slice(0, 80).map((f) => ({
      id: f.id,
      text: clip(f.text, 200),
      owner: clip(f.owner, 60),
      due: clip(f.due, 40),
      done: f.done,
      from: clip(f.from, 120),
      ...(f.place ? { place: clip(f.place, 160) } : {}),
      ...(f.date ? { date: f.date } : {}),
      ...(f.time ? { time: f.time } : {}),
      ...(f.calendar ? { calendar: true } : {}),
    })),
  };
}

// ---------------------------------------------------------------- links

const linkId = () => `l${Date.now().toString(36)}${Math.random().toString(36).slice(2, 6)}`;

/** Adds a web link, document or video to a point. Returns the meeting unchanged if the link is unusable. */
export function addItemLink(m: Meeting, itemId: string, raw: string, name = "", kind?: LinkKind): Meeting {
  const p = parseLink(raw, name, kind);
  if (!p) return m;
  return {
    ...m,
    items: m.items.map((i) =>
      i.id === itemId ? { ...i, links: mergeLinks(i.links, [{ ...p, id: linkId(), at: Date.now() }]) } : i
    ),
  };
}

export function removeItemLink(m: Meeting, itemId: string, id: string): Meeting {
  return { ...m, items: m.items.map((i) => (i.id === itemId ? { ...i, links: i.links.filter((l) => l.id !== id) } : i)) };
}

/** Adds a link to the whole meeting. */
export function addMeetingLink(m: Meeting, raw: string, name = "", kind?: LinkKind): Meeting {
  const p = parseLink(raw, name, kind);
  if (!p) return m;
  return { ...m, links: mergeLinks(m.links, [{ ...p, id: linkId(), at: Date.now() }]) };
}

export function removeMeetingLink(m: Meeting, id: string): Meeting {
  return { ...m, links: m.links.filter((l) => l.id !== id) };
}

export type { AttachedLink };

// ---------------------------------------------------------------- runner order

export interface RunnerGroup {
  id: string;
  label: string;
  items: MeetingItem[];
}

const byRank = (a: MeetingItem, b: MeetingItem) =>
  PRIORITY_RANK[a.priority] - PRIORITY_RANK[b.priority] || a.order - b.order;

/**
 * The runner's list. By priority (the default) it is one list from High down,
 * with ties kept in the order they were written. By section it is the old
 * PRIORITIES / WINS / ... layout, each section still sorted by priority.
 */
export function runnerGroups(m: Meeting, by: "priority" | "section"): RunnerGroup[] {
  if (by === "section") {
    return SECTIONS.map((s) => ({
      id: s.id,
      label: s.label,
      items: m.items.filter((i) => i.section === s.id).sort(byRank),
    })).filter((g) => g.items.length);
  }
  return PRIORITIES.map((p) => ({
    id: p,
    label: PRIORITY_LABEL[p].toUpperCase(),
    items: m.items.filter((i) => i.priority === p).sort((a, b) => a.order - b.order),
  })).filter((g) => g.items.length);
}
