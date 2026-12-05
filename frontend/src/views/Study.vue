<template>
  <section class="study-page">
    <div class="card">
      <div class="card-title">
        <h2>{{ $t("study.title") }}</h2>
      </div>
      <div class="card-content">
        <p class="study-intro">
          Mavae is your teacher here: she plans classes and syllabuses, teaches
          lessons at your pace, answers questions, sets quizzes, tests and
          assignments, grades your work and writes report cards. She keeps a
          copy of everything in your <code>/Study</code> folder.
        </p>
        <p v-if="error" class="study-error" role="alert">{{ error }}</p>
        <p v-if="notice" class="study-notice" role="status">{{ notice }}</p>
        <div class="study-tabs" role="tablist">
          <button
            v-for="t in tabs"
            :key="t.id"
            type="button"
            role="tab"
            class="button"
            :class="{ 'button--flat': tab !== t.id }"
            :aria-selected="tab === t.id"
            @click="tab = t.id"
          >
            {{ t.label }}
          </button>
        </div>
      </div>
    </div>

    <!-- ---------------------------------------------------------- classes -->
    <template v-if="tab === 'classes'">
      <div v-if="!course" class="card">
        <div class="card-title"><h3>Plan a class</h3></div>
        <div class="card-content study-form">
          <label>
            What do you want to learn?
            <input
              v-model.trim="form.subject"
              class="input input--block"
              maxlength="600"
              placeholder="Spanish for travel, Algebra 1, Public speaking, a book you uploaded..."
            />
          </label>
          <div class="study-row">
            <label
              >Level
              <input
                v-model.trim="form.level"
                class="input"
                maxlength="80"
                placeholder="3rd grade, high school, adult..."
            /></label>
            <label
              >Weeks
              <input
                v-model.number="form.weeks"
                class="input"
                type="number"
                min="1"
                max="20"
            /></label>
            <label>
              From a book
              <select v-model="form.materialId" class="input">
                <option value="">(none)</option>
                <option v-for="b in library.books" :key="b.id" :value="b.id">
                  {{ b.title }}
                </option>
              </select>
            </label>
          </div>
          <label
            >Goals (optional)
            <textarea
              v-model.trim="form.goals"
              class="input input--block"
              rows="2"
              maxlength="3000"
            />
          </label>
          <button
            type="button"
            class="button"
            :disabled="busy || (!form.subject && !form.materialId)"
            @click="createCourse"
          >
            {{
              busyLabel === "plan"
                ? "Mavae is planning the class..."
                : "Plan the class"
            }}
          </button>
        </div>
      </div>

      <div v-if="!course" class="card">
        <div class="card-title"><h3>Your classes</h3></div>
        <div class="card-content">
          <p v-if="loading">Loading...</p>
          <p v-else-if="!library.courses.length" class="study-muted">
            No classes yet.
          </p>
          <ul v-else class="study-list">
            <li v-for="c in library.courses" :key="c.id">
              <button
                type="button"
                class="study-item"
                @click="openCourse(c.id)"
              >
                <strong>{{ c.title }}</strong>
                <small>{{
                  [c.subject, c.level].filter(Boolean).join(" · ")
                }}</small>
              </button>
            </li>
          </ul>
        </div>
      </div>

      <template v-if="course">
        <div class="card">
          <div class="card-title study-title">
            <h3>{{ course.course.title }}</h3>
            <button
              type="button"
              class="button button--flat"
              @click="closeCourse"
            >
              All classes
            </button>
          </div>
          <div class="card-content">
            <p>{{ course.course.description }}</p>
            <div class="study-tabs">
              <button
                v-for="p in panes"
                :key="p.id"
                type="button"
                class="button"
                :class="{ 'button--flat': pane !== p.id }"
                @click="openPane(p.id)"
              >
                {{ p.label }}
              </button>
            </div>
          </div>
        </div>

        <!-- syllabus -->
        <div v-if="pane === 'syllabus'" class="card">
          <div class="card-title"><h3>Syllabus</h3></div>
          <div class="card-content">
            <pre class="study-pre">{{ course.syllabus_text }}</pre>
          </div>
        </div>

        <!-- lessons -->
        <div v-if="pane === 'lessons' && !lesson" class="card">
          <div class="card-title"><h3>Lessons</h3></div>
          <div class="card-content">
            <ul class="study-list">
              <li v-for="l in course.lessons" :key="l.id">
                <button
                  type="button"
                  class="study-item"
                  :disabled="busy"
                  @click="startLesson(l.id)"
                >
                  <strong>{{ l.position }}. {{ l.title }}</strong>
                  <small>{{ l.unit }} · {{ statusLabel(l.status) }}</small>
                </button>
              </li>
            </ul>
            <p v-if="busyLabel === 'lesson'" role="status">
              Mavae is preparing your lesson...
            </p>
          </div>
        </div>
        <div v-if="pane === 'lessons' && lesson" class="card">
          <div class="card-title study-title">
            <h3>
              Lesson {{ lesson.lesson.position }}: {{ lesson.lesson.title }}
            </h3>
            <button
              type="button"
              class="button button--flat"
              @click="
                lesson = null;
                checked = null;
              "
            >
              All lessons
            </button>
          </div>
          <div class="card-content study-lesson">
            <p class="study-lead">{{ lesson.content.hook }}</p>
            <template v-for="(s, i) in lesson.content.sections" :key="i">
              <h4>{{ s.heading }}</h4>
              <p>{{ s.body }}</p>
              <p v-if="s.example" class="study-example">{{ s.example }}</p>
            </template>
            <template v-if="lesson.content.activity"
              ><h4>Try this</h4>
              <p>{{ lesson.content.activity }}</p></template
            >
            <template v-if="lesson.content.summary"
              ><h4>Remember</h4>
              <p>{{ lesson.content.summary }}</p></template
            >

            <h4>Ask Mavae about this lesson</h4>
            <div class="study-row">
              <input
                v-model.trim="question"
                class="input input--block"
                maxlength="4000"
                placeholder="I don't get the second part..."
                @keyup.enter="askLesson"
              />
              <button
                type="button"
                class="button"
                :disabled="busy || !question"
                @click="askLesson"
              >
                Ask
              </button>
            </div>
            <div v-for="(qa, i) in answers" :key="i" class="study-qa">
              <strong>You:</strong> {{ qa.q }}<br /><strong>Mavae:</strong>
              {{ qa.a }}
            </div>

            <h4>Check what you learned</h4>
            <study-questions
              v-model="responses"
              :questions="lesson.content.check"
              :results="checked?.results"
            />
            <button
              type="button"
              class="button"
              :disabled="busy"
              @click="checkLesson"
            >
              {{ busyLabel === "check" ? "Marking..." : "Check my answers" }}
            </button>
            <div v-if="checked" class="study-result" role="status">
              <strong>Score: {{ percent(checked.score) }}</strong>
              <p v-if="checked.next">{{ checked.next.say }}</p>
              <button
                v-if="checked.next?.lessonId"
                type="button"
                class="button"
                @click="startLesson(checked.next.lessonId)"
              >
                {{
                  checked.status === "reteach" ? "Try it again" : "Next lesson"
                }}
              </button>
            </div>
          </div>
        </div>

        <!-- quizzes and tests -->
        <div v-if="pane === 'quizzes'" class="card">
          <div class="card-title"><h3>Quizzes and tests</h3></div>
          <div class="card-content">
            <div class="study-row">
              <button
                type="button"
                class="button"
                :disabled="busy"
                @click="makeQuiz('quiz')"
              >
                New quiz
              </button>
              <button
                type="button"
                class="button"
                :disabled="busy"
                @click="makeQuiz('test')"
              >
                New test
              </button>
              <span v-if="busyLabel === 'quiz'" role="status"
                >Mavae is writing it...</span
              >
            </div>
            <ul v-if="!quiz" class="study-list">
              <li
                v-for="q in course.quizzes.filter((x) => x.kind !== 'check')"
                :key="q.id"
              >
                <button
                  type="button"
                  class="study-item"
                  @click="openQuiz(q.id)"
                >
                  <strong>{{ q.title }}</strong
                  ><small>{{ q.kind }}</small>
                </button>
              </li>
            </ul>
            <template v-if="quiz">
              <h4>{{ quiz.title }}</h4>
              <study-questions
                v-model="responses"
                :questions="quiz.questions"
                :results="checked?.results"
              />
              <div class="study-row">
                <button
                  type="button"
                  class="button"
                  :disabled="busy || !!checked"
                  @click="submitQuiz"
                >
                  Hand it in
                </button>
                <button
                  type="button"
                  class="button button--flat"
                  @click="
                    quiz = null;
                    checked = null;
                  "
                >
                  Back
                </button>
              </div>
              <p v-if="checked" class="study-result" role="status">
                <strong>Score: {{ percent(checked.score) }}</strong>
              </p>
            </template>
          </div>
        </div>

        <!-- assignments -->
        <div v-if="pane === 'assignments'" class="card">
          <div class="card-title"><h3>Assignments</h3></div>
          <div class="card-content">
            <div class="study-row">
              <input
                v-model.trim="assignmentRequest"
                class="input input--block"
                maxlength="1000"
                placeholder="Optional: what kind of assignment (an essay, a worksheet, a project...)"
              />
              <button
                type="button"
                class="button"
                :disabled="busy"
                @click="makeAssignment"
              >
                {{
                  busyLabel === "assignment" ? "Writing..." : "New assignment"
                }}
              </button>
            </div>
            <p v-if="!course.assignments.length" class="study-muted">
              No assignments yet.
            </p>
            <div
              v-for="a in course.assignments"
              :key="a.id"
              class="study-assignment"
            >
              <h4>{{ a.title }}</h4>
              <p class="study-pre">{{ a.instructions }}</p>
              <ul v-if="a.rubric?.length" class="study-rubric">
                <li v-for="r in a.rubric" :key="r.criterion">
                  <strong>{{ r.criterion }}</strong> ({{ r.points }}):
                  {{ r.description }}
                </li>
              </ul>
              <textarea
                v-model="work[a.id]"
                class="input input--block"
                rows="6"
                maxlength="200000"
                placeholder="Write or paste your work here..."
              />
              <div class="study-row">
                <label class="button button--flat study-file">
                  Attach a text file
                  <input
                    type="file"
                    accept=".txt,.md,text/plain,text/markdown"
                    hidden
                    @change="attach(a.id, $event)"
                  />
                </label>
                <button
                  type="button"
                  class="button"
                  :disabled="busy || !work[a.id]?.trim()"
                  @click="submitAssignment(a)"
                >
                  {{
                    busyLabel === "grade:" + a.id
                      ? "Mavae is grading..."
                      : "Hand it in"
                  }}
                </button>
              </div>
              <div v-if="graded[a.id]" class="study-result" role="status">
                <strong
                  >Score: {{ graded[a.id].submission.score }} /
                  {{ graded[a.id].submission.max }}</strong
                >
                <p>{{ graded[a.id].submission.feedback.overall }}</p>
                <ul>
                  <li
                    v-for="c in graded[a.id].submission.feedback.criteria ?? []"
                    :key="c.criterion"
                  >
                    <strong>{{ c.criterion }}</strong
                    >: {{ c.score }}. {{ c.comment }}
                  </li>
                </ul>
                <p v-if="graded[a.id].submission.feedback.next_steps?.length">
                  <strong>Next steps:</strong>
                  {{ graded[a.id].submission.feedback.next_steps?.join("; ") }}
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- grades and report cards -->
        <div v-if="pane === 'grades'" class="card">
          <div class="card-title study-title">
            <h3>Grades</h3>
            <button
              type="button"
              class="button"
              :disabled="busy"
              @click="makeReportCard"
            >
              {{
                busyLabel === "report"
                  ? "Writing your report card..."
                  : "Get a report card"
              }}
            </button>
          </div>
          <div class="card-content">
            <p v-if="!grades">Loading...</p>
            <template v-else>
              <h4>Quizzes and tests</h4>
              <p
                v-if="!grades.attempts.filter((a) => a.kind !== 'check').length"
                class="study-muted"
              >
                None yet.
              </p>
              <ul>
                <li
                  v-for="(a, i) in grades.attempts.filter(
                    (x) => x.kind !== 'check'
                  )"
                  :key="i"
                >
                  {{ a.title }}: <strong>{{ percent(a.score) }}</strong>
                  <small>{{ day(a.created_at) }}</small>
                </li>
              </ul>
              <h4>Assignments</h4>
              <p v-if="!grades.submissions.length" class="study-muted">
                None handed in yet.
              </p>
              <ul>
                <li v-for="(s, i) in grades.submissions" :key="i">
                  {{ assignmentTitle(s.assignment_id) }}:
                  <strong>{{ s.score ?? "being graded" }}</strong>
                  <small>{{ day(s.submitted_at) }}</small>
                </li>
              </ul>
              <h4>What you have mastered</h4>
              <ul>
                <li v-for="m in grades.mastery" :key="m.objective">
                  {{ m.objective }}: <strong>{{ percent(m.score) }}</strong>
                </li>
              </ul>
              <h4>Report cards</h4>
              <div v-for="r in reportCards" :key="r.id" class="study-result">
                <strong>{{
                  r.body.grade ? "Grade " + r.body.grade : "Report card"
                }}</strong>
                <small>{{ day(r.created_at) }}</small>
                <p>{{ r.body.comment }}</p>
                <p v-if="r.body.strengths?.length">
                  <strong>Strengths:</strong> {{ r.body.strengths.join("; ") }}
                </p>
                <p v-if="r.body.focus?.length">
                  <strong>Focus next:</strong> {{ r.body.focus.join("; ") }}
                </p>
              </div>
              <p v-if="!reportCards.length" class="study-muted">
                No report cards yet.
              </p>
            </template>
          </div>
        </div>
      </template>
    </template>

    <!-- ---------------------------------------------------------- library -->
    <template v-if="tab === 'library'">
      <div class="card">
        <div class="card-title"><h3>Add a book</h3></div>
        <div class="card-content study-form">
          <p>
            EPUB, PDF (with text, not scanned) or a text file, up to 40 MB.
            Mavae can build a class around it.
          </p>
          <div class="study-row">
            <input
              ref="bookInput"
              type="file"
              accept=".epub,.pdf,.txt,application/epub+zip,application/pdf,text/plain"
            />
            <select v-model="audience" class="input">
              <option value="adults">for grown-ups</option>
              <option value="kids">for kids</option>
            </select>
            <button
              type="button"
              class="button"
              :disabled="busy"
              @click="uploadBook"
            >
              {{
                busyLabel === "upload"
                  ? "Reading the book..."
                  : "Add to the library"
              }}
            </button>
          </div>
        </div>
      </div>
      <div class="card">
        <div class="card-title"><h3>The library</h3></div>
        <div class="card-content">
          <p v-if="!library.books.length" class="study-muted">No books yet.</p>
          <ul class="study-list">
            <li
              v-for="b in library.books"
              :key="b.id"
              class="study-item study-item--static"
            >
              <strong>{{ b.title }}</strong>
              <small>{{
                [b.author, b.chapter_count ? b.chapter_count + " chapters" : ""]
                  .filter(Boolean)
                  .join(" · ")
              }}</small>
              <button
                type="button"
                class="button button--flat"
                @click="planFromBook(b)"
              >
                Plan a class from this book
              </button>
            </li>
          </ul>
        </div>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import StudyQuestions from "@/components/study/StudyQuestions.vue";
