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
          <p class="study-muted">
            Mavae sizes the class from what you give her: a bigger book or
            subject means more (and longer) lessons. K-12 classes follow Ohio's
            Learning Standards; adult classes are set up like a college or a
            professional course.
          </p>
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
            @click="createCourse()"
          >
            {{
              busyLabel === "plan"
                ? "Mavae is planning the class (about a minute)..."
                : "Plan the class"
            }}
          </button>
          <div v-if="frameworkAsk" class="study-choice" role="group">
            <strong>{{ frameworkAsk.question }}</strong>
            <button
              v-for="o in frameworkAsk.options"
              :key="o.value"
              type="button"
              class="study-item"
              :disabled="busy"
              @click="createCourse(o.value)"
            >
              <strong>{{ o.label }}</strong>
              <small>{{ o.detail }}</small>
            </button>
          </div>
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
            <p
              v-if="course.build && course.build.state !== 'done'"
              class="study-build"
              role="status"
            >
              <template v-if="course.build.state === 'failed'">
                Mavae stopped while writing this class ({{
                  course.build.error
                }}).
                <button
                  type="button"
                  class="button button--flat"
                  :disabled="busy"
                  @click="rebuild"
                >
                  Try again
                </button>
              </template>
              <template v-else-if="course.build.state === 'planning'">
                Mavae is planning the syllabus: the framework, outcomes and how
                many lessons this class needs. It appears here in a minute or
                two.
              </template>
              <template v-else-if="course.build.state === 'lessons'">
                Mavae is writing the lessons:
                {{ course.build.lessons_written }} of
                {{ course.build.lessons_planned }} so far.
              </template>
              <template v-else>
                Mavae is writing lesson plans: {{ course.build.plans_ready }} of
                {{ course.build.lessons_written }} ready. Open any lesson and
                she writes that one next.
              </template>
            </p>
            <div
              v-if="course.next_class && !live"
              class="study-next"
              role="status"
            >
              <span v-if="course.next_class.complete">
                Every lesson is done. You're ready for the final exam.
              </span>
              <template v-else-if="course.next_class.lesson">
                <span>
                  <template v-if="course.next_class.started">
                    <strong>Class is on now</strong> (it started at
                    {{ clockTime(course.next_class.started) }}).
                  </template>
                  <template v-else-if="course.next_class.at">
                    <strong>Next class:</strong>
                    {{ when(course.next_class.at) }}.
                  </template>
                  <template v-else><strong>Up next:</strong></template>
                  Lesson {{ course.next_class.lesson.position + 1 }}.
                  {{ course.next_class.lesson.title }}
                </span>
                <button
                  type="button"
                  class="button"
                  :disabled="busy"
                  @click="startClass(course.next_class.lesson.id)"
                >
                  {{
                    course.next_class.started ? "Join class" : "Start lesson"
                  }}
                </button>
              </template>
              <button
                type="button"
                class="button button--flat"
                @click="openSchedule"
              >
                Class times
              </button>
            </div>
            <div
              v-if="scheduleOpen && !live"
              class="study-build study-schedule"
            >
              <p>
                Pick the days and time this class meets. Mavae greets you
                knowing whether you're early, on time or late.
              </p>
              <div class="study-row">
                <label v-for="d in weekDays" :key="d.id">
                  <input
                    v-model="scheduleForm.days"
                    type="checkbox"
                    :value="d.id"
                  />
                  {{ d.label }}
                </label>
              </div>
              <div class="study-row">
                <label>
                  Time
                  <input
                    v-model="scheduleForm.time"
                    type="time"
                    class="input"
                  />
                </label>
                <label>
                  Time zone
                  <input
                    v-model="scheduleForm.tz"
                    type="text"
                    class="input"
                    maxlength="60"
                  />
                </label>
                <label>
                  <input v-model="scheduleForm.attendance" type="checkbox" />
                  Take attendance
                </label>
              </div>
              <div class="study-row">
                <button
                  type="button"
                  class="button"
                  :disabled="busy"
                  @click="saveSchedule(false)"
                >
                  Save class times
                </button>
                <button
                  type="button"
                  class="button button--flat"
                  :disabled="busy"
                  @click="saveSchedule(true)"
                >
                  No set times
                </button>
                <button
                  type="button"
                  class="button button--flat"
                  @click="scheduleOpen = false"
                >
                  Cancel
                </button>
              </div>
            </div>
            <div v-if="!live" class="study-tabs">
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

        <StudyClassroom
          v-if="live"
          :key="live.session.id"
          :cls="live"
          @close="leaveClass"
          @next="startClass"
          @final="finalExam"
        />
        <template v-else>
          <!-- syllabus -->
          <div v-if="pane === 'syllabus'" class="card">
            <div class="card-title"><h3>Syllabus</h3></div>
            <div class="card-content">
              <pre class="study-pre">{{ course.syllabus_text }}</pre>
            </div>
          </div>

          <!-- lessons -->
          <div v-if="pane === 'lessons' && !lesson && !plan" class="card">
            <div class="card-title"><h3>Lessons</h3></div>
            <div class="card-content">
              <ul class="study-list">
                <li
                  v-for="l in course.lessons"
                  :key="l.id"
                  class="study-lesson-row"
                >
                  <button
                    type="button"
                    class="study-item"
                    :disabled="busy"
                    @click="startLesson(l.id)"
                  >
                    <strong>{{ l.position + 1 }}. {{ l.title }}</strong>
                    <small>{{
                      [
                        l.unit,
                        statusLabel(l.status),
                        l.standards?.length ? l.standards.join(", ") : "",
                      ]
                        .filter(Boolean)
                        .join(" · ")
                    }}</small>
                  </button>
                  <button
                    type="button"
                    class="button"
                    :disabled="busy"
                    :title="
                      l.has_slides
                        ? 'Mavae teaches this lesson live, from her whiteboard'
                        : 'Mavae gets her slides ready first (a minute or two)'
                    "
                    @click="startClass(l.id)"
                  >
                    Start lesson
                  </button>
                  <button
                    type="button"
                    class="button button--flat"
                    :disabled="busy"
                    :title="
                      l.has_plan
                        ? 'Open the lesson plan'
                        : 'Not written yet: Mavae writes it next if you open it'
                    "
                    @click="openPlan(l.id)"
                  >
                    Lesson plan{{ l.has_plan ? "" : " (not yet)" }}
                  </button>
                </li>
              </ul>
              <p v-if="waiting" role="status">{{ waiting }}</p>
            </div>
          </div>

          <!-- lesson plan -->
          <div v-if="pane === 'lessons' && plan" class="card">
            <div class="card-title study-title">
              <h3>
                Lesson plan {{ plan.lesson.position + 1 }}:
                {{ plan.lesson.title }}
              </h3>
              <button
                type="button"
                class="button button--flat"
                @click="plan = null"
              >
                All lessons
              </button>
            </div>
            <div class="card-content study-lesson">
              <p class="study-muted">{{ plan.plan.minutes }} minutes</p>
              <h4>1. Standards addressed</h4>
              <ul>
                <li v-for="s in plan.plan.standards" :key="s.code">
                  <strong>{{ s.code }}</strong> {{ s.text }}
                </li>
                <li v-if="!plan.plan.standards.length">
                  None catalogued for this lesson.
                </li>
              </ul>
              <h4>2. Objectives</h4>
              <ul>
                <li v-for="(o, i) in plan.plan.objectives" :key="i">{{ o }}</li>
              </ul>
              <h4>3. Materials and instruction sequence</h4>
              <ul>
                <li v-for="(m, i) in plan.plan.materials" :key="i">{{ m }}</li>
              </ul>
              <table class="study-table">
                <tr>
                  <th>Phase</th>
                  <th>Minutes</th>
                  <th>Activity</th>
                </tr>
                <tr v-for="(s, i) in plan.plan.sequence" :key="i">
                  <td>{{ s.phase }}</td>
                  <td>{{ s.minutes }}</td>
                  <td>{{ s.activity }}</td>
                </tr>
              </table>
              <h4>4. Differentiation and accommodations</h4>
              <p><strong>IEP</strong></p>
              <ul>
                <li v-for="(x, i) in plan.plan.differentiation.iep" :key="i">
                  {{ x }}
                </li>
              </ul>
              <p><strong>English learners</strong></p>
              <ul>
                <li v-for="(x, i) in plan.plan.differentiation.ell" :key="i">
                  {{ x }}
                </li>
              </ul>
              <p><strong>Extension</strong></p>
              <ul>
                <li
                  v-for="(x, i) in plan.plan.differentiation.extension"
                  :key="i"
                >
                  {{ x }}
                </li>
              </ul>
              <h4>5. Assessment</h4>
              <p><strong>Formative</strong></p>
              <ul>
                <li v-for="(f, i) in plan.plan.formative" :key="i">
                  {{ f.check }} ({{ f.when }})
                </li>
              </ul>
              <p><strong>Summative:</strong> {{ plan.plan.summative.task }}</p>
              <table class="study-table">
                <tr>
                  <th>Criterion</th>
                  <th>Exemplary</th>
                  <th>Proficient</th>
                  <th>Developing</th>
                  <th>Beginning</th>
                </tr>
                <tr v-for="(r, i) in plan.plan.summative.rubric" :key="i">
                  <td>{{ r.criterion }}</td>
                  <td>{{ r.exemplary }}</td>
                  <td>{{ r.proficient }}</td>
                  <td>{{ r.developing }}</td>
                  <td>{{ r.beginning }}</td>
                </tr>
              </table>
              <h4>6. Evidence of mastery</h4>
              <ul>
                <li v-for="(e, i) in plan.plan.evidence" :key="i">
                  <strong>{{ e.objective }}:</strong> {{ e.evidence }}
                </li>
              </ul>
              <h4>7. Teaching notes</h4>
              <p class="study-notes">{{ plan.plan.teaching_notes }}</p>
              <p><strong>Sources</strong></p>
              <ul>
                <li v-for="s in plan.plan.sources" :key="s.id">
                  [{{ s.id }}] {{ s.cite ?? s.title }}
                  <a
                    v-if="s.url"
                    :href="s.url"
                    target="_blank"
                    rel="noopener noreferrer"
                    >{{ s.url }}</a
                  >
                </li>
                <li v-if="!plan.plan.sources.length">
                  None: general knowledge only. Check before teaching.
                </li>
              </ul>
            </div>
          </div>
          <div v-if="pane === 'lessons' && lesson" class="card">
            <div class="card-title study-title">
              <h3>
                Lesson {{ lesson.lesson.position + 1 }}:
                {{ lesson.lesson.title }}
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
              <p v-if="lesson.lesson.standards?.length" class="study-muted">
                Standards:
                <span
                  v-for="s in lesson.lesson.standards"
                  :key="s.code"
                  :title="s.text"
                >
                  {{ s.code }}</span
                >
              </p>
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
              <template v-if="lesson.content.sources?.length">
                <h4>Sources</h4>
                <ul>
                  <li v-for="s in lesson.content.sources" :key="s.id">
                    [{{ s.id }}] {{ s.cite ?? s.title }}
                    <a
                      v-if="s.url"
                      :href="s.url"
                      target="_blank"
                      rel="noopener noreferrer"
                      >{{ s.url }}</a
                    >
                  </li>
                </ul>
              </template>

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
                    checked.status === "reteach"
                      ? "Try it again"
                      : "Next lesson"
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
                      v-for="c in graded[a.id].submission.feedback.criteria ??
                      []"
                      :key="c.criterion"
                    >
                      <strong>{{ c.criterion }}</strong
                      >: {{ c.score }}. {{ c.comment }}
                    </li>
                  </ul>
                  <p v-if="graded[a.id].submission.feedback.next_steps?.length">
                    <strong>Next steps:</strong>
                    {{
                      graded[a.id].submission.feedback.next_steps?.join("; ")
                    }}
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
                  v-if="
                    !grades.attempts.filter((a) => a.kind !== 'check').length
                  "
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
                <template v-if="grades.attendance">
                  <h4>Attendance</h4>
                  <p>
                    {{ grades.attendance.classes }} classes:
                    {{ grades.attendance.on_time }} on time,
                    {{ grades.attendance.late }} late<template
                      v-if="grades.attendance.minutes_late"
                    >
                      ({{ grades.attendance.minutes_late }} minutes late in
                      all)</template
                    >.
                  </p>
                </template>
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
                    <strong>Strengths:</strong>
                    {{ r.body.strengths.join("; ") }}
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
import { computed, onBeforeUnmount, onMounted, reactive, ref } from "vue";
import StudyQuestions from "@/components/study/StudyQuestions.vue";
import StudyClassroom from "@/components/study/StudyClassroom.vue";
import {
  study,
  type StudyAssignment,
  type StudyBook,
  type StudyChecked,
  type StudyClass,
  type StudyCourse,
  type StudyFrameworkAsk,
  type StudyGraded,
  type StudyPlanReply,
  type StudyPreparing,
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
  materialId: "",
  goals: "",
});
const frameworkAsk = ref<StudyFrameworkAsk | null>(null);
const plan = ref<StudyPlanReply | null>(null);
const live = ref<StudyClass | null>(null);
const scheduleOpen = ref(false);
const weekDays = [
  { id: "mon", label: "Mon" },
  { id: "tue", label: "Tue" },
  { id: "wed", label: "Wed" },
  { id: "thu", label: "Thu" },
  { id: "fri", label: "Fri" },
  { id: "sat", label: "Sat" },
  { id: "sun", label: "Sun" },
];
const scheduleForm = reactive({
  days: [] as string[],
  time: "",
  tz: Intl.DateTimeFormat().resolvedOptions().timeZone || "America/New_York",
  attendance: true,
});
const waiting = ref("");
let buildTimer: ReturnType<typeof setTimeout> | undefined;
let waitToken = 0;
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

