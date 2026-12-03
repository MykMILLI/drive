/**
 * "Ask Mavae" from any Drive page. Works out where the person is (a file, a
 * folder, some selected files, a project, a meeting) and writes the opening
 * message that hands that over to Mavae, who already has access to their Drive.
 */

export interface AskContext {
  kind: "file" | "folder" | "selection" | "project" | "meeting" | "projects" | "meetings" | "page";
  /** One line saying where the person is, for the panel. */
  title: string;
  /** Drive path of the file or folder, when there is one. */
  path?: string;
  /** Drive paths of the selected files. */
  paths?: string[];
  /** Project or meeting id. */
  id?: string;
}

interface Item {
  path?: string;
  name?: string;
  isDir?: boolean;
}

export interface AskInput {
  /** The router path, such as /files/Documents/plan.pdf */
  route: string;
  /** What the file store holds: the open file or folder, if any. */
  req?: (Item & { items?: Item[] }) | null;
  /** Indexes of the selected items in req.items. */
  selected?: number[];
}

const decode = (s: string) => {
  try {
    return decodeURIComponent(s);
  } catch (e) {
    return s;
  }
};

const clean = (p: string) => ("/" + p.replace(/^\/+/, "")).replace(/\/{2,}/g, "/");
const last = (p: string) => p.replace(/\/+$/, "").split("/").pop() || "/";

export function describeContext(i: AskInput): AskContext {
  const route = i.route || "/";
  const files = route.match(/^\/files(\/.*)?$/);
  if (files) {
    const here = clean(decode(files[1] || "/"));
    const req = i.req;
    const chosen = (i.selected || [])
      .map((n) => req?.items?.[n])
      .filter((x): x is Item => !!x && !!x.path)
      .slice(0, 8);
    if (chosen.length) {
      const paths = chosen.map((c) => clean(c.path!));
      return {
        kind: "selection",
        title: paths.length === 1 ? `${last(paths[0])} (selected)` : `${paths.length} selected items`,
        path: paths[0],
        paths,
      };
    }
    if (req && req.isDir === false) {
      const p = clean(req.path || here);
      return { kind: "file", title: last(p), path: p };
    }
    return { kind: "folder", title: here === "/" ? "your files" : last(here), path: here };
  }
  const meeting = route.match(/^\/meetings\/([^/]+)/);
  if (meeting) return { kind: "meeting", title: "this meeting", id: decode(meeting[1]) };
  const project = route.match(/^\/projects\/([^/]+)/);
  if (project) return { kind: "project", title: "this project", id: decode(project[1]) };
  if (/^\/meetings\/?$/.test(route)) return { kind: "meetings", title: "your meetings" };
  if (/^\/projects\/?$/.test(route)) return { kind: "projects", title: "your projects" };
  return { kind: "page", title: "Drive" };
}

/** Quick questions that make sense for where the person is. */
export function quickAsks(c: AskContext): { id: string; label: string; text: string }[] {
  switch (c.kind) {
    case "file":
      return [
        { id: "about", label: "What is in this file?", text: "Read it and tell me what it is and what matters in it." },
        { id: "sum", label: "Summarize it", text: "Give me a short summary, then any dates, amounts, names or decisions in it." },
        { id: "act", label: "What should I do with it?", text: "Tell me what actions or follow-ups it calls for, and who they belong to." },
        { id: "rel", label: "Find related files", text: "Search my Drive for related files and tell me which ones go with it." },
      ];
    case "selection":
      return [
        { id: "cmp", label: "Compare them", text: "Look at these and tell me how they differ and which one I should keep." },
        { id: "sum", label: "Summarize them", text: "Summarize each one in a line or two." },
        { id: "org", label: "Where should they go?", text: "Suggest where in my Drive these belong and how to name them. Do not move anything yet." },
      ];
    case "folder":
      return [
        { id: "what", label: "What is in here?", text: "Look at this folder and tell me what is in it and what stands out." },
        { id: "org", label: "How would you organize it?", text: "Suggest a tidier structure for it. Do not move anything yet." },
        { id: "find", label: "Help me find something", text: "I am looking for a file in here. Ask me what it is." },
      ];
    case "meeting":
      return [
        { id: "prep", label: "Help me prepare", text: "Help me prepare for it: what to open with, what order to cover things, and what could derail it." },
        { id: "fu", label: "What follow-ups are open?", text: "List the open follow-ups with owners and dates, and add the ones that need a place or a date to my agenda." },
        { id: "recap", label: "Draft the recap", text: "Draft a short recap email: what was covered, decisions, and follow-ups." },
      ];
    case "project":
      return [
        { id: "stat", label: "Where does it stand?", text: "Tell me where it stands, what is blocked and what is due soon." },
        { id: "next", label: "What is next?", text: "Tell me the next three things to do and who should do them." },
        { id: "mtg", label: "Turn it into a meeting", text: "Help me turn it into a meeting runner for the open items." },
      ];
    default:
      return [
        { id: "find", label: "Find a file", text: "Help me find a file. Ask me what I remember about it." },
        { id: "today", label: "What do I have today?", text: "Tell me what my meetings and follow-ups look like today." },
        { id: "help", label: "What can you do here?", text: "Tell me what you can do with my Drive." },
      ];
  }
}

/** The opening message for Mavae. Short, because it travels in a web address. */
export function askPrompt(c: AskContext, question: string): string {
  const q = question.trim().slice(0, 1500);
  const where: string[] = [];
  switch (c.kind) {
    case "file":
      where.push(`I'm looking at the file ${c.path} in my Drive.`);
      break;
    case "selection":
      where.push(`I have these selected in my Drive:\n${(c.paths || []).map((p) => `- ${p}`).join("\n")}`);
      break;
    case "folder":
      where.push(`I'm in the folder ${c.path} in my Drive.`);
      break;
    case "meeting":
      where.push(`I'm looking at a meeting in my Drive (id ${c.id}; its summary is /Meetings/${c.id}.brief.txt).`);
      break;
    case "project":
      where.push(`I'm looking at a project in my Drive (id ${c.id}).`);
      break;
    case "meetings":
      where.push("I'm on the Meetings page of my Drive.");
      break;
    case "projects":
      where.push("I'm on the Projects page of my Drive.");
      break;
    default:
      where.push("I'm in my Drive.");
  }
  where.push("You have access to my Drive, so look at it yourself rather than asking me to paste it.");
  return `${where.join(" ")}\n\n${q || "Help me with this."}`.slice(0, 3400);
}

export const MAVAE_ASK_URL = "https://hub.millitop.net/mavae/app";

export function askUrl(prompt: string): string {
  return `${MAVAE_ASK_URL}?ask=${encodeURIComponent(prompt)}`;
}
