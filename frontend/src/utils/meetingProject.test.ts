import { describe, expect, it } from "vitest";
import type { Meeting } from "@/types/meetings";
import type { Project } from "@/types/projects";
import { addFollowUp, blankItem, itemsFromProject, normalizeMeeting, setNeedsFollowup } from "./meetingLogic";
import { mergeFollowUpsIntoProject, meetingFromProject, projectFromMeeting, quadFromPriority } from "./meetingProject";
import {
  extractJson,
  fromMavaeJson,
  guessKind,
  meetingFromOrganized,
  notesPrompt,
  parseNotes,
  projectFromOrganized,
} from "./notesOrganizer";

const project = (): Project => ({
  id: "network-refresh",
  name: "Network refresh",
  version: 3,
  links: [],
  cm: [],
  parents: [
    {
      id: "core",
      name: "Core switches",
      quad: "q1",
      owner: "Main office",
      target: "2026-12-20",
      mode: "auto",
      links: [],
      cm: [],
      tasks: [
        { id: "t1", text: "Order switches", date: "2026-12-05", st: "done", blockers: [], links: [], cm: [] },
        { id: "t2", text: "Schedule cutover", date: "", st: "todo", blockers: [{ text: "Vendor date", owner: "Dell", res: false }], links: [], cm: [] },
      ],
    },
  ],
});

const meeting = (): Meeting => {
  const a = blankItem("Core switches", "Main office", "H", ["Cutover is set."], 1);
  a.id = "i-a";
  a.fromParentId = "core";
  const b = blankItem("Wi-Fi survey", "Annex", "L", [], 2);
  b.id = "i-b";
  let m: Meeting = {
    id: "m-1", title: "IT priorities", date: "Thu Dec 3, 2026", time: "", minutes: 30, audience: "",
    projectId: "", items: [a, b], followups: [], recipients: [], links: [], status: "running", createdAt: 1, updatedAt: 1,
  };
  m = addFollowUp(m, "i-a", { text: "Confirm cutover date", owner: "Mykal", due: "Dec 10" });
  m = addFollowUp(m, "i-a", { text: "Order cables", owner: "", due: "" });
  return m;
};

describe("meeting from a project", () => {
  it("builds a runner from the project's parents", () => {
    const m = meetingFromProject(project(), []);
    expect(m.projectId).toBe("network-refresh");
    expect(m.title).toBe("Network refresh review");
    expect(m.items.map((i) => i.name)).toEqual(["Core switches"]);
    expect(m.items[0].fromParentId).toBe("core");
    expect(m.items[0].questions).toHaveLength(1);
    expect(normalizeMeeting(JSON.parse(JSON.stringify(m)))?.items).toHaveLength(1);
  });
});

describe("project from a meeting", () => {
  it("groups follow-ups under their agenda items", () => {
    const p = projectFromMeeting(meeting(), ["network-refresh"])!;
    expect(p.name).toBe("IT priorities follow-ups");
    expect(p.parents).toHaveLength(1);
    expect(p.parents[0].name).toBe("Core switches");
    expect(p.parents[0].quad).toBe("q1");
    expect(p.parents[0].tasks.map((t) => t.text)).toEqual(["Confirm cutover date (Mykal)", "Order cables"]);
    expect(p.parents[0].tasks[0].date).toBe("Dec 10");
    expect(p.cm[0].text).toContain("IT priorities");
  });

  it("returns null when there is nothing to carry over", () => {
    const m = meeting();
    m.followups = [];
    m.items.forEach((i) => (i.needsFollowup = false));
    expect(projectFromMeeting(m, [])).toBeNull();
  });

  it("only takes the follow-ups picked, and keeps done ones done", () => {
    const m = meeting();
    m.followups[1].done = true;
    const p = projectFromMeeting(m, [], [m.followups[1].id])!;
    expect(p.parents[0].tasks).toHaveLength(1);
    expect(p.parents[0].tasks[0].st).toBe("done");
  });

  it("makes a task for an item flagged needs follow-up with none written", () => {
    let m = meeting();
    m.followups = [];
    m = setNeedsFollowup(m, "i-a", false);
    m = setNeedsFollowup(m, "i-b", true);
    const p = projectFromMeeting(m, [])!;
    expect(p.parents[0].name).toBe("Wi-Fi survey");
    expect(p.parents[0].tasks[0].text).toBe("Follow up: Wi-Fi survey");
  });

  it("makes ids that do not clash", () => {
    const p = projectFromMeeting(meeting(), ["it-priorities-follow-ups"])!;
    expect(p.id).toBe("it-priorities-follow-ups-2");
  });
});

