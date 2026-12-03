import { describe, expect, it } from "vitest";
import type { Meeting } from "@/types/meetings";
import type { Project } from "@/types/projects";
import {
  addContact,
  addItemLink,
  addMeetingLink,
  removeItemLink,
  removeMeetingLink,
  runnerGroups,
  addLine,
  mavaeBrief,
  addOption,
  addQuestion,
  blankItem,
  editLine,
  editOption,
  editQuestion,
  removeItem,
  removeLine,
  removeOption,
  removeQuestion,
  replaceItem,
  addFollowUp,
  buildRecap,
  clearAnswer,
  coverBlock,
  dashboardRows,
  itemsFromProject,
  itemsFromText,
  mailtoLink,
  meetingBrief,
  normalizeMeeting,
  parseEmails,
  progress,
  rememberContacts,
  saveAnswer,
  sheetGroups,
  suggestContacts,
  syncItemsWithProject,
  toggleDone,
  toggleLine,
} from "./meetingLogic";

const project = (): Project => ({
  id: "net",
  name: "Network refresh",
  version: 1,
  links: [],
  cm: [],
  parents: [
    {
      id: "core",
      name: "Core switches",
      quad: "q1",
      owner: "Main office",
      target: "Dec 20",
      mode: "auto",
      links: [],
      cm: [],
      tasks: [
        { id: "t1", text: "Order switches", date: "2026-12-10", st: "done", blockers: [], links: [], cm: [] },
        {
          id: "t2",
          text: "Schedule cutover",
          date: "",
          st: "todo",
          blockers: [{ text: "Vendor has no window", owner: "Sam", res: false }, { text: "Old", owner: "", res: true }],
          links: [],
          cm: [],
        },
      ],
    },
    { id: "wifi", name: "Wi-Fi survey", quad: "q2", owner: "", target: "", mode: "auto", links: [], cm: [], tasks: [] },
    { id: "later", name: "Parked idea", quad: "q4", owner: "", target: "", mode: "auto", links: [], cm: [], tasks: [] },
  ],
});

const meeting = (items = itemsFromProject(project())): Meeting => ({
  id: "m1", title: "IT priorities", date: "Thu Dec 3, 2026", time: "", minutes: 36, audience: "",
  projectId: "net", items, followups: [], recipients: [], links: [], status: "draft", createdAt: 1, updatedAt: 1,
});

describe("itemsFromProject", () => {
  it("makes one item per in-scope parent, skips q4, and maps quadrants to priority", () => {
    const items = itemsFromProject(project());
    expect(items.map((i) => [i.name, i.priority, i.office])).toEqual([
      ["Core switches", "H", "Main office"],
      ["Wi-Fi survey", "MH", ""],
    ]);
  });
  it("makes open roadblocks into questions with follow-up options, and tasks into short lines", () => {
    const [core] = itemsFromProject(project());
    expect(core.questions).toHaveLength(1);
    expect(core.questions[0].options.some((o) => o.fu)).toBe(true);
    expect(core.roadblock).toBe("Vendor has no window");
    expect(core.lines.map((l) => l.t)).toEqual(["1 of 2 tasks done.", "Schedule cutover."]);
  });
});

describe("crossing off", () => {
  it("is locked until the question is answered", () => {
    let m = meeting();
    const id = m.items[0].id;
    expect(coverBlock(m, m.items[0])).toBe("Answer the question first");
    expect(toggleDone(m, id).why).toBe("Answer the question first");
    expect(toggleDone(m, id).meeting.items[0].done).toBe(false);
    m = saveAnswer(m, id, "b-t2-0", "Resolved");
    expect(m.status).toBe("running");
    expect(coverBlock(m, m.items[0])).toBeNull();
    m = toggleDone(m, id).meeting;
    expect(m.items[0].done).toBe(true);
    expect(m.items[0].lines.every((l) => l.d)).toBe(true);
    expect(toggleDone(m, id).meeting.items[0].done).toBe(false);
  });
  it("an answer that needs a follow-up locks the item until the follow-up has a what and a who", () => {
    let m = meeting();
    const id = m.items[0].id;
    m = saveAnswer(m, id, "b-t2-0", "Need a decision");
    expect(m.items[0].needsFollowup).toBe(true);
    expect(coverBlock(m, m.items[0])).toMatch(/follow-up/);
    m = addFollowUp(m, id, { text: "Get a vendor window", owner: "", due: "Dec 8" });
    expect(coverBlock(m, m.items[0])).toMatch(/follow-up/);
    m = { ...m, followups: [] };
    m = addFollowUp(m, id, { text: "Get a vendor window", owner: "Sam", due: "Dec 8" });
    expect(coverBlock(m, m.items[0])).toBeNull();
    expect(m.followups[0].from).toBe("Core switches");
  });
  it("reopening an answer locks the item again", () => {
    let m = meeting();
    const id = m.items[0].id;
    m = toggleDone(saveAnswer(m, id, "b-t2-0", "Resolved"), id).meeting;
    expect(m.items[0].done).toBe(true);
    m = clearAnswer(m, id, "b-t2-0");
    expect(m.items[0].done).toBe(false);
    expect(coverBlock(m, m.items[0])).toBe("Answer the question first");
  });
  it("ignores an answer that is not one of the options", () => {
    const m = meeting();
    expect(saveAnswer(m, m.items[0].id, "b-t2-0", "Nope").items[0].questions[0].answer).toBeNull();
  });
  it("ticking every line leaves the item un-ticked if one is unticked later", () => {
    let m = meeting([itemsFromText("Budget\n- one\n- two")[0]]);
    m = toggleDone(m, m.items[0].id).meeting;
    expect(m.items[0].done).toBe(true);
    m = toggleLine(m, m.items[0].id, 1);
    expect(m.items[0].done).toBe(false);
    expect(m.items[0].lines.map((l) => l.d)).toEqual([true, false]);
  });
});

