import PythonWorker from "./python.worker.ts?worker";

export interface PythonRun {
  output: string;
  error?: string;
}

let worker: Worker | null = null;
let seq = 0;

/** Where Drive serves Pyodide (static/pyodide/), as an absolute URL the worker can load from. */
function pyodideBase(): string {
  const prepend = (
    window as unknown as { __prependStaticUrl?: (u: string) => string }
  ).__prependStaticUrl;
  return new URL(
    prepend ? prepend("pyodide/") : "/static/pyodide/",
    location.href
  ).href;
}

/**
 * Runs Python in the browser. The first run downloads Python (about 12 MB, then cached).
 * A program that runs longer than `limitSeconds` is stopped.
 */
export function runPython(
  code: string,
  stdin: string[] = [],
  onStatus: (s: "loading" | "running") => void = () => {},
  limitSeconds = 10
): Promise<PythonRun> {
  const w = (worker ??= new PythonWorker());
  const id = ++seq;
  return new Promise((resolve) => {
    let timer: ReturnType<typeof setTimeout>;
    const finish = (run: PythonRun, kill = false) => {
      clearTimeout(timer);
      w.removeEventListener("message", onMessage);
      w.removeEventListener("error", onError);
      if (kill) {
        w.terminate();
        if (worker === w) worker = null;
      }
      resolve(run);
    };
    const onMessage = (e: MessageEvent) => {
      const m = e.data as {
        id: number;
        type: string;
        output?: string;
        error?: string;
      };
      if (m.id !== id) return;
      if (m.type === "loading") onStatus("loading");
      else if (m.type === "started") {
        onStatus("running");
        clearTimeout(timer);
        timer = setTimeout(
          () =>
            finish(
              {
                output: "",
                error: `Stopped after ${limitSeconds} seconds. Is there a loop that never ends?`,
              },
              true
            ),
          limitSeconds * 1000
        );
      } else if (m.type === "done")
        finish({ output: m.output ?? "", error: m.error || undefined });
    };
    const onError = (e: ErrorEvent) =>
      finish(
        {
          output: "",
          error: e.message || "Python couldn't start in this browser.",
        },
        true
      );
    w.addEventListener("message", onMessage);
    w.addEventListener("error", onError);
    timer = setTimeout(
      () =>
        finish(
          {
            output: "",
            error:
              "Python is taking too long to load. Check your connection and try again.",
          },
          true
        ),
      120000
    );
    w.postMessage({ id, code, stdin, base: pyodideBase() });
  });
}