describe("follow-ups into an existing project", () => {
  it("lands under the parent the agenda item came from, once", () => {
    const m = meeting();
    const first = mergeFollowUpsIntoProject(project(), m);
    expect(first.added).toBe(2);
    expect(first.project.parents).toHaveLength(1);
    expect(first.project.parents[0].tasks).toHaveLength(4);
    const again = mergeFollowUpsIntoProject(first.project, m);
    expect(again.added).toBe(0);
    expect(project().parents[0].tasks).toHaveLength(2);
  });

  it("makes a parent for an item the project does not have", () => {
    let m = meeting();
    m = addFollowUp(m, "i-b", { text: "Book survey", owner: "", due: "" });
    const r = mergeFollowUpsIntoProject(project(), m);
    expect(r.project.parents.map((p) => p.name)).toEqual(["Core switches", "Wi-Fi survey"]);
  });

  it("maps priority to quadrant", () => {
    expect(["H", "MH", "M", "ML", "L", "U"].map((p) => quadFromPriority(p as any))).toEqual(["q1", "q2", "q3", "q3", "q3", "q3"]);
  });
});

const NOTES = `# IT priorities
Date: Thu Dec 3, 2026

Network:
- Core switches arrive next week, need cutover plan
  - Cutover is set for the weekend
- Blocker: vendor has not confirmed the date
- Who owns the Wi-Fi survey?
- TODO: Mykal to confirm cutover date by Dec 10

Security
Patch the VPN gateway ASAP
- Action: @Dana send the audit summary
`;

describe("parseNotes", () => {
  const o = parseNotes(NOTES);
  it("reads title, date and topics", () => {
    expect(o.title).toBe("IT priorities");
    expect(o.date).toBe("Thu Dec 3, 2026");
    expect(o.topics.map((t) => t.name)).toEqual(["Network", "Security"]);
  });
  it("sorts lines into say, questions, roadblocks and follow-ups", () => {
    const n = o.topics[0];
    expect(n.say).toContain("Core switches arrive next week, need cutover plan");
    expect(n.say).toContain("Cutover is set for the weekend");
    expect(n.roadblock).toBe("vendor has not confirmed the date");
    expect(n.questions[0].text).toBe("Who owns the Wi-Fi survey?");
    expect(n.actions[0]).toEqual({ text: "Confirm cutover date by Dec 10", owner: "Mykal", due: "Dec 10" });
  });
  it("reads owners written with @", () => {
    expect(o.topics[1].actions[0].owner).toBe("Dana");
  });
  it("raises priority for urgent words and blockers", () => {
    expect(o.topics[1].priority).toBe("H");
    expect(o.topics[0].priority).toBe("H");
  });
  it("uses top-level bullets as topics when there are no headings", () => {
    const f = parseNotes("- Core switches!\n  - cutover date\n- Wi-Fi survey ~\n  - book it");
    expect(f.topics.map((t) => [t.name, t.priority])).toEqual([["Core switches", "H"], ["Wi-Fi survey", "L"]]);
    expect(f.topics[0].say).toEqual(["cutover date"]);
  });
  it("keeps the Office > Topic form", () => {
    expect(parseNotes("Main office > Core switches!").topics[0]).toMatchObject({ office: "Main office", name: "Core switches", priority: "H" });
  });
  it("never throws on empty or odd input", () => {
    expect(parseNotes("").topics).toEqual([]);
    expect(() => parseNotes("{{{ ???\n\n>>>")).not.toThrow();
  });
  it("guesses meeting or project", () => {
    expect(guessKind("Agenda: discuss budget. Questions for the team. Decision needed.")).toBe("meeting");
    expect(guessKind("Project phases: migration milestone, rollout deadline, tasks, launch")).toBe("project");
  });
});

