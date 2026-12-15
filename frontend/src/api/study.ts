import { fetchURL } from "./utils";

/** Mavae's study service (MILLITOP), through Drive's /api/study proxy. */

export interface StudyQuestion {
  id: string;
  type: "choice" | "truefalse" | "short";
  prompt: string;
  choices?: string[];
}
export interface StudyCourseSummary {
  id: string;
  title: string;
  subject?: string;
  level?: string;
  description?: string;
  owner_email?: string;
}
export interface StudyBook {
  id: string;
  title: string;
  author?: string;
  chapter_count?: number;
  audience?: string;
}
export interface StudyLibrary {
  courses: StudyCourseSummary[];
  books: StudyBook[];
}
export interface StudyLessonRow {
  id: string;
  position: number;
  unit: string;
  title: string;
  objectives: string[];
  status: string;
  pace: string;
  standards?: string[];
  has_plan?: boolean;
  has_slides?: boolean;
}
/** When the class meets: days (mon..sun), a time (HH:MM) in a time zone; attendance can be turned off. */
export interface StudySchedule {
  days: string[];
  time: string | null;
  tz: string;
  attendance: boolean;
}
export interface StudyNextClass {
  lesson: { id: string; position: number; title: string } | null;
  at: string | null;
  /** Set while today's class is on (it began at this time). */
  started: string | null;
  schedule: StudySchedule | null;
  complete: boolean;
}
export interface StudySlide {
  id: string;
  kind: "teach" | "example" | "lab" | "check" | "summary";
  title: string;
  board: string;
  say: string;
  minutes: number;
  lab?: {
    language: "python" | "text";
    instructions: string;
    starter: string;
    hints?: string[];
  };
  check?: { question: string };
}
/** A live class: Mavae's greeting (knowing the time), her slides and the exit ticket. */
export interface StudyClass {
  session: {
    id: string;
    scheduled_for: string | null;
    late_minutes: number | null;
    attendance: boolean;
    resumed: boolean;
    started_at: string;
  };
  greeting: string;
  course: { id: string; title: string };
  lesson: {
    id: string;
    position: number;
    title: string;
    objectives: string[];
    standards: { code: string; text: string }[];
  };
  minutes: number;
  technical: boolean;
  slides: StudySlide[];
  exit_ticket: StudyQuestion[];
  position: number;
  lessons_total: number;
}
export interface StudyLabResult {
  passed: boolean;
  feedback: string;
  hint?: string;
  attempt: number;
  show_hint: string | null;
}
export interface StudyAttendance {
  classes: number;
  on_time: number;
  late: number;
  minutes_late: number;
  sessions: {
    lesson: string;
    scheduled_for: string | null;
    started_at: string;
    late_minutes: number | null;
    status: string;
  }[];
}
export interface StudyBuild {
  state: "planning" | "lessons" | "plans" | "done" | "failed";
  lessons_planned: number;
  lessons_written: number;
  plans_ready: number;
  error?: string;
}
/** Asked before planning an adult's class: college-style or professional. */
export interface StudyFrameworkAsk {
  ask: "framework";
  question: string;
  options: {
    value: "college" | "professional";
    label: string;
    detail: string;
  }[];
}
/** A lesson whose plan is still being written; check back after retry_after seconds. */
export interface StudyPreparing {
  preparing: true;
  retry_after: number;
  message: string;
  lesson: { id: string; position: number; title: string };
}
export interface StudyPlan {
  standards: { code: string; text: string }[];
  objectives: string[];
  minutes: number;
  materials: string[];
  sequence: { phase: string; minutes: number; activity: string }[];
  differentiation: { iep: string[]; ell: string[]; extension: string[] };
  formative: { check: string; when: string }[];
  summative: {
    task: string;
    rubric: {
      criterion: string;
      exemplary: string;
      proficient: string;
      developing: string;
      beginning: string;
    }[];
  };
  evidence: { objective: string; evidence: string }[];
  teaching_notes: string;
  sources: { id: string; title: string; url?: string; cite?: string }[];
}
export interface StudyPlanReply {
  lesson: { id: string; position: number; title: string };
  course: { id: string; title: string };
  plan: StudyPlan;
  plan_text: string;
  saved?: string;
}
export interface StudyAssignment {
  id: string;
  title: string;
  instructions: string;
  rubric: { criterion: string; points: number; description: string }[];
  points?: number;
  due_at?: string | null;
}
export interface StudyCourse {
  course: StudyCourseSummary & {
    students: { student_email: string; student_name?: string }[];
  };
  syllabus_text: string;
  build?: StudyBuild;
  next_class?: StudyNextClass;
  lessons: StudyLessonRow[];
  assignments: StudyAssignment[];
  quizzes: {
    id: string;
    title: string;
    kind: string;
    lesson_id?: string | null;
  }[];
  saved?: string;
}
export interface StudyLesson {
  lesson: {
    id: string;
    position: number;
    title: string;
    objectives: string[];
    standards?: { code: string; text: string }[];
  };
  pace: string;
  content: {
    hook: string;
    sections: { heading: string; body: string; example?: string }[];
    activity?: string;
    summary?: string;
    check: StudyQuestion[];
    sources?: StudyPlan["sources"];
  };
  saved?: string;
}
export interface StudyResult {
  id: string;
  credit: number;
  feedback: string;
  answer?: string;
}
export interface StudyChecked {
  score: number;
  results: StudyResult[];
  status?: string;
  next?: { action?: string; lessonId?: string; title?: string; say: string };
}
export interface StudyGraded {
  submission: {
    id: string;
    score: number;
    max: number;
    feedback: {
      overall?: string;
      criteria?: { criterion: string; score: number; comment: string }[];
      strengths?: string[];
      next_steps?: string[];
    };
  };
  saved?: string;
}
export interface StudyReportCard {
  report_card: {
    grade?: string;
    overall?: number | null;
    comment: string;
    strengths: string[];
    focus: string[];
  };
  saved?: string;
}

