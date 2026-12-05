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
  next?: { lessonId?: string; say: string };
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
    }>("grades", { courseId }),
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
