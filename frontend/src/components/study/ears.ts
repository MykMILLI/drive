import { study } from "@/api/study";

/** What the microphone is doing, for the classroom to show. */
export type EarState = "idle" | "waiting" | "hearing" | "thinking";

interface Recognition {
  lang: string;
  interimResults: boolean;
  maxAlternatives: number;
  onresult:
    | ((e: { results: ArrayLike<ArrayLike<{ transcript: string }>> }) => void)
    | null;
  onerror: ((e: { error: string }) => void) | null;
  onend: (() => void) | null;
  start(): void;
  stop(): void;
  abort(): void;
}

function browserRecognition(): (new () => Recognition) | null {
  const w = window as unknown as {
    SpeechRecognition?: new () => Recognition;
    webkitSpeechRecognition?: new () => Recognition;
  };
  return w.SpeechRecognition ?? w.webkitSpeechRecognition ?? null;
}

/**
 * The student's microphone during a class. Keeps the microphone open for the class (no permission
 * prompt or start-up delay each time), records one answer at a time and ends it by itself when the
 * student stops talking, then Mavae (Whisper on her AI server) works out what was said.
 */
export class ClassEars {
  private stream: MediaStream | null = null;
  private ctx: AudioContext | null = null;
  private analyser: AnalyserNode | null = null;
  private serverListens = true;
  private cancel: (() => void) | null = null;

  static supported(): boolean {
    return (
      (typeof navigator.mediaDevices?.getUserMedia === "function" &&
        typeof window.MediaRecorder === "function") ||
      Boolean(browserRecognition())
    );
  }

  async open(): Promise<void> {
    if (this.stream) return;
    this.stream = await navigator.mediaDevices.getUserMedia({
      audio: {
        echoCancellation: true,
        noiseSuppression: true,
        autoGainControl: true,
      },
    });
    this.ctx = new AudioContext();
    const source = this.ctx.createMediaStreamSource(this.stream);
    this.analyser = this.ctx.createAnalyser();
    this.analyser.fftSize = 1024;
    source.connect(this.analyser);
  }

  close(): void {
    this.stop();
    this.stream?.getTracks().forEach((t) => t.stop());
    this.stream = null;
    void this.ctx?.close();
    this.ctx = null;
    this.analyser = null;
  }

  /** Stops listening now (what was heard so far is still used). */
  stop(): void {
    this.cancel?.();
  }

  private level(): number {
    const a = this.analyser;
    if (!a) return 0;
    const data = new Float32Array(a.fftSize);
    a.getFloatTimeDomainData(data);
    let sum = 0;
    for (const v of data) sum += v * v;
    return Math.sqrt(sum / data.length);
  }

  /** One spoken answer as a recording; null when nobody spoke. */
  private record(
    onState: (s: EarState) => void,
    onLevel: (l: number) => void,
    waitMs: number
  ): Promise<Blob | null> {
    const stream = this.stream!;
    const type = [
      "audio/webm;codecs=opus",
      "audio/ogg;codecs=opus",
      "audio/webm",
      "audio/mp4",
    ].find((t) => MediaRecorder.isTypeSupported(t));
    const recorder = new MediaRecorder(
      stream,
      type ? { mimeType: type } : undefined
    );
    const chunks: Blob[] = [];
    recorder.ondataavailable = (e) => e.data.size && chunks.push(e.data);
    return new Promise((resolve) => {
      const started = performance.now();
      let floor = 0.004;
      let spoke = false;
      let lastVoice = 0;
      let done = false;
      let timer = 0;
      const finish = (keep: boolean) => {
        if (done) return;
        done = true;
        cancelAnimationFrame(timer);
        this.cancel = null;
        recorder.onstop = () =>
          resolve(
            keep && spoke ? new Blob(chunks, { type: recorder.mimeType }) : null
          );
        if (recorder.state !== "inactive") recorder.stop();
        else resolve(null);
      };
      this.cancel = () => finish(true);
      const tick = () => {
        const now = performance.now();
        const l = this.level();
        onLevel(l);
        // The first moment sets the room's noise level; speech is well above it.
        if (now - started < 300) floor = Math.max(floor, l);
        const loud = l > Math.max(0.018, floor * 2.5);
        if (loud) {
          lastVoice = now;
          if (!spoke) {
            spoke = true;
            onState("hearing");
          }
        }
        if (!spoke && now - started > waitMs) return finish(false);
        if (spoke && now - lastVoice > 1300) return finish(true);
        if (now - started > 60000) return finish(true);
        timer = requestAnimationFrame(tick);
      };
      recorder.start(250);
      onState("waiting");
      timer = requestAnimationFrame(tick);
    });
  }

  /** The browser's own speech recognition (when Mavae's listening isn't available). */
  private recognize(
    onState: (s: EarState) => void,
    waitMs: number
  ): Promise<string | null> {
    const Ctor = browserRecognition();
    if (!Ctor)
      return Promise.reject(
        new Error("This browser can't listen. Type your answer instead.")
      );
    return new Promise((resolve, reject) => {
      const r = new Ctor();
      r.lang = "en-US";
      r.interimResults = false;
      r.maxAlternatives = 1;
      let heard: string | null = null;
      const wait = setTimeout(() => r.stop(), waitMs + 15000);
      r.onresult = (e) => {
        heard = Array.from(e.results)
          .map((x) => x[0]?.transcript ?? "")
          .join(" ")
          .trim();
      };
      r.onerror = (e) => {
        if (e.error !== "no-speech" && e.error !== "aborted")
          reject(new Error("I couldn't hear you. Check the microphone."));
      };
      r.onend = () => {
        clearTimeout(wait);
        this.cancel = null;
        resolve(heard);
      };
      this.cancel = () => r.stop();
      onState("hearing");
      r.start();
    });
  }

  /**
   * Listens for one answer and returns what was said ("" or null when nothing was heard).
   * `prompt` (the lesson and slide) helps with names and subject words.
   */
  async hear(
    prompt: string,
    onState: (s: EarState) => void = () => {},
    onLevel: (l: number) => void = () => {},
    waitMs = 9000
  ): Promise<string | null> {
    try {
      if (this.serverListens && window.MediaRecorder) {
        await this.open();
        if (this.ctx?.state === "suspended") await this.ctx.resume();
        const audio = await this.record(onState, onLevel, waitMs);
        if (!audio) return null;
        onState("thinking");
        const text = await study.listen(audio, prompt);
        if (text !== null) return text;
        this.serverListens = false;
      }
      return await this.recognize(onState, waitMs);
    } finally {
      onState("idle");
      onLevel(0);
    }
  }
}