/** A slow job (a reading, discussion or exam being written): ask again after `retry_after` seconds. */
export interface StudyWorking {
  preparing: true;
  retry_after: number;
  message: string;
}

/** The school: readings, discussions, exams, the quality audit and the certificate. */
export interface StudyReading {
  lesson: { id: string; position: number; title: string };
  reading: {
    title: string;
    text: string;
    key_terms: string[];
    references: string[];
    quality?: { ok: boolean; attempts: number; issues: string[] };
  };
  saved?: string;
}
export interface StudyPost {
  id: string;
  email: string;
  name: string;
  prompt: number;
  body: string;
  score: number;
  feedback: string;
  at: string;
}
export interface StudyDiscussion {
  lesson: { id: string; title: string };
  prompts: string[];
  rubric: { criterion: string; description: string }[];
  posts: StudyPost[];
}
export interface StudyAuditIssue {
  code: string;
  severity: "error" | "warn";
  message: string;
  lesson?: number;
}
export interface StudyUpgrade {
  state: "running" | "done" | "failed";
  done?: number;
  total?: number;
  lesson?: number | null;
  error?: string | null;
}
export interface StudyAudit {
  upgrade?: StudyUpgrade | null;
  audit: {
    ok: boolean;
    errors: number;
    warnings: number;
    standard: string;
    issues: StudyAuditIssue[];
    lessons: number;
    lessonsWithReading: number;
    lessonsWithDiscussion: number;
  };
}
export interface StudyCertificate {
  certificate: { id: string; text: string; html: string } | null;
  missing?: string[];
  summary: {
    overall: number | null;
    letter: string;
    lessonsDone: number;
    lessonsTotal: number;
    midterm: number | null;
    final: number | null;
    passPercent: number;
    standard: string;
  };
  saved?: string;
}
export interface StudyExam {
  exam: {
    role: "midterm" | "final";
    quizId: string;
    questions?: number;
    required?: number;
    short?: boolean;
  };
  existing?: boolean;
}

async function call<T>(
  action: string,
  args: Record<string, unknown> = {},
  copy?: { course?: string; title?: string }
): Promise<T> {
  try {
    const res = await fetchURL("/api/study", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      // v 2: this page understands "choose a framework" and "lesson plan being written" replies.
      body: JSON.stringify({ action, args: { ...args, v: 2 }, copy }),
    });
    return (await res.json()) as T;
  } catch (e) {
    throw new Error(readable(e));
  }
}

