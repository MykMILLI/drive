/**
 * Reads saved emails so they can be shown inside Drive: .eml (any mail app,
 * Outlook on the web, Apple Mail, Thunderbird) and .msg (Outlook for Windows).
 * Nothing is sent anywhere and no script or remote image in a message is ever
 * run or loaded: the body is shown as text.
 */

export interface ParsedEmail {
  subject: string;
  from: string;
  to: string;
  cc: string;
  /** ISO time, or "" when the message has none. */
  date: string;
  text: string;
  attachments: { name: string; size: number }[];
}

const empty = (): ParsedEmail => ({ subject: "", from: "", to: "", cc: "", date: "", text: "", attachments: [] });

const bytesOf = (b: ArrayBuffer | Uint8Array): Uint8Array => (b instanceof Uint8Array ? b : new Uint8Array(b));

function decodeBytes(bytes: Uint8Array, charset = "utf-8"): string {
  const cs = (charset || "utf-8").trim().replace(/^"|"$/g, "").toLowerCase();
  const names: Record<string, string> = { "us-ascii": "utf-8", ascii: "utf-8", "iso-8859-1": "windows-1252", latin1: "windows-1252" };
  try {
    return new TextDecoder(names[cs] || cs).decode(bytes);
  } catch (e) {
    return new TextDecoder("utf-8").decode(bytes);
  }
}

const latin1 = (bytes: Uint8Array): string => {
  let s = "";
  for (let i = 0; i < bytes.length; i += 8192) s += String.fromCharCode(...bytes.subarray(i, i + 8192));
  return s;
};
const toBytes = (s: string): Uint8Array => Uint8Array.from(s, (c) => c.charCodeAt(0) & 0xff);

function fromBase64(s: string): Uint8Array {
  try {
    return toBytes(atob(s.replace(/[^A-Za-z0-9+/=]/g, "")));
  } catch (e) {
    return new Uint8Array();
  }
}

function fromQuotedPrintable(s: string): Uint8Array {
  const joined = s.replace(/=\r?\n/g, "");
  const out: number[] = [];
  for (let i = 0; i < joined.length; i++) {
    const c = joined[i];
    if (c === "=" && /^[0-9A-Fa-f]{2}$/.test(joined.slice(i + 1, i + 3))) {
      out.push(parseInt(joined.slice(i + 1, i + 3), 16));
      i += 2;
    } else out.push(joined.charCodeAt(i) & 0xff);
  }
  return Uint8Array.from(out);
}

/** =?utf-8?B?...?= and =?iso-8859-1?Q?...?= in a header. */
export function decodeWords(v: string): string {
  return v
    .replace(/(\?=)\s+(=\?)/g, "$1$2")
    .replace(/=\?([^?]+)\?([bBqQ])\?([^?]*)\?=/g, (_m, cs: string, enc: string, text: string) => {
      const bytes = enc.toLowerCase() === "b" ? fromBase64(text) : fromQuotedPrintable(text.replace(/_/g, " "));
      return decodeBytes(bytes, cs);
    });
}

