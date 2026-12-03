import { describe, expect, it } from "vitest";
import { decodeWords, htmlToText, parseEml, parseMsg, readCfb } from "./emailParse";

const b64 = (s: string) => btoa(s);

describe("eml", () => {
  const eml = [
    "From: =?UTF-8?B?QW5hIEzDs3Bleg==?= <ana@example.com>",
    "To: Mykal <mykal@example.com>,",
    " Dana <dana@example.com>",
    "Subject: =?utf-8?Q?Core_switches_=E2=80=94_cutover?=",
    "Date: Wed, 02 Dec 2026 15:04:00 -0500",
    'Content-Type: multipart/mixed; boundary="BOUND"',
    "",
    "--BOUND",
    'Content-Type: multipart/alternative; boundary="ALT"',
    "",
    "--ALT",
    'Content-Type: text/plain; charset="utf-8"',
    "Content-Transfer-Encoding: quoted-printable",
    "",
    "The cutover is set for Saturday =E2=80=94 please confirm.=",
    " Thanks!",
    "--ALT",
    "Content-Type: text/html; charset=utf-8",
    "",
    "<p>HTML copy</p>",
    "--ALT--",
    "--BOUND",
    'Content-Type: application/pdf; name="quote.pdf"',
    'Content-Disposition: attachment; filename="quote.pdf"',
    "Content-Transfer-Encoding: base64",
    "",
    b64("%PDF-1.4 fake"),
    "--BOUND--",
    "",
  ].join("\r\n");
  const e = parseEml(eml);
  it("reads the headers, including encoded names and folded lines", () => {
    expect(e.subject).toBe("Core switches — cutover");
    expect(e.from).toBe("Ana López <ana@example.com>");
    expect(e.to).toBe("Mykal <mykal@example.com>, Dana <dana@example.com>");
    expect(e.date).toBe("2026-12-02T20:04:00.000Z");
  });
  it("prefers the plain text body and decodes it", () => {
    expect(e.text).toBe("The cutover is set for Saturday — please confirm. Thanks!");
  });
  it("lists attachments with their size", () => {
    expect(e.attachments).toEqual([{ name: "quote.pdf", size: 13 }]);
  });
  it("falls back to HTML as plain text, never keeping scripts", () => {
    const h = parseEml("Subject: x\r\nContent-Type: text/html\r\n\r\n<style>p{}</style><script>alert(1)</script><p>Hello&nbsp;<b>there</b></p><p>Bye &amp; thanks</p>");
    expect(h.text).toBe("Hello there\nBye & thanks");
    expect(h.text).not.toContain("alert");
  });
  it("copes with junk", () => {
    expect(parseEml("").subject).toBe("");
    expect(decodeWords("plain")).toBe("plain");
    expect(htmlToText("<div>a</div><div>b</div>")).toBe("a\nb");
  });
});