import {
  study,
  type StudyAssignment,
  type StudyBook,
  type StudyChecked,
  type StudyCourse,
  type StudyGraded,
  type StudyLesson,
  type StudyLibrary,
  type StudyQuestion,
} from "@/api/study";

const tabs = [
  { id: "classes", label: "Classes" },
  { id: "library", label: "Library" },
] as const;
const panes = [
  { id: "syllabus", label: "Syllabus" },
  { id: "lessons", label: "Lessons" },
  { id: "quizzes", label: "Quizzes & tests" },
  { id: "assignments", label: "Assignments" },
  { id: "grades", label: "Grades & report cards" },
] as const;

const tab = ref<(typeof tabs)[number]["id"]>("classes");
const pane = ref<(typeof panes)[number]["id"]>("syllabus");
const library = ref<StudyLibrary>({ courses: [], books: [] });
const course = ref<StudyCourse | null>(null);
const lesson = ref<StudyLesson | null>(null);
const quiz = ref<{
  id: string;
  title: string;
  questions: StudyQuestion[];
} | null>(null);
const checked = ref<StudyChecked | null>(null);
const grades = ref<Awaited<ReturnType<typeof study.grades>> | null>(null);
const responses = ref<Record<string, string>>({});
const answers = ref<{ q: string; a: string }[]>([]);
const work = reactive<Record<string, string>>({});
const graded = reactive<Record<string, StudyGraded>>({});
const form = reactive({
  subject: "",
  level: "",
  weeks: 4,
  materialId: "",
  goals: "",
});
const question = ref("");
const assignmentRequest = ref("");
const audience = ref<"kids" | "adults">("adults");
const bookInput = ref<HTMLInputElement | null>(null);
const loading = ref(true);
const busy = ref(false);
const busyLabel = ref("");
const error = ref("");
const notice = ref("");