async function createCourse(framework?: "college" | "professional") {
  const made = await run("plan", () =>
    study.createCourse({
      subject: form.subject || undefined,
      materialId: form.materialId || undefined,
      level: form.level || undefined,
      goals: form.goals || undefined,
      framework,
    })
  );
  if (made && "ask" in made) {
    frameworkAsk.value = made;
    return;
  }
  if (made) {
    form.subject = form.goals = "";
    frameworkAsk.value = null;
    showCourse(made);
    pane.value = "syllabus";
    void loadLibrary();
  }
}

/** Shows a class; while Mavae is still writing it, refreshes every 20 seconds. */
// Lessons already being warmed up (slides written, her voice ready) since the page opened.
const warmed = new Set<string>();

function showCourse(found: StudyCourse) {
  course.value = found;
  const next = found.next_class?.lesson?.id;
  if (next && !warmed.has(next)) {
    warmed.add(next);
    void study.prepareClass(next).catch(() => warmed.delete(next));
  }
  clearTimeout(buildTimer);
  const state = found.build?.state;
  if (state === "planning" || state === "lessons" || state === "plans") {
    const id = found.course.id;
    buildTimer = setTimeout(async () => {
      const fresh = await study.course(id).catch(() => null);
      if (fresh && course.value?.course.id === id) showCourse(fresh);
    }, 20000);
  }
}