export function htmlToText(html: string): string {
  const named: Record<string, string> = { nbsp: " ", amp: "&", lt: "<", gt: ">", quot: '"', apos: "'", rsquo: "'", lsquo: "'", rdquo: '"', ldquo: '"', ndash: "-", mdash: "-" };
  return html
    .replace(/<(script|style|head)[\s\S]*?<\/\1>/gi, "")
    .replace(/<br\s*\/?>/gi, "\n")
    .replace(/<\/(p|div|tr|li|h[1-6]|table)>/gi, "\n")
    .replace(/<[^>]*>/g, "")
    .replace(/&#(\d+);/g, (_m, n: string) => String.fromCodePoint(Math.min(parseInt(n, 10), 0x10ffff)))
    .replace(/&#x([0-9a-f]+);/gi, (_m, n: string) => String.fromCodePoint(Math.min(parseInt(n, 16), 0x10ffff)))
    .replace(/&([a-z]+);/gi, (m, n: string) => named[n.toLowerCase()] ?? m)
    .replace(/[ \t]+\n/g, "\n")
    .replace(/\n{3,}/g, "\n\n")
    .trim();
}

interface Part {
  headers: Map<string, string>;
  body: string; // binary string
}

function splitPart(raw: string): Part {
  const m = raw.match(/\r?\n\r?\n/);
  const head = m ? raw.slice(0, m.index) : raw;
  const body = m ? raw.slice((m.index || 0) + m[0].length) : "";
  const headers = new Map<string, string>();
  const unfolded = head.replace(/\r?\n[ \t]+/g, " ");
  for (const line of unfolded.split(/\r?\n/)) {
    const i = line.indexOf(":");
    if (i < 1) continue;
    const k = line.slice(0, i).trim().toLowerCase();
    if (!headers.has(k)) headers.set(k, line.slice(i + 1).trim());
  }
  return { headers, body };
}

function param(header: string, name: string): string {
  const re = new RegExp(`${name}\\*?\\s*=\\s*(?:"([^"]*)"|([^;\\s]+))`, "i");
  const m = header.match(re);
  return m ? m[1] ?? m[2] : "";
}

function partBytes(p: Part): Uint8Array {
  const enc = (p.headers.get("content-transfer-encoding") || "").toLowerCase();
  if (enc === "base64") return fromBase64(p.body);
  if (enc === "quoted-printable") return fromQuotedPrintable(p.body);
  return toBytes(p.body);
}

function walk(p: Part, out: { plain: string[]; html: string[]; att: { name: string; size: number }[] }) {
  const type = (p.headers.get("content-type") || "text/plain").toLowerCase();
  const disp = p.headers.get("content-disposition") || "";
  const ctype = p.headers.get("content-type") || "";
  if (type.startsWith("multipart/")) {
    const boundary = param(ctype, "boundary");
    if (!boundary) return;
    const pieces = p.body.split(new RegExp(`--${boundary.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}(?:--)?[ \\t]*\\r?\\n?`));
    for (const piece of pieces.slice(1)) {
      if (!piece.trim()) continue;
      walk(splitPart(piece.replace(/^\r?\n/, "")), out);
    }
    return;
  }
  const name = decodeWords(param(disp, "filename") || param(ctype, "name"));
  const isAttachment = /^attachment/i.test(disp) || (!!name && !/^text\/(plain|html)/.test(type));
  if (isAttachment || type.startsWith("message/")) {
    out.att.push({ name: name || "attachment", size: partBytes(p).length });
    return;
  }
  const text = decodeBytes(partBytes(p), param(ctype, "charset") || "utf-8");
  if (type.startsWith("text/html")) out.html.push(text);
  else if (type.startsWith("text/")) out.plain.push(text);
}

export function parseEml(input: ArrayBuffer | Uint8Array | string): ParsedEmail {
  const raw = typeof input === "string" ? input : latin1(bytesOf(input));
  const top = splitPart(raw);
  const h = top.headers;
  const out = { plain: [] as string[], html: [] as string[], att: [] as { name: string; size: number }[] };
  walk(top, out);
  const date = h.get("date") ? new Date(h.get("date")!) : null;
  const text = (out.plain.join("\n\n").trim() || htmlToText(out.html.join("\n\n"))).replace(/\r\n/g, "\n");
  return {
    subject: decodeWords(h.get("subject") || ""),
    from: decodeWords(h.get("from") || ""),
    to: decodeWords(h.get("to") || ""),
    cc: decodeWords(h.get("cc") || ""),
    date: date && !isNaN(date.getTime()) ? date.toISOString() : "",
    text,
    attachments: out.att,
  };
}

// ------------------------------------------------------------------ .msg (Outlook)

const END = 0xfffffffe;

interface Dirent {
  name: string;
  type: number;
  left: number;
  right: number;
  child: number;
  start: number;
  size: number;
}

/** Reads a Microsoft compound file into path -> bytes ("__substg1.0_0037001F", "__attach_version1.0_#00000000/..."). */
export function readCfb(input: ArrayBuffer | Uint8Array): Map<string, Uint8Array> {
  const buf = bytesOf(input);
  const dv = new DataView(buf.buffer, buf.byteOffset, buf.byteLength);
  const sig = [0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1];
  if (buf.length < 512 || sig.some((b, i) => buf[i] !== b)) throw new Error("Not an Outlook message file");
  const ss = 1 << dv.getUint16(30, true);
  const mss = 1 << dv.getUint16(32, true);
  const cutoff = dv.getUint32(56, true);
  const sector = (n: number) => buf.subarray((n + 1) * ss, (n + 2) * ss);

  // FAT
  const fatSecs: number[] = [];
  for (let i = 0; i < 109; i++) {
    const s = dv.getUint32(76 + i * 4, true);
    if (s < 0xfffffffa) fatSecs.push(s);
  }
  let dif = dv.getUint32(68, true);
  for (let guard = 0; dif < 0xfffffffa && guard < 1000; guard++) {
    const sec = sector(dif);
    const sdv = new DataView(sec.buffer, sec.byteOffset, sec.byteLength);
    const per = ss / 4 - 1;
    for (let i = 0; i < per; i++) {
      const s = sdv.getUint32(i * 4, true);
      if (s < 0xfffffffa) fatSecs.push(s);
    }
    dif = sdv.getUint32(per * 4, true);
  }
  const fat: number[] = [];
  for (const s of fatSecs) {
    const sec = sector(s);
    const sdv = new DataView(sec.buffer, sec.byteOffset, sec.byteLength);
    for (let i = 0; i < ss / 4; i++) fat.push(sdv.getUint32(i * 4, true));
  }

  const chain = (start: number, table: number[]): number[] => {
    const out: number[] = [];
    let n = start;
    while (n < 0xfffffffa && out.length <= table.length) {
      out.push(n);
      n = table[n] ?? END;
    }
    return out;
  };
  const readChain = (start: number, size: number): Uint8Array => {
    const secs = chain(start, fat);
    const out = new Uint8Array(secs.length * ss);
    secs.forEach((s, i) => out.set(sector(s), i * ss));
    return out.subarray(0, size);
  };

  // directory
  const dirBytes = readChain(dv.getUint32(48, true), Number.MAX_SAFE_INTEGER);
  const ddv = new DataView(dirBytes.buffer, dirBytes.byteOffset, dirBytes.byteLength);
  const ents: Dirent[] = [];
  for (let o = 0; o + 128 <= dirBytes.length; o += 128) {
    const len = Math.max(0, Math.min(ddv.getUint16(o + 64, true), 64) - 2);
    ents.push({
      name: new TextDecoder("utf-16le").decode(dirBytes.subarray(o, o + len)),
      type: dirBytes[o + 66],
      left: ddv.getUint32(o + 68, true),
      right: ddv.getUint32(o + 72, true),
      child: ddv.getUint32(o + 76, true),
      start: ddv.getUint32(o + 116, true),
      size: ddv.getUint32(o + 120, true),
    });
  }
  if (!ents.length) throw new Error("Empty message file");

  // mini stream
  const root = ents[0];
  const miniStream = readChain(root.start, root.size);
  const miniFat: number[] = [];
  for (const s of chain(dv.getUint32(60, true), fat)) {
    const sec = sector(s);
    const sdv = new DataView(sec.buffer, sec.byteOffset, sec.byteLength);
    for (let i = 0; i < ss / 4; i++) miniFat.push(sdv.getUint32(i * 4, true));
  }
  const readMini = (start: number, size: number): Uint8Array => {
    const secs = chain(start, miniFat);
    const out = new Uint8Array(secs.length * mss);
    secs.forEach((s, i) => out.set(miniStream.subarray(s * mss, (s + 1) * mss), i * mss));
    return out.subarray(0, size);
  };

  const out = new Map<string, Uint8Array>();
  const seen = new Set<number>();
  const visit = (idx: number, prefix: string) => {
    if (idx >= ents.length || seen.has(idx)) return;
    seen.add(idx);
    const e = ents[idx];
    visit(e.left, prefix);
    visit(e.right, prefix);
    const path = prefix + e.name;
    if (e.type === 2) out.set(path, e.size < cutoff ? readMini(e.start, e.size) : readChain(e.start, e.size));
    else if (e.type === 1) visit(e.child, path + "/");
  };
  seen.add(0);
  visit(root.child, "");
  return out;
}

export function parseMsg(input: ArrayBuffer | Uint8Array): ParsedEmail {
  const files = readCfb(input);
  const out = empty();
  const text = (dir: string, id: string): string => {
    const u = files.get(`${dir}__substg1.0_${id}001F`);
    if (u) return new TextDecoder("utf-16le").decode(u).replace(/\u0000+$/, "");
    const a = files.get(`${dir}__substg1.0_${id}001E`);
    return a ? decodeBytes(a, "windows-1252").replace(/\u0000+$/, "") : "";
  };
  out.subject = text("", "0037");
  const name = text("", "0C1A") || text("", "0042");
  const addr = text("", "5D01") || text("", "0C1F");
  out.from = name && addr && !name.includes(addr) ? `${name} <${addr}>` : name || addr;
  out.to = text("", "0E04");
  out.cc = text("", "0E03");
  const body = text("", "1000");
  if (body) out.text = body.replace(/\r\n/g, "\n").trim();
  else {
    const html = files.get("__substg1.0_10130102") || files.get("__substg1.0_1013001F");
    if (html) out.text = htmlToText(decodeBytes(html, "windows-1252"));
  }

  // times live in the properties stream: 16 bytes each after a 32 byte header
  const props = files.get("__properties_version1.0");
  if (props) {
    const pdv = new DataView(props.buffer, props.byteOffset, props.byteLength);
    for (let o = 32; o + 16 <= props.length; o += 16) {
      const type = pdv.getUint16(o, true);
      const id = pdv.getUint16(o + 2, true);
      if (type === 0x0040 && (id === 0x0039 || id === 0x0e06) && !out.date) {
        const ticks = pdv.getUint32(o + 8, true) + pdv.getUint32(o + 12, true) * 4294967296;
        const ms = ticks / 10000 - 11644473600000;
        if (ms > 0 && ms < 4102444800000) out.date = new Date(ms).toISOString();
      }
    }
  }

  const dirs = new Set<string>();
  for (const k of files.keys()) {
    const m = k.match(/^(__attach_version1\.0_#[0-9A-Fa-f]+\/)/);
    if (m) dirs.add(m[1]);
  }
  for (const d of [...dirs].sort()) {
    const n = text(d, "3707") || text(d, "3704") || text(d, "3001") || "attachment";
    const data = files.get(`${d}__substg1.0_37010102`);
    out.attachments.push({ name: n, size: data ? data.length : 0 });
  }
  return out;
}

/** Reads a saved email of either kind. */
export function parseEmail(kind: "eml" | "msg", input: ArrayBuffer | Uint8Array): ParsedEmail {
  return kind === "msg" ? parseMsg(input) : parseEml(input);
}
