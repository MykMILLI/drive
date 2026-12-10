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
          v-if="canListen"
          class="classroom-toggle"
          title="After she asks you something, she listens for your answer"
        >
          <input v-model="handsFree" type="checkbox" />
          Talk with her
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
      <!-- the waiting room: she gets her voice ready before class starts -->
      <div v-if="phase === 'lobby'" class="classroom-lobby" role="status">
        <div class="classroom-avatar" aria-hidden="true">M</div>
        <h2>Mavae is getting ready for class</h2>
        <p class="classroom-muted">
          {{ cls.greeting }}
        </p>
        <div class="classroom-progress" aria-hidden="true">
          <span :style="{ width: `${lobbyPercent}%` }" />
        </div>
        <p class="classroom-muted">
          {{
            lobbyPercent >= 100
              ? "Ready."
              : `Warming up her voice... ${lobbyPercent}%`
          }}
        </p>
        <div class="classroom-row classroom-center">
          <button type="button" class="button" @click="enterClass">
            Start class now
          </button>
        </div>
        <p v-if="canListen" class="classroom-muted classroom-small">
          Tip: turn on "Talk with her" and allow the microphone so you can
          answer out loud and raise your hand by voice.
        </p>
      </div>

      <template v-else>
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
            title="Click to show the whole board"
            @click="revealAll"
          >
            <span class="classroom-kind">{{ kindLabel[slide.kind] }}</span>
            <h2>{{ slide.title }}</h2>
            <pre :class="{ 'classroom-code': cls.technical }">{{
              boardShown
            }}</pre>
          </section>

          <div class="classroom-say">
            <span
              class="classroom-speaker"
              :class="{ 'is-talking': voiceState === 'playing' }"
              aria-hidden="true"
              >M</span
            >
            <span>{{ saying || slide.say }}</span>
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
              placeholder="Your answer (or say it out loud)"
            />
            <div class="classroom-row">
              <button
                type="button"
                class="button"
                :disabled="busy || !checkAnswers[slide.id]"
                @click="answerCheck()"
              >
                Tell Mavae
              </button>
              <button
                v-if="canListen"
                type="button"
                class="button button--flat"
                :disabled="busy || ear !== 'idle'"
                @click="listenFor('check')"
              >
                🎤 Say it
              </button>
            </div>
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
            <template v-else>
              <textarea
                v-model="lab.code"
                class="input input--block"
                rows="6"
                maxlength="20000"
                placeholder="Your work (type it, or dictate it)"
              />
              <div v-if="canListen" class="classroom-row">
                <button
                  type="button"
                  class="button button--flat"
                  :disabled="busy || ear !== 'idle'"
                  @click="listenFor('dictate')"
                >
                  🎤 Dictate
                </button>
              </div>
            </template>
            <div class="classroom-row">
              <button
                type="button"
                class="button"
                :disabled="busy || !lab.code.trim() || lab.running !== ''"
                @click="checkLab"
              >
                {{
                  busyLabel === "lab"
                    ? "Mavae is looking..."
                    : "Check with Mavae"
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

        <!-- raise your hand / talk -->
        <div v-if="!result" class="classroom-hand">
          <ul v-if="talk.length" ref="talkList" class="classroom-talk">
            <li
              v-for="(m, i) in talk"
              :key="i"
              :class="m.role === 'assistant' ? 'from-mavae' : 'from-student'"
            >
              <strong>{{ m.role === "assistant" ? "Mavae" : "You" }}:</strong>
              {{ m.text }}
            </li>
          </ul>
          <div v-if="ear !== 'idle'" class="classroom-listening" role="status">
            <span class="classroom-meter"
              ><span :style="{ transform: `scaleY(${0.15 + level * 9})` }"
            /></span>
            {{
              ear === "waiting"
                ? "Mavae is listening... go ahead."
                : ear === "hearing"
                  ? "Listening..."
                  : "Got it, one moment..."
            }}
            <button
              type="button"
              class="button button--flat"
              @click="ears?.stop()"
            >
              Done
            </button>
          </div>
          <div class="classroom-row">
            <button
              v-if="canListen"
              type="button"
              class="button"
              :disabled="busy || ear !== 'idle'"
              title="She stops and listens to your question"
              @click="raiseHand"
            >
              ✋ Raise hand
            </button>
            <textarea
              v-model="question"
              class="input input--block classroom-ask"
              rows="2"
              maxlength="4000"
              placeholder="Or type a question for Mavae"
              @keydown.enter.exact.prevent="ask()"
              @focus="pauseForHand"
            />
            <button
              type="button"
              class="button button--flat"
              :disabled="busy || !question.trim()"
              @click="ask()"
            >
              {{ busyLabel === "ask" ? "Mavae is thinking..." : "Ask" }}
            </button>
          </div>
        </div>
      </template>

      <p v-if="error" class="classroom-no" role="alert">{{ error }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  reactive,
  ref,
  watch,
} from "vue";
import StudyQuestions from "@/components/study/StudyQuestions.vue";
import { runPython } from "@/components/study/python";
import { ClassEars, type EarState } from "@/components/study/ears";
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

// Lines she says in every class. The server voices exactly these ahead (CLASS_LINES in mavae-study.mjs).
const LINES = {
  exit: "Time for your exit ticket. Answer these on your own, then hand it in.",
  listening: "Yes? Go ahead, I'm listening.",
  yourTurn: "Take your time. Tell me your answer when you're ready.",
  carryOn: "Alright, let's keep going.",
  thinking: "Good question. Let me think about that.",
  looking: "Let me take a look at your work.",
};

const phase = ref<"lobby" | "class">("lobby");
const index = ref(
  Math.max(0, Math.min(props.cls.position, props.cls.slides.length - 1))
);
const stage = ref<"slides" | "exit">("slides");
const slide = computed(() => props.cls.slides[index.value]);
const greetingShown = ref(true);
const voiceOn = ref(localStorage.getItem("study.voice") !== "off");
const autoContinue = ref(localStorage.getItem("study.keepGoing") !== "off");
const canListen = ClassEars.supported();
const handsFree = ref(
  canListen && localStorage.getItem("study.handsFree") !== "off"
);
const voiceState = ref<"" | "loading" | "playing">("");
const saying = ref("");
const busy = ref(false);
const busyLabel = ref("");
const error = ref("");
const question = ref("");
const talk = ref<{ role: "student" | "assistant"; text: string }[]>([]);
const talkList = ref<HTMLElement | null>(null);
const checkAnswers = reactive<Record<string, string>>({});
const checked = reactive<Record<string, boolean>>({});
const exitAnswers = ref<Record<string, string>>({});
const result = ref<StudyChecked | null>(null);
const labDone = reactive<Record<string, boolean>>({});
const ear = ref<EarState>("idle");
const level = ref(0);
const ears = canListen ? new ClassEars() : null;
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
    ? { late: true, text: `Arrived ${late} min late` }
    : { late: false, text: "On time" };
});

