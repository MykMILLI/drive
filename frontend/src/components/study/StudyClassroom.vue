<template>
  <div class="card classroom">
    <div class="card-title classroom-head">
      <div>
        <h3>
          Lesson {{ cls.lesson.position + 1 }} of {{ cls.lessons_total }}:
          {{ cls.lesson.title }}
        </h3>
        <small class="classroom-muted">
          {{ cls.course.title }}
          <template v-if="cls.lesson.standards.length">
            · {{ cls.lesson.standards.map((s) => s.code).join(", ") }}
          </template>
        </small>
      </div>
      <div class="classroom-tools">
        <span
          class="classroom-clock"
          :class="{ 'classroom-over': elapsed > cls.minutes }"
          :title="`Planned for ${cls.minutes} minutes`"
        >
          {{ elapsed }} / {{ cls.minutes }} min
        </span>
        <span
          v-if="cls.session.attendance && cls.session.late_minutes !== null"
          class="classroom-badge"
          :class="lateBadge.late ? 'classroom-late' : 'classroom-ontime'"
        >
          {{ lateBadge.text }}
        </span>
        <label class="classroom-toggle">
          <input v-model="voiceOn" type="checkbox" @change="voiceChanged" />
          Voice
        </label>
        <label
          class="classroom-toggle"
          title="Move on by herself after speaking"
        >
          <input v-model="autoContinue" type="checkbox" />
          Keep going
        </label>
        <button type="button" class="button button--flat" @click="leave">
          Leave class
        </button>
      </div>
    </div>

    <div class="card-content">
      <p v-if="greetingShown" class="classroom-greeting" role="status">
        {{ cls.greeting }}
      </p>

      <ol class="classroom-dots" aria-label="Slides">
        <li
          v-for="(s, i) in cls.slides"
          :key="s.id"
          :class="{
            'is-on': stage === 'slides' && i === index,
            'is-done': i < index || stage === 'exit',
            'is-lab': s.kind === 'lab',
          }"
        >
          <button
            type="button"
            :aria-label="`Slide ${i + 1}: ${s.title}`"
            :title="`${i + 1}. ${s.title}`"
            @click="go(i)"
          />
        </li>
        <li :class="{ 'is-on': stage === 'exit' }">
          <button
            type="button"
            aria-label="Exit ticket"
            title="Exit ticket"
            @click="toExit"
          />
        </li>
      </ol>

      <template v-if="stage === 'slides' && slide">
        <section
          class="classroom-board"
          :aria-label="`Whiteboard: ${slide.title}`"
        >
          <span class="classroom-kind">{{ kindLabel[slide.kind] }}</span>
          <h2>{{ slide.title }}</h2>
          <pre :class="{ 'classroom-code': cls.technical }">{{
            slide.board
          }}</pre>
        </section>

        <div class="classroom-say">
          <strong>Mavae:</strong>
          <span>{{ slide.say }}</span>
          <span v-if="voiceState === 'loading'" class="classroom-muted">
            (getting ready to speak...)
          </span>
          <button
            type="button"
            class="button button--flat"
            :title="voiceState === 'playing' ? 'Pause' : 'Say it again'"
            @click="
              voiceState === 'playing'
                ? hush()
                : speak(slide.say, afterSpeaking)
            "
          >
            {{ voiceState === "playing" ? "Pause" : "Replay" }}
          </button>
        </div>

        <!-- quick check -->
        <div
          v-if="slide.kind === 'check' && slide.check"
          class="classroom-panel"
        >
          <p><strong>Quick check:</strong> {{ slide.check.question }}</p>
          <textarea
            v-model="checkAnswers[slide.id]"
            class="input input--block"
            rows="2"
            maxlength="2000"
            placeholder="Your answer"
          />
          <button
            type="button"
            class="button"
            :disabled="busy || !checkAnswers[slide.id]"
            @click="answerCheck"
          >
            Tell Mavae
          </button>
        </div>

        <!-- lab -->
        <div v-if="slide.kind === 'lab' && slide.lab" class="classroom-panel">
          <p><strong>Lab:</strong></p>
          <p class="classroom-pre">{{ slide.lab.instructions }}</p>
          <template v-if="slide.lab.language === 'python'">
            <textarea
              v-model="lab.code"
              class="input input--block classroom-editor"
              rows="10"
              spellcheck="false"
              aria-label="Your Python code"
              @input="lab.ran = false"
              @keydown.tab.prevent="indent"
            />
            <details class="classroom-stdin">
              <summary>Input for input() (one line each)</summary>
              <textarea
                v-model="lab.stdin"
                class="input input--block classroom-editor"
                rows="3"
                spellcheck="false"
              />
            </details>
            <div class="classroom-row">
              <button
                type="button"
                class="button"
                :disabled="lab.running !== ''"
                @click="runLab"
              >
                {{
                  lab.running === "loading"
                    ? "Starting Python..."
                    : lab.running === "running"
                      ? "Running..."
                      : "Run"
                }}
              </button>
              <button
                type="button"
                class="button button--flat"
                @click="startOver"
              >
                Start over
              </button>
            </div>
            <pre
              v-if="lab.ran"
              class="classroom-output"
              :class="{
                'classroom-output--error': lab.error,
              }">{{ lab.output }}{{ lab.error }}<template v-if="!lab.output && !lab.error">(nothing printed)</template></pre>
          </template>
          <textarea
            v-else
            v-model="lab.code"
            class="input input--block"
            rows="6"
            maxlength="20000"
            placeholder="Your work"
          />
          <div class="classroom-row">
            <button
              type="button"
              class="button"
              :disabled="busy || !lab.code.trim() || lab.running !== ''"
              @click="checkLab"
            >
              {{
                busyLabel === "lab" ? "Mavae is looking..." : "Check with Mavae"
              }}
            </button>
            <button
              v-if="(slide.lab.hints?.length ?? 0) > lab.hints"
              type="button"
              class="button button--flat"
              @click="lab.hints++"
            >
              Show a hint
            </button>
            <span v-if="labDone[slide.id]" class="classroom-ok"
              >✓ Lab passed</span
            >
          </div>
          <ul v-if="lab.hints" class="classroom-hints">
            <li
              v-for="h in (slide.lab.hints ?? []).slice(0, lab.hints)"
              :key="h"
            >
              {{ h }}
            </li>
          </ul>
          <p
            v-if="lab.feedback"
            :class="lab.passed ? 'classroom-ok' : 'classroom-no'"
            role="status"
          >
            {{ lab.feedback }}
          </p>
        </div>

        <div class="classroom-row classroom-nav">
          <button
            type="button"
            class="button button--flat"
            :disabled="index === 0"
            @click="go(index - 1)"
          >
            Back
          </button>
          <button
            v-if="index < cls.slides.length - 1"
            type="button"
            class="button"
            @click="go(index + 1)"
          >
            Next
          </button>
          <button v-else type="button" class="button" @click="toExit">
            Exit ticket
          </button>
        </div>
      </template>

      <!-- exit ticket -->
      <template v-if="stage === 'exit'">
        <h3>Exit ticket</h3>
        <p class="classroom-muted">
          A few questions to show what you learned today.
        </p>
        <StudyQuestions
          v-model="exitAnswers"
          :questions="cls.exit_ticket"
          :results="result?.results"
        />
        <div class="classroom-row">
          <button
            v-if="!result"
            type="button"
            class="button"
            :disabled="busy"
            @click="submitExit"
          >
            {{ busyLabel === "exit" ? "Mavae is marking..." : "Hand it in" }}
          </button>
          <button
            v-if="!result"
            type="button"
            class="button button--flat"
            @click="go(cls.slides.length - 1)"
          >
            Back to the slides
          </button>
        </div>
        <div v-if="result" class="classroom-panel" role="status">
          <p>
            <strong>Score: {{ Math.round(result.score) }}%</strong>
          </p>
          <p v-if="result.next">{{ result.next.say }}</p>
          <div class="classroom-row">
            <button
              v-if="result.next?.lessonId"
              type="button"
              class="button"
              @click="nextLesson"
            >
              {{
                result.next.lessonId === cls.lesson.id
                  ? "Go over it again"
                  : "Start the next lesson"
              }}
            </button>
            <button
              v-else-if="result.next?.action === 'final'"
              type="button"
              class="button"
              @click="emit('final')"
            >
              Take the final exam
            </button>
            <button type="button" class="button button--flat" @click="leave">
              Back to the class
            </button>
          </div>
        </div>
      </template>

      <!-- raise your hand -->
      <div v-if="!result" class="classroom-hand">
        <ul v-if="talk.length" class="classroom-talk">
          <li
            v-for="(m, i) in talk"
            :key="i"
            :class="m.role === 'assistant' ? 'from-mavae' : 'from-student'"
          >
            <strong>{{ m.role === "assistant" ? "Mavae" : "You" }}:</strong>
            {{ m.text }}
          </li>
        </ul>
        <div class="classroom-row">
          <textarea
            v-model="question"
            class="input input--block classroom-ask"
            rows="2"
            maxlength="4000"
            placeholder="Raise your hand: ask Mavae anything about this lesson"
            @keydown.enter.exact.prevent="ask"
            @focus="pauseForHand"
          />
          <button
            type="button"
            class="button"
            :disabled="busy || !question.trim()"
            @click="ask"
          >
            {{ busyLabel === "ask" ? "Mavae is thinking..." : "Ask" }}
          </button>
        </div>
      </div>

      <p v-if="error" class="classroom-no" role="alert">{{ error }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  computed,
  onBeforeUnmount,
  onMounted,
  reactive,
  ref,
  watch,
} from "vue";
import StudyQuestions from "@/components/study/StudyQuestions.vue";
import { runPython } from "@/components/study/python";
import { study, type StudyChecked, type StudyClass } from "@/api/study";