describe("syncItemsWithProject", () => {
  it("keeps answers, ticks and hand-added items when the project changes", () => {
    const pr = project();
    let m = meeting();
    m = saveAnswer(m, m.items[0].id, "b-t2-0", "Escalate");
    m = toggleLine(m, m.items[0].id, 1);
    m = { ...m, items: [...m.items, ...itemsFromText("Parking")] };
    pr.parents[1].name = "Wi-Fi survey (renamed)";
    const next = syncItemsWithProject(m.items, pr);
    expect(next[0].questions[0].answer).toBe("Escalate");
    expect(next[0].lines[1].d).toBe(true);
    expect(next[1].name).toBe("Wi-Fi survey (renamed)");
    expect(next[next.length - 1].name).toBe("Parking");
    expect(next).toHaveLength(3);
  });
  it("drops an uncovered item whose parent was removed", () => {
    const pr = project();
    const items = itemsFromProject(pr);
    pr.parents = pr.parents.filter((p) => p.id !== "wifi");
    expect(syncItemsWithProject(items, pr).map((i) => i.name)).toEqual(["Core switches"]);
  });
});

describe("views", () => {
  const m = (): Meeting => {
    const items = itemsFromText("Akron > Renovation!\nLocust > Server move\nLocust > Datto ~\nBrooklyn > Sensors");
    items[1].priority = "MH";
    items[3].priority = "U";
    return meeting(items);
  };
  it("groups the sheet by office or priority, most urgent first, and can show only the must-cover", () => {
    expect(sheetGroups(m(), "office", false).map((g) => g.label)).toEqual(["Akron", "Locust", "Brooklyn"]);
    expect(sheetGroups(m(), "priority", false).map((g) => g.label)).toEqual(["High", "Med-High", "Low", "None set"]);
    expect(sheetGroups(m(), "office", true).map((g) => g.label)).toEqual(["Akron", "Locust"]);
  });
  it("builds the dashboard as offices by priority column", () => {
    const rows = dashboardRows(m());
    expect(rows.map((r) => r.office)).toEqual(["Akron", "Locust", "Brooklyn"]);
    expect(rows[1].cells.MH).toHaveLength(1);
    expect(rows[1].cells.X).toHaveLength(1);
  });
  it("counts progress", () => {
    expect(progress(meeting())).toEqual({ total: 2, done: 0, openQs: 1, followUps: 0 });
  });
});

describe("normalizeMeeting", () => {
  it("upgrades a version-1 meeting", () => {
    const old = {
      id: "m-old", title: "Old", date: "2026-12-03", time: "09:00", projectId: "", recipients: ["a@x.com"], status: "running",
      items: [{ id: "i1", topic: "Budget", office: "General", priority: "must", points: ["one", "two"], covered: true,
        questions: [{ id: "q1", text: "Ok?", options: ["Yes", "No"], answer: "Yes", saved: true }],
        followUp: { needed: true, owner: "Sam", text: "Send quote", due: "" } }],
    };
    const n = normalizeMeeting(old)!;
    expect(n.items[0]).toMatchObject({ name: "Budget", priority: "H", office: "", done: true, needsFollowup: true });
    expect(n.items[0].lines.map((l) => l.t)).toEqual(["one", "two"]);
    expect(n.items[0].questions[0].options[0]).toEqual({ t: "Yes", fu: false });
    expect(n.followups[0]).toMatchObject({ itemId: "i1", owner: "Sam", text: "Send quote" });
  });
  it("refuses something that is not a meeting", () => {
    expect(normalizeMeeting(null)).toBeNull();
    expect(normalizeMeeting({ id: 1 })).toBeNull();
  });
});