// ---- a small compound-file writer, so .msg reading is tested without a real Outlook file
interface E {
  name: string;
  kind: "root" | "storage" | "stream";
  parent: number;
  data?: Uint8Array;
}
function buildCfb(es: E[]): Uint8Array {
  const SS = 512, MS = 64, FREE = 0xffffffff, END = 0xfffffffe, FATSECT = 0xfffffffd;
  const small = es.map((e) => e.kind === "stream" && e.data!.length < 4096);
  const mini: number[] = [];
  const miniFat: number[] = [];
  const start: number[] = es.map(() => END);
  es.forEach((e, i) => {
    if (!small[i]) return;
    const n = Math.max(1, Math.ceil(e.data!.length / MS));
    start[i] = miniFat.length;
    for (let k = 0; k < n; k++) miniFat.push(k === n - 1 ? END : miniFat.length + 1);
    const padded = new Uint8Array(n * MS);
    padded.set(e.data!);
    mini.push(...padded);
  });
  const dirSecs = Math.ceil(es.length / 4);
  const miniFatSecs = Math.ceil(Math.max(1, miniFat.length) / 128);
  const miniSecs = Math.ceil(mini.length / SS);
  let next = 1 + dirSecs + miniFatSecs;
  const fat: number[] = new Array(128).fill(FREE);
  fat[0] = FATSECT;
  const chainFor = (first: number, n: number) => {
    for (let k = 0; k < n; k++) fat[first + k] = k === n - 1 ? END : first + k + 1;
  };
  chainFor(1, dirSecs);
  chainFor(1 + dirSecs, miniFatSecs);
  const rootStart = miniSecs ? next : END;
  if (miniSecs) {
    chainFor(next, miniSecs);
    next += miniSecs;
  }
  const bigParts: [number, Uint8Array][] = [];
  es.forEach((e, i) => {
    if (e.kind !== "stream" || small[i]) return;
    const n = Math.ceil(e.data!.length / SS);
    start[i] = next;
    chainFor(next, n);
    bigParts.push([next, e.data!]);
    next += n;
  });
  const out = new Uint8Array((next + 1) * SS);
  const dv = new DataView(out.buffer);
  [0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1].forEach((b, i) => (out[i] = b));
  dv.setUint16(24, 0x3e, true); dv.setUint16(26, 3, true); dv.setUint16(28, 0xfffe, true);
  dv.setUint16(30, 9, true); dv.setUint16(32, 6, true);
  dv.setUint32(44, 1, true); dv.setUint32(48, 1, true); dv.setUint32(56, 4096, true);
  dv.setUint32(60, miniFat.length ? 1 + dirSecs : END, true); dv.setUint32(64, miniFat.length ? miniFatSecs : 0, true);
  dv.setUint32(68, END, true); dv.setUint32(72, 0, true);
  for (let i = 0; i < 109; i++) dv.setUint32(76 + i * 4, i === 0 ? 0 : FREE, true);
  fat.forEach((v, i) => dv.setUint32(SS + i * 4, v, true));
  miniFat.forEach((v, i) => dv.setUint32((2 + dirSecs) * SS + i * 4, v, true));
  // directory
  const kids = es.map((_, i) => es.map((x, j) => (x.parent === i && j !== i && j !== 0 ? j : -1)).filter((j) => j >= 0));
  es.forEach((e, i) => {
    const o = 2 * SS + i * 128;
    for (let k = 0; k < e.name.length; k++) dv.setUint16(o + k * 2, e.name.charCodeAt(k), true);
    dv.setUint16(o + 64, (e.name.length + 1) * 2, true);
    out[o + 66] = e.kind === "root" ? 5 : e.kind === "storage" ? 1 : 2;
    out[o + 67] = 1;
    dv.setUint32(o + 68, FREE, true);
    const k = kids[i];
    dv.setUint32(o + 72, FREE, true);
    dv.setUint32(o + 76, k.length ? k[0] : FREE, true);
    dv.setUint32(o + 116, e.kind === "root" ? rootStart : start[i], true);
    dv.setUint32(o + 120, e.kind === "root" ? mini.length : e.kind === "stream" ? e.data!.length : 0, true);
  });
  // chain siblings through "right"
  kids.forEach((k) => k.forEach((c, n) => dv.setUint32(2 * SS + c * 128 + 72, n + 1 < k.length ? k[n + 1] : FREE, true)));
  if (miniSecs) out.set(Uint8Array.from(mini), (rootStart + 1) * SS);
  bigParts.forEach(([s, d]) => out.set(d, (s + 1) * SS));
  return out;
}
const u16 = (s: string) => Uint8Array.from([...s].flatMap((c) => [c.charCodeAt(0) & 255, c.charCodeAt(0) >> 8]));

describe("msg", () => {
  const big = new Uint8Array(5000).map((_, i) => 65 + (i % 26));
  const files: E[] = [
    { name: "Root Entry", kind: "root", parent: 0 },
    { name: "__substg1.0_0037001F", kind: "stream", parent: 0, data: u16("Dec 3 priorities") },
    { name: "__substg1.0_0C1A001F", kind: "stream", parent: 0, data: u16("Ana López") },
    { name: "__substg1.0_5D01001F", kind: "stream", parent: 0, data: u16("ana@example.com") },
    { name: "__substg1.0_0E04001F", kind: "stream", parent: 0, data: u16("Mykal") },
    { name: "__substg1.0_1000001F", kind: "stream", parent: 0, data: u16("Cutover is Saturday.\r\nPlease confirm.") },
    { name: "__attach_version1.0_#00000000", kind: "storage", parent: 0 },
    { name: "__substg1.0_3707001F", kind: "stream", parent: 6, data: u16("quote.pdf") },
    { name: "__substg1.0_37010102", kind: "stream", parent: 6, data: big },
  ];
  it("reads the compound file, small and large streams", () => {
    const m = readCfb(buildCfb(files));
    expect(new TextDecoder("utf-16le").decode(m.get("__substg1.0_0037001F"))).toBe("Dec 3 priorities");
    expect(m.get("__attach_version1.0_#00000000/__substg1.0_37010102")!.length).toBe(5000);
    expect(m.get("__attach_version1.0_#00000000/__substg1.0_37010102")![1]).toBe(66);
  });
  it("reads subject, people, body and attachments", () => {
    const e = parseMsg(buildCfb(files));
    expect(e.subject).toBe("Dec 3 priorities");
    expect(e.from).toBe("Ana López <ana@example.com>");
    expect(e.to).toBe("Mykal");
    expect(e.text).toBe("Cutover is Saturday.\nPlease confirm.");
    expect(e.attachments).toEqual([{ name: "quote.pdf", size: 5000 }]);
  });
  it("says so when the file is not a message", () => {
    expect(() => parseMsg(new Uint8Array(1024))).toThrow("Not an Outlook message file");
  });
});
