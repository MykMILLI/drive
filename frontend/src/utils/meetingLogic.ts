import type {
  Contact,
  Meeting,
  MeetingItem,
  MeetingPriority,
  MeetingQuestion,
} from "@/types/meetings";
import type { Project, Quad } from "@/types/projects";

export const PRIORITIES: MeetingPriority[] = ["must", "should", "fyi"];

export const PRIORITY_LABEL: Record<MeetingPriority, string> = {
  must: "Must cover",
  should: "Should cover",
  fyi: "FYI",
};

export const DEFAULT_OPTIONS = [
  "Resolved",
  "Still blocked",
  "Need a decision",
  "Escalate",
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
  if (q === "q1") return "must";
  if (q === "q2") return "should";
  if (q === "q3") return "fyi";
  return null;
}

export function emptyFollowUp() {
  return { needed: false, owner: "", text: "", due: "" };
}

export function blankItem(
  topic: string,
  office = "General",
  priority: MeetingPriority = "should",
  points: string[] = []
): MeetingItem {
  return {
    id: newId("i"),
    topic,
    office: office.trim() || "General",
    priority,
    points,
    covered: false,
    questions: [],
    followUp: emptyFollowUp(),
  };
}

/** The meeting's runner, generated from a project: one item per in-scope parent. */
export function itemsFromProject(pr: Project): MeetingItem[] {
  const out: MeetingItem[] = [];
  for (const p of pr.parents) {
    const priority = priorityFromQuad(p.quad);
    if (!priority) continue;
    const open = p.tasks.filter((t) => t.st !== "done");
    const done = p.tasks.length - open.length;
    const points: string[] = [];
    if (p.target) points.push(`Target ${p.target}`);
    if (p.tasks.length) points.push(`${done} of ${p.tasks.length} tasks done`);
    for (const t of open.slice(0, 6)) {
      points.push(t.date ? `${t.text} (due ${t.date})` : t.text);
    }
    if (open.length > 6) points.push(`+${open.length - 6} more open`);
    const questions: MeetingQuestion[] = [];
    p.tasks.forEach((t) => {
      t.blockers.forEach((b, i) => {
        if (b.res) return;
        questions.push({
          id: `b-${t.id}-${i}`,
          text: b.owner
            ? `Roadblock: ${b.text} (${b.owner}). Where does it stand?`
            : `Roadblock: ${b.text}. Where does it stand?`,
          options: [...DEFAULT_OPTIONS],
          answer: "",
          saved: false,
        });
      });
    });
    out.push({
      id: `p-${p.id}`,
      topic: p.name,
      office: p.owner.trim() || "General",
      priority,
      points,
      covered: false,
      questions,
      followUp: emptyFollowUp(),
      fromParentId: p.id,
    });
  }
  return out;
}

/**
 * Brings a meeting's generated items up to date with its project, keeping
 * everything that was already done in the meeting (covered, saved answers,
 * follow-ups). Hand-added items are left alone.
 */
export function syncItemsWithProject(
  existing: MeetingItem[],
  pr: Project
): MeetingItem[] {
  const fresh = itemsFromProject(pr);
  const byParent = new Map<string, MeetingItem>();
  existing.forEach((i) => {
    if (i.fromParentId) byParent.set(i.fromParentId, i);
  });
  const merged = fresh.map((f) => {
    const old = f.fromParentId ? byParent.get(f.fromParentId) : undefined;
    if (!old) return f;
    const answers = new Map(old.questions.map((q) => [q.id, q]));
    return {
      ...f,
      id: old.id,
      covered: old.covered,
      followUp: old.followUp,
      questions: f.questions.map((q) => {
        const prev = answers.get(q.id);
        return prev ? { ...q, answer: prev.answer, saved: prev.saved } : q;
      }),
    };
  });
  const manual = existing.filter((i) => !i.fromParentId);
  // A generated item whose parent left the project stays only if it was covered.
  const stale = existing.filter(
    (i) =>
      i.fromParentId &&
      i.covered &&
      !fresh.some((f) => f.fromParentId === i.fromParentId)
  );
  return [...merged, ...stale, ...manual];
}

export function unansweredCount(it: MeetingItem): number {
  return it.questions.filter((q) => !q.saved || !q.answer).length;
}

export function followUpMissing(it: MeetingItem): boolean {
  return it.followUp.needed && (!it.followUp.owner.trim() || !it.followUp.text.trim());
}

/** Why an item cannot be crossed off yet, or null when it can. */
export function coverBlock(it: MeetingItem): string | null {
  const n = unansweredCount(it);
  if (n > 0) return n === 1 ? "Answer the question first" : `Answer ${n} questions first`;
  if (followUpMissing(it)) return "Add who owns the follow-up first";
  return null;
}