describe("address book", () => {
  it("parses pasted emails", () => {
    expect(parseEmails('Sam <Sam@X.com>, lee@y.org; sam@x.com bad@')).toEqual(["sam@x.com", "lee@y.org"]);
  });
  it("remembers people and brings the most used to the top", () => {
    let book = rememberContacts([], [{ email: "mykal.mills@millitop.net" }, { email: "sam@x.com", name: "Sam Ortiz" }], 100);
    book = rememberContacts(book, [{ email: "sam@x.com" }], 200);
    expect(book.find((c) => c.email === "mykal.mills@millitop.net")!.name).toBe("Mykal Mills");
    expect(suggestContacts(book, "")[0].email).toBe("sam@x.com");
    expect(suggestContacts(book, "mil")[0].email).toBe("mykal.mills@millitop.net");
    expect(suggestContacts(book, "zzz")).toHaveLength(0);
  });
  it("adds a typed address without counting a use, and ignores duplicates and junk", () => {
    let book = addContact([], "New@X.com");
    book = addContact(book, "new@x.com");
    book = addContact(book, "nonsense");
    expect(book).toHaveLength(1);
    expect(book[0].uses).toBe(0);
  });
});

describe("recap and Mavae", () => {
  const done = (): Meeting => {
    let m = meeting();
    const id = m.items[0].id;
    m = saveAnswer(m, id, "b-t2-0", "Need a decision");
    m = addFollowUp(m, id, { text: "Get a vendor window", owner: "Sam", due: "Dec 8" });
    return toggleDone(m, id).meeting;
  };
  it("lists what was covered, decided, owed and left", () => {
    const { subject, body } = buildRecap(done());
    expect(subject).toBe("Recap: IT priorities (Thu Dec 3, 2026)");
    expect(body).toContain("COVERED\n• Core switches (Main office)");
    expect(body).toContain("→ Need a decision");
    expect(body).toContain("Get a vendor window — Sam (by Dec 8)");
    expect(body).toContain("NOT COVERED\n• Wi-Fi survey");
  });
  it("keeps the mailto link short and addressed", () => {
    const link = mailtoLink(["a@x.com", "b@y.org"], "S", "line of text\n".repeat(400));
    expect(link.startsWith("mailto:a%40x.com,b%40y.org?subject=S")).toBe(true);
    expect(link.length).toBeLessThanOrEqual(1900);
  });
  it("gives Mavae a brief without email addresses", () => {
    const m = { ...done(), recipients: ["secret@x.com"] };
    const brief = meetingBrief(m);
    expect(brief).toContain("Core switches");
    expect(brief).toContain("[covered]");
    expect(brief).not.toContain("secret@x.com");
  });
});

describe("itemsFromText", () => {
  it("reads topics, offices, priority marks and bullet lines", () => {
    const items = itemsFromText("Main office > Core switches!\n- cutover date\n- vendor window\nWi-Fi survey ~\n\nBudget");
    expect(items.map((i) => [i.name, i.office, i.priority])).toEqual([
      ["Core switches", "Main office", "H"],
      ["Wi-Fi survey", "", "L"],
      ["Budget", "", "M"],
    ]);
    expect(items[0].lines.map((l) => l.t)).toEqual(["cutover date", "vendor window"]);
  });
});

