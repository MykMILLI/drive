// Runs a student's Python for Study labs, off the page's thread, with Drive's own copy of Pyodide.
// Messages in:  { id, code, stdin: string[], base }  (base = URL of the pyodide/ folder)
// Messages out: { id, type: "loading" | "started" } then { id, type: "done", output, error? }

interface Pyodide {
  setStdout(o: { batched: (s: string) => void }): void;
  setStderr(o: { batched: (s: string) => void }): void;
  setStdin(o: { stdin: () => string | null }): void;
  runPythonAsync(code: string, o?: { globals?: unknown }): Promise<unknown>;
  globals: { get(name: string): () => unknown };
}

const ctx = self as unknown as {
  postMessage(message: unknown): void;
  onmessage: ((e: MessageEvent) => void) | null;
  importScripts(...urls: string[]): void;
  loadPyodide(o: { indexURL: string }): Promise<Pyodide>;
};

let loading: Promise<Pyodide> | null = null;

/** Python's own lines from a traceback (not Pyodide's internals), kept short. */
function tidy(message: string): string {
  const lines = message.split("\n");
  const own = lines.findIndex((l) => l.includes('File "<exec>"'));
  const kept =
    own >= 0
      ? ["Traceback (most recent call last):", ...lines.slice(own)]
      : lines.filter((l) => !/File "\/lib\/python|_pyodide|pyodide\//.test(l));
  return kept.slice(-12).join("\n").trim();
}

// One run at a time: each has its own input() lines and output.
let queue: Promise<void> = Promise.resolve();
ctx.onmessage = (e: MessageEvent) => {
  queue = queue.then(() => runOne(e));
};

async function runOne(e: MessageEvent): Promise<void> {
  const { id, code, stdin, base } = e.data as {
    id: number;
    code: string;
    stdin: string[];
    base: string;
  };
  let output = "";
  try {
    if (!loading) {
      ctx.postMessage({ id, type: "loading" });
      loading = (async () => {
        ctx.importScripts(`${base}pyodide.js`);
        return ctx.loadPyodide({ indexURL: base });
      })().catch((err) => {
        loading = null;
        throw new Error(
          `Python couldn't start in this browser (${err instanceof Error ? err.message : err}).`
        );
      });
    }
    const py = await loading;
    const input = [...stdin];
    py.setStdout({ batched: (s) => (output += `${s}\n`) });
    py.setStderr({ batched: (s) => (output += `${s}\n`) });
    py.setStdin({ stdin: () => input.shift() ?? null });
    ctx.postMessage({ id, type: "started" });
    // A fresh namespace each run, like running a new file.
    await py.runPythonAsync(code, { globals: py.globals.get("dict")() });
    ctx.postMessage({ id, type: "done", output });
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    ctx.postMessage({ id, type: "done", output, error: tidy(message) });
  }
}
