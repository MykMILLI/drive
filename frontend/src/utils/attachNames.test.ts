import { describe, expect, it } from "vitest";
import { linkFor, safeName, sizeLabel, uniqueName } from "./attachNames";
import { parseLink, viewKind, drivePath } from "./links";

describe("attachment names", () => {
  it("never replaces a file that is there", () => {
    expect(uniqueName("plan.pdf", ["Plan.PDF", "plan (2).pdf"])).toBe("plan (3).pdf");
    expect(uniqueName("notes", ["notes"])).toBe("notes (2)");
    expect(uniqueName("a.txt", [])).toBe("a.txt");
  });
  it("cleans a file name", () => {
    expect(safeName('Re: Q4 / budget?*.eml')).toBe("Re Q4 budget .eml");
    expect(safeName("   ")).toBe("untitled");
    expect(safeName("..hidden")).toBe("hidden");
  });
  it("makes the stored address for a Drive path, the same way parseLink does", () => {
    expect(linkFor("/Meetings/m-1/Q4 plan.pdf")).toBe("/files/Meetings/m-1/Q4%20plan.pdf");
    expect(parseLink("/Meetings/m-1/Q4 plan.pdf")!.url).toBe(linkFor("/Meetings/m-1/Q4 plan.pdf"));
    expect(drivePath(linkFor("/Meetings/m-1/Q4 plan.pdf"))).toBe("/Meetings/m-1/Q4 plan.pdf");
  });
  it("says how big", () => {
    expect([512, 2048, 5 * 1048576].map(sizeLabel)).toEqual(["512 B", "2.0 KB", "5.0 MB"]);
  });
});

describe("how a file is shown", () => {
  it("picks a viewer by type", () => {
    const k = (p: string) => viewKind(parseLink(p)!.url);
    expect(k("/a/b.eml")).toBe("eml");
    expect(k("/a/b.MSG")).toBe("msg");
    expect(k("/a/b.png")).toBe("image");
    expect(k("/a/b.mp4")).toBe("video");
    expect(k("/a/b.mp3")).toBe("audio");
    expect(k("/a/b.pdf")).toBe("pdf");
    expect(k("/a/b.md")).toBe("text");
    expect(k("/a/b.xlsx")).toBe("none");
    expect(viewKind("https://example.com/x.pdf")).toBe("none");
  });
  it("tags emails and images when attached", () => {
    expect(parseLink("/Inbox/Re plan.msg")!.kind).toBe("email");
    expect(parseLink("/Pics/site.jpg")!.kind).toBe("image");
  });
});