describe("editing an item", () => {
  const base = () => {
    const it = blankItem("Core switches", "Main", "H", ["one", "two"], 1);
    it.id = "i1";
    return it;
  };
  it("edits lines", () => {
    let it = addLine(base(), "  three ");
    expect(it.lines.map((l) => l.t)).toEqual(["one", "two", "three"]);
    expect(addLine(it, "   ")).toBe(it);
    it = editLine(it, 0, "uno");
    it = removeLine(it, 1);
    expect(it.lines.map((l) => l.t)).toEqual(["uno", "three"]);
  });
  it("builds questions with their options and follow-up flags", () => {
    let it = addQuestion(base(), "Which vendor?", [{ t: "Ubiquiti", fu: false }, { t: "Cisco", fu: true }]);
    const qid = it.questions[0].id;
    it = addOption(it, qid, "Other", true);
    it = addOption(it, qid, "other", false);
    expect(it.questions[0].options.map((o) => o.t)).toEqual(["Ubiquiti", "Cisco", "Other"]);
    it = editOption(it, qid, 0, { fu: true });
    expect(it.questions[0].options[0].fu).toBe(true);
    expect(addQuestion(it, " ")).toBe(it);
    expect(addQuestion(base(), "Ready?").questions[0].options.length).toBeGreaterThan(1);
  });
  it("keeps a saved answer when its option is renamed, drops it when removed", () => {
    let it = addQuestion(base(), "Which?", [{ t: "A", fu: false }, { t: "B", fu: false }]);
    const qid = it.questions[0].id;
    it = { ...it, questions: [{ ...it.questions[0], answer: "A" }] };
    expect(editOption(it, qid, 0, { t: "A2" }).questions[0].answer).toBe("A2");
    expect(editOption(it, qid, 1, { t: "B2" }).questions[0].answer).toBe("A");
    expect(removeOption(it, qid, 0).questions[0].answer).toBeNull();
    expect(removeQuestion(it, qid).questions).toHaveLength(0);
    expect(editQuestion(it, qid, "Which one?").questions[0].text).toBe("Which one?");
  });
  it("removes an item with its follow-ups and renumbers", () => {
    const a = base();
    const b = { ...blankItem("Wi-Fi", "", "M", [], 2), id: "i2" };
    let m: Meeting = { ...meetingWith([a, b]) };
    m = addFollowUp(m, "i1", { text: "x", owner: "o", due: "" });
    const r = removeItem(m, "i1");
    expect(r.items.map((i) => [i.id, i.order])).toEqual([["i2", 1]]);
    expect(r.followups).toHaveLength(0);
    expect(replaceItem(m, { ...a, name: "Core" }).items[0].name).toBe("Core");
  });
});

function meetingWith(items: any[]): Meeting {
  return { id: "m", title: "t", date: "", time: "", minutes: 0, audience: "", projectId: "", items, followups: [], recipients: [], links: [], status: "draft", createdAt: 1, updatedAt: 1 };
}

describe("where and when, and Mavae's summary", () => {
  it("keeps a place, day and time on a follow-up and drops junk", () => {
    const it = blankItem("Site visit", "", "M", [], 1);
    it.id = "iv";
    let m = meetingWith([it]);
    m = addFollowUp(m, "iv", { text: "Walk the annex", owner: "Mykal", due: "", place: "  Annex, 12 Main St ", date: "2026-12-10", time: "09:30", calendar: true });
    m = addFollowUp(m, "iv", { text: "Bad", owner: "x", due: "", place: "", date: "Dec 10", time: "9am", calendar: false });
    expect(m.followups[0]).toMatchObject({ place: "Annex, 12 Main St", date: "2026-12-10", time: "09:30", calendar: true });
    expect(m.followups[1].date).toBeUndefined();
    expect(m.followups[1].time).toBeUndefined();
    expect(m.followups[1].calendar).toBeUndefined();
    const back = normalizeMeeting(JSON.parse(JSON.stringify(m)))!;
    expect(back.followups[0].calendar).toBe(true);
  });
  it("builds a brief with no email addresses", () => {
    const it = blankItem("Core", "Main", "H", ["x"], 1);
    it.id = "i1";
    let m = meetingWith([it]);
    m.recipients = ["boss@example.com"];
    m = addFollowUp(m, "i1", { text: "Order cables", owner: "Dana", due: "Dec 8" });
    const b = mavaeBrief(m);
    expect(JSON.stringify(b)).not.toContain("example.com");
    expect(b.followups[0]).toMatchObject({ text: "Order cables", owner: "Dana", done: false });
    expect(b.points[0].name).toBe("Core");
    expect(JSON.stringify(b).length).toBeLessThan(8000);
  });
});