const props = defineProps<{ cls: StudyClass }>();
const emit = defineEmits<{
  (e: "close"): void;
  (e: "next", lessonId: string): void;
  (e: "final"): void;
}>();

const kindLabel = {
  teach: "Teaching",
  example: "Worked example",
  lab: "Lab",
  check: "Quick check",
  summary: "Wrap-up",
} as const;

const index = ref(
  Math.max(0, Math.min(props.cls.position, props.cls.slides.length - 1))
);
const stage = ref<"slides" | "exit">("slides");
const slide = computed(() => props.cls.slides[index.value]);
const greetingShown = ref(true);
const voiceOn = ref(localStorage.getItem("study.voice") !== "off");
const autoContinue = ref(localStorage.getItem("study.keepGoing") !== "off");
const voiceState = ref<"" | "loading" | "playing">("");
const busy = ref(false);
const busyLabel = ref("");
const error = ref("");
const question = ref("");
const talk = ref<{ role: "student" | "assistant"; text: string }[]>([]);
const checkAnswers = reactive<Record<string, string>>({});
const exitAnswers = ref<Record<string, string>>({});
const result = ref<StudyChecked | null>(null);
const labDone = reactive<Record<string, boolean>>({});
const labs = reactive<
  Record<
    string,
    {
      code: string;
      stdin: string;
      output: string;
      error: string;
      ran: boolean;
      running: "" | "loading" | "running";
      feedback: string;
      passed: boolean;
      hints: number;
    }
  >
