import type { Meeting, MeetingFollowUp, MeetingItem, MeetingPriority } from "@/types/meetings";
import type { Parent, Project, Task } from "@/types/projects";
import { DEFAULT_OPTIONS, PRIORITIES, blankItem, newId } from "./meetingLogic";
import { quadFromPriority } from "./meetingProject";
import { newTask, slugify, uniqueId } from "./ticketImport";

/**
 * Turns unorganized notes into a meeting runner or a project.
 *
 * Two routes lead to the same "organized" shape (Organized below):
 *  - parseNotes(): a rule-based pass that works offline, and
 *  - fromMavaeJson(): reads the JSON Mavae sends back after she organizes the
 *    notes (notesPrompt() is what asks her).
 * meetingFromOrganized() and projectFromOrganized() build the real thing.
 */

export interface OrganizedAction {
  text: string;
  owner: string;
  due: string;
}

export interface OrganizedTopic {
  name: string;
  office: string;
  priority: MeetingPriority;
  due: string;
  status: string;
  roadblock: string;
  say: string[];
  questions: { text: string; options: { t: string; fu: boolean }[] }[];
  actions: OrganizedAction[];
}

export interface Organized {
  kind: "meeting" | "project";
  title: string;
  date: string;
  audience: string;
  topics: OrganizedTopic[];
}

const clip = (s: unknown, max: number) => String(s ?? "").replace(/\s+/g, " ").trim().slice(0, max);

function topic(name: string): OrganizedTopic {
  return {
    name: clip(name, 160),
    office: "",
    priority: "M",
    due: "",
    status: "Not started",
    roadblock: "",
    say: [],
    questions: [],
    actions: [],
  };
}

// ---------------------------------------------------------------- reading notes

