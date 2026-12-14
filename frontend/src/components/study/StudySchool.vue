<template>
  <div class="sc">
    <p v-if="error" class="sc-error" role="alert">{{ error }}</p>
    <p v-if="busyLabel" class="sc-busy" role="status">
      <span class="sc-spin" aria-hidden="true" />{{ busyLabel }}
    </p>

    <!-- the standard the class is held to -->
    <section class="sc-card">
      <div class="sc-head">
        <div>
          <h2>Course standard</h2>
          <p class="sc-muted">
            Mavae checks every reading, lesson and exam against the bar for the
            level of this class. Anything that falls short is listed here, not
            passed off as finished.
          </p>
        </div>
        <button
          type="button"
          class="sc-btn"
          :disabled="busy"
          @click="runAudit"
        >
          {{ audit ? "Check again" : "Check this course" }}
        </button>
      </div>
      <div v-if="upgrade?.state === 'running'" class="sc-warn" role="status">
        <span class="sc-spin" aria-hidden="true" />
        Mavae is bringing this class up to the standard: lesson
        {{ upgrade.lesson ?? "…" }} of {{ upgrade.total }} ({{ upgrade.done }}
        done). You can keep using the class; this page updates itself.
      </div>
      <p v-else-if="upgrade?.state === 'failed'" class="sc-error">
        The upgrade stopped: {{ upgrade.error }}. Press "Upgrade this class" to
        carry on where it left off.
      </p>
      <div v-if="needsUpgrade && upgrade?.state !== 'running'" class="sc-row">
        <button
          type="button"
          class="sc-btn sc-btn--primary"
          :disabled="busy"
          @click="startUpgrade"
        >
          <i class="material-icons" aria-hidden="true">auto_fix_high</i>
          Upgrade this class
        </button>
        <small class="sc-muted"
          >Rewrites lessons that fall short and writes the missing readings and
          discussions. It runs in the background and can take a long time for a
          big class.</small
        >
      </div>
      <template v-if="audit">
        <p
          class="sc-verdict"
          :class="audit.ok ? 'sc-verdict--ok' : 'sc-verdict--no'"
        >
          <i class="material-icons" aria-hidden="true">{{
            audit.ok ? "verified" : "report_problem"
          }}</i>
          {{
            audit.ok
              ? `Meets the ${audit.standard} standard.`
              : `Not yet at the ${audit.standard} standard: ${audit.errors} problem${
                  audit.errors === 1 ? "" : "s"
                } to fix.`
          }}
        </p>
        <p class="sc-muted">
          {{ audit.lessonsWithReading }} of {{ audit.lessons }} lessons have a
          reading; {{ audit.lessonsWithDiscussion }} have a discussion.
        </p>
        <ul v-if="auditGroups.length" class="sc-issues">
          <li v-for="g in auditGroups" :key="g.message">
            <strong>{{ g.message }}</strong>
            <small v-if="g.lessons.length" class="sc-muted">
              Lesson{{ g.lessons.length === 1 ? "" : "s" }}
              {{ g.lessons.join(", ") }}</small
            >
          </li>
        </ul>
      </template>
    </section>

    <!-- each lesson's reading and discussion -->
    <section class="sc-card">
      <div class="sc-head">
        <h2>Readings and discussions</h2>
      </div>
      <p v-if="!course.lessons.length" class="sc-muted">
        The lessons are still being written.
      </p>
      <div v-for="l in course.lessons" :key="l.id" class="sc-lesson">
        <div class="sc-row">
          <span class="sc-num">{{ l.position + 1 }}</span>
          <span class="sc-grow">{{ l.title }}</span>
          <button
            type="button"
            class="sc-btn sc-btn--sm"
            :class="{ on: open?.id === l.id && open.mode === 'reading' }"
            :disabled="busy"
            @click="show(l.id, 'reading')"
          >
            <i class="material-icons" aria-hidden="true">menu_book</i> Reading
          </button>
          <button
            type="button"
            class="sc-btn sc-btn--sm"
            :class="{ on: open?.id === l.id && open.mode === 'discussion' }"
            :disabled="busy"
            @click="show(l.id, 'discussion')"
          >
            <i class="material-icons" aria-hidden="true">forum</i> Discussion
          </button>
        </div>

        <div v-if="open?.id === l.id && open.mode === 'reading'" class="sc-body">
          <template v-if="readings[l.id]">
            <p v-if="readings[l.id].reading.quality?.ok === false" class="sc-warn">
              <i class="material-icons" aria-hidden="true">warning_amber</i>
              This reading did not meet the standard after
              {{ readings[l.id].reading.quality?.attempts }} tries
              ({{ readings[l.id].reading.quality?.issues.join(", ") }}). Treat
              it as a draft.
            </p>
            <h3>{{ readings[l.id].reading.title }}</h3>
            <!-- eslint-disable-next-line vue/no-v-html -->
            <div class="sc-md" v-html="html(readings[l.id].reading.text)" />
            <div v-if="readings[l.id].reading.key_terms.length" class="sc-terms">
              <strong>Key terms</strong>
              <span v-for="t in readings[l.id].reading.key_terms" :key="t">{{
                t
              }}</span>
            </div>
            <p v-if="readings[l.id].reading.references.length" class="sc-muted">
              References: {{ readings[l.id].reading.references.join("; ") }}
            </p>
            <p v-if="readings[l.id].saved" class="sc-muted">
              Saved a copy to {{ readings[l.id].saved }}.
            </p>
          </template>
        </div>

        <div
          v-if="open?.id === l.id && open.mode === 'discussion'"
          class="sc-body"
        >
          <template v-if="discussions[l.id]">
            <p class="sc-muted">
              Pick a prompt, make your case, and use the reading. Mavae grades
              your post against the rubric
              ({{ discussions[l.id].rubric.map((r) => r.criterion).join(", ") }}).
            </p>
            <div
              v-for="(p, i) in discussions[l.id].prompts"
              :key="i"
              class="sc-prompt"
            >
              <p>
                <strong>{{ i + 1 }}.</strong> {{ p }}
              </p>
              <div
                v-for="post in postsFor(l.id, i)"
                :key="post.id"
                class="sc-post"
              >
                <div class="sc-post-top">
                  <strong>{{ post.name }}</strong>
                  <span class="sc-score">{{ post.score }}</span>
                </div>
                <p>{{ post.body }}</p>
                <p class="sc-feedback">{{ post.feedback }}</p>
              </div>
              <textarea
                v-model="drafts[l.id + ':' + i]"
                rows="4"
                class="sc-text"
                placeholder="Write your post (about 60 words or more)…"
                :aria-label="'Your post for prompt ' + (i + 1)"
              />
              <div class="sc-row">
                <small class="sc-muted"
                  >{{ wordCount(drafts[l.id + ":" + i]) }} words</small
                >
                <span class="sc-grow" />
                <button
                  type="button"
                  class="sc-btn sc-btn--primary sc-btn--sm"
                  :disabled="busy || !wordCount(drafts[l.id + ':' + i])"
                  @click="post(l.id, i)"
                >
                  Post
                </button>
              </div>
            </div>
          </template>
        </div>
      </div>
    </section>

    <!-- midterm and final -->
    <section class="sc-card">
      <div class="sc-head">
        <div>
          <h2>Exams</h2>
          <p class="sc-muted">
            The midterm covers the first half of the class and unlocks when
            you've finished it. The final covers everything.
          </p>
        </div>
      </div>
      <div class="sc-row">
        <button
          type="button"
          class="sc-btn"
          :disabled="busy"
          @click="exam('midterm')"
        >
          <i class="material-icons" aria-hidden="true">fact_check</i> Midterm
          exam
        </button>
        <button
          type="button"
          class="sc-btn"
          :disabled="busy"
          @click="exam('final')"
        >
          <i class="material-icons" aria-hidden="true">assignment_turned_in</i>
          Final exam
        </button>
      </div>
      <p v-if="examNote" class="sc-warn">{{ examNote }}</p>
    </section>

    <!-- certificate -->
    <section class="sc-card">
      <div class="sc-head">
        <div>
          <h2>Certificate</h2>
          <p class="sc-muted">
            Earned by finishing every lesson, posting in the discussions,
            handing in your work, passing the final exam and reaching the
            passing grade for this level.
          </p>
        </div>
        <button
          type="button"
          class="sc-btn sc-btn--primary"
          :disabled="busy"
          @click="checkCertificate"
        >
          {{ cert ? "Check again" : "Check my certificate" }}
        </button>
      </div>
      <template v-if="cert">
        <p class="sc-muted">
          Overall grade:
          <strong>{{
            cert.summary.overall == null
              ? "not yet available"
              : `${Math.round(cert.summary.overall)}% (${cert.summary.letter})`
          }}</strong>
          · needs {{ cert.summary.passPercent }}% · lessons
          {{ cert.summary.lessonsDone }}/{{ cert.summary.lessonsTotal }}
        </p>
        <template v-if="cert.certificate">
          <p class="sc-verdict sc-verdict--ok">
            <i class="material-icons" aria-hidden="true">workspace_premium</i>
            Earned. Certificate no. {{ cert.certificate.id }}
          </p>
          <!-- eslint-disable-next-line vue/no-v-html -->
          <div class="sc-md sc-cert" v-html="html(cert.certificate.text)" />
          <div class="sc-row">
            <button type="button" class="sc-btn" @click="downloadCertificate">
              <i class="material-icons" aria-hidden="true">download</i>
              Download
            </button>
            <small v-if="cert.saved" class="sc-muted"
              >Saved a copy to {{ cert.saved }}.</small
            >
          </div>
        </template>
        <template v-else>
          <p class="sc-verdict sc-verdict--no">
            <i class="material-icons" aria-hidden="true">hourglass_top</i>
            Not earned yet. Still to do:
          </p>
          <ul class="sc-issues">
            <li v-for="m in cert.missing" :key="m">{{ m }}</li>
          </ul>
        </template>
      </template>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from "vue";