>({});
watch(
  slide,
  (s) => {
    if (!labs[s.id])
      labs[s.id] = {
        code: s.lab?.starter ?? "",
        stdin: "",
        output: "",
        error: "",
        ran: false,
        running: "",
        feedback: "",
        passed: false,
        hints: 0,
      };
  },
  { immediate: true }
);
const lab = computed(() => labs[slide.value.id]);

// ---------------------------------------------------------------- the clock

const now = ref(Date.now());
const clockTimer = setInterval(() => (now.value = Date.now()), 15000);
const elapsed = computed(() =>
  Math.max(
    0,
    Math.round(
      (now.value - new Date(props.cls.session.started_at).getTime()) / 60000
    )
  )
);
const lateBadge = computed(() => {
  const late = props.cls.session.late_minutes ?? 0;
  return late > 5
    ? { late: true, text: `Joined ${late} min late` }
    : { late: false, text: "On time" };
});

// ---------------------------------------------------------------- her voice

const audio = new Audio();
const clips = new Map<string, Promise<string | null>>();
let speakToken = 0;
let advanceTimer: ReturnType<typeof setTimeout> | undefined;

function clip(text: string): Promise<string | null> {
  if (!clips.has(text))
    clips.set(
      text,
      study
        .speech(text)
        .then((b) => (b ? URL.createObjectURL(b) : null))
        .catch(() => {
          clips.delete(text);
          return null;
        })
    );
  return clips.get(text)!;
}

async function speak(text: string, then?: () => void) {
  hush();
  if (!voiceOn.value || !text.trim()) return;
  const token = ++speakToken;
  voiceState.value = "loading";
  const url = await clip(text);
  if (token !== speakToken) return;
  if (!url) {
    voiceState.value = "";
    return;
  }
  audio.src = url;
  audio.onended = () => {
    if (token !== speakToken) return;
    voiceState.value = "";
    then?.();
  };
  try {
    await audio.play();
    if (token === speakToken) voiceState.value = "playing";
  } catch {
    if (token === speakToken) voiceState.value = "";
  }
}

function hush() {
  speakToken++;
  clearTimeout(advanceTimer);
  audio.pause();
  voiceState.value = "";
}

function voiceChanged() {
  localStorage.setItem("study.voice", voiceOn.value ? "on" : "off");
  if (voiceOn.value) speak(slide.value.say, afterSpeaking);
  else hush();
}
watch(autoContinue, (on) =>
  localStorage.setItem("study.keepGoing", on ? "on" : "off")
);