/** The server's own words ("That book isn't one for kids."), never a raw status line. */
export function readable(e: unknown): string {
  const text = e instanceof Error ? e.message : String(e ?? "");
  try {
    const body = JSON.parse(text) as { error?: string };
    if (body?.error) return body.error;
  } catch {
    /* not JSON */
  }
  if (/^000/.test(text))
    return "No connection. Check your network and try again.";
  return "Mavae couldn't finish that. Please try again.";
}

export const study = {
  library: () => call<StudyLibrary>("library"),
  createCourse: (args: {
    subject?: string;
    materialId?: string;
    level?: string;
    goals?: string;
    framework?: "college" | "professional";
  }) => call<StudyCourse | StudyFrameworkAsk>("course.create", args),
  course: (courseId: string) => call<StudyCourse>("course.get", { courseId }),
  enrolStudent: (courseId: string, email: string, name: string) =>
    call<{ enrolled: boolean }>("course.enrol", { courseId, email, name }),
  rebuild: (courseId: string) =>
    call<StudyCourse>("course.rebuild", { courseId }),
  startLesson: (lessonId: string) =>
    call<StudyLesson | StudyPreparing>("lesson.start", { lessonId }),
  lessonPlan: (lessonId: string, course: string) =>
    call<StudyPlanReply | StudyPreparing>(
      "lesson.plan",
      { lessonId },
      { course }
    ),
  askLesson: (lessonId: string, question: string) =>
    call<{ answer: string }>("lesson.ask", { lessonId, question }),
  checkLesson: (lessonId: string, answers: Record<string, string>) =>
    call<StudyChecked>("lesson.check", { lessonId, answers }),
  createQuiz: (courseId: string, kind: "quiz" | "test") =>
    call<{
      quiz: {
        id: string;
        title: string;
        kind: string;
        questions: StudyQuestion[];
      };
    }>("quiz.create", { courseId, kind }),
  quiz: (quizId: string) =>
    call<{
      quiz: {
        id: string;
        title: string;
        kind: string;
        questions: StudyQuestion[];
      };
    }>("quiz.get", { quizId }),
  submitQuiz: (quizId: string, answers: Record<string, string>) =>
    call<StudyChecked>("quiz.submit", { quizId, answers }),
  createAssignment: (courseId: string, request: string) =>
    call<{ assignment: StudyAssignment }>("assignment.create", {
      courseId,
      request,
    }),
  submitAssignment: (
    assignmentId: string,
    body: string,
    fileName: string | undefined,
    course: string,
    title: string
  ) =>
    call<StudyGraded>(
      "assignment.submit",
      { assignmentId, body, fileName },
      { course, title }
    ),
  grades: (courseId: string) =>
    call<{
      attempts: {
        kind?: string;
        title?: string;
        score: number;
        created_at: string;
      }[];
      submissions: {
        assignment_id: string;
        status: string;
        score: number | null;
        submitted_at: string;
      }[];
      mastery: { objective: string; score: number }[];
      report_cards: {
        id: string;
        body: StudyReportCard["report_card"];
        created_at: string;
      }[];
      attendance: StudyAttendance | null;
    }>("grades", { courseId }),
  schedule: (courseId: string, schedule: StudySchedule) =>
    call<StudyCourse>("course.schedule", { courseId, ...schedule }),
  startClass: (lessonId: string) =>
    call<StudyClass | StudyPreparing>("class.start", { lessonId }),
  askClass: (
    sessionId: string,
    slide: number,
    question: string,
    history: { role: "student" | "assistant"; text: string }[]
  ) =>
    call<{ answer: string }>("class.ask", {
      sessionId,
      slide,
      question,
      history,
    }),
  labClass: (
    sessionId: string,
    slide: number,
    work: { code: string; output?: string; error?: string }
  ) => call<StudyLabResult>("class.lab", { sessionId, slide, ...work }),
  classProgress: (sessionId: string, slide: number) =>
    call<{ slide: number }>("class.progress", { sessionId, slide }),
  checkClass: (sessionId: string, answers: Record<string, string>) =>
    call<StudyChecked>("class.check", { sessionId, answers }),
  /** Gets a lesson ready ahead (slides written, her voice for every slide): call it when the class page opens. */
  prepareClass: (lessonId: string) =>
    call<{ ready: boolean; slides: boolean; voiced?: number; lines?: number }>(
      "class.prepare",
      { lessonId }
    ),
  /**
   * What the student said (a short microphone recording), heard by Mavae.
   * Null when listening isn't set up on the server (use the browser's own speech recognition).
   */
  async listen(audio: Blob, prompt = ""): Promise<string | null> {
    const q = prompt
      ? `?${new URLSearchParams({ prompt: prompt.slice(0, 400) })}`
      : "";
    try {
      const res = await fetchURL(`/api/study/listen${q}`, {
        method: "POST",
        headers: { "Content-Type": audio.type || "application/octet-stream" },
        body: audio,
      });
      const body = (await res.json()) as { text?: string };
      return String(body.text ?? "").trim();
    } catch (e) {
      if ((e as { status?: number })?.status === 503) return null;
      throw new Error(readable(e));
    }
  } /** Mavae's voice for a line she says in class (an MP3 blob), or null when she has nothing to say. */,
  async speech(text: string): Promise<Blob | null> {
    try {
      const res = await fetchURL("/api/study/speech", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ text }),
      });
      if (res.status === 204) return null;
      return await res.blob();
    } catch (e) {
      throw new Error(readable(e));
    }
  },
  /** Hand in work as a file: one uploaded now, or one already in this person's Drive. Mavae reads it, then grades it. */
  async submitFile(
    assignmentId: string,
    source: { file: File } | { path: string },
    course: string,
    title: string
  ): Promise<StudyGraded> {
    const q = new URLSearchParams({ assignmentId, course, title });
    if ("path" in source) q.set("path", source.path);
    else q.set("name", source.file.name);
    try {
      const res = await fetchURL(`/api/study/submit?${q}`, {
        method: "POST",
        headers: { "Content-Type": "application/octet-stream" },
        body: "file" in source ? source.file : undefined,
      });
      return (await res.json()) as StudyGraded;
    } catch (e) {
      throw new Error(readable(e));
    }
  },
  reading: (lessonId: string, course: string) =>
    call<StudyReading | StudyWorking>("lesson.reading", { lessonId }, { course }),
  discussion: (lessonId: string) =>
    call<StudyDiscussion | StudyWorking>("lesson.discussion", { lessonId }),
  postDiscussion: (lessonId: string, promptIndex: number, body: string) =>
    call<{ post: StudyPost }>("discussion.post", {
      lessonId,
      promptIndex,
      body,
    }),
  createExam: (courseId: string, role: "midterm" | "final") =>
    call<StudyExam | StudyWorking>("exam.create", { courseId, role }),
  upgrade: (courseId: string) =>
    call<{ upgrade: StudyUpgrade }>("course.upgrade", { courseId }),
  importClass: (pack: unknown, replace = false) =>
    call<{
      course: { id: string; title: string };
      lessons: number;
      quizzes: number;
      exams: number;
      assignments: number;
    }>("course.import", { pack, replace }),
  audit: (courseId: string) => call<StudyAudit>("course.audit", { courseId }),
  certificate: (courseId: string, course: string) =>
    call<StudyCertificate>("course.certificate", { courseId }, { course }),
  reportCard: (courseId: string, course: string) =>
    call<StudyReportCard>("report.card", { courseId }, { course }),
  async upload(
    file: File,
    audience: "kids" | "adults"
  ): Promise<{ material: StudyBook }> {
    const q = new URLSearchParams({ name: file.name, audience });
    try {
      const res = await fetchURL(`/api/study/upload?${q}`, {
        method: "POST",
        headers: { "Content-Type": "application/octet-stream" },
        body: file,
      });
      return (await res.json()) as { material: StudyBook };
    } catch (e) {
      throw new Error(readable(e));
    }
  },
};
