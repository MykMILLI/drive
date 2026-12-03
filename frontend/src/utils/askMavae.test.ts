import { describe, expect, it } from "vitest";
import { askPrompt, askUrl, describeContext, quickAsks } from "./askMavae";

describe("where the person is", () => {
  it("knows an open file", () => {
    const c = describeContext({ route: "/files/Documents/Q4%20plan.pdf", req: { path: "/Documents/Q4 plan.pdf", isDir: false } });
    expect(c).toMatchObject({ kind: "file", path: "/Documents/Q4 plan.pdf", title: "Q4 plan.pdf" });
  });
  it("knows a folder, and the root", () => {
    expect(describeContext({ route: "/files/Documents/", req: { path: "/Documents", isDir: true, items: [] } })).toMatchObject({ kind: "folder", path: "/Documents/" });
    expect(describeContext({ route: "/files/" }).title).toBe("your files");
  });
  it("prefers what is selected", () => {
    const req = { path: "/Docs", isDir: true, items: [{ path: "/Docs/a.pdf" }, { path: "/Docs/b.pdf" }, { path: "/Docs/c.pdf" }] };
    expect(describeContext({ route: "/files/Docs/", req, selected: [0] })).toMatchObject({ kind: "selection", title: "a.pdf (selected)" });
    const two = describeContext({ route: "/files/Docs/", req, selected: [0, 2] });
    expect(two.paths).toEqual(["/Docs/a.pdf", "/Docs/c.pdf"]);
    expect(two.title).toBe("2 selected items");
  });
  it("knows projects, meetings and other pages", () => {
    expect(describeContext({ route: "/meetings/m-dec3-it" })).toMatchObject({ kind: "meeting", id: "m-dec3-it" });
    expect(describeContext({ route: "/projects/network-refresh" })).toMatchObject({ kind: "project", id: "network-refresh" });
    expect(describeContext({ route: "/meetings" }).kind).toBe("meetings");
    expect(describeContext({ route: "/settings/global" }).kind).toBe("page");
  });
});

describe("what she is asked", () => {
  it("names the file and says she can look herself", () => {
    const c = describeContext({ route: "/files/a.pdf", req: { path: "/a.pdf", isDir: false } });
    const p = askPrompt(c, quickAsks(c)[0].text);
    expect(p).toContain("/a.pdf");
    expect(p).toContain("access to my Drive");
    expect(p).toContain("tell me what it is");
  });
  it("gives every kind of page some quick questions, and stays short enough for an address", () => {
    for (const r of ["/files/x", "/meetings/m1", "/projects/p1", "/meetings", "/projects", "/settings"]) {
      const c = describeContext({ route: r, req: r === "/files/x" ? { path: "/x", isDir: false } : null });
      expect(quickAsks(c).length).toBeGreaterThan(1);
    }
    const long = askPrompt(describeContext({ route: "/" }), "x".repeat(9000));
    expect(long.length).toBeLessThanOrEqual(3400);
    expect(askUrl(long).startsWith("https://hub.millitop.net/mavae/app?ask=")).toBe(true);
  });
});