const reportCards = computed(() => grades.value?.report_cards ?? []);

async function run<T>(
  label: string,
  task: () => Promise<T>
): Promise<T | undefined> {
  if (busy.value) return undefined;
  busy.value = true;
  busyLabel.value = label;
  error.value = "";
  notice.value = "";
  try {
    const result = await task();
    const saved = (result as { saved?: string } | undefined)?.saved;
    if (saved) notice.value = `Saved a copy to ${saved}.`;
    return result;
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e);
    return undefined;
  } finally {
    busy.value = false;
    busyLabel.value = "";
  }
}

async function loadLibrary() {
  try {
    library.value = await study.library();
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e);
  } finally {
    loading.value = false;
  }
}

async function createCourse() {
  const made = await run("plan", () =>
    study.createCourse({
      subject: form.subject || undefined,
      materialId: form.materialId || undefined,
      level: form.level || undefined,
      goals: form.goals || undefined,
      weeks: form.weeks || 4,
    })
  );
  if (made) {
    form.subject = form.goals = "";
    course.value = made;
    pane.value = "syllabus";
    void loadLibrary();
  }
}

async function openCourse(id: string) {
  const found = await run("open", () => study.course(id));
  if (found) {
    course.value = found;
    pane.value = "syllabus";
  }
}