// ---------------------------------------------------------------- her voice

const audio = new Audio();
const clips = new Map<string, Promise<string | null>>();
const voiced = reactive(new Set<string>());
let speakToken = 0;
let advanceTimer: ReturnType<typeof setTimeout> | undefined;

function clip(text: string): Promise<string | null> {
  if (!clips.has(text))
    clips.set(
      text,
      study
        .speech(text)
        .then((b) => {
          voiced.add(text);
          return b ? URL.createObjectURL(b) : null;
        })
        .catch(() => {
          clips.delete(text);
          return null;
        })
    );
  return clips.get(text)!;
}

/** Everything she will say, in the order she'll need it (from the current slide on). */
function upcoming(): string[] {
  const from = phase.value === "lobby" ? 0 : index.value;
  const order = [
    ...(phase.value === "lobby" ? [props.cls.greeting] : []),
    ...props.cls.slides.slice(from).map((s) => s.say),
    LINES.listening,
    LINES.thinking,
    LINES.carryOn,
    LINES.yourTurn,
    LINES.looking,
    ...props.cls.slides.slice(0, from).map((s) => s.say),
    LINES.exit,
  ];
  return order.filter((t, i) => t && order.indexOf(t) === i);
}

// One at a time (her voice server works line by line), always the next one she needs.
let preloading = true;
async function preload() {
  while (preloading) {
    const next = upcoming().find((t) => !clips.has(t));
    if (!next) return;
    await clip(next);
  }
}