describe("links on meetings", () => {
  const mk = (): Meeting => {
    const a = blankItem("Low one", "", "L", [], 1);
    const b = blankItem("High one", "", "H", [], 2);
    const c = blankItem("Another high", "", "H", [], 3);
    c.section = "wins";
    const d = blankItem("Medium", "", "M", [], 4);
    return {
      id: "m-x", title: "T", date: "", time: "", minutes: 0, audience: "", projectId: "",
      items: [a, b, c, d], followups: [], recipients: [], links: [], status: "draft", createdAt: 1, updatedAt: 1,
    };
  };

  it("attaches a link, a document and a video to a point, and removes one", () => {
    let m = mk();
    const id = m.items[1].id;
    m = addItemLink(m, id, "https://example.com/spec");
    m = addItemLink(m, id, "/Documents/plan.pdf");
    m = addItemLink(m, id, "https://youtu.be/xyz");
    expect(m.items[1].links.map((l) => l.kind)).toEqual(["web", "doc", "video"]);
    expect(m.items[0].links).toEqual([]);
    m = removeItemLink(m, id, m.items[1].links[0].id);
    expect(m.items[1].links).toHaveLength(2);
  });

  it("ignores a bad link and a repeat", () => {
    let m = mk();
    const id = m.items[0].id;
    expect(addItemLink(m, id, "javascript:alert(1)")).toBe(m);
    m = addItemLink(m, id, "https://example.com/");
    m = addItemLink(m, id, "https://example.com/");
    expect(m.items[0].links).toHaveLength(1);
  });

  it("attaches materials to the whole meeting", () => {
    let m = addMeetingLink(mk(), "https://example.com/agenda.pdf", "Agenda");
    expect(m.links[0]).toMatchObject({ name: "Agenda", kind: "doc" });
    m = removeMeetingLink(m, m.links[0].id);
    expect(m.links).toEqual([]);
  });

  it("keeps links through save and load, and loads old meetings without them", () => {
    const m = addItemLink(addMeetingLink(mk(), "https://example.com/a"), mk().items[0].id, "x.com");
    const back = normalizeMeeting(JSON.parse(JSON.stringify(m)))!;
    expect(back.links).toHaveLength(1);
    const old = JSON.parse(JSON.stringify(mk()));
    delete old.links;
    old.items.forEach((i: any) => delete i.links);
    const o = normalizeMeeting(old)!;
    expect(o.links).toEqual([]);
    expect(o.items.every((i) => Array.isArray(i.links))).toBe(true);
  });
});

describe("runner order", () => {
  const items = () => {
    const mk = (n: string, p: any, s: any, o: number) => ({ ...blankItem(n, "", p, [], o), section: s });
    return [mk("low", "L", "priorities", 1), mk("high-wins", "H", "wins", 2), mk("med", "M", "priorities", 3), mk("high", "H", "priorities", 4)];
  };
  const m = (): Meeting => ({
    id: "m", title: "", date: "", time: "", minutes: 0, audience: "", projectId: "", items: items(),
    followups: [], recipients: [], links: [], status: "draft", createdAt: 1, updatedAt: 1,
  });

  it("goes from High down across sections, ties in written order", () => {
    const g = runnerGroups(m(), "priority");
    expect(g.map((x) => x.label)).toEqual(["HIGH", "MEDIUM", "LOW"]);
    expect(g.flatMap((x) => x.items.map((i) => i.name))).toEqual(["high-wins", "high", "med", "low"]);
  });

  it("can still group by section, each sorted by priority", () => {
    const g = runnerGroups(m(), "section");
    expect(g.map((x) => x.id)).toEqual(["priorities", "wins"]);
    expect(g[0].items.map((i) => i.name)).toEqual(["high", "med", "low"]);
  });
});

describe("a project's links reach the meeting", () => {
  it("carries a parent's links onto its agenda item", () => {
    const pr: Project = {
      id: "p", name: "P", version: 1, links: [], cm: [],
      parents: [{ id: "a", name: "A", quad: "q1", owner: "", target: "", mode: "auto", tasks: [], cm: [], links: [{ id: "1", name: "Spec", url: "https://a.com/spec.pdf", at: 1 }] }],
    };
    expect(itemsFromProject(pr)[0].links.map((l) => [l.name, l.kind])).toEqual([["Spec", "doc"]]);
  });
});

describe("Mavae's summary lists what is attached", () => {
  it("names the files with their Drive paths, never web addresses' details", () => {
    let m = addMeetingLink(blankMeetingForBrief(), "/Meetings/m-b/agenda.pdf", "Agenda");
    m = addItemLink(m, m.items[0].id, "/Meetings/m-b/Re cutover.msg");
    m = addItemLink(m, m.items[0].id, "https://example.com/secret?token=abc");
    const b = mavaeBrief(m);
    expect(b.files).toEqual([
      { name: "Agenda", kind: "doc", path: "/Meetings/m-b/agenda.pdf" },
      { point: "Only point", name: "Re cutover.msg", kind: "email", path: "/Meetings/m-b/Re cutover.msg" },
      { point: "Only point", name: "example.com", kind: "web" },
    ]);
    expect(JSON.stringify(b)).not.toContain("token=abc");
  });
});

function blankMeetingForBrief(): Meeting {
  return {
    id: "m-b", title: "T", date: "", time: "", minutes: 0, audience: "", projectId: "",
    items: [blankItem("Only point", "", "H", [], 1)], followups: [], recipients: [], links: [], status: "draft", createdAt: 1, updatedAt: 1,
  };
}