/** After she finishes a teaching slide she moves on, like a teacher would; labs and checks wait for the student. */
function afterSpeaking() {
  const s = slide.value;
  if (!autoContinue.value || stage.value !== "slides" || question.value.trim())
    return;
  if (s.kind !== "teach" && s.kind !== "example") return;
  if (index.value >= props.cls.slides.length - 1) return;
  advanceTimer = setTimeout(() => go(index.value + 1), 1500);
}

function prefetch(from: number) {
  for (const s of props.cls.slides.slice(from, from + 2))
    if (s.say) void clip(s.say);
}

// ---------------------------------------------------------------- moving through the class

function go(i: number) {
  if (i < 0 || i >= props.cls.slides.length) return;
  greetingShown.value = greetingShown.value && i === index.value;
  stage.value = "slides";
  index.value = i;
  void study.classProgress(props.cls.session.id, i).catch(() => {});
  prefetch(i + 1);
  speak(props.cls.slides[i].say, afterSpeaking);
}

function toExit() {
  hush();
  greetingShown.value = false;
  stage.value = "exit";
  void speak(
    "Time for your exit ticket. Answer these on your own, then hand it in."
  );
}

function pauseForHand() {
  clearTimeout(advanceTimer);
}

function leave() {
  hush();
  emit("close");
}

async function run<T>(
  label: string,
  task: () => Promise<T>
): Promise<T | undefined> {
  if (busy.value) return undefined;
  busy.value = true;
  busyLabel.value = label;
  error.value = "";
  try {
    return await task();
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e);
    return undefined;
  } finally {
    busy.value = false;
    busyLabel.value = "";
  }
}

async function ask() {
  const q = question.value.trim();
  if (!q) return;
  hush();
  const history = talk.value.slice(-6);
  talk.value.push({ role: "student", text: q });
  question.value = "";
  const reply = await run("ask", () =>
    study.askClass(props.cls.session.id, index.value, q, history)
  );
  if (!reply) return;
  talk.value.push({ role: "assistant", text: reply.answer });
  // She answers, then picks the lesson back up.
  speak(reply.answer);
}

async function answerCheck() {
  const s = slide.value;
  const answer = checkAnswers[s.id]?.trim();
  if (!answer || !s.check) return;
  question.value = `My answer to the quick check ("${s.check.question}"): ${answer}`;
  await ask();
}

// ---------------------------------------------------------------- labs

function indent(e: KeyboardEvent) {
  const el = e.target as HTMLTextAreaElement;
  const { selectionStart: a, selectionEnd: b, value } = el;
  lab.value.code = `${value.slice(0, a)}    ${value.slice(b)}`;
  requestAnimationFrame(() => el.setSelectionRange(a + 4, a + 4));
}

async function runLab() {
  const l = lab.value;
  l.running = "running";
  const stdin = l.stdin ? l.stdin.split(/\r?\n/) : [];
  const out = await runPython(l.code, stdin, (s) => (l.running = s));
  l.output = out.output;
  l.error = out.error ?? "";
  l.ran = true;
  l.running = "";
}

async function checkLab() {
  const s = slide.value;
  const l = lab.value;
  if (s.lab?.language === "python" && !l.ran) await runLab();
  const coached = await run("lab", () =>
    study.labClass(props.cls.session.id, index.value, {
      code: l.code,
      output: l.output,
      error: l.error,
    })
  );
  if (!coached) return;
  l.feedback =
    coached.feedback +
    (coached.hint && !coached.passed ? ` ${coached.hint}` : "");
  l.passed = coached.passed;
  if (coached.passed) labDone[s.id] = true;
  if (coached.show_hint) {
    const at = (s.lab?.hints ?? []).indexOf(coached.show_hint);
    if (at >= 0) l.hints = Math.max(l.hints, at + 1);
  }
  speak(l.feedback);
}

function startOver() {
  lab.value.code = slide.value.lab?.starter ?? "";
  lab.value.ran = false;
}

// ---------------------------------------------------------------- exit ticket

function nextLesson() {
  const id = result.value?.next?.lessonId;
  if (id) emit("next", id);
}

async function submitExit() {
  hush();
  const checked = await run("exit", () =>
    study.checkClass(props.cls.session.id, exitAnswers.value)
  );
  if (!checked) return;
  result.value = checked;
  if (checked.next?.say)
    speak(
      `You scored ${Math.round(checked.score)} percent. ${checked.next.say}`
    );
}

onMounted(() => {
  prefetch(index.value);
  speak(props.cls.greeting, () => speak(slide.value.say, afterSpeaking));
});