async function rebuild() {
  if (!course.value) return;
  const fresh = await run("rebuild", () =>
    study.rebuild(course.value!.course.id)
  );
  if (fresh) showCourse(fresh);
}

async function openCourse(id: string) {
  const found = await run("open", () => study.course(id));
  if (found) {
    showCourse(found);
    pane.value = "syllabus";
  }
}

function closeCourse() {
  clearTimeout(buildTimer);
  waitToken++;
  waiting.value = "";
  live.value = null;
  scheduleOpen.value = false;
  course.value =
    lesson.value =
    quiz.value =
    checked.value =
    grades.value =
    plan.value =
      null;
}

/**
 * Asks until Mavae has written the lesson plan (she writes the one you open
 * first), showing her message meanwhile. Undefined if cancelled or failed.
 */
async function untilReady<T extends object>(
  label: string,
  ask: () => Promise<T | StudyPreparing>
): Promise<T | undefined> {
  const token = ++waitToken;
  for (let i = 0; i < 40; i++) {
    const reply = await run(label, ask);
    if (!reply || token !== waitToken) return undefined;
    if (!("preparing" in reply)) {
      waiting.value = "";
      return reply;
    }
    waiting.value = reply.message;
    await new Promise((r) =>
      setTimeout(r, Math.max(5, reply.retry_after) * 1000)
    );
    if (token !== waitToken) return undefined;
  }
  waiting.value = "";
  error.value =
    "Mavae is taking longer than usual. Try this lesson again in a few minutes.";
  return undefined;
}