import DOMPurify from "dompurify";
import { marked } from "marked";
import {
  study,
  type StudyAudit,
  type StudyCertificate,
  type StudyCourse,
  type StudyDiscussion,
  type StudyReading,
  type StudyWorking,
  type StudyUpgrade,
} from "@/api/study";

const props = defineProps<{ course: StudyCourse }>();
const emit = defineEmits<{ (e: "open-exam", quizId: string): void }>();

const busy = ref(false);
const busyLabel = ref("");
const error = ref("");
const examNote = ref("");

const audit = ref<StudyAudit["audit"] | null>(null);
const upgrade = ref<StudyUpgrade | null>(null);
let poll: ReturnType<typeof setTimeout> | null = null;
const cert = ref<StudyCertificate | null>(null);
const open = ref<{ id: string; mode: "reading" | "discussion" } | null>(null);
const readings = reactive<Record<string, StudyReading>>({});
const discussions = reactive<Record<string, StudyDiscussion>>({});
const drafts = reactive<Record<string, string>>({});

const courseId = computed(() => props.course.course.id);
const courseTitle = computed(() => props.course.course.title);

function html(md: string): string {
  return DOMPurify.sanitize(marked.parse(md ?? "", { async: false }) as string);
}
function wordCount(text: string | undefined): number {
  return (String(text ?? "").match(/\S+/g) ?? []).length;
}