describe("building from organized notes", () => {
  it("makes a runner with questions and follow-ups", () => {
    const m = meetingFromOrganized(parseNotes(NOTES), []);
    expect(m.title).toBe("IT priorities");
    expect(m.items).toHaveLength(2);
    expect(m.items[0].questions[0].options.length).toBeGreaterThan(1);
    expect(m.followups).toHaveLength(2);
    expect(m.items[0].needsFollowup).toBe(true);
    expect(normalizeMeeting(JSON.parse(JSON.stringify(m)))?.followups).toHaveLength(2);
  });
  it("makes a project whose tasks come from the actions", () => {
    const p = projectFromOrganized(parseNotes(NOTES, "project"), ["it-priorities"]);
    expect(p.id).toBe("it-priorities-2");
    expect(p.parents[0].tasks[0].text).toBe("Confirm cutover date by Dec 10 (Mykal)");
    expect(p.parents[0].quad).toBe("q1");
    expect(p.parents[0].tasks.some((t) => t.text.startsWith("Decide:"))).toBe(true);
    expect(p.parents[0].tasks[0].blockers[0].text).toContain("vendor");
  });
});

describe("Mavae's reply", () => {
  const reply = `Sure! Here you go:\n\`\`\`json\n{"type":"project","title":"Wi-Fi rollout","items":[{"name":"Survey","office":"Annex","priority":"high","due":"Dec 12","say":["Walk the floor"],"questions":[{"text":"Which vendor?","options":["Ubiquiti","Cisco"],"followUpOn":["Cisco"]}],"followUps":[{"text":"Book the survey","owner":"Dana","due":"Dec 8"},"Order APs"]}]}\n\`\`\`\nAnything else?`;
  it("finds the JSON among chatter and code fences", () => {
    expect((extractJson(reply) as any).title).toBe("Wi-Fi rollout");
    expect(extractJson("no json here")).toBeNull();
    expect(extractJson('{"a": "}"} trailing')).toEqual({ a: "}" });
  });
  it("reads the notes schema", () => {
    const o = fromMavaeJson(reply)!;
    expect(o.kind).toBe("project");
    expect(o.topics[0].priority).toBe("H");
    expect(o.topics[0].questions[0].options).toEqual([{ t: "Ubiquiti", fu: false }, { t: "Cisco", fu: true }]);
    expect(o.topics[0].actions).toEqual([
      { text: "Book the survey", owner: "Dana", due: "Dec 8" },
      { text: "Order APs", owner: "", due: "" },
    ]);
  });
  it("accepts a saved meeting or project shape too", () => {
    const m = fromMavaeJson(JSON.stringify(meeting()))!;
    expect(m.kind).toBe("meeting");
    expect(m.topics.map((t) => t.name)).toEqual(["Core switches", "Wi-Fi survey"]);
    const p = fromMavaeJson(JSON.stringify(project()))!;
    expect(p.kind).toBe("project");
    expect(p.topics[0].actions.map((a) => a.text)).toEqual(["Order switches", "Schedule cutover"]);
    expect(p.topics[0].priority).toBe("H");
  });
  it("returns null when nothing usable is there", () => {
    expect(fromMavaeJson("sorry, I can't")).toBeNull();
    expect(fromMavaeJson('{"type":"meeting","items":[]}')).toBeNull();
  });
  it("asks without any email address and within the link limit", () => {
    const p = notesPrompt("x".repeat(9000), "either");
    expect(p).toContain("ONE JSON object");
    expect(p.length).toBeLessThan(4000);
    expect(itemsFromProject(project())).toHaveLength(1);
  });
});