function closeCourse() {
  course.value =
    lesson.value =
    quiz.value =
    checked.value =
    grades.value =
      null;
}

async function openPane(id: (typeof panes)[number]["id"]) {
  pane.value = id;
  checked.value = null;
  if (id === "grades" && course.value) {
    grades.value = null;
    grades.value =
      (await run("grades", () => study.grades(course.value!.course.id))) ??
      null;
  }
}

async function startLesson(id: string) {
  const started = await run("lesson", () => study.startLesson(id));
  if (started) {
    lesson.value = started;
    responses.value = {};
    answers.value = [];
    checked.value = null;
  }
}

async function askLesson() {
  if (!lesson.value || !question.value) return;
  const q = question.value;
  const reply = await run("ask", () =>
    study.askLesson(lesson.value!.lesson.id, q)
  );
  if (reply) {
    answers.value = [{ q, a: reply.answer }, ...answers.value];
    question.value = "";
  }
}

async function checkLesson() {
  if (!lesson.value) return;
  const result = await run("check", () =>
    study.checkLesson(lesson.value!.lesson.id, responses.value)
  );
  if (result) {
    checked.value = result;
    if (course.value)
      course.value =
        (await study.course(course.value.course.id).catch(() => null)) ??
        course.value;
  }
}

async function makeQuiz(kind: "quiz" | "test") {
  if (!course.value) return;
  const made = await run("quiz", () =>
    study.createQuiz(course.value!.course.id, kind)
  );
  if (made) {
    quiz.value = made.quiz;
    responses.value = {};
    checked.value = null;
    course.value.quizzes = [
      ...course.value.quizzes,
      { id: made.quiz.id, title: made.quiz.title, kind: made.quiz.kind },
    ];
  }
}