/** Taps an item. Crossing off is refused while it is blocked; un-crossing always works. */
export function toggleCovered(it: MeetingItem): MeetingItem {
  if (it.covered) return { ...it, covered: false };
  if (coverBlock(it)) return it;
  return { ...it, covered: true };
}

/** Pick an option, then Save: only a saved answer counts. */
export function saveAnswer(
  it: MeetingItem,
  questionId: string,
  answer: string
): MeetingItem {
  return {
    ...it,
    questions: it.questions.map((q) =>
      q.id === questionId && q.options.includes(answer)
        ? { ...q, answer, saved: true }
        : q
    ),
  };
}

export function progress(m: Meeting) {
  const total = m.items.length;
  const covered = m.items.filter((i) => i.covered).length;
  const mustLeft = m.items.filter((i) => i.priority === "must" && !i.covered).length;
  const followUps = m.items.filter((i) => i.followUp.needed).length;
  return { total, covered, mustLeft, followUps };
}

export interface OfficeGroup {
  office: string;
  byPriority: Record<MeetingPriority, MeetingItem[]>;
  count: number;
  covered: number;
}

/** Items grouped by office, then priority. Offices are sorted by name, General last. */
export function groupByOffice(items: MeetingItem[], mustOnly = false): OfficeGroup[] {
  const map = new Map<string, OfficeGroup>();
  for (const it of items) {
    if (mustOnly && it.priority !== "must") continue;
    let g = map.get(it.office);
    if (!g) {
      g = {
        office: it.office,
        byPriority: { must: [], should: [], fyi: [] },
        count: 0,
        covered: 0,
      };
      map.set(it.office, g);
    }
    g.byPriority[it.priority].push(it);
    g.count++;
    if (it.covered) g.covered++;
  }
  return [...map.values()].sort((a, b) => {
    if (a.office === "General") return 1;
    if (b.office === "General") return -1;
    return a.office.localeCompare(b.office);
  });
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
  const covered = m.items.filter((i) => i.covered);
  const open = m.items.filter((i) => !i.covered);
  const lines: string[] = [];
  lines.push(`${m.title}${m.date ? ` · ${m.date}` : ""}${m.time ? ` ${m.time}` : ""}`);
  lines.push("");
  if (covered.length) {
    lines.push("COVERED");
    covered.forEach((i) => lines.push(`• ${i.topic}${i.office !== "General" ? ` (${i.office})` : ""}`));
    lines.push("");
  }
  const answers = m.items.flatMap((i) =>
    i.questions.filter((q) => q.saved && q.answer).map((q) => ({ i, q }))
  );
  if (answers.length) {
    lines.push("DECISIONS AND ANSWERS");
    answers.forEach(({ i, q }) => lines.push(`• ${i.topic}: ${q.text.replace(/\. Where does it stand\?$/, "")} → ${q.answer}`));
    lines.push("");
  }
  const fus = m.items.filter((i) => i.followUp.needed);
  if (fus.length) {
    lines.push("FOLLOW-UPS");
    fus.forEach((i) => {
      const f = i.followUp;
      lines.push(`• ${f.text || i.topic}${f.owner ? ` — ${f.owner}` : ""}${f.due ? ` (by ${f.due})` : ""}`);
    });
    lines.push("");
  }
  if (open.length) {
    lines.push("NOT COVERED");
    open.forEach((i) => lines.push(`• ${i.topic}`));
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

// ---------------------------------------------------------------- import

/**
 * Builds items from pasted notes. A line is a topic; "Office > Topic" sets the
 * office; a trailing "!" means must-cover and "~" means FYI. Bullet lines
 * ("-", "•", "*") under a topic are its points.
 */
export function itemsFromText(text: string): MeetingItem[] {
  const items: MeetingItem[] = [];
  for (const raw of String(text || "").split(/\r?\n/)) {
    const line = raw.trim();
    if (!line) continue;
    const bullet = line.match(/^[-•*]\s+(.*)$/);
    if (bullet) {
      const last = items[items.length - 1];
      if (last && bullet[1].trim()) last.points.push(bullet[1].trim());
      continue;
    }
    let office = "General";
    let topic = line;
    const split = line.split(">");
    if (split.length >= 2) {
      office = split[0].trim() || "General";
      topic = split.slice(1).join(">").trim();
    }
    let priority: MeetingPriority = "should";
    if (/!\s*$/.test(topic)) priority = "must";
    else if (/~\s*$/.test(topic)) priority = "fyi";
    topic = topic.replace(/[!~]\s*$/, "").trim();
    if (topic) items.push(blankItem(topic, office, priority));
  }
  return items;
}