/** Her words as separate sentences, so a long answer starts as soon as its first sentence is voiced. */
function sentences(text: string): string[] {
  const parts = text.match(/[^.!?]+[.!?]+["')\]]*\s*|[^.!?]+$/g) ?? [text];
  const out: string[] = [];
  for (const p of parts.map((s) => s.trim()).filter(Boolean)) {
    if (out.length && (out[out.length - 1].length < 40 || p.length < 12))
      out[out.length - 1] += ` ${p}`;
    else out.push(p);
  }
  return out;
}

function playUrl(url: string, token: number): Promise<boolean> {
  return new Promise((resolve) => {
    audio.src = url;
    audio.onended = () => resolve(token === speakToken);
    audio.onerror = () => resolve(token === speakToken);
    audio.onloadedmetadata = () => {
      if (token === speakToken) revealOver(audio.duration);
    };
    audio
      .play()
      .then(() => {
        if (token === speakToken) voiceState.value = "playing";
      })
      .catch(() => resolve(false));
  });
}

/**
 * Says a line. `split` voices it sentence by sentence (her live answers); slide lines are voiced
 * whole, ahead of time. Calls `then` when she has finished (not when interrupted).
 */
async function speak(text: string, then?: () => void, { split = false } = {}) {
  hush();
  if (!text.trim()) return then?.();
  const token = ++speakToken;
  saying.value = "";
  if (!voiceOn.value) {
    revealAll();
    if (then) advanceTimer = setTimeout(then, 600);
    return;
  }
  const parts = split ? sentences(text) : [text];
  parts.slice(1, 3).forEach((p) => void clip(p));
  for (let i = 0; i < parts.length; i++) {
    if (token !== speakToken) return;
    if (i + 2 < parts.length) void clip(parts[i + 2]);
    if (!voiced.has(parts[i])) voiceState.value = "loading";
    const url = await clip(parts[i]);
    if (token !== speakToken) return;
    if (!url) {
      revealAll();
      continue;
    }
    const finished = await playUrl(url, token);
    if (!finished) return;
  }
  if (token !== speakToken) return;
  voiceState.value = "";
  revealAll();
  then?.();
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
watch(handsFree, (on) => {
  localStorage.setItem("study.handsFree", on ? "on" : "off");
  if (on) void ears?.open().catch(() => (handsFree.value = false));
});

/**
 * After she finishes a slide: on a quick check she waits for the answer (listening, when the
 * student talks with her); on teaching slides she moves on, like a teacher would.
 */
function afterSpeaking() {
  const s = slide.value;
  if (stage.value !== "slides" || question.value.trim()) return;
  if (s.kind === "check" && !checked[s.id]) {
    if (handsFree.value) void listenFor("check", 14000);
    return;
  }
  if (!autoContinue.value) return;
  if (s.kind !== "teach" && s.kind !== "example") return;
  if (index.value >= props.cls.slides.length - 1) return;
  advanceTimer = setTimeout(() => go(index.value + 1), 1500);
}

// ---------------------------------------------------------------- the whiteboard

const reveal = ref(Number.POSITIVE_INFINITY);
let revealTimer: ReturnType<typeof setInterval> | undefined;
const boardLines = computed(() => slide.value.board.split("\n"));
const boardShown = computed(() =>
  boardLines.value.slice(0, reveal.value).join("\n")
);

/** She writes the board while she talks: line by line over the first part of what she says. */
function revealOver(seconds: number) {
  if (reveal.value >= boardLines.value.length) return;
  clearInterval(revealTimer);
  const lines = boardLines.value.length;
  const every = Math.max(250, Math.min(4000, ((seconds || 6) * 700) / lines));
  revealTimer = setInterval(() => {
    reveal.value++;
    if (reveal.value >= lines) clearInterval(revealTimer);
  }, every);
}

function revealAll() {
  clearInterval(revealTimer);
  reveal.value = Number.POSITIVE_INFINITY;
}

// ---------------------------------------------------------------- moving through the class

function go(i: number) {
  if (i < 0 || i >= props.cls.slides.length) return;
  ears?.stop();
  greetingShown.value = greetingShown.value && i === index.value;
  stage.value = "slides";
  index.value = i;
  revealAll();
  if (voiceOn.value) reveal.value = 1;
  void study.classProgress(props.cls.session.id, i).catch(() => {});
  speak(props.cls.slides[i].say, afterSpeaking);
}

function toExit() {
  hush();
  ears?.stop();
  greetingShown.value = false;
  stage.value = "exit";
  void speak(LINES.exit);
}

function pauseForHand() {
  clearTimeout(advanceTimer);
}

function leave() {
  hush();
  ears?.stop();
  emit("close");
}

// ---------------------------------------------------------------- the waiting room

const lobbyWanted = computed(() =>
  [
    props.cls.greeting,
    ...props.cls.slides.slice(index.value, index.value + 2).map((s) => s.say),
  ].filter(Boolean)
);
const lobbyPercent = computed(() =>
  Math.round(
    (100 * lobbyWanted.value.filter((t) => voiced.has(t)).length) /
      Math.max(1, lobbyWanted.value.length)
  )
);
let lobbyTimer: ReturnType<typeof setTimeout> | undefined;
watch(lobbyPercent, (p) => {
  if (p >= 100 && phase.value === "lobby") enterClass();
});

/** She walks in: greets the class, then starts teaching from the board. */
function enterClass() {
  if (phase.value !== "lobby") return;
  clearTimeout(lobbyTimer);
  phase.value = "class";
  if (voiceOn.value) reveal.value = 1;
  speak(props.cls.greeting, () => speak(slide.value.say, afterSpeaking));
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

function scrollTalk() {
  void nextTick(() => {
    const el = talkList.value;
    if (el) el.scrollTop = el.scrollHeight;
  });
}

// ---------------------------------------------------------------- talking with her

/** Listens for one spoken answer and does the right thing with it (question, quick check, dictation). */
async function listenFor(purpose: "ask" | "check" | "dictate", waitMs = 9000) {
  if (!ears || ear.value !== "idle") return;
  clearTimeout(advanceTimer);
  error.value = "";
  const s = slide.value;
  const prompt = `${props.cls.course.title}. ${props.cls.lesson.title}. ${s.title}.`;
  let heard: string | null = null;
  try {
    heard = await ears.hear(
      prompt,
      (st) => (ear.value = st),
      (l) => (level.value = l),
      waitMs
    );
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e);
    if (/permission|denied|notallowed/i.test(error.value)) {
      handsFree.value = false;
      error.value = "Allow the microphone for this site to talk with Mavae.";
    }
    return;
  }
  if (!heard) {
    if (purpose === "ask") void speak(LINES.carryOn, afterSpeaking);
    return;
  }
  if (purpose === "dictate") {
    lab.value.code = `${lab.value.code.trim()} ${heard}`.trim();
    return;
  }
  if (purpose === "check" && s.kind === "check") {
    checkAnswers[s.id] = heard;
    await answerCheck();
    return;
  }
  await ask(heard);
}

/** ✋ She stops mid-sentence, says "Yes?", and listens. */
function raiseHand() {
  hush();
  greetingShown.value = false;
  void speak(LINES.listening, () => void listenFor("ask"));
}

/** After answering a question she checks it made sense, then picks the lesson back up. */
function afterAnswer() {
  if (stage.value !== "slides") return;
  if (handsFree.value) {
    void (async () => {
      if (!ears) return;
      const s = slide.value;
      const followUp = await ears
        .hear(
          `${props.cls.lesson.title}. ${s.title}.`,
          (st) => (ear.value = st),
          (l) => (level.value = l),
          5000
        )
        .catch(() => null);
      if (followUp) return void ask(followUp);
      void speak(LINES.carryOn, afterSpeaking);
    })();
    return;
  }
  afterSpeaking();
}

async function ask(spoken?: string) {
  const q = (spoken ?? question.value).trim();
  if (!q) return;
  hush();
  greetingShown.value = false;
  const history = talk.value.slice(-6);
  talk.value.push({ role: "student", text: q });
  if (!spoken) question.value = "";
  scrollTalk();
  // A real teacher reacts at once; the answer follows as soon as it's written.
  void speak(LINES.thinking);
  const reply = await run("ask", () =>
    study.askClass(props.cls.session.id, index.value, q, history)
  );
  if (!reply) return;
  talk.value.push({ role: "assistant", text: reply.answer });
  scrollTalk();
  const waitForFiller = () =>
    new Promise<void>((r) => {
      if (voiceState.value !== "playing") return r();
      const prev = audio.onended;
      audio.onended = (ev) => {
        if (typeof prev === "function") prev.call(audio, ev);
        r();
      };
    });
  await waitForFiller();
  speak(reply.answer, afterAnswer, { split: true });
}

async function answerCheck() {
  const s = slide.value;
  const answer = checkAnswers[s.id]?.trim();
  if (!answer || !s.check) return;
  checked[s.id] = true;
  await ask(`My answer to the quick check ("${s.check.question}"): ${answer}`);
}

// ---------------------------------------------------------------- labs

function indent(e: KeyboardEvent) {
  const el = e.target as HTMLTextAreaElement;
  const { selectionStart: a, selectionEnd: b, value } = el;
  lab.value.code = `${value.slice(0, a)}    ${value.slice(b)}`;
  requestAnimationFrame(() => el.setSelectionRange(a + 4, a + 4));
}

function startOver() {
  lab.value.code = slide.value.lab?.starter ?? "";
  lab.value.ran = false;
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
  void speak(LINES.looking);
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
  speak(l.feedback, undefined, { split: true });
}

// ---------------------------------------------------------------- exit ticket

function nextLesson() {
  const id = result.value?.next?.lessonId;
  if (id) emit("next", id);
}

async function submitExit() {
  hush();
  const checkedExit = await run("exit", () =>
    study.checkClass(props.cls.session.id, exitAnswers.value)
  );
  if (!checkedExit) return;
  result.value = checkedExit;
  if (checkedExit.next?.say)
    speak(
      `You scored ${Math.round(checkedExit.score)} percent. ${checkedExit.next.say}`,
      undefined,
      { split: true }
    );
}

onMounted(() => {
  if (props.cls.session.resumed || !voiceOn.value) {
    // Coming back to a class (or no voice): no waiting room.
    phase.value = "lobby";
    enterClass();
  } else {
    // Never keep the student waiting long: start anyway after 25 seconds.
    lobbyTimer = setTimeout(enterClass, 25000);
  }
  void preload();
  if (handsFree.value) void ears?.open().catch(() => (handsFree.value = false));
});

onBeforeUnmount(() => {
  preloading = false;
  hush();
  clearInterval(clockTimer);
  clearInterval(revealTimer);
  clearTimeout(lobbyTimer);
  ears?.close();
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
.classroom-lobby {
  text-align: center;
  padding: 2rem 1rem;
}
.classroom-lobby h2 {
  margin: 0.6rem 0;
}
.classroom-center {
  justify-content: center;
}
.classroom-small {
  font-size: 0.85em;
}
.classroom-avatar,
.classroom-speaker {
  display: inline-grid;
  place-items: center;
  border-radius: 50%;
  background: linear-gradient(135deg, #5e35b1, #1e88e5);
  color: #fff;
  font-weight: 700;
}
.classroom-avatar {
  width: 4rem;
  height: 4rem;
  font-size: 1.6rem;
  animation: classroom-breathe 2.4s ease-in-out infinite;
}
.classroom-speaker {
  width: 1.8rem;
  height: 1.8rem;
  flex: none;
  align-self: center;
}
.classroom-speaker.is-talking {
  box-shadow: 0 0 0 0 #1e88e588;
  animation: classroom-pulse 1.2s ease-out infinite;
}
@keyframes classroom-breathe {
  50% {
    transform: scale(1.06);
  }
}
@keyframes classroom-pulse {
  to {
    box-shadow: 0 0 0 10px #1e88e500;
  }
}
.classroom-progress {
  height: 6px;
  max-width: 22rem;
  margin: 1rem auto 0.4rem;
  border-radius: 3px;
  background: #8883;
  overflow: hidden;
}
.classroom-progress span {
  display: block;
  height: 100%;
  background: #1e88e5;
  transition: width 0.4s;
}
.classroom-listening {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  margin: 0.4rem 0;
  padding: 0.5rem 0.7rem;
  border-radius: 10px;
  background: #1e88e522;
}
.classroom-meter {
  display: inline-flex;
  align-items: center;
  width: 0.6rem;
  height: 1.4rem;
}
.classroom-meter span {
  display: block;
  width: 100%;
  height: 100%;
  border-radius: 3px;
  background: #1e88e5;
  transform-origin: center;
  transition: transform 0.08s;
}
</style>
