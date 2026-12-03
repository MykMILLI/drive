import { describe, expect, it } from "vitest";
import { linkKind, mergeLinks, normalizeLinks, parseLink } from "./links";

describe("parseLink", () => {
  it("accepts web links and adds https", () => {
    expect(parseLink("example.com/page")).toMatchObject({ url: "https://example.com/page", kind: "web", name: "example.com" });
  });
  it("tells videos and documents apart", () => {
    expect(parseLink("https://youtu.be/abc123")!.kind).toBe("video");
    expect(parseLink("https://vimeo.com/12345")!.kind).toBe("video");
    expect(parseLink("https://example.com/talk.mp4")!.kind).toBe("video");
    expect(parseLink("https://example.com/Plan.PDF")).toMatchObject({ kind: "doc", name: "Plan.PDF" });
    expect(parseLink("https://docs.google.com/document/d/abc/edit")!.kind).toBe("doc");
    expect(linkKind("https://example.com/")).toBe("web");
  });
  it("lets the person choose the kind and the name", () => {
    expect(parseLink("https://example.com/x", "Kickoff", "video")).toMatchObject({ kind: "video", name: "Kickoff" });
  });
  it("links a file in this Drive by its path", () => {
    expect(parseLink("/Documents/Q4 plan.pdf")).toEqual({ url: "/files/Documents/Q4%20plan.pdf", kind: "doc", name: "Q4 plan.pdf" });
    expect(parseLink("drive:/Videos/demo.mp4")!.kind).toBe("video");
  });
  it("refuses anything that could run script or leave the folder", () => {
    for (const bad of ["javascript:alert(1)", "data:text/html,x", "file:///etc/passwd", "ftp://x.com/a", "/../etc/passwd", "/a/../b", "", "   ", "//evil.com/x", "http://", "nodots"]) {
      expect(parseLink(bad)).toBeNull();
    }
  });
});

describe("stored links", () => {
  it("drops unusable entries and fills in missing fields", () => {
    const out = normalizeLinks([{ url: "https://a.com/v.mp4" }, { url: "javascript:x" }, "junk", { id: "k", name: "Plan", url: "/files/Docs/p.pdf", kind: "doc", at: 5 }]);
    expect(out.map((l) => [l.kind, l.name])).toEqual([["video", "v.mp4"], ["doc", "Plan"]]);
    expect(normalizeLinks(undefined)).toEqual([]);
  });
  it("merges without repeating an address", () => {
    const a = normalizeLinks([{ id: "1", url: "https://a.com/" }]);
    const b = normalizeLinks([{ id: "2", url: "https://a.com/" }, { id: "3", url: "https://b.com/" }]);
    expect(mergeLinks(a, b).map((l) => l.id)).toEqual(["1", "3"]);
  });
});