async function openQuiz(id: string) {
  const found = await run("open", () => study.quiz(id));
  if (found) {
    quiz.value = found.quiz;
    responses.value = {};
    checked.value = null;
  }
}

async function submitQuiz() {
  if (!quiz.value) return;
  const result = await run("check", () =>
    study.submitQuiz(quiz.value!.id, responses.value)
  );
  if (result) checked.value = result;
}

async function makeAssignment() {
  if (!course.value) return;
  const made = await run("assignment", () =>
    study.createAssignment(course.value!.course.id, assignmentRequest.value)
  );
  if (made) {
    course.value.assignments = [...course.value.assignments, made.assignment];
    assignmentRequest.value = "";
  }
}

function attach(id: string, event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0];
  if (!file) return;
  if (file.size > 2_000_000) {
    error.value = "That file is too big to hand in as text.";
    return;
  }
  void file.text().then((text) => (work[id] = text));
}

async function submitAssignment(a: StudyAssignment) {
  if (!course.value) return;
  const result = await run("grade:" + a.id, () =>
    study.submitAssignment(
      a.id,
      work[a.id] ?? "",
      undefined,
      course.value!.course.title,
      a.title
    )
  );
  if (result) graded[a.id] = result;
}

async function makeReportCard() {
  if (!course.value) return;
  const made = await run("report", () =>
    study.reportCard(course.value!.course.id, course.value!.course.title)
  );
  if (made && grades.value) {
    grades.value.report_cards = [
      {
        id: crypto.randomUUID(),
        body: made.report_card,
        created_at: new Date().toISOString(),
      },
      ...grades.value.report_cards,
    ];
  }
}