const BULLET = /^(\s*)(?:[-•*–]|\d+[.)]|[a-z][.)])\s+(.*)$/;
const ACTION = /^(?:todo|to-do|to do|action(?: item)?|a\/i|ai|follow[- ]?up|f\/u|next step)s?\s*[:\-–]\s*(.*)$/i;
const QUESTION_LABEL = /^(?:question|q|open question|decision(?: needed)?)\s*[:\-–]\s*(.*)$/i;
const ROADBLOCK = /^(?:blocker|blocked(?: by)?|roadblock|risk|issue)\s*[:\-–]\s*(.*)$/i;
const DUE = /\b(?:due|by|before|deadline|target)\s*:?\s+((?:mon|tue|wed|thu|fri|sat|sun)[a-z]*\.?(?:\s+\w+\s+\d{1,2})?|(?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\.?\s+\d{1,2}(?:,?\s+\d{4})?|\d{1,2}\/\d{1,2}(?:\/\d{2,4})?|\d{4}-\d{2}-\d{2}|tomorrow|today|eod|eow|end of (?:day|week|month)|next week)\b/i;
const HIGH = /\b(urgent|critical|asap|top priority|high priority|must[- ]have|blocker)\b/i;
const LOW = /\b(low priority|nice to have|someday|eventually|when we can)\b/i;

function dueOf(text: string): string {
  const m = text.match(DUE);
  return m ? m[1].trim() : "";
}

function ownerOf(text: string): { owner: string; rest: string } {
  const at = text.match(/(^|\s)@([A-Za-z][\w.-]{1,30})/);
  if (at) return { owner: at[2], rest: text.replace(at[0], at[1]).replace(/\s+/g, " ").trim() };
  const to = text.match(/^([A-Z][a-z]+(?: [A-Z][a-z]+)?)\s+(?:to|will|should)\s+(.*)$/);
  if (to) return { owner: to[1], rest: `${to[2].charAt(0).toUpperCase()}${to[2].slice(1)}` };
  const tail = text.match(/\s*\(([A-Z][a-z]+(?: [A-Z][a-z]+)?)\)\s*[.!]?$/);
  if (tail) return { owner: tail[1], rest: text.slice(0, tail.index).trim() };
  return { owner: "", rest: text };
}

function priorityOf(text: string): MeetingPriority | null {
  if (/!\s*$/.test(text) || HIGH.test(text)) return "H";
  if (/~\s*$/.test(text) || LOW.test(text)) return "L";
  return null;
}

const isHeading = (line: string) =>
  /^#{1,6}\s+\S/.test(line) ||
  /^[A-Z][\w&/'’-]*(?: [\w&/'’-]+){0,3}$/.test(line) ||
  /^[A-Z0-9][A-Z0-9 &/'’-]{3,60}:?$/.test(line) ||
  (/^[^.?!]{2,70}:$/.test(line) && !ACTION.test(line) && !QUESTION_LABEL.test(line) && !ROADBLOCK.test(line));

/** Guesses whether notes describe a meeting (talk through and decide) or a project (get done). */
export function guessKind(text: string): "meeting" | "project" {
  const t = text.toLowerCase();
  const meeting = (t.match(/\b(meeting|agenda|attendees?|discuss(?:ion)?|review|standup|1:1|sync|decide|decision|questions?)\b/g) || []).length;
  const project = (t.match(/\b(project|milestone|phase|deliverables?|deadline|tasks?|sprint|roadmap|rollout|launch|install|migrate|migration)\b/g) || []).length;
  return project > meeting + 1 ? "project" : "meeting";
}

/** Rule-based organizing for when Mavae is not at hand. Never throws. */
export function parseNotes(text: string, kind?: "meeting" | "project"): Organized {
  const topics: OrganizedTopic[] = [];
  let title = "";
  let date = "";
  let audience = "";
  let cur: OrganizedTopic | null = null;
  // Lines before any topic go in "General notes". Boxed so TypeScript sees closure writes.
  const loose: { t: OrganizedTopic | null } = { t: null };
  const into = () => cur ?? (loose.t ??= topic("General notes"));
  const candidates = String(text || "")
    .split(/\r?\n/)
    .filter((l) => {
      const t = l.trim();
      return (
        t &&
        !BULLET.test(l) &&
        !/^(?:title|meeting|project|date|when|audience|attendees|who)\s*[:\-–]/i.test(t) &&
        !ACTION.test(t) &&
        !QUESTION_LABEL.test(t) &&
        !ROADBLOCK.test(t) &&
        !/\?\s*$/.test(t)
      );
    })
    .map((l) => l.trim());
  // A single "# Title" line on top is the title, not a heading for the rest.
  if (candidates.length && /^#\s+/.test(candidates[0])) candidates.shift();
  const hasHeadings = candidates.length > 0;

  let prevBlank = true;
  for (const rawLine of String(text || "").split(/\r?\n/)) {
    const raw = rawLine.replace(/\t/g, "    ");
    const line = raw.trim();
    if (!line) {
      prevBlank = true;
      continue;
    }
    const afterBlank = prevBlank;
    prevBlank = false;

    const meta = line.match(/^(title|meeting|project|date|when|audience|attendees|who)\s*[:\-–]\s*(.+)$/i);
    if (meta) {
      const k = meta[1].toLowerCase();
      if (k === "title" || k === "meeting" || k === "project") title ||= clip(meta[2], 120);
      else if (k === "date" || k === "when") date ||= clip(meta[2], 60);
      else audience ||= clip(meta[2], 120);
      continue;
    }

    const bullet = raw.match(BULLET);
    const body = bullet ? bullet[2].trim() : line;
    const indent = bullet ? bullet[1].length : 0;

    const act = body.match(ACTION);
    if (act && act[1].trim()) {
      const { owner, rest } = ownerOf(act[1].trim());
      into().actions.push({ text: clip(rest, 200), owner, due: dueOf(rest) });
      continue;
    }
    const q = body.match(QUESTION_LABEL);
    if (q && q[1].trim()) {
      into().questions.push({ text: clip(q[1], 200), options: DEFAULT_OPTIONS.map((o) => ({ ...o })) });
      continue;
    }
    const rb = body.match(ROADBLOCK);
    if (rb && rb[1].trim()) {
      const t = into();
      t.roadblock ||= clip(rb[1], 200);
      t.priority = t.priority === "M" ? "H" : t.priority;
      continue;
    }
    if (/\?\s*$/.test(body) && body.length > 8) {
      into().questions.push({ text: clip(body, 200), options: DEFAULT_OPTIONS.map((o) => ({ ...o })) });
      continue;
    }

    // Headings and plain lines start a topic. When the notes have no such lines
    // at all, top-level bullets are the topics instead. Everything else is
    // something to say under the current topic.
    // A plain sentence straight under a topic (no blank line, not heading-shaped) is
    // something to say, not a new topic.
    const startsTopic = bullet ? !hasHeadings && indent === 0 : !(cur && !afterBlank && !isHeading(line));
    if (startsTopic) {
      if (!bullet && !title && !topics.length && /^#\s+/.test(line)) {
        title = clip(line.replace(/^#+\s*/, ""), 120);
        continue;
      }
      const clean = line.replace(/^#{1,6}\s+/, "").replace(/:$/, "");
      const split = clean.split(">");
      const label = (split.length > 1 ? split.slice(1).join(">") : clean)
        .replace(/^(?:[-•*–]|\d+[.)])\s+/, "")
        .replace(/[!~]\s*$/, "");
      const t = topic(label);
      if (split.length > 1) t.office = clip(split[0], 60);
      t.priority = priorityOf(clean) ?? "M";
      t.due = dueOf(clean);
      if (t.name) {
        topics.push(t);
        cur = t;
        continue;
      }
    }
    // Deeper bullet: what to say under the current topic.
    const prio = priorityOf(body);
    const due = dueOf(body);
    const t = into();
    t.say.push(clip(body.replace(/[!~]\s*$/, ""), 300));
    if (prio === "H" && t.priority === "M") t.priority = "H";
    if (due && !t.due) t.due = due;
  }
  const lonely = loose.t;
  if (lonely && (lonely.say.length || lonely.questions.length || lonely.actions.length)) topics.push(lonely);

  // A topic with sub-lines that are all short tasks reads fine as it is; nothing more to do.
  return {
    kind: kind ?? guessKind(text),
    title,
    date,
    audience,
    topics: topics.filter((t) => t.name),
  };
}

// ---------------------------------------------------------------- Mavae's reply

/** The first {...} object in text (code fences and chatter around it are ignored), parsed. */
export function extractJson(text: string): unknown | null {
  const s = String(text || "");
  for (let start = s.indexOf("{"); start >= 0; start = s.indexOf("{", start + 1)) {
    let depth = 0;
    let inStr = false;
    let esc = false;
    for (let i = start; i < s.length; i++) {
      const c = s[i];
      if (inStr) {
        if (esc) esc = false;
        else if (c === "\\") esc = true;
        else if (c === '"') inStr = false;
        continue;
      }
      if (c === '"') inStr = true;
      else if (c === "{") depth++;
      else if (c === "}" && --depth === 0) {
        try {
          return JSON.parse(s.slice(start, i + 1));
        } catch {
          break;
        }
      }
    }
  }
  return null;
}

const asArr = (v: unknown): any[] => (Array.isArray(v) ? v : []);
const asPriority = (v: unknown): MeetingPriority => {
  const s = String(v ?? "").trim().toUpperCase();
  if ((PRIORITIES as string[]).includes(s)) return s as MeetingPriority;
  if (/^(HIGH|CRITICAL|URGENT|P0|P1)$/.test(s)) return "H";
  if (/^(MED(IUM)?[- ]?HIGH)$/.test(s)) return "MH";
  if (/^(MED(IUM)?|NORMAL|P2)$/.test(s)) return "M";
  if (/^(MED(IUM)?[- ]?LOW)$/.test(s)) return "ML";
  if (/^(LOW|P3|P4)$/.test(s)) return "L";
  return "M";
};

function topicFromJson(raw: any): OrganizedTopic | null {
  const name = clip(raw?.name ?? raw?.title ?? raw?.topic, 160);
  if (!name) return null;
  const t = topic(name);
  t.office = clip(raw?.office ?? raw?.owner ?? raw?.team, 60);
  t.priority = asPriority(raw?.priority);
  t.due = clip(raw?.due ?? raw?.target ?? raw?.date, 40);
  t.status = clip(raw?.status, 60) || "Not started";
  t.roadblock = clip(raw?.roadblock ?? raw?.blocker, 200);
  const say = asArr(raw?.say ?? raw?.points ?? raw?.talkingPoints ?? raw?.lines ?? raw?.notes);
  t.say = say.map((x) => clip(typeof x === "string" ? x : x?.t ?? x?.text, 300)).filter(Boolean);
  for (const q of asArr(raw?.questions)) {
    const text = clip(typeof q === "string" ? q : q?.text ?? q?.q, 200);
    if (!text) continue;
    const fuOn = asArr(q?.followUpOn).map((x) => clip(x, 80).toLowerCase());
    const opts = asArr(q?.options)
      .map((o) => (typeof o === "string" ? { t: clip(o, 80), fu: fuOn.includes(clip(o, 80).toLowerCase()) } : { t: clip(o?.t ?? o?.text, 80), fu: !!(o?.fu ?? o?.followUp) }))
      .filter((o) => o.t);
    t.questions.push({ text, options: opts.length ? opts : DEFAULT_OPTIONS.map((o) => ({ ...o })) });
  }
  const acts = asArr(raw?.followUps ?? raw?.actions ?? raw?.tasks ?? raw?.todos);
  for (const a of acts) {
    const text = clip(typeof a === "string" ? a : a?.text ?? a?.t ?? a?.name, 200);
    if (text) t.actions.push({ text, owner: clip(typeof a === "string" ? "" : a?.owner, 60), due: clip(typeof a === "string" ? "" : a?.due ?? a?.date, 40) });
  }
  for (const b of asArr(raw?.blockers)) {
    const text = clip(typeof b === "string" ? b : b?.text, 200);
    if (text && !t.roadblock) t.roadblock = text;
  }
  return t;
}

/**
 * Reads what Mavae sent back: the notes schema (type, title, items or parents),
 * or a whole saved meeting or project. Returns null if no usable JSON is there.
 */
export function fromMavaeJson(text: string): Organized | null {
  const raw: any = extractJson(text);
  if (!raw || typeof raw !== "object") return null;
  const parentsLike = asArr(raw.parents);
  const itemsLike = asArr(raw.items ?? raw.topics ?? raw.agenda);
  let kind: "meeting" | "project" = String(raw.type ?? raw.kind ?? "").toLowerCase() === "project" ? "project" : "meeting";
  if (!raw.type && !raw.kind && parentsLike.length && !itemsLike.length) kind = "project";
  const source = kind === "project" && parentsLike.length ? parentsLike : itemsLike.length ? itemsLike : parentsLike;
  const topics: OrganizedTopic[] = [];
  for (const r of source) {
    const t = topicFromJson(r);
    if (!t) continue;
    // A saved project's tasks ({text, date, st}) are this topic's actions.
    if (!t.actions.length && asArr(r?.tasks).length) {
      for (const task of asArr(r.tasks)) {
        const tx = clip(task?.text, 200);
        if (tx) t.actions.push({ text: tx, owner: clip(task?.owner, 60), due: clip(task?.date ?? task?.due, 40) });
      }
    }
    if (r?.quad && !r?.priority) t.priority = r.quad === "q1" ? "H" : r.quad === "q2" ? "MH" : "M";
    topics.push(t);
  }
  if (!topics.length) return null;
  return {
    kind,
    title: clip(raw.title ?? raw.name, 120),
    date: clip(raw.date, 60),
    audience: clip(raw.audience, 120),
    topics,
  };
}

/** What gets sent to Mavae (no email addresses are ever included). */
export function notesPrompt(notes: string, want: "meeting" | "project" | "either" = "either", max = 2200): string {
  const choice =
    want === "either"
      ? 'Decide whether these notes are best as a meeting runner ("meeting") or a project ("project").'
      : `Organize these notes as a ${want === "meeting" ? "meeting runner" : "project"}.`;
  return [
    "Please organize my unorganized notes.",
    choice,
    "Reply with ONE JSON object only, no other text, in this shape:",
    '{"type":"meeting"|"project","title":"","date":"","audience":"","items":[{"name":"","office":"","priority":"H|MH|M|ML|L","due":"","status":"","roadblock":"","say":["what I will say, one line each"],"questions":[{"text":"","options":["Done","Need a decision"],"followUpOn":["Need a decision"]}],"followUps":[{"text":"","owner":"","due":""}]}]}',
    "Rules: keep my own wording, do not invent facts, dates or names, and leave a field empty if the notes do not say. Group related lines under one item. Turn anything phrased as a question into a question. Turn anything someone has to do into a follow-up with its owner and due date. For a project, put each item's tasks in followUps.",
    "",
    "NOTES:",
    String(notes || "").slice(0, max),
  ].join("\n");
}

// ---------------------------------------------------------------- building

/** A meeting runner from organized notes. Questions and follow-ups come across. */
export function meetingFromOrganized(
  o: Organized,
  takenIds: string[],
  fallbackTitle = "Meeting",
  now = Date.now()
): Meeting {
  const items: MeetingItem[] = [];
  const followups: MeetingFollowUp[] = [];
  o.topics.forEach((t, n) => {
    const it = blankItem(t.name, t.office, t.priority, t.say, n + 1);
    it.due = t.due;
    it.status = t.status || "Not started";
    it.roadblock = t.roadblock;
    it.questions = t.questions.map((q, i) => ({
      id: `q-${it.id}-${i}`,
      text: q.text,
      options: q.options.map((x) => ({ ...x })),
      answer: null,
    }));
    items.push(it);
    for (const a of t.actions) {
      followups.push({
        id: newId("f", followups.map((x) => x.id)),
        itemId: it.id,
        from: it.name,
        text: a.text,
        owner: a.owner,
        due: a.due,
        done: false,
        ts: followups.length + 1,
      });
      it.needsFollowup = true;
    }
  });
  return {
    id: newId("m", takenIds),
    title: o.title || fallbackTitle,
    date: o.date || new Date(now).toDateString(),
    time: "",
    minutes: 30,
    audience: o.audience,
    projectId: "",
    items,
    followups,
    recipients: [],
    links: [],
    status: "draft",
    createdAt: now,
    updatedAt: now,
  };
}

/** A project from organized notes: each topic is a parent, its actions and lines are tasks. */
export function projectFromOrganized(o: Organized, takenIds: string[], fallbackTitle = "New project"): Project {
  const parents: Parent[] = [];
  for (const t of o.topics) {
    const tasks: Task[] = [];
    for (const a of t.actions) tasks.push(newTask(a.owner ? `${a.text} (${a.owner})` : a.text, a.due, "todo", []));
    // With no explicit actions, the lines the notes gave are the work.
    if (!t.actions.length) for (const s of t.say) tasks.push(newTask(s, "", "todo", []));
    for (const q of t.questions) tasks.push(newTask(`Decide: ${q.text}`, "", "todo", []));
    if (t.roadblock && tasks.length) tasks[0].blockers.push({ text: t.roadblock, owner: t.office, res: false });
    parents.push({
      id: uniqueId(slugify(t.name) || "item", parents.map((p) => p.id)),
      name: t.name,
      quad: quadFromPriority(t.priority),
      owner: t.office,
      target: t.due,
      mode: "auto",
      tasks,
      links: [],
      cm: [],
    });
  }
  const name = o.title || fallbackTitle;
  return {
    id: uniqueId(slugify(name) || "project", takenIds),
    name,
    version: 0,
    parents,
    links: [],
    cm: [],
  };
}