async function work<T>(label: string, task: () => Promise<T>) {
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

/** Asks again until the slow job is done (a reading can take several minutes to write). */
async function until<T extends object>(
  label: string,
  ask: () => Promise<T | StudyWorking>
): Promise<T | undefined> {
  return work(label, async () => {
    for (let i = 0; i < 120; i++) {
      const reply = await ask();
      if (!("preparing" in reply)) return reply;
      busyLabel.value = reply.message;
      await new Promise((r) =>
        setTimeout(r, Math.max(3, reply.retry_after) * 1000)
      );
    }
    throw new Error(
      "Mavae is taking longer than usual. Try again in a few minutes; it keeps working."
    );
  });
}

/** Lesson-level problems (thin plans, missing readings or discussions) are what an upgrade fixes; exams and projects are set separately. */
const needsUpgrade = computed(
  () =>
    !!audit.value &&
    (audit.value.lessonsWithReading < audit.value.lessons ||
      audit.value.lessonsWithDiscussion < audit.value.lessons ||
      audit.value.issues.some((i) => i.severity === "error" && i.lesson))
);

/** Same problem on several lessons becomes one line ("Reading is 250 words; needs 1500" per lesson is noise). */
const auditGroups = computed(() => {
  const groups = new Map<string, { message: string; lessons: number[] }>();
  for (const i of audit.value?.issues ?? []) {
    if (i.severity !== "error") continue;
    const key = i.lesson ? i.code : i.message;
    const g = groups.get(key) ?? {
      message: i.lesson ? i.message.replace(/\d+/g, "N") : i.message,
      lessons: [],
    };
    if (i.lesson) g.lessons.push(i.lesson);
    groups.set(key, g);
  }
  return [...groups.values()];
});

function watchUpgrade() {
  if (poll) clearTimeout(poll);
  if (upgrade.value?.state !== "running") return;
  poll = setTimeout(async () => {
    try {
      const r = await study.audit(courseId.value);
      audit.value = r.audit;
      upgrade.value = r.upgrade ?? null;
    } catch {
      /* try again on the next tick */
    }
    watchUpgrade();
  }, 20000);
}

async function runAudit() {
  const r = await work("Checking the course…", () =>
    study.audit(courseId.value)
  );
  if (r) {
    audit.value = r.audit;
    upgrade.value = r.upgrade ?? null;
    watchUpgrade();
  }
}

async function startUpgrade() {
  const r = await work("Starting the upgrade…", () =>
    study.upgrade(courseId.value)
  );
  if (r) {
    upgrade.value = r.upgrade;
    watchUpgrade();
  }
}

onMounted(() => {
  void runAudit();
});
onBeforeUnmount(() => {
  if (poll) clearTimeout(poll);
});

async function show(lessonId: string, mode: "reading" | "discussion") {
  if (open.value?.id === lessonId && open.value.mode === mode) {
    open.value = null;
    return;
  }
  open.value = { id: lessonId, mode };
  if (mode === "reading" && !readings[lessonId]) {
    const r = await until("Mavae is writing this reading…", () =>
      study.reading(lessonId, courseTitle.value)
    );
    if (r) readings[lessonId] = r;
    else open.value = null;
  }
  if (mode === "discussion" && !discussions[lessonId]) {
    const r = await until("Getting the discussion ready…", () =>
      study.discussion(lessonId)
    );
    if (r) discussions[lessonId] = r;
    else open.value = null;
  }
}

function postsFor(lessonId: string, prompt: number) {
  return (discussions[lessonId]?.posts ?? []).filter(
    (p) => p.prompt === prompt
  );
}

async function post(lessonId: string, prompt: number) {
  const key = `${lessonId}:${prompt}`;
  const r = await work("Mavae is reading your post…", () =>
    study.postDiscussion(lessonId, prompt, drafts[key] ?? "")
  );
  if (r) {
    discussions[lessonId].posts = [...discussions[lessonId].posts, r.post];
    drafts[key] = "";
  }
}

async function exam(role: "midterm" | "final") {
  examNote.value = "";
  const r = await until(`Mavae is writing the ${role} exam…`, () =>
    study.createExam(courseId.value, role)
  );
  if (!r) return;
  if (r.exam.short)
    examNote.value = `This exam has ${r.exam.questions} questions; the standard for this level is ${r.exam.required}. Treat it as a draft.`;
  emit("open-exam", r.exam.quizId);
}

async function checkCertificate() {
  const r = await work("Checking your record…", () =>
    study.certificate(courseId.value, courseTitle.value)
  );
  if (r) cert.value = r;
}

function downloadCertificate() {
  const c = cert.value?.certificate;
  if (!c) return;
  const url = URL.createObjectURL(new Blob([c.html], { type: "text/html" }));
  const a = document.createElement("a");
  a.href = url;
  a.download = `Certificate ${c.id}.html`;
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
</script>

<style scoped>
.sc {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  color: var(--sd-ink, var(--textSecondary));
}
.sc-card {
  background: var(--sd-card, var(--surfacePrimary));
  border: 1px solid var(--sd-line, var(--borderPrimary));
  border-radius: 16px;
  padding: 1.1rem 1.25rem;
  display: flex;
  flex-direction: column;
  gap: 0.7rem;
  min-width: 0;
}
.sc-head {
  display: flex;
  gap: 1rem;
  align-items: flex-start;
  justify-content: space-between;
  flex-wrap: wrap;
}
.sc-head h2 {
  margin: 0;
  font-size: 1.1rem;
}
.sc-muted {
  color: var(--sd-mut, var(--textPrimary));
  font-size: 0.88rem;
  margin: 0.2rem 0 0;
}
.sc-row {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
}
.sc-grow {
  flex: 1;
  min-width: 0;
}
.sc-num {
  width: 1.8rem;
  height: 1.8rem;
  border-radius: 50%;
  background: var(--sd-soft, var(--surfaceSecondary));
  display: inline-grid;
  place-items: center;
  font-size: 0.8rem;
  font-weight: 700;
  flex: none;
}
.sc-lesson {
  border-top: 1px solid var(--sd-line, var(--borderPrimary));
  padding-top: 0.6rem;
}
.sc-body {
  margin: 0.8rem 0 0.4rem;
  padding: 1rem 1.1rem;
  background: var(--sd-soft, var(--surfaceSecondary));
  border-radius: 12px;
}
.sc-body h3 {
  margin: 0 0 0.5rem;
}
.sc-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  min-height: 2.4rem;
  padding: 0 1rem;
  border-radius: 10px;
  border: 1px solid var(--borderSecondary, #cfd6e0);
  background: var(--sd-card, var(--surfacePrimary));
  color: inherit;
  font: inherit;
  font-weight: 600;
  cursor: pointer;
}
.sc-btn .material-icons {
  font-size: 1.1rem;
}
.sc-btn:hover:not(:disabled),
.sc-btn.on {
  border-color: var(--sd-acc, var(--accent));
  color: var(--sd-acc, var(--accent));
}
.sc-btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.sc-btn--sm {
  min-height: 2rem;
  padding: 0 0.7rem;
  font-size: 0.85rem;
}
.sc-btn--primary {
  background: var(--sd-acc, var(--accent));
  border-color: var(--sd-acc, var(--accent));
  color: #fff;
}
.sc-btn--primary:hover:not(:disabled) {
  color: #fff;
  filter: brightness(1.08);
}
.sc-verdict {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-weight: 700;
  margin: 0.2rem 0;
}
.sc-verdict--ok {
  color: var(--sd-ok, #1f8a55);
}
.sc-verdict--no {
  color: var(--sd-warn, #b4690e);
}
.sc-issues {
  margin: 0;
  padding-left: 1.2rem;
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
}
.sc-issues small {
  display: block;
}
.sc-warn {
  display: flex;
  gap: 0.5rem;
  align-items: flex-start;
  background: var(--sd-warn-soft, rgba(245, 165, 36, 0.16));
  color: var(--sd-warn, #b4690e);
  border-radius: 10px;
  padding: 0.6rem 0.8rem;
  margin: 0;
  font-size: 0.9rem;
}
.sc-error {
  background: rgba(220, 60, 60, 0.12);
  color: #b3261e;
  border-radius: 10px;
  padding: 0.6rem 0.8rem;
  margin: 0;
}
.sc-busy {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  margin: 0;
  font-weight: 600;
}
.sc-spin {
  width: 1rem;
  height: 1rem;
  border-radius: 50%;
  border: 2px solid var(--sd-line, #ccd);
  border-top-color: var(--sd-acc, var(--accent));
  animation: sc-turn 0.8s linear infinite;
}
@keyframes sc-turn {
  to {
    transform: rotate(360deg);
  }
}
.sc-terms {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  align-items: center;
  margin: 0.8rem 0;
}
.sc-terms span {
  background: var(--sd-card, var(--surfacePrimary));
  border: 1px solid var(--sd-line, var(--borderPrimary));
  border-radius: 999px;
  padding: 0.15rem 0.65rem;
  font-size: 0.82rem;
}
.sc-prompt {
  border-top: 1px dashed var(--sd-line, var(--borderPrimary));
  padding-top: 0.7rem;
  margin-top: 0.7rem;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
.sc-prompt p {
  margin: 0;
}
.sc-text {
  width: 100%;
  box-sizing: border-box;
  padding: 0.6rem 0.7rem;
  border-radius: 10px;
  border: 1px solid var(--borderSecondary, #cfd6e0);
  background: var(--sd-card, var(--surfacePrimary));
  color: inherit;
  font: inherit;
  resize: vertical;
}
.sc-post {
  background: var(--sd-card, var(--surfacePrimary));
  border-radius: 10px;
  padding: 0.6rem 0.8rem;
}
.sc-post-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.sc-score {
  font-weight: 800;
  color: var(--sd-acc, var(--accent));
}
.sc-feedback {
  color: var(--sd-mut, var(--textPrimary));
  font-size: 0.9rem;
  font-style: italic;
}
.sc-md {
  line-height: 1.7;
  overflow-wrap: anywhere;
}
.sc-md :deep(pre) {
  overflow-x: auto;
  background: var(--sd-card, var(--surfacePrimary));
  padding: 0.7rem;
  border-radius: 8px;
}
.sc-md :deep(h1),
.sc-md :deep(h2),
.sc-md :deep(h3) {
  margin: 1.2rem 0 0.4rem;
}
.sc-cert {
  text-align: center;
  border: 3px double var(--sd-acc, var(--accent));
  border-radius: 12px;
  padding: 1rem;
}
</style>