async function openPlan(id: string) {
  const found = await untilReady("plan", () =>
    study.lessonPlan(id, course.value?.course.title ?? "")
  );
  if (found) {
    plan.value = found;
    lesson.value = null;
  }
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
  const started = await untilReady("lesson", () => study.startLesson(id));
  if (started) {
    plan.value = null;
    lesson.value = started;
    responses.value = {};
    answers.value = [];
    checked.value = null;
  }
}

/** A live class: Mavae teaches the lesson from her whiteboard (getting the slides ready first if needed). */
async function startClass(id: string) {
  const started = await untilReady("class", () => study.startClass(id));
  if (started) {
    plan.value = lesson.value = checked.value = null;
    scheduleOpen.value = false;
    pane.value = "lessons";
    live.value = started;
  }
}

async function leaveClass() {
  live.value = null;
  if (!course.value) return;
  const fresh = await study.course(course.value.course.id).catch(() => null);
  if (fresh && course.value?.course.id === fresh.course.id) showCourse(fresh);
}

async function finalExam() {
  live.value = null;
  pane.value = "quizzes";
  await makeQuiz("test");
}

function openSchedule() {
  const s = course.value?.next_class?.schedule;
  if (s) {
    scheduleForm.days = [...s.days];
    scheduleForm.time = s.time ?? "";
    scheduleForm.tz = s.tz;
    scheduleForm.attendance = s.attendance;
  }
  scheduleOpen.value = !scheduleOpen.value;
}

