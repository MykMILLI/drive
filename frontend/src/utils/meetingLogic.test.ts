import { describe, expect, it } from "vitest";
import type { Meeting, MeetingItem } from "@/types/meetings";
import type { Project } from "@/types/projects";
import {
  addContact,
  blankItem,
  buildRecap,
  coverBlock,
  groupByOffice,
  itemsFromProject,
  itemsFromText,
  mailtoLink,
  parseEmails,
  priorityFromQuad,
  progress,
  rememberContacts,
  saveAnswer,
  suggestContacts,
  syncItemsWithProject,
  toggleCovered,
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
      target: "2026-12-20",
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

describe("itemsFromProject", () => {
  it("makes one item per in-scope parent and skips q4", () => {
    const items = itemsFromProject(project());
    expect(items.map((i) => i.topic)).toEqual(["Core switches", "Wi-Fi survey"]);
    expect(priorityFromQuad("q4")).toBeNull();
    expect(items[0].priority).toBe("must");
    expect(items[0].office).toBe("Main office");
    expect(items[1].office).toBe("General");
  });
  it("turns open roadblocks into questions and lists open tasks as short points", () => {
    const [core] = itemsFromProject(project());
    expect(core.questions).toHaveLength(1);
    expect(core.questions[0].text).toContain("Vendor has no window");
    expect(core.points).toContain("1 of 2 tasks done");
    expect(core.points).toContain("Schedule cutover");
    expect(core.points.some((p) => p.includes("Order switches"))).toBe(false);
  });
});

describe("crossing off", () => {
  it("is locked until the question is answered and saved", () => {
    let [core] = itemsFromProject(project());
    expect(coverBlock(core)).toBe("Answer the question first");
    expect(toggleCovered(core).covered).toBe(false);
    const q = core.questions[0];
    core = saveAnswer(core, q.id, "Not an option");
    expect(coverBlock(core)).not.toBeNull();
    core = saveAnswer(core, q.id, "Resolved");
    expect(coverBlock(core)).toBeNull();
    core = toggleCovered(core);
    expect(core.covered).toBe(true);
    expect(toggleCovered(core).covered).toBe(false);
  });
  it("is locked while a needed follow-up has no owner or text", () => {
    let it: MeetingItem = blankItem("Budget", "Finance", "must");
    it = { ...it, followUp: { needed: true, owner: "", text: "Send quote", due: "" } };
    expect(coverBlock(it)).toBe("Add who owns the follow-up first");
    it = { ...it, followUp: { ...it.followUp, owner: "Lee" } };
    expect(toggleCovered(it).covered).toBe(true);
  });
});

describe("syncItemsWithProject", () => {
  it("keeps answers, covered state and hand-added items when the project changes", () => {
    const pr = project();
    let items = itemsFromProject(pr);
    items[0] = saveAnswer(items[0], items[0].questions[0].id, "Escalate");
    items[0] = toggleCovered(items[0]);
    items.push(blankItem("Parking", "Main office"));
    pr.parents[1].name = "Wi-Fi survey (renamed)";
    const next = syncItemsWithProject(items, pr);
    expect(next[0].covered).toBe(true);
    expect(next[0].questions[0].answer).toBe("Escalate");
    expect(next[1].topic).toBe("Wi-Fi survey (renamed)");
    expect(next[next.length - 1].topic).toBe("Parking");
    expect(next).toHaveLength(3);
  });
  it("drops an uncovered item whose parent was removed", () => {
    const pr = project();
    const items = itemsFromProject(pr);
    pr.parents = pr.parents.filter((p) => p.id !== "wifi");
    expect(syncItemsWithProject(items, pr).map((i) => i.topic)).toEqual(["Core switches"]);
  });
});

describe("groupByOffice", () => {
  it("groups by office then priority, General last, and can show must-cover only", () => {
    const items = [
      blankItem("A", "Zeta", "must"),
      blankItem("B", "Alpha", "fyi"),
      blankItem("C", "General", "must"),
      blankItem("D", "Alpha", "must"),
    ];
    const groups = groupByOffice(items);
    expect(groups.map((g) => g.office)).toEqual(["Alpha", "Zeta", "General"]);
    expect(groups[0].byPriority.must).toHaveLength(1);
    expect(groups[0].byPriority.fyi).toHaveLength(1);
    expect(groupByOffice(items, true).map((g) => g.office)).toEqual(["Alpha", "Zeta", "General"]);
    expect(groupByOffice(items, true)[0].count).toBe(1);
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

describe("recap", () => {
  const meeting = (): Meeting => {
    const items = itemsFromProject(project());
    items[0] = saveAnswer(items[0], items[0].questions[0].id, "Need a decision");
    items[0] = toggleCovered(items[0]);
    items[0] = { ...items[0], followUp: { needed: true, owner: "Sam", text: "Get a vendor window", due: "2026-12-08" } };
    return {
      id: "m1", title: "IT priorities", date: "2026-12-03", time: "09:00", location: "", projectId: "net",
      attendees: [], items, recipients: ["sam@x.com"], status: "done", createdAt: 1, updatedAt: 1,
    };
  };
  it("lists what was covered, decided, owed and left", () => {
    const { subject, body } = buildRecap(meeting());
    expect(subject).toBe("Recap: IT priorities (2026-12-03)");
    expect(body).toContain("COVERED\n• Core switches (Main office)");
    expect(body).toContain("→ Need a decision");
    expect(body).toContain("Get a vendor window — Sam (by 2026-12-08)");
    expect(body).toContain("NOT COVERED\n• Wi-Fi survey");
  });
  it("keeps the mailto link short and addressed", () => {
    const long = "line of text\n".repeat(400);
    const link = mailtoLink(["a@x.com", "b@y.org"], "S", long);
    expect(link.startsWith("mailto:a%40x.com,b%40y.org?subject=S")).toBe(true);
    expect(link.length).toBeLessThanOrEqual(1900);
  });
  it("counts progress", () => {
    const p = progress(meeting());
    expect(p).toEqual({ total: 2, covered: 1, mustLeft: 0, followUps: 1 });
  });
});

describe("itemsFromText", () => {
  it("reads topics, offices, priority marks and bullet points", () => {
    const items = itemsFromText("Main office > Core switches!\n- cutover date\n- vendor window\nWi-Fi survey ~\n\nBudget");
    expect(items.map((i) => [i.topic, i.office, i.priority])).toEqual([
      ["Core switches", "Main office", "must"],
      ["Wi-Fi survey", "General", "fyi"],
      ["Budget", "General", "should"],
    ]);
    expect(items[0].points).toEqual(["cutover date", "vendor window"]);
  });
});
