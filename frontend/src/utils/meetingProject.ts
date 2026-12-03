import type { Meeting, MeetingFollowUp, MeetingItem, MeetingPriority } from "@/types/meetings";
import type { Parent, Project, Quad, Task } from "@/types/projects";
import { itemsFromProject, newId } from "./meetingLogic";
import { newTask, slugify, uniqueId } from "./ticketImport";

/**
 * Projects and Meetings work as a pair:
 *  - a project becomes a meeting (its parents are the agenda), and
 *  - a meeting's follow-ups become a project's tasks.
 * These helpers are pure so they can be tested without the app.
 */

/** Meeting priority to project quadrant. Nothing lands out of scope (q4). */
export function quadFromPriority(p: MeetingPriority): Quad {
  if (p === "H") return "q1";
  if (p === "MH") return "q2";
  return "q3";
}

/** A new meeting whose runner is generated from a project. */
export function meetingFromProject(pr: Project, takenIds: string[], now = Date.now()): Meeting {
  return {
    id: newId("m", takenIds),
    title: `${pr.name} review`,
    date: new Date(now).toDateString(),
    time: "",
    minutes: 30,
    audience: "",
    projectId: pr.id,
    items: itemsFromProject(pr),
    followups: [],
    recipients: [],
    links: [],
    status: "draft",
    createdAt: now,
    updatedAt: now,
  };
}

const taskText = (f: MeetingFollowUp) => (f.owner ? `${f.text} (${f.owner})` : f.text);

/** Follow-ups to carry over, in meeting order. Nothing selected means all open ones. */
function chosen(m: Meeting, ids?: string[]): MeetingFollowUp[] {
  const list = ids ? m.followups.filter((f) => ids.includes(f.id)) : m.followups.filter((f) => !f.done);
  return list.filter((f) => f.text.trim());
}

interface Planned {
  key: string;
  name: string;
  item?: MeetingItem;
  tasks: Task[];
}

function plan(m: Meeting, ids?: string[]): Planned[] {
  const out: Planned[] = [];
  const bucket = (key: string, name: string, item?: MeetingItem) => {
    let b = out.find((x) => x.key === key);
    if (!b) {
      b = { key, name, item, tasks: [] };
      out.push(b);
    }
    return b;
  };
  const list = chosen(m, ids);
  for (const f of list) {
    const it = m.items.find((i) => i.id === f.itemId);
    const b = it ? bucket(it.id, it.name, it) : bucket("general", "General follow-ups");
    b.tasks.push(newTask(taskText(f), f.due, f.done ? "done" : "todo", []));
  }
  // Items flagged "needs follow-up" with nothing written yet still get a task.
  if (!ids) {
    for (const it of m.items) {
      if (!it.needsFollowup || it.done) continue;
      if (list.some((f) => f.itemId === it.id)) continue;
      bucket(it.id, it.name, it).tasks.push(newTask(`Follow up: ${it.name}`, it.due, "todo", []));
    }
  }
  return out;
}

const source = (m: Meeting) => ({
  id: newId("c"),
  by: "Meetings",
  at: Date.now(),
  text: `From the meeting "${m.title}"${m.date ? ` (${m.date})` : ""}.`,
  activity: true,
});

/** A new project from a meeting's follow-ups. Returns null when there is nothing to carry over. */
export function projectFromMeeting(m: Meeting, takenProjectIds: string[], ids?: string[]): Project | null {
  const groups = plan(m, ids);
  if (!groups.length) return null;
  const parents: Parent[] = [];
  for (const g of groups) {
    parents.push({
      id: uniqueId(slugify(g.name) || "item", parents.map((p) => p.id)),
      name: g.name,
      quad: g.item ? quadFromPriority(g.item.priority) : "q3",
      owner: g.item ? g.item.office : "",
      target: g.item ? g.item.due : "",
      mode: "auto",
      tasks: g.tasks,
      links: [],
      cm: [],
    });
  }
  return {
    id: uniqueId(slugify(`${m.title} follow-ups`), takenProjectIds),
    name: `${m.title} follow-ups`,
    version: 0,
    parents,
    links: [],
    cm: [source(m)],
  };
}

/**
 * Adds a meeting's follow-ups to an existing project. A follow-up whose agenda
 * item came from one of the project's parents lands under that parent; others
 * go under a parent with the item's name (made if needed). Tasks already there
 * (same text) are skipped, so doing it twice adds nothing.
 */
export function mergeFollowUpsIntoProject(
  pr: Project,
  m: Meeting,
  ids?: string[]
): { project: Project; added: number } {
  const next: Project = JSON.parse(JSON.stringify(pr));
  let added = 0;
  for (const g of plan(m, ids)) {
    let parent =
      (g.item?.fromParentId && next.parents.find((p) => p.id === g.item!.fromParentId)) ||
      next.parents.find((p) => p.name.trim().toLowerCase() === g.name.trim().toLowerCase());
    if (!parent) {
      parent = {
        id: uniqueId(slugify(g.name) || "item", next.parents.map((p) => p.id)),
        name: g.name,
        quad: g.item ? quadFromPriority(g.item.priority) : "q3",
        owner: g.item ? g.item.office : "",
        target: g.item ? g.item.due : "",
        mode: "auto",
        tasks: [],
        links: [],
        cm: [],
      };
      next.parents.push(parent);
    }
    const have = new Set(parent.tasks.map((t) => t.text.trim().toLowerCase()));
    for (const t of g.tasks) {
      if (have.has(t.text.trim().toLowerCase())) continue;
      parent.tasks.push(t);
      have.add(t.text.trim().toLowerCase());
      added++;
    }
  }
  if (added) next.cm.push(source(m));
  return { project: next, added };
}