async function saveSchedule(clear: boolean) {
  if (!course.value) return;
  const id = course.value.course.id;
  const fresh = await run("schedule", () =>
    study.schedule(id, {
      days: clear ? [] : scheduleForm.days,
      time: clear ? null : scheduleForm.time || null,
      tz: scheduleForm.tz,
      attendance: scheduleForm.attendance,
    })
  );
  if (fresh) {
    showCourse(fresh);
    scheduleOpen.value = false;
  }
}

function clockTime(value: string): string {
  return new Date(value).toLocaleTimeString(undefined, {
    hour: "numeric",
    minute: "2-digit",
  });
}

/** "Wed, 7:00 PM (in 2 hours)". */
function when(value: string): string {
  const at = new Date(value);
  const label = at.toLocaleString(undefined, {
    weekday: "short",
    hour: "numeric",
    minute: "2-digit",
  });
  const minutes = Math.round((at.getTime() - Date.now()) / 60000);
  if (minutes < 0) return label;
  const away =
    minutes < 60
      ? `in ${minutes} min`
      : minutes < 48 * 60
        ? `in ${Math.round(minutes / 60)} hour${Math.round(minutes / 60) === 1 ? "" : "s"}`
        : `in ${Math.round(minutes / 1440)} days`;
  return `${label} (${away})`;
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
onBeforeUnmount(() => {
  clearTimeout(buildTimer);
  waitToken++;
});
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
.study-choice {
  display: grid;
  gap: 0.5em;
  margin-top: 1em;
}
.study-build {
  padding: 0.6em 0.8em;
  border-radius: 6px;
  background: var(--surfaceSecondary, rgba(127, 127, 127, 0.12));
}
.study-lesson-row {
  display: flex;
  gap: 0.5em;
  align-items: center;
}
.study-lesson-row .study-item {
  flex: 1;
}
.study-table {
  width: 100%;
  border-collapse: collapse;
  margin: 0.5em 0 1em;
}
.study-table th,
.study-table td {
  border: 1px solid var(--divider, rgba(127, 127, 127, 0.3));
  padding: 0.4em 0.5em;
  text-align: left;
  vertical-align: top;
}
.study-notes {
  white-space: pre-wrap;
}
.study-next {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5em;
  align-items: center;
  margin: 0.6em 0;
}
.study-next > span {
  flex: 1;
  min-width: 14em;
}
.study-schedule input[type="time"],
.study-schedule input[type="text"] {
  margin-left: 0.3em;
}
</style>