async function uploadBook() {
  const file = bookInput.value?.files?.[0];
  if (!file) {
    bookInput.value?.click();
    return;
  }
  if (file.size > 40 * 1024 * 1024) {
    error.value = "That file is too large (40 MB at most).";
    return;
  }
  const added = await run("upload", () => study.upload(file, audience.value));
  if (added) {
    notice.value = `Added "${added.material.title}" to the library.`;
    if (bookInput.value) bookInput.value.value = "";
    await loadLibrary();
  }
}

function planFromBook(b: StudyBook) {
  form.materialId = b.id;
  form.subject = "";
  tab.value = "classes";
  course.value = null;
}

function assignmentTitle(id: string): string {
  return (
    course.value?.assignments.find((a) => a.id === id)?.title ?? "Assignment"
  );
}

function statusLabel(s: string): string {
  return (
    (
      {
        "not started": "Not started",
        started: "Started",
        reteach: "Let's try again",
        done: "Done ✓",
      } as Record<string, string>
    )[s] ?? s
  );
}

function percent(score: number | null | undefined): string {
  return score == null
    ? "-"
    : `${Math.round(score <= 1 ? score * 100 : score)}%`;
}

function day(value: string): string {
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? "" : d.toLocaleDateString();
}

onMounted(loadLibrary);
</script>

<style scoped>
.study-page {
  max-width: 900px;
  margin: 0 auto;
  padding: 1rem;
}
.study-tabs,
.study-row {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
  margin: 0.5rem 0;
}
.study-form label {
  display: block;
  margin: 0.5rem 0;
}
.study-row label {
  margin: 0;
}
.study-list {
  list-style: none;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 0.6rem;
}
.study-item {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.25rem;
  width: 100%;
  padding: 0.8rem;
  border: 1px solid #8884;
  border-radius: 12px;
  background: none;
  color: inherit;
  text-align: left;
  cursor: pointer;
}
.study-item--static {
  cursor: default;
}
.study-item small,
.study-muted {
  opacity: 0.75;
}
.study-title {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
}
.study-pre {
  white-space: pre-wrap;
  font-family: inherit;
}
.study-lead {
  font-weight: 600;
}
.study-example {
  border-left: 4px solid #8886;
  padding-left: 0.6rem;
  opacity: 0.9;
}
.study-qa,
.study-result,
.study-assignment {
  margin: 0.8rem 0;
  padding: 0.8rem;
  border: 1px solid #8884;
  border-radius: 12px;
}
.study-error {
  color: #c62828;
}
.study-notice {
  color: #2e7d32;
}
.study-file {
  cursor: pointer;
}
</style>