onBeforeUnmount(() => {
  hush();
  clearInterval(clockTimer);
  audio.removeAttribute("src");
  for (const p of clips.values())
    void p.then((u) => u && URL.revokeObjectURL(u));
});
</script>

<style scoped>
.classroom-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 0.75rem;
  flex-wrap: wrap;
}
.classroom-tools,
.classroom-row {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
}
.classroom-row {
  margin: 0.5rem 0;
}
.classroom-nav {
  justify-content: space-between;
}
.classroom-muted {
  opacity: 0.75;
}
.classroom-clock {
  font-variant-numeric: tabular-nums;
  opacity: 0.85;
}
.classroom-over {
  color: #ef6c00;
}
.classroom-badge {
  padding: 0.15em 0.6em;
  border-radius: 999px;
  font-size: 0.85em;
}
.classroom-late {
  background: #ef6c0022;
  color: #ef6c00;
}
.classroom-ontime {
  background: #2e7d3222;
  color: #2e7d32;
}
.classroom-toggle {
  display: inline-flex;
  gap: 0.3em;
  align-items: center;
  cursor: pointer;
}
.classroom-greeting {
  padding: 0.7em 0.9em;
  border-radius: 10px;
  background: var(--surfaceSecondary, rgba(127, 127, 127, 0.12));
}
.classroom-dots {
  list-style: none;
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
  padding: 0;
  margin: 0.5rem 0 0.8rem;
}
.classroom-dots button {
  width: 0.8rem;
  height: 0.8rem;
  border-radius: 50%;
  border: 2px solid #8888;
  background: none;
  padding: 0;
  cursor: pointer;
}
.classroom-dots .is-lab button {
  border-radius: 3px;
}
.classroom-dots .is-done button {
  background: #8888;
}
.classroom-dots .is-on button {
  background: #1e88e5;
  border-color: #1e88e5;
}
/* The whiteboard: white, marker-dark text, whatever the page theme. */
.classroom-board {
  position: relative;
  min-height: 14rem;
  padding: 1.2rem 1.4rem;
  border: 10px solid #9e9e9e;
  border-radius: 8px;
  background: #fdfdfb;
  color: #1a237e;
  box-shadow: inset 0 0 18px #0001;
}
.classroom-board h2 {
  margin: 0 0 0.6rem;
  color: #b71c1c;
  font-size: 1.4rem;
}
.classroom-board pre {
  margin: 0;
  white-space: pre-wrap;
  font-family:
    "Segoe Print", "Comic Sans MS", "Chalkboard SE", cursive, sans-serif;
  font-size: 1.1rem;
  line-height: 1.5;
}
.classroom-board pre.classroom-code {
  font-family: ui-monospace, "Cascadia Code", Consolas, monospace;
  font-size: 1rem;
}
.classroom-kind {
  position: absolute;
  top: 0.4rem;
  right: 0.7rem;
  font-size: 0.75rem;
  opacity: 0.6;
}
.classroom-say {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  align-items: baseline;
  margin: 0.8rem 0;
}
.classroom-panel {
  margin: 0.8rem 0;
  padding: 0.8rem;
  border: 1px solid #8884;
  border-radius: 12px;
}
.classroom-pre {
  white-space: pre-wrap;
}
.classroom-editor {
  font-family: ui-monospace, "Cascadia Code", Consolas, monospace;
  tab-size: 4;
}
.classroom-stdin {
  margin: 0.4rem 0;
}
.classroom-output {
  margin: 0.4rem 0;
  padding: 0.6rem;
  border-radius: 8px;
  background: #111;
  color: #e0e0e0;
  white-space: pre-wrap;
  font-family: ui-monospace, "Cascadia Code", Consolas, monospace;
  max-height: 16rem;
  overflow: auto;
}
.classroom-output--error {
  color: #ffab91;
}
.classroom-hints {
  margin: 0.3rem 0;
}
.classroom-ok {
  color: #2e7d32;
}
.classroom-no {
  color: #c62828;
}
.classroom-hand {
  margin-top: 1rem;
  border-top: 1px solid #8884;
  padding-top: 0.6rem;
}
.classroom-talk {
  list-style: none;
  padding: 0;
  margin: 0 0 0.5rem;
  display: grid;
  gap: 0.4rem;
  max-height: 18rem;
  overflow: auto;
}
.classroom-talk .from-mavae {
  padding: 0.5em 0.7em;
  border-radius: 10px;
  background: var(--surfaceSecondary, rgba(127, 127, 127, 0.12));
  white-space: pre-wrap;
}
.classroom-ask {
  flex: 1;
  min-width: 14rem;
}
</style>
