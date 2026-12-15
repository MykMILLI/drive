<template>
  <section class="sd">
    <!-- messages -->
    <div v-if="error" class="sd-toast sd-toast--error" role="alert">
      <i class="material-icons" aria-hidden="true">error_outline</i>
      <span>{{ error }}</span>
      <button type="button" aria-label="Dismiss" @click="error = ''">
        <i class="material-icons">close</i>
      </button>
    </div>
    <div v-if="notice" class="sd-toast sd-toast--ok" role="status">
      <i class="material-icons" aria-hidden="true">check_circle</i>
      <span>{{ notice }}</span>
      <button type="button" aria-label="Dismiss" @click="notice = ''">
        <i class="material-icons">close</i>
      </button>
    </div>

    <!-- =========================================================== HOME -->
    <template v-if="!course">
      <!-- hero -->
      <div class="sd-hero-row">
        <div class="sd-hero">
          <div class="sd-hero-ring" aria-hidden="true" />
          <template v-if="continueCourse">
            <div class="sd-eyebrow">Continue learning</div>
            <h1>
              {{ greeting }}. Lesson {{ continueCourse.stat.nextPos }} of
              {{ continueCourse.course.title }} is up next.
            </h1>
            <p class="sd-hero-sub">
              {{ continueCourse.stat.next }}
              <template v-if="continueCourse.stat.started">
                · Class is on now (started
                {{ clockTime(continueCourse.stat.started) }})
              </template>
              <template v-else-if="continueCourse.stat.at">
                · Next class {{ when(continueCourse.stat.at) }}
              </template>
            </p>
            <div class="sd-hero-progress">
              <div class="sd-bar sd-bar--hero">
                <span :style="{ width: pct(continueCourse.stat) + '%' }" />
              </div>
              <span
                >{{ continueCourse.stat.done }} of
                {{ continueCourse.stat.total }} lessons ·
                {{ pct(continueCourse.stat) }}%</span
              >
            </div>
            <div class="sd-hero-actions">
              <button
                type="button"
                class="sd-btn sd-btn--light"
                :disabled="busy"
                @click="startFromHome(continueCourse.course.id, 'class')"
              >
                {{
                  continueCourse.stat.started ? "Attend class" : "Start class"
                }}
              </button>
              <button
                type="button"
                class="sd-btn sd-btn--ghost-light"
                :disabled="busy"
                @click="startFromHome(continueCourse.course.id, 'read')"
              >
                Read the lesson instead
              </button>
            </div>
          </template>
          <template v-else>
            <div class="sd-eyebrow">Study with Mavae</div>
            <h1>Learn anything, taught by Mavae.</h1>
            <p class="sd-hero-sub">
              Tell her what you want to learn. She plans the syllabus, teaches
              live classes with voice and labs, sets quizzes and assignments,
              grades your work and keeps a copy in your
              <code>/Study</code> folder.
            </p>
            <div class="sd-hero-actions">
              <button
                type="button"
                class="sd-btn sd-btn--light"
                @click="focusNew"
              >
                Plan my first class
              </button>
            </div>
          </template>
        </div>
        <div class="sd-tiles">
          <div class="sd-tile">
            <span>Classes</span><strong>{{ library.courses.length }}</strong
            ><small>{{ inProgressCount }} in progress</small>
          </div>
          <div class="sd-tile">
            <span>Lessons done</span><strong>{{ totals.done }}</strong
            ><small>of {{ totals.total }} planned</small>
          </div>
          <div class="sd-tile">
            <span>Overall</span><strong>{{ totals.pct }}%</strong
            ><small>across your classes</small>
          </div>
          <div class="sd-tile">
            <span>Books</span><strong>{{ library.books.length }}</strong
            ><small>in your library</small>
          </div>
        </div>
      </div>

      <!-- home tabs -->
      <div class="sd-tabs" role="tablist">
        <button
          v-for="t in homeTabs"
          :key="t.id"
          type="button"
          role="tab"
          :aria-selected="homeTab === t.id"
          :class="{ on: homeTab === t.id }"
          @click="homeTab = t.id"
        >
          {{ t.label }}
        </button>
        <span class="sd-spacer" />
        <button
          type="button"
          class="sd-btn sd-btn--primary sd-btn--sm"
          @click="focusNew"
        >
          <i class="material-icons" aria-hidden="true">add</i> New class
        </button>
      </div>

      <!-- my learning -->
      <template v-if="homeTab === 'learning'">
        <div class="sd-head">
          <h2>Your classes</h2>
          <small v-if="library.courses.length"
            >{{ library.courses.length }} class{{
              library.courses.length === 1 ? "" : "es"
            }}</small
          >
        </div>
        <div v-if="loading" class="sd-grid">
          <div v-for="i in 3" :key="i" class="sd-card sd-skel" />
        </div>
        <p v-else-if="!library.courses.length" class="sd-empty">
          No classes yet. Plan one below and it shows up here.
        </p>
        <div v-else class="sd-grid">
          <button
            v-for="c in library.courses"
            :key="c.id"
            type="button"
            class="sd-card sd-course"
            :disabled="busy"
            @click="openCourse(c.id)"
          >
            <div class="sd-cover" :style="{ background: tint(c.id) }">
              <span v-if="c.level" class="sd-chip-cover">{{ c.level }}</span>
              <span class="sd-mono">{{ mono(c.title) }}</span>
            </div>
            <div class="sd-course-body">
              <strong class="sd-course-title">{{ c.title }}</strong>
              <small class="sd-muted">{{
                [c.subject, stats[c.id] ? stats[c.id].total + " lessons" : ""]
                  .filter(Boolean)
                  .join(" · ")
              }}</small>
              <template v-if="stats[c.id]">
                <div class="sd-bar">
                  <span :style="{ width: pct(stats[c.id]) + '%' }" />
                </div>
                <div class="sd-split sd-muted sd-small">
                  <span
                    >{{ stats[c.id].done }} of
                    {{ stats[c.id].total }} lessons</span
                  >
                  <span>{{ pct(stats[c.id]) }}%</span>
                </div>
              </template>
              <div class="sd-course-foot">
                <span class="sd-small">
                  <template v-if="!stats[c.id]">&nbsp;</template>
                  <template v-else-if="stats[c.id].building"
                    ><span class="sd-muted">Mavae is still writing it</span>
                  </template>
                  <template v-else-if="stats[c.id].complete"
                    ><span class="sd-muted">All lessons done</span></template
                  >
                  <template v-else-if="stats[c.id].next"
                    ><span class="sd-muted">Next:</span>
                    {{ stats[c.id].next }}</template
                  >
                </span>
                <span class="sd-link"
                  >{{ stats[c.id]?.done ? "Resume" : "Open" }} →</span
                >
              </div>
            </div>
          </button>
        </div>

        <!-- new class -->
        <div class="sd-row-wrap">
          <div ref="newBox" class="sd-panel sd-new">
            <h2>Start something new</h2>
            <p class="sd-muted">
              Tell Mavae what you want to learn. She sizes the class from what
              you give her. K-12 classes follow Ohio's Learning Standards; adult
              classes are set up like a college or professional course.
            </p>
            <div class="sd-input-row">
              <label class="sd-grow">
                <span class="sd-sr">What do you want to learn?</span>
                <input
                  ref="subjectInput"
                  v-model.trim="form.subject"
                  class="sd-input sd-input--lg"
                  maxlength="600"
                  placeholder="e.g. Spanish for travel, Algebra 1, Public speaking"
                  @keyup.enter="createCourse()"
                />
              </label>
              <button
                type="button"
                class="sd-btn sd-btn--primary sd-btn--lg"
                :disabled="busy || (!form.subject && !form.materialId)"
                @click="createCourse()"
              >
                {{
                  busyLabel === "plan"
                    ? "Planning (about a minute)..."
                    : "Plan class"
                }}
              </button>
            </div>
            <div class="sd-chips">
              <span class="sd-chips-label">Ideas:</span>
              <button
                v-for="s in ideas"
                :key="s"
                type="button"
                class="sd-chip"
                :class="{ on: form.subject === s }"
                @click="form.subject = s"
              >
                {{ s }}
              </button>
            </div>
            <div class="sd-chips">
              <span class="sd-chips-label">Level:</span>
              <button
                v-for="l in levels"
                :key="l"
                type="button"
                class="sd-chip"
                :class="{ on: form.level === l }"
                @click="form.level = form.level === l ? '' : l"
              >
                {{ l }}
              </button>
              <input
                v-model.trim="form.level"
                class="sd-input sd-input--chip"
                maxlength="80"
                placeholder="or type one"
                aria-label="Level"
              />
            </div>
            <div class="sd-input-row">
              <label class="sd-grow sd-field">
                <span>From a book in your library (optional)</span>
                <select v-model="form.materialId" class="sd-input">
                  <option value="">No book</option>
                  <option v-for="b in library.books" :key="b.id" :value="b.id">
                    {{ b.title }}
                  </option>
                </select>
              </label>
            </div>
            <label class="sd-field">
              <span>Goals (optional)</span>
              <textarea
                v-model.trim="form.goals"
                class="sd-input"
                rows="2"
                maxlength="3000"
                placeholder="What should you be able to do at the end?"
              />
            </label>
            <div v-if="frameworkAsk" class="sd-choice" role="group">
              <strong>{{ frameworkAsk.question }}</strong>
              <div class="sd-choice-row">
                <button
                  v-for="o in frameworkAsk.options"
                  :key="o.value"
                  type="button"
                  class="sd-card sd-choice-card"
                  :disabled="busy"
                  @click="createCourse(o.value)"
                >
                  <strong>{{ o.label }}</strong>
                  <small class="sd-muted">{{ o.detail }}</small>
                </button>
              </div>
            </div>
          </div>
          <div class="sd-panel sd-week">
            <h2>Coming up</h2>
            <p v-if="!upcoming.length" class="sd-muted sd-small">
              Nothing scheduled. Set class times on a class page and they show
              here.
            </p>
            <button
              v-for="u in upcoming"
              :key="u.id"
              type="button"
              class="sd-week-row"
              @click="openCourse(u.id)"
            >
              <span class="sd-date">
                <small>{{ u.dow }}</small
                ><strong>{{ u.day }}</strong>
              </span>
              <span class="sd-grow">
                <strong>{{ u.title }}</strong>
                <small class="sd-muted">{{ u.detail }}</small>
              </span>
            </button>
          </div>
        </div>
      </template>

      <!-- library -->
      <template v-if="homeTab === 'library'">
        <div class="sd-head">
          <h2>Your library</h2>
          <small>Mavae can build a class around any book here.</small>
        </div>
        <div class="sd-grid sd-grid--books">
          <div class="sd-card sd-upload">
            <i class="material-icons" aria-hidden="true">school</i>
            <strong>Import a finished class</strong>
            <small class="sd-muted"
              >A class file (.json) written for Mavae. It is checked against
              the school standard and added to My learning.</small
            >
            <input
              ref="classInput"
              type="file"
              class="sd-file"
              accept=".json,application/json"
              @change="importChosen"
            />
          </div>
          <div class="sd-card sd-upload">
            <i class="material-icons" aria-hidden="true">upload_file</i>
            <strong>Add a book</strong>
            <small class="sd-muted"
              >EPUB, PDF with text (not scanned) or a text file, up to 250
              MB.</small
            >
            <input
              ref="bookInput"
              type="file"
              class="sd-file"
              accept=".epub,.pdf,.txt,application/epub+zip,application/pdf,text/plain"
              @change="bookChosen"
            />
            <small v-if="bookName" class="sd-small">{{ bookName }}</small>
            <select v-model="audience" class="sd-input" aria-label="Audience">
              <option value="adults">For grown-ups</option>
              <option value="kids">For kids</option>
            </select>
            <button
              type="button"
              class="sd-btn sd-btn--primary"
              :disabled="busy"
              @click="uploadBook"
            >
              {{
                busyLabel === "upload"
                  ? "Reading the book..."
                  : bookName
                    ? "Add to library"
                    : "Choose a file"
              }}
            </button>
          </div>
          <div v-for="b in library.books" :key="b.id" class="sd-card sd-book">
            <div class="sd-book-cover" :style="{ background: tint(b.id) }">
              <strong>{{ b.title }}</strong>
              <small v-if="b.author">{{ b.author }}</small>
            </div>
            <div class="sd-book-body">
              <small class="sd-muted">{{
                [
                  b.chapter_count ? b.chapter_count + " chapters" : "",
                  b.audience === "kids" ? "For kids" : "",
                ]
                  .filter(Boolean)
                  .join(" · ") || "Book"
              }}</small>
              <button
                type="button"
                class="sd-btn sd-btn--soft sd-btn--sm"
                @click="planFromBook(b)"
              >
                Plan a class
              </button>
            </div>
          </div>
        </div>
      </template>
    </template>

    <!-- =========================================================== CLASS -->
    <template v-else>
      <!-- banner -->
      <div
        class="sd-banner"
        :class="{ 'sd-banner--solo': live || lesson || plan }"
      >
        <button type="button" class="sd-back" @click="closeCourse">
          <i class="material-icons" aria-hidden="true">arrow_back</i> My
          learning
        </button>
        <div class="sd-banner-row">
          <div class="sd-banner-text">
            <div class="sd-pills">
              <span v-if="course.course.level" class="sd-pill">{{
                course.course.level
              }}</span>
              <span v-if="course.course.subject" class="sd-pill sd-pill--dim">{{
                course.course.subject
              }}</span>
              <span class="sd-pill sd-pill--dim"
                >{{ course.lessons.length }} lessons</span
              >
              <span class="sd-pill sd-pill--dim">Taught live by Mavae</span>
            </div>
            <h1>{{ course.course.title }}</h1>
            <p v-if="course.course.description">
              {{ course.course.description }}
            </p>
          </div>
          <div class="sd-banner-card">
            <div class="sd-ring-row">
              <svg
                width="64"
                height="64"
                viewBox="0 0 64 64"
                role="img"
                :aria-label="`${pct(curStat)} percent complete`"
              >
                <circle class="sd-ring-bg" cx="32" cy="32" r="27" />
                <circle
                  class="sd-ring-fg"
                  cx="32"
                  cy="32"
                  r="27"
                  :stroke-dasharray="`${(pct(curStat) / 100) * 169.6} 170`"
                  transform="rotate(-90 32 32)"
                />
                <text x="32" y="37" text-anchor="middle">
                  {{ pct(curStat) }}%
                </text>
              </svg>
              <div>
                <strong
                  >{{ curStat.done }} of {{ curStat.total }} lessons
                  done</strong
                >
                <small class="sd-muted">{{
                  course.next_class?.complete
                    ? "Every lesson is done"
                    : curStat.next
                      ? "Next: " + curStat.next
                      : ""
                }}</small>
              </div>
            </div>
            <template v-if="course.next_class?.complete">
              <button
                type="button"
                class="sd-btn sd-btn--primary sd-btn--lg"
                :disabled="busy"
                @click="finalExam"
              >
                Take the final exam
              </button>
            </template>
            <template v-else-if="course.next_class?.lesson">
              <button
                type="button"
                class="sd-btn sd-btn--primary sd-btn--lg"
                :disabled="busy"
                @click="startClass(course.next_class.lesson.id)"
              >
                {{
                  busyLabel === "class"
                    ? "Getting class ready..."
                    : course.next_class.started
                      ? "Attend class"
                      : "Start class"
                }}
              </button>
              <button
                type="button"
                class="sd-btn sd-btn--soft"
                :disabled="busy"
                @click="startLesson(course.next_class.lesson.id)"
              >
                Read lesson {{ course.next_class.lesson.position + 1 }} instead
              </button>
            </template>
            <button
              type="button"
              class="sd-btn sd-btn--soft"
              @click="showAddStudent = !showAddStudent"
            >
              Add a student
            </button>
            <form
              v-if="showAddStudent"
              class="sd-addstudent"
              @submit.prevent="addStudent"
            >
              <input
                v-model="studentName"
                type="text"
                placeholder="Name (optional)"
                autocomplete="off"
              />
              <input
                v-model="studentEmail"
                type="email"
                placeholder="Email they sign in with"
                required
                autocomplete="off"
              />
              <button
                type="submit"
                class="sd-btn sd-btn--primary"
                :disabled="busy || !studentEmail"
              >
                Add
              </button>
            </form>
            <small class="sd-muted sd-center">
              <template v-if="course.next_class?.started"
                ><strong class="sd-live">● Class is on now</strong> (started
                {{ clockTime(course.next_class.started) }})</template
              >
              <template v-else-if="course.next_class?.at"
                >Next class {{ when(course.next_class.at) }}</template
              >
              <template v-else>No set class times</template>
            </small>
          </div>
        </div>
      </div>

      <div v-if="!live && !lesson && !plan" class="sd-ctabs" role="tablist">
        <button
          v-for="p in panes"
          :key="p.id"
          type="button"
          role="tab"
          :aria-selected="pane === p.id"
          :class="{ on: pane === p.id }"
          @click="openPane(p.id)"
        >
          {{ p.label }}
          <span
            v-if="p.id === 'assignments' && openAssignments"
            class="sd-count"
            >{{ openAssignments }}</span
          >
        </button>
      </div>

      <!-- build status -->
      <div
        v-if="course.build && course.build.state !== 'done'"
        class="sd-build"
        role="status"
      >
        <template v-if="course.build.state === 'failed'">
          <i class="material-icons" aria-hidden="true">error_outline</i>
          <span class="sd-grow"
            >Mavae stopped while writing this class ({{
              course.build.error
            }}).</span
          >
          <button
            type="button"
            class="sd-btn sd-btn--soft sd-btn--sm"
            :disabled="busy"
            @click="rebuild"
          >
            Try again
          </button>
        </template>
        <template v-else>
          <span class="sd-spin" aria-hidden="true" />
          <span class="sd-grow">
            <template v-if="course.build.state === 'planning'">
              Mavae is planning the syllabus: the framework, outcomes and how
              many lessons this class needs.
            </template>
            <template v-else-if="course.build.state === 'lessons'">
              Mavae is writing the lessons:
              {{ course.build.lessons_written }} of
              {{ course.build.lessons_planned }} so far.
            </template>
            <template v-else>
              Mavae is writing lesson plans: {{ course.build.plans_ready }} of
              {{ course.build.lessons_written }} ready. Open any lesson and she
              writes that one next.
            </template>
          </span>
        </template>
      </div>

      <!-- live class -->
      <StudyClassroom
        v-if="live"
        :key="live.session.id"
        :cls="live"
        @close="leaveClass"
        @next="startClass"
        @final="finalExam"
      />

      <!-- ------------------------------------------------ reader (lesson / plan) -->
      <div v-else-if="lesson || plan" class="sd-reader">
        <aside class="sd-rail" aria-label="Lessons">
          <div class="sd-rail-head">
            <button
              type="button"
              class="sd-back sd-back--dark"
              @click="closeReader"
            >
              <i class="material-icons" aria-hidden="true">arrow_back</i> Class
              overview
            </button>
          </div>
          <template v-for="u in units" :key="u.name">
            <div class="sd-rail-unit">{{ u.name }}</div>
            <button
              v-for="l in u.lessons"
              :key="l.id"
              type="button"
              class="sd-rail-item"
              :class="{ on: readerId === l.id }"
              :disabled="busy"
              @click="plan ? openPlan(l.id) : startLesson(l.id)"
            >
              <span class="sd-dot" :class="'sd-dot--' + kindOf(l)">
                <i v-if="kindOf(l) === 'done'" class="material-icons">check</i>
                <template v-else>{{ l.position + 1 }}</template>
              </span>
              <span class="sd-grow">
                <span class="sd-rail-title">{{ l.title }}</span>
                <small class="sd-muted">{{ statusLabel(l.status) }}</small>
              </span>
            </button>
          </template>
        </aside>

        <!-- lesson -->
        <article v-if="lesson" class="sd-read">
          <div class="sd-read-tools">
            <span class="sd-eyebrow sd-eyebrow--accent"
              >Lesson {{ lesson.lesson.position + 1 }}</span
            >
            <span class="sd-spacer" />
            <button
              type="button"
              class="sd-btn sd-btn--soft sd-btn--sm"
              :disabled="busy"
              @click="openPlan(lesson.lesson.id)"
            >
              Lesson plan
            </button>
            <button
              type="button"
              class="sd-btn sd-btn--primary sd-btn--sm"
              :disabled="busy"
              @click="startClass(lesson.lesson.id)"
            >
              Start class
            </button>
          </div>
          <h1>{{ lesson.lesson.title }}</h1>
          <div v-if="lesson.lesson.objectives?.length" class="sd-objectives">
            <strong>By the end you will be able to</strong>
            <ul>
              <li v-for="(o, i) in lesson.lesson.objectives" :key="i">
                <i class="material-icons" aria-hidden="true">check</i>{{ o }}
              </li>
            </ul>
            <small v-if="lesson.lesson.standards?.length" class="sd-muted">
              Standards:
              <span
                v-for="s in lesson.lesson.standards"
                :key="s.code"
                :title="s.text"
                class="sd-code"
                >{{ s.code }}</span
              >
            </small>
          </div>
          <p class="sd-lead">{{ lesson.content.hook }}</p>
          <template v-for="(s, i) in lesson.content.sections" :key="i">
            <h2>{{ s.heading }}</h2>
            <p class="sd-body">{{ s.body }}</p>
            <div v-if="s.example" class="sd-example">
              <strong>Example.</strong> {{ s.example }}
            </div>
          </template>
          <div v-if="lesson.content.activity" class="sd-callout">
            <strong
              ><i class="material-icons" aria-hidden="true">edit</i> Try
              this</strong
            >
            <p class="sd-body">{{ lesson.content.activity }}</p>
          </div>
          <div v-if="lesson.content.summary" class="sd-callout sd-callout--sum">
            <strong
              ><i class="material-icons" aria-hidden="true">bookmark</i>
              Remember</strong
            >
            <p class="sd-body">{{ lesson.content.summary }}</p>
          </div>
          <details v-if="lesson.content.sources?.length" class="sd-sources">
            <summary>Sources ({{ lesson.content.sources.length }})</summary>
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
          </details>

          <div class="sd-panel sd-ask">
            <div class="sd-ask-head">
              <span class="sd-avatar" aria-hidden="true">M</span>
              <strong>Stuck? Ask Mavae about this lesson</strong>
            </div>
            <div class="sd-input-row">
              <label class="sd-grow">
                <span class="sd-sr">Your question</span>
                <input
                  v-model.trim="question"
                  class="sd-input"
                  maxlength="4000"
                  placeholder="I don't get the second part..."
                  @keyup.enter="askLesson"
                />
              </label>
              <button
                type="button"
                class="sd-btn sd-btn--primary"
                :disabled="busy || !question"
                @click="askLesson"
              >
                {{ busyLabel === "ask" ? "Thinking..." : "Ask" }}
              </button>
            </div>
            <div v-for="(qa, i) in answers" :key="i" class="sd-qa">
              <p class="sd-qa-q">{{ qa.q }}</p>
              <p class="sd-qa-a">{{ qa.a }}</p>
            </div>
          </div>

          <div class="sd-panel">
            <div class="sd-split">
              <h2 class="sd-h2-tight">Check what you learned</h2>
              <small class="sd-muted"
                >{{ lesson.content.check.length }} question{{
                  lesson.content.check.length === 1 ? "" : "s"
                }}</small
              >
            </div>
            <study-questions
              v-model="responses"
              :questions="lesson.content.check"
              :results="checked?.results"
            />
            <div class="sd-split">
              <span />
              <button
                type="button"
                class="sd-btn sd-btn--primary"
                :disabled="busy"
                @click="checkLesson"
              >
                {{ busyLabel === "check" ? "Marking..." : "Check my answers" }}
              </button>
            </div>
            <div
              v-if="checked"
              class="sd-result"
              :class="
                checked.status === 'reteach'
                  ? 'sd-result--warn'
                  : 'sd-result--ok'
              "
              role="status"
            >
              <div class="sd-score">{{ percent(checked.score) }}</div>
              <div class="sd-grow">
                <p v-if="checked.next">{{ checked.next.say }}</p>
                <button
                  v-if="checked.next?.lessonId"
                  type="button"
                  class="sd-btn sd-btn--primary sd-btn--sm"
                  @click="startLesson(checked.next.lessonId)"
                >
                  {{
                    checked.status === "reteach"
                      ? "Try it again"
                      : "Next lesson →"
                  }}
                </button>
              </div>
            </div>
          </div>
        </article>

        <!-- lesson plan -->
        <article v-else-if="plan" class="sd-read">
          <div class="sd-read-tools">
            <span class="sd-eyebrow sd-eyebrow--accent"
              >Lesson plan {{ plan.lesson.position + 1 }} ·
              {{ plan.plan.minutes }} minutes</span
            >
            <span class="sd-spacer" />
            <button
              type="button"
              class="sd-btn sd-btn--soft sd-btn--sm"
              :disabled="busy"
              @click="startLesson(plan.lesson.id)"
            >
              Read the lesson
            </button>
            <button
              type="button"
              class="sd-btn sd-btn--primary sd-btn--sm"
              :disabled="busy"
              @click="startClass(plan.lesson.id)"
            >
              Start class
            </button>
          </div>
          <h1>{{ plan.lesson.title }}</h1>

          <div class="sd-plan-grid">
            <div class="sd-panel">
              <h3>Objectives</h3>
              <ul class="sd-list">
                <li v-for="(o, i) in plan.plan.objectives" :key="i">{{ o }}</li>
              </ul>
            </div>
            <div class="sd-panel">
              <h3>Standards</h3>
              <ul class="sd-list">
                <li v-for="s in plan.plan.standards" :key="s.code">
                  <span class="sd-code">{{ s.code }}</span> {{ s.text }}
                </li>
                <li v-if="!plan.plan.standards.length" class="sd-muted">
                  None catalogued for this lesson.
                </li>
              </ul>
            </div>
          </div>

          <div class="sd-panel">
            <h3>Materials</h3>
            <div class="sd-chips">
              <span
                v-for="(m, i) in plan.plan.materials"
                :key="i"
                class="sd-tag"
                >{{ m }}</span
              >
            </div>
          </div>

          <div class="sd-panel">
            <h3>Instruction sequence</h3>
            <ol class="sd-timeline">
              <li v-for="(s, i) in plan.plan.sequence" :key="i">
                <span class="sd-tl-min">{{ s.minutes }} min</span>
                <div>
                  <strong>{{ s.phase }}</strong>
                  <p>{{ s.activity }}</p>
                </div>
              </li>
            </ol>
          </div>

          <div class="sd-plan-grid sd-plan-grid--3">
            <div class="sd-panel">
              <h3>IEP</h3>
              <ul class="sd-list">
                <li v-for="(x, i) in plan.plan.differentiation.iep" :key="i">
                  {{ x }}
                </li>
              </ul>
            </div>
            <div class="sd-panel">
              <h3>English learners</h3>
              <ul class="sd-list">
                <li v-for="(x, i) in plan.plan.differentiation.ell" :key="i">
                  {{ x }}
                </li>
              </ul>
            </div>
            <div class="sd-panel">
              <h3>Extension</h3>
              <ul class="sd-list">
                <li
                  v-for="(x, i) in plan.plan.differentiation.extension"
                  :key="i"
                >
                  {{ x }}
                </li>
              </ul>
            </div>
          </div>

          <div class="sd-panel">
            <h3>Assessment</h3>
            <p class="sd-label">Formative checks</p>
            <ul class="sd-list">
              <li v-for="(f, i) in plan.plan.formative" :key="i">
                {{ f.check }} <small class="sd-muted">({{ f.when }})</small>
              </li>
            </ul>
            <p class="sd-label">Summative task</p>
            <p>{{ plan.plan.summative.task }}</p>
            <div class="sd-table-wrap">
              <table class="sd-table">
                <thead>
                  <tr>
                    <th>Criterion</th>
                    <th>Exemplary</th>
                    <th>Proficient</th>
                    <th>Developing</th>
                    <th>Beginning</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(r, i) in plan.plan.summative.rubric" :key="i">
                    <th scope="row">{{ r.criterion }}</th>
                    <td>{{ r.exemplary }}</td>
                    <td>{{ r.proficient }}</td>
                    <td>{{ r.developing }}</td>
                    <td>{{ r.beginning }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div class="sd-panel">
            <h3>Evidence of mastery</h3>
            <ul class="sd-list">
              <li v-for="(e, i) in plan.plan.evidence" :key="i">
                <strong>{{ e.objective }}:</strong> {{ e.evidence }}
              </li>
            </ul>
          </div>

          <div class="sd-callout">
            <strong
              ><i class="material-icons" aria-hidden="true">sticky_note_2</i>
              Teaching notes</strong
            >
            <p class="sd-body">{{ plan.plan.teaching_notes }}</p>
          </div>

          <details class="sd-sources">
            <summary>Sources ({{ plan.plan.sources.length }})</summary>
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
          </details>
        </article>
      </div>

      <!-- ------------------------------------------------ panes -->
      <div v-else class="sd-layout">
        <div class="sd-main">
          <p v-if="waiting" class="sd-build" role="status">
            <span class="sd-spin" aria-hidden="true" />{{ waiting }}
          </p>

          <!-- overview -->
          <template v-if="pane === 'overview'">
            <div v-if="objectives.length" class="sd-panel">
              <h2 class="sd-h2-tight">What you'll learn</h2>
              <ul class="sd-learn">
                <li v-for="(o, i) in objectives" :key="i">
                  <i class="material-icons" aria-hidden="true">check</i>{{ o }}
                </li>
              </ul>
            </div>

            <div class="sd-head">
              <h2>Course content</h2>
              <small
                >{{ units.length }} unit{{ units.length === 1 ? "" : "s" }} ·
                {{ course.lessons.length }} lessons</small
              >
            </div>
            <p v-if="!course.lessons.length" class="sd-empty">
              The lessons appear here as soon as Mavae writes them.
            </p>
            <div v-for="u in units" :key="u.name" class="sd-unit">
              <div class="sd-unit-head">
                <div>
                  <small class="sd-eyebrow">Unit {{ u.index }}</small>
                  <strong>{{ u.name }}</strong>
                </div>
                <small class="sd-muted"
                  >{{ u.lessons.length }} lessons ·
                  {{ u.lessons.filter((l) => l.status === "done").length }}
                  done</small
                >
              </div>
              <div v-for="l in u.lessons" :key="l.id" class="sd-lrow">
                <span class="sd-dot" :class="'sd-dot--' + kindOf(l)">
                  <i v-if="kindOf(l) === 'done'" class="material-icons"
                    >check</i
                  >
                  <template v-else>{{ l.position + 1 }}</template>
                </span>
                <button
                  type="button"
                  class="sd-lrow-main"
                  :disabled="busy"
                  @click="startLesson(l.id)"
                >
                  <strong>{{ l.title }}</strong>
                  <small class="sd-muted">{{
                    [
                      l.objectives?.[0],
                      l.standards?.length ? l.standards.join(", ") : "",
                    ]
                      .filter(Boolean)
                      .join(" · ")
                  }}</small>
                </button>
                <span class="sd-status" :class="'sd-status--' + kindOf(l)">{{
                  kindOf(l) === "next" ? "Up next" : statusLabel(l.status)
                }}</span>
                <div class="sd-lrow-actions">
                  <button
                    type="button"
                    class="sd-icon"
                    :disabled="busy"
                    :title="
                      l.has_plan
                        ? 'Lesson plan'
                        : 'Lesson plan (Mavae writes it when you open it)'
                    "
                    :aria-label="'Lesson plan for ' + l.title"
                    @click="openPlan(l.id)"
                  >
                    <i class="material-icons">assignment</i>
                  </button>
                  <button
                    type="button"
                    class="sd-icon"
                    :disabled="busy"
                    title="Read the lesson"
                    :aria-label="'Read ' + l.title"
                    @click="startLesson(l.id)"
                  >
                    <i class="material-icons">menu_book</i>
                  </button>
                  <button
                    type="button"
                    class="sd-btn sd-btn--sm"
                    :class="
                      kindOf(l) === 'next' ? 'sd-btn--primary' : 'sd-btn--soft'
                    "
                    :disabled="busy"
                    :title="
                      l.has_slides
                        ? 'Mavae teaches this lesson live, from her whiteboard'
                        : 'Mavae gets her slides ready first (a minute or two)'
                    "
                    @click="startClass(l.id)"
                  >
                    Start class
                  </button>
                </div>
              </div>
            </div>
          </template>

          <!-- syllabus -->
          <div v-if="pane === 'syllabus'" class="sd-panel">
            <!-- eslint-disable-next-line vue/no-v-html -->
            <div class="sd-md" v-html="syllabusHtml" />
          </div>

          <!-- quizzes -->
          <template v-if="pane === 'quizzes'">
            <template v-if="!quiz">
              <div class="sd-head">
                <h2>Quizzes and tests</h2>
                <div class="sd-actions">
                  <button
                    type="button"
                    class="sd-btn sd-btn--soft"
                    :disabled="busy"
                    @click="makeQuiz('quiz')"
                  >
                    New quiz
                  </button>
                  <button
                    type="button"
                    class="sd-btn sd-btn--primary"
                    :disabled="busy"
                    @click="makeQuiz('test')"
                  >
                    New test
                  </button>
                </div>
              </div>
              <p v-if="busyLabel === 'quiz'" class="sd-build" role="status">
                <span class="sd-spin" aria-hidden="true" />Mavae is writing
                it...
              </p>
              <p v-if="!quizzes.length" class="sd-empty">
                No quizzes yet. Mavae writes one from the lessons you've done.
              </p>
              <div class="sd-grid sd-grid--small">
                <button
                  v-for="q in quizzes"
                  :key="q.id"
                  type="button"
                  class="sd-card sd-quiz"
                  @click="openQuiz(q.id)"
                >
                  <i class="material-icons" aria-hidden="true">{{
                    q.kind === "test" ? "fact_check" : "quiz"
                  }}</i>
                  <strong>{{ q.title }}</strong>
                  <span class="sd-tag">{{
                    q.kind === "test" ? "Test" : "Quiz"
                  }}</span>
                </button>
              </div>
            </template>
            <div v-else class="sd-panel">
              <button
                type="button"
                class="sd-back sd-back--dark"
                @click="
                  quiz = null;
                  checked = null;
                "
              >
                <i class="material-icons" aria-hidden="true">arrow_back</i> All
                quizzes
              </button>
              <h2 class="sd-h2-tight">{{ quiz.title }}</h2>
              <small class="sd-muted"
                >{{ quiz.questions.length }} questions</small
              >
              <study-questions
                v-model="responses"
                :questions="quiz.questions"
                :results="checked?.results"
              />
              <div class="sd-split">
                <small class="sd-muted"
                  >{{ answeredCount }} of
                  {{ quiz.questions.length }} answered</small
                >
                <button
                  type="button"
                  class="sd-btn sd-btn--primary"
                  :disabled="busy || !!checked"
                  @click="submitQuiz"
                >
                  {{ busyLabel === "check" ? "Marking..." : "Hand it in" }}
                </button>
              </div>
              <div v-if="checked" class="sd-result sd-result--ok" role="status">
                <div class="sd-score">{{ percent(checked.score) }}</div>
                <p class="sd-grow">Your score is saved to your grades.</p>
              </div>
            </div>
          </template>

          <!-- assignments -->
          <template v-if="pane === 'assignments'">
            <div class="sd-panel">
              <h2 class="sd-h2-tight">New assignment</h2>
              <div class="sd-input-row">
                <label class="sd-grow">
                  <span class="sd-sr">What kind of assignment</span>
                  <input
                    v-model.trim="assignmentRequest"
                    class="sd-input"
                    maxlength="1000"
                    placeholder="Optional: an essay, a worksheet, a project..."
                  />
                </label>
                <button
                  type="button"
                  class="sd-btn sd-btn--primary"
                  :disabled="busy"
                  @click="makeAssignment"
                >
                  {{ busyLabel === "assignment" ? "Writing..." : "Create" }}
                </button>
              </div>
            </div>
            <p v-if="!course.assignments.length" class="sd-empty">
              No assignments yet.
            </p>
            <div v-for="a in course.assignments" :key="a.id" class="sd-panel">
              <div class="sd-split">
                <div>
                  <h2 class="sd-h2-tight">{{ a.title }}</h2>
                  <small v-if="a.due_at" class="sd-muted"
                    >Due {{ dueText(a.due_at) }}</small
                  >
                </div>
                <span
                  class="sd-status"
                  :class="graded[a.id] ? 'sd-status--done' : 'sd-status--next'"
                  >{{
                    graded[a.id]
                      ? `${graded[a.id].submission.score} / ${graded[a.id].submission.max}`
                      : a.due_at
                        ? "Due " + day(a.due_at)
                        : (a.points ?? rubricPoints(a)) + " points"
                  }}</span
                >
              </div>
              <p class="sd-body">{{ a.instructions }}</p>
              <div v-if="a.rubric?.length" class="sd-table-wrap">
                <table class="sd-table">
                  <thead>
                    <tr>
                      <th>Criterion</th>
                      <th>Points</th>
                      <th>What earns them</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="r in a.rubric" :key="r.criterion">
                      <th scope="row">{{ r.criterion }}</th>
                      <td>{{ r.points }}</td>
                      <td>{{ r.description }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
              <label class="sd-field">
                <span>Your work</span>
                <textarea
                  v-model="work[a.id]"
                  class="sd-input"
                  rows="7"
                  maxlength="200000"
                  placeholder="Write or paste your work here..."
                />
              </label>
              <div v-if="handIn[a.id]" class="sd-handin">
                <i class="material-icons" aria-hidden="true">{{
                  handIn[a.id].path ? "cloud" : "description"
                }}</i>
                <span class="sd-grow"
                  >{{ handIn[a.id].label }}
                  <small class="sd-muted">{{
                    handIn[a.id].path ? "from your Drive" : "uploaded"
                  }}</small></span
                >
                <button
                  type="button"
                  class="sd-icon"
                  aria-label="Remove this file"
                  @click="delete handIn[a.id]"
                >
                  <i class="material-icons">close</i>
                </button>
              </div>
              <div class="sd-split">
                <div class="sd-actions">
                  <label class="sd-btn sd-btn--soft sd-btn--sm">
                    <i class="material-icons" aria-hidden="true">upload_file</i>
                    Upload a file
                    <input
                      type="file"
                      :accept="handInTypes"
                      hidden
                      @change="chooseUpload(a.id, $event)"
                    />
                  </label>
                  <button
                    type="button"
                    class="sd-btn sd-btn--soft sd-btn--sm"
                    @click="openPicker(a.id)"
                  >
                    <i class="material-icons" aria-hidden="true">folder_open</i>
                    Choose from Drive
                  </button>
                </div>
                <button
                  type="button"
                  class="sd-btn sd-btn--primary"
                  :disabled="busy || (!work[a.id]?.trim() && !handIn[a.id])"
                  @click="submitAssignment(a)"
                >
                  {{
                    busyLabel === "grade:" + a.id
                      ? "Mavae is reading and grading..."
                      : "Hand it in"
                  }}
                </button>
              </div>
              <small class="sd-muted"
                >Type your work above, or hand in a PDF, Word (.docx) or text
                file. Mavae grades it against the rubric and saves the graded
                copy to your Study folder.</small
              >
              <div
                v-if="graded[a.id]"
                class="sd-result sd-result--ok"
                role="status"
              >
                <div class="sd-score">
                  {{ graded[a.id].submission.score
                  }}<small>/{{ graded[a.id].submission.max }}</small>
                </div>
                <div class="sd-grow">
                  <p>{{ graded[a.id].submission.feedback.overall }}</p>
                  <ul class="sd-list">
                    <li
                      v-for="c in graded[a.id].submission.feedback.criteria ??
                      []"
                      :key="c.criterion"
                    >
                      <strong>{{ c.criterion }}</strong> ({{ c.score }}):
                      {{ c.comment }}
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
          </template>

          <!-- school: readings, discussions, exams, the standard and the certificate -->
          <StudySchool
            v-if="pane === 'school'"
            :course="course"
            @open-exam="openExam"
          />

          <!-- grades -->
          <template v-if="pane === 'grades'">
            <div class="sd-head">
              <h2>Grades</h2>
              <button
                type="button"
                class="sd-btn sd-btn--primary"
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
            <div v-if="!grades" class="sd-grid sd-grid--small">
              <div
                v-for="i in 3"
                :key="i"
                class="sd-card sd-skel sd-skel--sm"
              />
            </div>
            <template v-else>
              <div class="sd-tiles sd-tiles--row">
                <div class="sd-tile">
                  <span>Quiz average</span><strong>{{ quizAverage }}</strong
                  ><small>{{ quizAttempts.length }} taken</small>
                </div>
                <div class="sd-tile">
                  <span>Lessons done</span><strong>{{ curStat.done }}</strong
                  ><small>of {{ curStat.total }}</small>
                </div>
                <div class="sd-tile">
                  <span>Assignments</span
                  ><strong>{{ grades.submissions.length }}</strong
                  ><small>handed in</small>
                </div>
                <div v-if="grades.attendance" class="sd-tile">
                  <span>On time</span
                  ><strong
                    >{{ grades.attendance.on_time }}/{{
                      grades.attendance.classes
                    }}</strong
                  ><small
                    >{{ grades.attendance.late }} late<template
                      v-if="grades.attendance.minutes_late"
                      >, {{ grades.attendance.minutes_late }} min</template
                    ></small
                  >
                </div>
              </div>

              <div class="sd-plan-grid">
                <div class="sd-panel">
                  <h3>What you have mastered</h3>
                  <p v-if="!grades.mastery.length" class="sd-muted">
                    Shows up after your first lesson check.
                  </p>
                  <div
                    v-for="m in grades.mastery"
                    :key="m.objective"
                    class="sd-mastery"
                  >
                    <div class="sd-split sd-small">
                      <span>{{ m.objective }}</span
                      ><strong>{{ percent(m.score) }}</strong>
                    </div>
                    <div class="sd-bar">
                      <span
                        :class="{ warn: score100(m.score) < 70 }"
                        :style="{ width: score100(m.score) + '%' }"
                      />
                    </div>
                  </div>
                </div>
                <div class="sd-panel">
                  <h3>Graded work</h3>
                  <p
                    v-if="!quizAttempts.length && !grades.submissions.length"
                    class="sd-muted"
                  >
                    Nothing graded yet.
                  </p>
                  <div
                    v-for="(a, i) in quizAttempts"
                    :key="'q' + i"
                    class="sd-grade-row"
                  >
                    <i class="material-icons" aria-hidden="true">quiz</i>
                    <span class="sd-grow"
                      >{{ a.title
                      }}<small class="sd-muted">
                        · {{ day(a.created_at) }}</small
                      ></span
                    >
                    <strong>{{ percent(a.score) }}</strong>
                  </div>
                  <div
                    v-for="(s, i) in grades.submissions"
                    :key="'s' + i"
                    class="sd-grade-row"
                  >
                    <i class="material-icons" aria-hidden="true">description</i>
                    <span class="sd-grow"
                      >{{ assignmentTitle(s.assignment_id)
                      }}<small class="sd-muted">
                        · {{ day(s.submitted_at) }}</small
                      ></span
                    >
                    <strong>{{ s.score ?? "Grading" }}</strong>
                  </div>
                </div>
              </div>

              <div class="sd-head"><h2>Report cards</h2></div>
              <p v-if="!reportCards.length" class="sd-empty">
                No report cards yet.
              </p>
              <div
                v-for="r in reportCards"
                :key="r.id"
                class="sd-panel sd-report"
              >
                <div class="sd-report-grade">{{ r.body.grade ?? "—" }}</div>
                <div class="sd-grow">
                  <small class="sd-muted">{{ day(r.created_at) }}</small>
                  <p>{{ r.body.comment }}</p>
                  <p v-if="r.body.strengths?.length">
                    <strong>Strengths:</strong>
                    {{ r.body.strengths.join("; ") }}
                  </p>
                  <p v-if="r.body.focus?.length">
                    <strong>Focus next:</strong> {{ r.body.focus.join("; ") }}
                  </p>
                </div>
              </div>
            </template>
          </template>
        </div>

        <!-- side -->
        <aside class="sd-side">
          <div class="sd-panel">
            <div class="sd-ask-head">
              <span class="sd-avatar" aria-hidden="true">M</span>
              <div>
                <strong>Your teacher, Mavae</strong>
                <small class="sd-muted"
                  >Live classes with voice, labs and Q&amp;A</small
                >
              </div>
            </div>
            <p class="sd-small">
              <template v-if="scheduleText"
                >Class meets <strong>{{ scheduleText }}</strong
                >.
                {{
                  course.next_class?.schedule?.attendance
                    ? "Attendance is on."
                    : ""
                }}</template
              >
              <template v-else
                >No set class times. Learn whenever you like.</template
              >
            </p>
            <button
              type="button"
              class="sd-btn sd-btn--soft"
              @click="openSchedule"
            >
              {{ scheduleOpen ? "Close" : "Change class times" }}
            </button>
            <div v-if="scheduleOpen" class="sd-schedule">
              <div class="sd-days">
                <label
                  v-for="d in weekDays"
                  :key="d.id"
                  :class="{ on: scheduleForm.days.includes(d.id) }"
                >
                  <input
                    v-model="scheduleForm.days"
                    type="checkbox"
                    :value="d.id"
                  />
                  {{ d.label }}
                </label>
              </div>
              <label class="sd-field">
                <span>Time</span>
                <input
                  v-model="scheduleForm.time"
                  type="time"
                  class="sd-input"
                />
              </label>
              <label class="sd-field">
                <span>Time zone</span>
                <input
                  v-model="scheduleForm.tz"
                  type="text"
                  class="sd-input"
                  maxlength="60"
                />
              </label>
              <label class="sd-check">
                <input v-model="scheduleForm.attendance" type="checkbox" />
                Take attendance
              </label>
              <div class="sd-actions">
                <button
                  type="button"
                  class="sd-btn sd-btn--primary sd-btn--sm"
                  :disabled="busy"
                  @click="saveSchedule(false)"
                >
                  Save
                </button>
                <button
                  type="button"
                  class="sd-btn sd-btn--soft sd-btn--sm"
                  :disabled="busy"
                  @click="saveSchedule(true)"
                >
                  No set times
                </button>
              </div>
            </div>
          </div>

          <div v-if="dueSoon" class="sd-panel">
            <h3>Due soon</h3>
            <strong class="sd-small">{{ dueSoon.title }}</strong>
            <small class="sd-muted">{{
              dueSoon.due_at
                ? "Due " + day(dueSoon.due_at)
                : (dueSoon.points ?? rubricPoints(dueSoon)) + " points"
            }}</small>
            <button
              type="button"
              class="sd-linkbtn"
              @click="openPane('assignments')"
            >
              Open assignment →
            </button>
          </div>

          <div class="sd-panel">
            <h3>Practice</h3>
            <button
              type="button"
              class="sd-linkbtn"
              :disabled="busy"
              @click="
                openPane('quizzes');
                makeQuiz('quiz');
              "
            >
              Quiz me on what I've done →
            </button>
            <button
              type="button"
              class="sd-linkbtn"
              @click="openPane('grades')"
            >
              See my grades →
            </button>
          </div>

          <div class="sd-panel">
            <h3>Files</h3>
            <small class="sd-muted"
              >Syllabus, lessons, graded work and report cards are saved to
              <code>/Study</code>.</small
            >
            <router-link class="sd-linkbtn" to="/files/Study/"
              >Open folder →</router-link
            >
          </div>
        </aside>
      </div>
    </template>

    <!-- choose a file from Drive to hand in -->
    <div
      v-if="picker"
      class="sd-modal"
      role="dialog"
      aria-modal="true"
      aria-label="Choose a file from your Drive"
      @click.self="picker = null"
    >
      <div class="sd-modal-card">
        <div class="sd-split">
          <h2 class="sd-h2-tight">Choose a file from Drive</h2>
          <button
            type="button"
            class="sd-icon"
            aria-label="Close"
            @click="picker = null"
          >
            <i class="material-icons">close</i>
          </button>
        </div>
        <div class="sd-crumbs">
          <button
            type="button"
            class="sd-linkbtn"
            :disabled="picker.dir === '/'"
            @click="browse(parentDir(picker.dir))"
          >
            <i class="material-icons" aria-hidden="true">arrow_upward</i> Up
          </button>
          <code>{{ picker.dir }}</code>
        </div>
        <p v-if="picker.loading" class="sd-muted">Loading...</p>
        <p v-else-if="picker.error" class="sd-muted">{{ picker.error }}</p>
        <p v-else-if="!picker.items.length" class="sd-muted">
          Nothing you can hand in here.
        </p>
        <div v-else class="sd-pick-list">
          <button
            v-for="it in picker.items"
            :key="it.path"
            type="button"
            class="sd-pick"
            @click="it.isDir ? browse(it.path) : pickFile(it.path, it.name)"
          >
            <i class="material-icons" aria-hidden="true">{{
              it.isDir ? "folder" : "description"
            }}</i>
            <span class="sd-grow">{{ it.name }}</span>
            <small v-if="!it.isDir" class="sd-muted">{{
              sizeOf(it.size)
            }}</small>
          </button>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  reactive,
  ref,
} from "vue";
import DOMPurify from "dompurify";
import { fetch as fetchResource } from "@/api/files";
import { marked } from "marked";
import StudyQuestions from "@/components/study/StudyQuestions.vue";
import StudyClassroom from "@/components/study/StudyClassroom.vue";
import StudySchool from "@/components/study/StudySchool.vue";
import {
  study,
  type StudyAssignment,
  type StudyBook,
  type StudyChecked,
  type StudyClass,
  type StudyCourse,
  type StudyFrameworkAsk,
  type StudyGraded,
  type StudyLessonRow,
  type StudyPlanReply,
  type StudyPreparing,
  type StudyLesson,
  type StudyLibrary,
  type StudyQuestion,
} from "@/api/study";

const homeTabs = [
  { id: "learning", label: "My learning" },
  { id: "library", label: "Library" },
] as const;
const panes = [
  { id: "overview", label: "Overview" },
  { id: "syllabus", label: "Syllabus" },
  { id: "quizzes", label: "Quizzes & tests" },
  { id: "assignments", label: "Assignments" },
  { id: "school", label: "School" },
  { id: "grades", label: "Grades" },
] as const;
type Pane = (typeof panes)[number]["id"];

const ideas = [
  "Intro to Python",
  "Spanish for travel",
  "Algebra 1",
  "Personal finance",
  "Public speaking",
  "Excel for work",
];
const levels = [
  "Grades K-5",
  "Grades 6-8",
  "High school",
  "College",
  "Professional",
  "Beginner adult",
];

/** Where each class stands, for the cards on the home page. */
interface CourseStat {
  total: number;
  done: number;
  next: string;
  nextPos: number;
  started: string | null;
  at: string | null;
  complete: boolean;
  building: boolean;
}

const homeTab = ref<(typeof homeTabs)[number]["id"]>("learning");
const pane = ref<Pane>("overview");
const library = ref<StudyLibrary>({ courses: [], books: [] });
const stats = reactive<Record<string, CourseStat>>({});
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
const bookName = ref("");
const newBox = ref<HTMLElement | null>(null);
const subjectInput = ref<HTMLInputElement | null>(null);
const loading = ref(true);
const busy = ref(false);
const busyLabel = ref("");
const error = ref("");
const notice = ref("");

// ------------------------------------------------------------------ derived

const reportCards = computed(() => grades.value?.report_cards ?? []);

const greeting = computed(() => {
  const h = new Date().getHours();
  return h < 12 ? "Good morning" : h < 18 ? "Good afternoon" : "Good evening";
});

function statOf(c: StudyCourse): CourseStat {
  const nc = c.next_class;
  const state = c.build?.state;
  return {
    total: c.lessons.length,
    done: c.lessons.filter((l) => l.status === "done").length,
    next: nc?.lesson?.title ?? "",
    nextPos: (nc?.lesson?.position ?? 0) + 1,
    started: nc?.started ?? null,
    at: nc?.at ?? null,
    complete: !!nc?.complete,
    building: state === "planning" || state === "lessons",
  };
}

const curStat = computed<CourseStat>(() =>
  course.value
    ? statOf(course.value)
    : {
        total: 0,
        done: 0,
        next: "",
        nextPos: 1,
        started: null,
        at: null,
        complete: false,
        building: false,
      }
);

const totals = computed(() => {
  let done = 0;
  let total = 0;
  for (const s of Object.values(stats)) {
    done += s.done;
    total += s.total;
  }
  return { done, total, pct: total ? Math.round((done / total) * 100) : 0 };
});

const inProgressCount = computed(
  () => Object.values(stats).filter((s) => !s.complete && s.total > 0).length
);

/** The class to pick up: one that's on now, else the soonest scheduled, else the first unfinished. */
const continueCourse = computed(() => {
  const open = library.value.courses
    .map((c) => ({ course: c, stat: stats[c.id] }))
    .filter((x) => x.stat && !x.stat.complete && x.stat.next);
  if (!open.length) return null;
  const on = open.find((x) => x.stat.started);
  if (on) return on;
  const timed = open
    .filter((x) => x.stat.at)
    .sort((a, b) => Date.parse(a.stat.at!) - Date.parse(b.stat.at!));
  return timed[0] ?? open.find((x) => x.stat.done > 0) ?? open[0];
});

const upcoming = computed(() =>
  library.value.courses
    .map((c) => ({ c, s: stats[c.id] }))
    .filter((x) => x.s && (x.s.at || x.s.started) && !x.s.complete)
    .sort(
      (a, b) =>
        Date.parse(a.s.started ?? a.s.at!) - Date.parse(b.s.started ?? b.s.at!)
    )
    .slice(0, 4)
    .map(({ c, s }) => {
      const d = new Date(s.started ?? s.at!);
      return {
        id: c.id,
        dow: d
          .toLocaleDateString(undefined, { weekday: "short" })
          .toUpperCase(),
        day: d.getDate(),
        title: `${c.title} · Lesson ${s.nextPos}`,
        detail: s.started
          ? "Class is on now"
          : `Live class · ${clockTime(s.at!)}`,
      };
    })
);

/** Lessons grouped by unit, in order. */
const units = computed(() => {
  const out: { name: string; index: number; lessons: StudyLessonRow[] }[] = [];
  for (const l of [...(course.value?.lessons ?? [])].sort(
    (a, b) => a.position - b.position
  )) {
    const name = l.unit?.trim() || "Lessons";
    let u = out[out.length - 1];
    if (!u || u.name !== name) {
      u = { name, index: out.length + 1, lessons: [] };
      out.push(u);
    }
    u.lessons.push(l);
  }
  return out;
});

const objectives = computed(() => {
  const seen = new Set<string>();
  const out: string[] = [];
  for (const l of course.value?.lessons ?? []) {
    const o = l.objectives?.[0];
    if (o && !seen.has(o)) {
      seen.add(o);
      out.push(o);
    }
    if (out.length >= 8) break;
  }
  return out;
});

const syllabusHtml = computed(() => {
  const md = course.value?.syllabus_text ?? "";
  if (!md.trim()) return "<p>Mavae is still writing the syllabus.</p>";
  return DOMPurify.sanitize(marked.parse(md, { async: false }) as string);
});

const quizzes = computed(() =>
  (course.value?.quizzes ?? []).filter((x) => x.kind !== "check")
);

const quizAttempts = computed(() =>
  (grades.value?.attempts ?? []).filter((a) => a.kind !== "check")
);

const quizAverage = computed(() => {
  const a = quizAttempts.value;
  if (!a.length) return "-";
  return percent(a.reduce((n, x) => n + score100(x.score), 0) / a.length);
});

const answeredCount = computed(
  () =>
    (quiz.value?.questions ?? []).filter((q) =>
      (responses.value[q.id] ?? "").trim()
    ).length
);

const openAssignments = computed(
  () => (course.value?.assignments ?? []).filter((a) => !graded[a.id]).length
);

const dueSoon = computed(() => {
  const open = (course.value?.assignments ?? []).filter((a) => !graded[a.id]);
  const dated = open
    .filter((a) => a.due_at)
    .sort((a, b) => Date.parse(a.due_at!) - Date.parse(b.due_at!));
  return dated[0] ?? open[0] ?? null;
});

const scheduleText = computed(() => {
  const s = course.value?.next_class?.schedule;
  if (!s || !s.days.length) return "";
  const days = s.days
    .map((d) => weekDays.find((w) => w.id === d)?.label ?? d)
    .join(", ");
  if (!s.time) return days;
  const [h, m] = s.time.split(":").map(Number);
  const t = new Date(2000, 0, 1, h, m).toLocaleTimeString(undefined, {
    hour: "numeric",
    minute: "2-digit",
  });
  return `${days} at ${t}`;
});

/** The lesson open in the reader (for highlighting it in the rail). */
const readerId = computed(
  () => lesson.value?.lesson.id ?? plan.value?.lesson.id ?? ""
);

// ------------------------------------------------------------------ helpers

const palette = [
  "#2f6fed",
  "#d9622b",
  "#1f7a4d",
  "#8e4ec6",
  "#0f7c90",
  "#b5345a",
  "#a8740a",
  "#3d4f7a",
];
function tint(id: string): string {
  let h = 0;
  for (const ch of id) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  return palette[h % palette.length];
}

function mono(title: string): string {
  const words = title.split(/\s+/).filter((w) => /^[\p{L}\p{N}]/u.test(w));
  const pick = words.filter(
    (w) => !/^(to|of|for|and|the|a|an|in|on)$/i.test(w)
  );
  const src = pick.length ? pick : words;
  return (
    src
      .slice(0, 2)
      .map((w) => w[0])
      .join("") || "?"
  ).toUpperCase();
}

function pct(s: CourseStat | undefined): number {
  if (!s || !s.total) return 0;
  return Math.round((s.done / s.total) * 100);
}

function kindOf(
  l: StudyLessonRow
): "done" | "next" | "retry" | "started" | "todo" {
  if (l.status === "done") return "done";
  if (course.value?.next_class?.lesson?.id === l.id) return "next";
  if (l.status === "reteach") return "retry";
  if (l.status === "started") return "started";
  return "todo";
}

function rubricPoints(a: StudyAssignment): number {
  return (a.rubric ?? []).reduce((n, r) => n + (Number(r.points) || 0), 0);
}

function score100(score: number | null | undefined): number {
  if (score == null) return 0;
  return Math.round(score <= 1 ? score * 100 : score);
}

// ------------------------------------------------------------------ actions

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

const showAddStudent = ref(false);
const studentName = ref("");
const studentEmail = ref("");

async function addStudent() {
  const courseId = course.value?.course.id;
  if (!courseId) return;
  const email = studentEmail.value.trim();
  const name = studentName.value.trim();
  const done = await run("enrol", () =>
    study.enrolStudent(courseId, email, name)
  );
  if (done?.enrolled) {
    notice.value = `${email} can now take this class.`;
    studentEmail.value = "";
    studentName.value = "";
    showAddStudent.value = false;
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
  void loadStats();
}

/** Progress for each class card (a few at a time, so a long list doesn't flood Mavae). */
async function loadStats() {
  const queue = library.value.courses.slice(0, 30).map((c) => c.id);
  const worker = async () => {
    for (let id = queue.shift(); id; id = queue.shift()) {
      const full = await study.course(id).catch(() => null);
      if (full) stats[id] = statOf(full);
    }
  };
  await Promise.all([worker(), worker(), worker(), worker()]);
}

function focusNew() {
  homeTab.value = "learning";
  void nextTick(() => {
    newBox.value?.scrollIntoView({ behavior: "smooth", block: "center" });
    subjectInput.value?.focus({ preventScroll: true });
  });
}

async function createCourse(framework?: "college" | "professional") {
  if (!form.subject && !form.materialId) return;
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
    form.subject = form.goals = form.materialId = "";
    frameworkAsk.value = null;
    showCourse(made);
    pane.value = "overview";
    void loadLibrary();
  }
}

// Lessons already being warmed up (slides written, her voice ready) since the page opened.
const warmed = new Set<string>();

/** Shows a class; while Mavae is still writing it, refreshes every 20 seconds. */
function showCourse(found: StudyCourse) {
  course.value = found;
  stats[found.course.id] = statOf(found);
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

async function openCourse(id: string): Promise<boolean> {
  const found = await run("open", () => study.course(id));
  if (!found) return false;
  showCourse(found);
  pane.value = "overview";
  window.scrollTo({ top: 0 });
  return true;
}

/** From the home hero: open the class, then go straight into class or the reading. */
async function startFromHome(id: string, how: "class" | "read") {
  if (!(await openCourse(id))) return;
  const next = course.value?.next_class?.lesson?.id;
  if (!next) return;
  if (how === "class") await startClass(next);
  else await startLesson(next);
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

function closeReader() {
  waitToken++;
  waiting.value = "";
  lesson.value = plan.value = checked.value = null;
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
    window.scrollTo({ top: 0 });
  }
}

async function openPane(id: Pane) {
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
    window.scrollTo({ top: 0 });
  }
}

/** A live class: Mavae teaches the lesson from her whiteboard (getting the slides ready first if needed). */
async function startClass(id: string) {
  const started = await untilReady("class", () => study.startClass(id));
  if (started) {
    plan.value = lesson.value = checked.value = null;
    scheduleOpen.value = false;
    pane.value = "overview";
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
  lesson.value = plan.value = null;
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
    if (course.value) {
      const fresh = await study
        .course(course.value.course.id)
        .catch(() => null);
      if (fresh) showCourse(fresh);
    }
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

async function openExam(id: string) {
  pane.value = "quizzes";
  await openQuiz(id);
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

/** Work to hand in as a file: uploaded now, or one already in Drive. */
const handIn = reactive<
  Record<string, { label: string; file?: File; path?: string }>
>({});
const handInTypes =
  ".pdf,.docx,.odt,.txt,.md,.csv,.json,.py,.js,.ts,.html,.css,.java,.c,.cpp,.cs,.go,.rs,.rb,.php,.sql,.sh,.ps1,.r,.swift,.kt,.tex";
const handInExt = new RegExp(
  `(${handInTypes
    .split(",")
    .map((e) => "\\" + e)
    .join("|")})$`,
  "i"
);

function chooseUpload(id: string, event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  if (!file) return;
  if (file.size > 25 * 1024 * 1024) {
    error.value = "That file is too large to hand in (25 MB at most).";
    return;
  }
  handIn[id] = { label: file.name, file };
}

const picker = ref<{
  assignmentId: string;
  dir: string;
  items: { name: string; path: string; isDir: boolean; size: number }[];
  loading: boolean;
  error: string;
} | null>(null);

function parentDir(dir: string): string {
  const parts = dir.split("/").filter(Boolean);
  parts.pop();
  return "/" + parts.join("/") + (parts.length ? "/" : "");
}

async function browse(dir: string) {
  if (!picker.value) return;
  picker.value.dir = dir.endsWith("/") ? dir : dir + "/";
  picker.value.loading = true;
  picker.value.error = "";
  try {
    const res = await fetchResource("/files" + picker.value.dir);
    picker.value.items = (res.items ?? [])
      .filter(
        (it) =>
          !it.name.startsWith(".") && (it.isDir || handInExt.test(it.name))
      )
      .map((it) => ({
        name: it.name,
        path: picker.value!.dir + it.name,
        isDir: it.isDir,
        size: it.size,
      }))
      .sort((a, b) =>
        a.isDir === b.isDir ? a.name.localeCompare(b.name) : a.isDir ? -1 : 1
      );
  } catch {
    picker.value.items = [];
    picker.value.error = "That folder couldn't be opened.";
  } finally {
    if (picker.value) picker.value.loading = false;
  }
}

function openPicker(id: string) {
  picker.value = {
    assignmentId: id,
    dir: "/",
    items: [],
    loading: true,
    error: "",
  };
  void browse("/");
}

function pickFile(path: string, name: string) {
  if (!picker.value) return;
  handIn[picker.value.assignmentId] = { label: name, path };
  picker.value = null;
}

/** "Mon, Dec 7, 7:00 PM". */
function dueText(value: string): string {
  const d = new Date(value);
  return Number.isNaN(d.getTime())
    ? ""
    : d.toLocaleString(undefined, {
        weekday: "short",
        month: "short",
        day: "numeric",
        hour: "numeric",
        minute: "2-digit",
      });
}

function sizeOf(bytes: number): string {
  if (!bytes) return "";
  if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} KB`;
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

async function submitAssignment(a: StudyAssignment) {
  if (!course.value) return;
  const title = course.value.course.title;
  const chosen = handIn[a.id];
  const result = await run("grade:" + a.id, () =>
    chosen
      ? study.submitFile(
          a.id,
          chosen.file ? { file: chosen.file } : { path: chosen.path! },
          title,
          a.title
        )
      : study.submitAssignment(
          a.id,
          work[a.id] ?? "",
          undefined,
          title,
          a.title
        )
  );
  if (result) {
    graded[a.id] = result;
    delete handIn[a.id];
  }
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

function bookChosen() {
  bookName.value = bookInput.value?.files?.[0]?.name ?? "";
}

const classInput = ref<HTMLInputElement | null>(null);
async function importChosen() {
  const file = classInput.value?.files?.[0];
  if (!file) return;
  if (file.size > 6 * 1024 * 1024) {
    error.value = "That class file is too large (6 MB at most).";
    return;
  }
  let pack: unknown;
  try {
    pack = JSON.parse(await file.text());
  } catch {
    error.value = "That file isn't a class file (it isn't valid JSON).";
    return;
  }
  const done = await run("upload", () => study.importClass(pack));
  if (classInput.value) classInput.value.value = "";
  if (done) {
    notice.value = `Added "${done.course.title}": ${done.lessons} lessons, ${done.exams} exams. Find it under My learning.`;
    await loadLibrary();
  }
}

async function uploadBook() {
  const file = bookInput.value?.files?.[0];
  if (!file) {
    bookInput.value?.click();
    return;
  }
  if (file.size > 250 * 1024 * 1024) {
    error.value = "That file is too large (250 MB at most).";
    return;
  }
  const added = await run("upload", () => study.upload(file, audience.value));
  if (added) {
    notice.value = `Added "${added.material.title}" to the library.`;
    if (bookInput.value) bookInput.value.value = "";
    bookName.value = "";
    await loadLibrary();
  }
}

function planFromBook(b: StudyBook) {
  form.materialId = b.id;
  form.subject = "";
  focusNew();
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
        reteach: "Try again",
        done: "Done",
      } as Record<string, string>
    )[s] ?? s
  );
}

function percent(score: number | null | undefined): string {
  return score == null ? "-" : `${score100(score)}%`;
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
/* Study: a course-site layout (home, class page, reader). Colours come from
   Drive's theme variables so light and dark both work. */
.sd {
  --sd-ink: var(--textSecondary, #1a2130);
  --sd-mut: var(--textPrimary, #5f6b7a);
  --sd-line: var(--borderPrimary, #e3e7ee);
  --sd-card: var(--surfacePrimary, #fff);
  --sd-soft: var(--surfaceSecondary, #eef1f6);
  --sd-acc: var(--accent, #2f6fed);
  --sd-acc-soft: var(--accent-soft, rgba(47, 111, 237, 0.1));
  --sd-ok: #1f8a55;
  --sd-ok-soft: rgba(48, 164, 108, 0.14);
  --sd-warn: #b4690e;
  --sd-warn-soft: rgba(245, 165, 36, 0.16);
  --sd-navy: #14213d;
  max-width: 1240px;
  margin: 0 auto;
  padding: 1.5rem 1.25rem 4rem;
  color: var(--sd-ink);
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}
.sd h1,
.sd h2,
.sd h3 {
  color: inherit;
}
.sd .material-icons {
  font-size: 1.15em;
  vertical-align: -0.2em;
}
.sd-muted {
  color: var(--sd-mut);
}
.sd-small {
  font-size: 0.85rem;
}
.sd-center {
  text-align: center;
}
.sd-grow {
  flex: 1;
  min-width: 0;
}
.sd-spacer {
  flex: 1;
}
.sd-sr {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
}
.sd-split {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.75rem;
  flex-wrap: wrap;
}
.sd-actions {
  display: flex;
  gap: 0.5rem;
  flex-wrap: wrap;
}
.sd-empty {
  padding: 2rem;
  text-align: center;
  color: var(--sd-mut);
  border: 1px dashed var(--sd-line);
  border-radius: 16px;
  margin: 0;
}
.sd code {
  font-size: 0.9em;
  background: var(--sd-soft);
  padding: 0.05em 0.35em;
  border-radius: 5px;
}

/* buttons */
.sd-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.35rem;
  height: 2.6rem;
  padding: 0 1.1rem;
  border-radius: 10px;
  border: 1px solid transparent;
  font: inherit;
  font-weight: 600;
  font-size: 0.92rem;
  cursor: pointer;
  white-space: nowrap;
  text-decoration: none;
  transition:
    background 0.15s,
    border-color 0.15s;
}
.sd-btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.sd-btn--sm {
  height: 2.2rem;
  padding: 0 0.85rem;
  font-size: 0.85rem;
}
.sd-btn--lg {
  height: 3rem;
  padding: 0 1.4rem;
  font-size: 0.98rem;
  font-weight: 700;
}
.sd-btn--primary {
  background: var(--sd-acc);
  color: #fff;
}
.sd-btn--primary:hover:not(:disabled) {
  background: var(--accent-hover, #2560d6);
}
.sd-btn--soft {
  background: var(--sd-card);
  border-color: var(--borderSecondary, #cfd6e0);
  color: var(--sd-ink);
}
.sd-btn--soft:hover:not(:disabled) {
  border-color: var(--sd-acc);
  color: var(--sd-acc);
}
.sd-btn--light {
  background: #fff;
  color: var(--sd-navy);
  font-weight: 700;
  height: 2.9rem;
}
.sd-btn--ghost-light {
  background: transparent;
  border-color: rgba(255, 255, 255, 0.35);
  color: #fff;
  height: 2.9rem;
}
.sd-btn--ghost-light:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.08);
}
.sd-linkbtn {
  background: none;
  border: 0;
  padding: 0;
  font: inherit;
  font-weight: 700;
  font-size: 0.9rem;
  color: var(--sd-acc);
  cursor: pointer;
  text-align: left;
  text-decoration: none;
}
.sd-linkbtn:disabled {
  opacity: 0.55;
}
.sd-icon {
  width: 2.2rem;
  height: 2.2rem;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  border: 0;
  background: none;
  color: var(--sd-mut);
  cursor: pointer;
}
.sd-icon:hover:not(:disabled) {
  background: var(--sd-soft);
  color: var(--sd-acc);
}
.sd-link {
  color: var(--sd-acc);
  font-weight: 700;
  font-size: 0.9rem;
  white-space: nowrap;
}
.sd-back {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  background: none;
  border: 0;
  padding: 0;
  font: inherit;
  font-weight: 600;
  font-size: 0.9rem;
  color: #9fb8ff;
  cursor: pointer;
}
.sd-back--dark {
  color: var(--sd-acc);
}

/* inputs */
.sd-input {
  width: 100%;
  box-sizing: border-box;
  height: 2.6rem;
  padding: 0 0.85rem;
  border: 1px solid var(--borderSecondary, #cfd6e0);
  border-radius: 10px;
  background: var(--sd-card);
  color: var(--sd-ink);
  font: inherit;
  font-size: 0.95rem;
}
textarea.sd-input {
  height: auto;
  padding: 0.65rem 0.85rem;
  line-height: 1.5;
  resize: vertical;
}
.sd-input:focus {
  outline: none;
  border-color: var(--sd-acc);
  box-shadow: 0 0 0 3px var(--sd-acc-soft);
}
.sd-input--lg {
  height: 3rem;
  font-size: 1rem;
}
.sd-input--chip {
  width: 9.5rem;
  height: 2.1rem;
  border-radius: 99px;
  font-size: 0.85rem;
}
.sd-input-row {
  display: flex;
  gap: 0.6rem;
  align-items: flex-end;
  flex-wrap: wrap;
}
.sd-field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  font-size: 0.85rem;
  font-weight: 600;
  color: var(--sd-mut);
}
.sd-check {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  font-size: 0.9rem;
}
.sd-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
  align-items: center;
}
.sd-chips-label {
  font-size: 0.8rem;
  color: var(--sd-mut);
  margin-right: 0.2rem;
}
.sd-chip {
  height: 2.1rem;
  padding: 0 0.85rem;
  border-radius: 99px;
  border: 1px solid var(--sd-line);
  background: var(--sd-card);
  color: var(--sd-ink);
  font: inherit;
  font-size: 0.85rem;
  cursor: pointer;
}
.sd-chip:hover {
  border-color: var(--sd-acc);
}
.sd-chip.on {
  border-color: var(--sd-acc);
  background: var(--sd-acc-soft);
  color: var(--sd-acc);
  font-weight: 600;
}
.sd-tag {
  display: inline-block;
  font-size: 0.78rem;
  font-weight: 600;
  padding: 0.25rem 0.6rem;
  border-radius: 99px;
  background: var(--sd-soft);
  color: var(--sd-mut);
}

/* toasts */
.sd-toast {
  display: flex;
  gap: 0.6rem;
  align-items: center;
  padding: 0.75rem 1rem;
  border-radius: 12px;
  font-size: 0.92rem;
}
.sd-toast span {
  flex: 1;
}
.sd-toast button {
  background: none;
  border: 0;
  color: inherit;
  cursor: pointer;
}
.sd-toast--error {
  background: var(--input-red, rgba(229, 72, 77, 0.12));
  color: var(--dark-red, #ce2c31);
}
.sd-toast--ok {
  background: var(--sd-ok-soft);
  color: var(--sd-ok);
}

/* hero + tiles */
.sd-hero-row {
  display: flex;
  flex-wrap: wrap;
  gap: 1.25rem;
}
.sd-hero {
  flex: 999 1 520px;
  min-width: 0;
  position: relative;
  overflow: hidden;
  background: var(--sd-navy);
  color: #fff;
  border-radius: 20px;
  padding: 2rem 2.2rem;
  display: flex;
  flex-direction: column;
  gap: 1rem;
}
.sd-hero-ring {
  position: absolute;
  right: -70px;
  top: -70px;
  width: 260px;
  height: 260px;
  border-radius: 50%;
  border: 40px solid rgba(91, 140, 255, 0.18);
  pointer-events: none;
}
.sd-hero h1 {
  margin: 0;
  font-size: 1.95rem;
  line-height: 1.2;
  font-weight: 800;
  max-width: 40rem;
  color: #fff;
}
.sd-hero-sub {
  margin: 0;
  color: #c9d4ee;
  line-height: 1.55;
  max-width: 36rem;
}
.sd-hero-sub code {
  background: rgba(255, 255, 255, 0.12);
  color: #fff;
}
.sd-hero-progress {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  flex-wrap: wrap;
  font-size: 0.85rem;
  color: #c9d4ee;
}
.sd-hero-actions {
  display: flex;
  gap: 0.75rem;
  flex-wrap: wrap;
  margin-top: 0.25rem;
}
.sd-eyebrow {
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.07em;
  text-transform: uppercase;
  color: #9fb8ff;
}
.sd-eyebrow--accent {
  color: var(--sd-acc);
}
.sd-tiles {
  flex: 1 1 280px;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.85rem;
}
.sd-tiles--row {
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
}
.sd-tile {
  background: var(--sd-card);
  border: 1px solid var(--sd-line);
  border-radius: 16px;
  padding: 1rem 1.1rem;
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}
.sd-tile span {
  font-size: 0.78rem;
  font-weight: 600;
  color: var(--sd-mut);
}
.sd-tile strong {
  font-size: 1.85rem;
  font-weight: 800;
  line-height: 1.2;
}
.sd-tile small {
  font-size: 0.78rem;
  color: var(--sd-mut);
}

/* progress bars */
.sd-bar {
  height: 6px;
  border-radius: 99px;
  background: var(--sd-soft);
  overflow: hidden;
}
.sd-bar span {
  display: block;
  height: 100%;
  background: var(--sd-acc);
  border-radius: 99px;
  transition: width 0.4s;
}
.sd-bar span.warn {
  background: #d08a16;
}
.sd-bar--hero {
  flex: 0 1 260px;
  height: 8px;
  background: rgba(255, 255, 255, 0.15);
}
.sd-bar--hero span {
  background: #5b8cff;
}

/* tabs */
.sd-tabs,
.sd-ctabs {
  display: flex;
  gap: 0.25rem;
  align-items: center;
  border-bottom: 1px solid var(--sd-line);
  flex-wrap: wrap;
}
.sd-tabs > button[role="tab"],
.sd-ctabs > button {
  height: 2.9rem;
  padding: 0 1rem;
  border: 0;
  border-bottom: 3px solid transparent;
  background: none;
  font: inherit;
  font-weight: 600;
  color: var(--sd-mut);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
}
.sd-tabs > button.on,
.sd-ctabs > button.on {
  color: var(--sd-acc);
  border-bottom-color: var(--sd-acc);
  font-weight: 700;
}
.sd-tabs > .sd-btn {
  margin-bottom: 0.4rem;
}
.sd-count {
  background: #f76b15;
  color: #fff;
  font-size: 0.7rem;
  font-weight: 700;
  padding: 0.1rem 0.45rem;
  border-radius: 99px;
}

/* section heads */
.sd-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 0.75rem;
  flex-wrap: wrap;
}
.sd-head h2 {
  margin: 0;
  font-size: 1.25rem;
}
.sd-head small {
  color: var(--sd-mut);
}
.sd-h2-tight {
  margin: 0;
  font-size: 1.15rem;
}

/* cards + grids */
.sd-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(270px, 1fr));
  gap: 1.1rem;
}
.sd-grid--small {
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
}
.sd-grid--books {
  grid-template-columns: repeat(auto-fill, minmax(190px, 1fr));
}
.sd-card {
  background: var(--sd-card);
  border: 1px solid var(--sd-line);
  border-radius: 16px;
  color: inherit;
  font: inherit;
  text-align: left;
  padding: 0;
  overflow: hidden;
}
button.sd-card {
  cursor: pointer;
  transition:
    transform 0.15s,
    box-shadow 0.15s,
    border-color 0.15s;
}
button.sd-card:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: var(--shadow-md, 0 6px 18px rgba(16, 24, 40, 0.08));
  border-color: var(--borderSecondary, #cfd6e0);
}
.sd-panel {
  background: var(--sd-card);
  border: 1px solid var(--sd-line);
  border-radius: 16px;
  padding: 1.25rem 1.35rem;
  display: flex;
  flex-direction: column;
  gap: 0.8rem;
}
.sd-panel h2,
.sd-panel h3 {
  margin: 0;
}
.sd-panel h3 {
  font-size: 1rem;
}
.sd-panel p {
  margin: 0;
}
.sd-skel {
  height: 15rem;
  background: linear-gradient(
    90deg,
    var(--sd-card),
    var(--sd-soft),
    var(--sd-card)
  );
  background-size: 200% 100%;
  animation: sd-shimmer 1.4s infinite;
}
.sd-skel--sm {
  height: 6rem;
}
@keyframes sd-shimmer {
  to {
    background-position: -200% 0;
  }
}

/* course cards */
.sd-course {
  display: flex;
  flex-direction: column;
}
.sd-cover {
  height: 7rem;
  position: relative;
  display: flex;
  align-items: flex-end;
  padding: 1rem;
  box-sizing: border-box;
}
.sd-chip-cover {
  position: absolute;
  top: 0.85rem;
  left: 1rem;
  font-size: 0.68rem;
  font-weight: 700;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  background: rgba(255, 255, 255, 0.92);
  color: #1a2130;
  padding: 0.25rem 0.6rem;
  border-radius: 99px;
}
.sd-mono {
  font-size: 2.5rem;
  font-weight: 800;
  color: rgba(255, 255, 255, 0.9);
  line-height: 1;
}
.sd-course-body {
  padding: 1rem 1.1rem 1.1rem;
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
  flex: 1;
}
.sd-course-title {
  font-size: 1.05rem;
  line-height: 1.3;
}
.sd-course-foot {
  margin-top: auto;
  padding-top: 0.75rem;
  border-top: 1px solid var(--sd-line);
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
}

/* new class + week */
.sd-row-wrap {
  display: flex;
  flex-wrap: wrap;
  gap: 1.25rem;
  align-items: flex-start;
}
.sd-new {
  flex: 999 1 520px;
  min-width: 0;
}
.sd-week {
  flex: 1 1 280px;
  gap: 0.25rem;
}
.sd-week h2 {
  margin-bottom: 0.5rem;
  font-size: 1.15rem;
}
.sd-week-row {
  display: flex;
  gap: 0.85rem;
  align-items: center;
  padding: 0.7rem 0.25rem;
  border: 0;
  border-bottom: 1px solid var(--sd-line);
  background: none;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.sd-week-row:last-child {
  border-bottom: 0;
}
.sd-week-row strong,
.sd-week-row small {
  display: block;
}
.sd-week-row strong {
  font-size: 0.92rem;
}
.sd-date {
  width: 2.8rem;
  text-align: center;
  flex: none;
}
.sd-date small {
  display: block;
  font-size: 0.68rem;
  font-weight: 700;
  color: var(--sd-mut);
}
.sd-date strong {
  display: block;
  font-size: 1.3rem;
  font-weight: 800;
}
.sd-choice {
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
  padding-top: 0.5rem;
}
.sd-choice-row {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 0.75rem;
}
.sd-choice-card {
  padding: 1rem;
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
}

/* library */
.sd-upload {
  padding: 1.1rem;
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
  border-style: dashed;
  align-items: stretch;
}
.sd-upload > .material-icons {
  font-size: 2rem;
  color: var(--sd-acc);
}
.sd-file {
  font-size: 0.8rem;
  max-width: 100%;
}
.sd-book {
  display: flex;
  flex-direction: column;
}
.sd-book-cover {
  aspect-ratio: 3 / 4;
  max-height: 15rem;
  padding: 1.1rem;
  color: #fff;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  gap: 0.3rem;
  box-shadow: inset 6px 0 0 rgba(0, 0, 0, 0.15);
}
.sd-book-cover strong {
  font-size: 1.05rem;
  line-height: 1.25;
  display: -webkit-box;
  -webkit-line-clamp: 4;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.sd-book-cover small {
  opacity: 0.85;
}
.sd-book-body {
  padding: 0.85rem 1rem 1rem;
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
  align-items: flex-start;
}

/* class banner */
.sd-banner {
  background: var(--sd-navy);
  color: #fff;
  border-radius: 20px 20px 0 0;
  padding: 1.5rem 2rem 0;
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}
.sd-banner--solo {
  border-radius: 20px;
}
.sd-banner-row {
  display: flex;
  flex-wrap: wrap;
  gap: 1.75rem;
  align-items: flex-end;
}
.sd-banner-text {
  flex: 999 1 480px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  padding-bottom: 1.5rem;
}
.sd-banner-text h1 {
  margin: 0;
  font-size: 2.1rem;
  font-weight: 800;
  line-height: 1.15;
  color: #fff;
}
.sd-banner-text p {
  margin: 0;
  color: #c9d4ee;
  line-height: 1.6;
  max-width: 44rem;
}
.sd-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
}
.sd-pill {
  font-size: 0.75rem;
  font-weight: 700;
  padding: 0.3rem 0.65rem;
  border-radius: 99px;
  background: rgba(91, 140, 255, 0.25);
  color: #d6e1ff;
}
.sd-pill--dim {
  background: rgba(255, 255, 255, 0.1);
  color: #dbe3f5;
}
.sd-banner-card {
  flex: 1 1 290px;
  background: var(--sd-card);
  color: var(--sd-ink);
  border-radius: 16px 16px 0 0;
  padding: 1.25rem;
  display: flex;
  flex-direction: column;
  gap: 0.7rem;
}
.sd-ring-row {
  display: flex;
  gap: 0.9rem;
  align-items: center;
}
.sd-ring-row strong,
.sd-ring-row small {
  display: block;
}
.sd-ring-bg {
  fill: none;
  stroke: var(--sd-soft);
  stroke-width: 7;
}
.sd-ring-fg {
  fill: none;
  stroke: var(--sd-acc);
  stroke-width: 7;
  stroke-linecap: round;
  transition: stroke-dasharray 0.4s;
}
.sd-ring-row text {
  font-size: 14px;
  font-weight: 800;
  fill: currentColor;
}
.sd-live {
  color: var(--sd-ok);
}
.sd-ctabs {
  margin-top: -1.5rem;
  background: var(--sd-card);
  border: 1px solid var(--sd-line);
  border-top: 0;
  border-radius: 0 0 16px 16px;
  padding: 0 1rem;
}

.sd-build {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  padding: 0.8rem 1rem;
  border-radius: 12px;
  background: var(--sd-acc-soft);
  font-size: 0.92rem;
  margin: 0;
}
.sd-spin {
  width: 1rem;
  height: 1rem;
  flex: none;
  border-radius: 50%;
  border: 2px solid var(--sd-acc);
  border-right-color: transparent;
  animation: sd-spin 0.8s linear infinite;
}
@keyframes sd-spin {
  to {
    transform: rotate(360deg);
  }
}

/* class layout */
.sd-layout {
  display: flex;
  flex-wrap: wrap;
  gap: 1.5rem;
  align-items: flex-start;
}
.sd-main {
  flex: 999 1 560px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1.1rem;
}
.sd-side {
  flex: 1 1 280px;
  display: flex;
  flex-direction: column;
  gap: 1rem;
}
.sd-side .sd-panel {
  gap: 0.6rem;
}
.sd-ask-head {
  display: flex;
  gap: 0.75rem;
  align-items: center;
}
.sd-ask-head strong,
.sd-ask-head small {
  display: block;
}
.sd-avatar {
  width: 2.4rem;
  height: 2.4rem;
  flex: none;
  border-radius: 50%;
  background: var(--sd-acc);
  color: #fff;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-weight: 800;
}
.sd-learn {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 0.55rem 1.5rem;
  font-size: 0.92rem;
  line-height: 1.45;
}
.sd-learn li {
  display: flex;
  gap: 0.5rem;
}
.sd-learn .material-icons,
.sd-objectives .material-icons {
  color: var(--sd-ok);
}

/* curriculum */
.sd-unit {
  background: var(--sd-card);
  border: 1px solid var(--sd-line);
  border-radius: 16px;
  overflow: hidden;
}
.sd-unit-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.75rem;
  padding: 0.9rem 1.2rem;
  background: var(--sd-soft);
}
.sd-unit-head .sd-eyebrow {
  color: var(--sd-mut);
  display: block;
}
.sd-unit-head strong {
  font-size: 1rem;
}
.sd-lrow {
  display: flex;
  align-items: center;
  gap: 0.85rem;
  padding: 0.7rem 1.2rem;
  border-top: 1px solid var(--sd-line);
}
.sd-lrow:hover {
  background: var(--hover, rgba(17, 24, 39, 0.03));
}
.sd-lrow-main {
  flex: 1;
  min-width: 0;
  background: none;
  border: 0;
  padding: 0.2rem 0;
  text-align: left;
  font: inherit;
  color: inherit;
  cursor: pointer;
}
.sd-lrow-main strong,
.sd-lrow-main small {
  display: block;
}
.sd-lrow-main small {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-top: 0.1rem;
}
.sd-lrow-actions {
  display: flex;
  align-items: center;
  gap: 0.15rem;
}
.sd-dot {
  width: 1.75rem;
  height: 1.75rem;
  flex: none;
  border-radius: 50%;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 0.78rem;
  font-weight: 700;
  background: var(--sd-soft);
  color: var(--sd-mut);
}
.sd-dot .material-icons {
  font-size: 1rem;
  vertical-align: 0;
}
.sd-dot--done {
  background: var(--sd-ok-soft);
  color: var(--sd-ok);
}
.sd-dot--next {
  background: var(--sd-acc);
  color: #fff;
}
.sd-dot--retry {
  background: var(--sd-warn-soft);
  color: var(--sd-warn);
}
.sd-dot--started {
  background: var(--sd-acc-soft);
  color: var(--sd-acc);
}
.sd-status {
  font-size: 0.75rem;
  font-weight: 700;
  padding: 0.25rem 0.6rem;
  border-radius: 99px;
  background: var(--sd-soft);
  color: var(--sd-mut);
  white-space: nowrap;
}
.sd-status--done {
  background: var(--sd-ok-soft);
  color: var(--sd-ok);
}
.sd-status--next,
.sd-status--started {
  background: var(--sd-acc-soft);
  color: var(--sd-acc);
}
.sd-status--retry {
  background: var(--sd-warn-soft);
  color: var(--sd-warn);
}

/* reader */
.sd-reader {
  display: flex;
  gap: 1.5rem;
  align-items: flex-start;
  flex-wrap: wrap;
}
.sd-rail {
  flex: 1 1 250px;
  max-width: 300px;
  background: var(--sd-card);
  border: 1px solid var(--sd-line);
  border-radius: 16px;
  padding: 0.5rem 0 0.75rem;
  position: sticky;
  top: calc(var(--header-height, 64px) + 1rem);
  max-height: calc(100vh - var(--header-height, 64px) - 2rem);
  overflow-y: auto;
}
.sd-rail-head {
  padding: 0.6rem 1rem 0.4rem;
}
.sd-rail-unit {
  padding: 0.9rem 1rem 0.35rem;
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--sd-mut);
}
.sd-rail-item {
  width: 100%;
  display: flex;
  gap: 0.7rem;
  align-items: center;
  padding: 0.6rem 1rem;
  border: 0;
  border-left: 3px solid transparent;
  background: none;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.sd-rail-item:hover:not(:disabled) {
  background: var(--hover, rgba(17, 24, 39, 0.04));
}
.sd-rail-item.on {
  background: var(--sd-acc-soft);
  border-left-color: var(--sd-acc);
}
.sd-rail-item.on .sd-rail-title {
  font-weight: 700;
}
.sd-rail-title {
  display: block;
  font-size: 0.88rem;
  line-height: 1.3;
}
.sd-rail-item small {
  font-size: 0.75rem;
}
.sd-read {
  flex: 999 1 520px;
  min-width: 0;
  max-width: 46rem;
  display: flex;
  flex-direction: column;
  gap: 1.1rem;
}
.sd-read > h1 {
  margin: 0;
  font-size: 2rem;
  font-weight: 800;
  line-height: 1.2;
}
.sd-read > h2 {
  margin: 0.6rem 0 0;
  font-size: 1.35rem;
}
.sd-read-tools {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  flex-wrap: wrap;
}
.sd-objectives {
  background: var(--sd-card);
  border: 1px solid var(--sd-line);
  border-radius: 14px;
  padding: 1rem 1.2rem;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
.sd-objectives ul {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}
.sd-objectives li {
  display: flex;
  gap: 0.5rem;
  line-height: 1.45;
}
.sd-code {
  display: inline-block;
  font-family: ui-monospace, Menlo, monospace;
  font-size: 0.78rem;
  padding: 0.05rem 0.4rem;
  margin-right: 0.3rem;
  border-radius: 5px;
  background: var(--sd-soft);
  color: var(--sd-ink);
}
.sd-lead {
  margin: 0;
  font-size: 1.15rem;
  line-height: 1.6;
  font-weight: 600;
}
.sd-body {
  margin: 0;
  font-size: 1.02rem;
  line-height: 1.75;
  white-space: pre-wrap;
}
.sd-example {
  background: var(--sd-warn-soft);
  border-radius: 12px;
  padding: 0.85rem 1.1rem;
  line-height: 1.6;
  white-space: pre-wrap;
}
.sd-callout {
  background: var(--sd-acc-soft);
  border-radius: 14px;
  padding: 1rem 1.2rem;
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
}
.sd-callout--sum {
  background: var(--sd-ok-soft);
}
.sd-sources {
  font-size: 0.88rem;
  color: var(--sd-mut);
}
.sd-sources summary {
  cursor: pointer;
  font-weight: 600;
}
.sd-sources a {
  word-break: break-all;
}
.sd-ask .sd-input-row {
  align-items: stretch;
}
.sd-qa {
  border-top: 1px solid var(--sd-line);
  padding-top: 0.75rem;
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
}
.sd-qa-q {
  font-weight: 600;
  margin: 0;
}
.sd-qa-a {
  margin: 0;
  line-height: 1.65;
  white-space: pre-wrap;
}
.sd-result {
  display: flex;
  gap: 1rem;
  align-items: center;
  border-radius: 14px;
  padding: 1rem 1.2rem;
}
.sd-result p {
  margin: 0 0 0.5rem;
}
.sd-result--ok {
  background: var(--sd-ok-soft);
}
.sd-result--warn {
  background: var(--sd-warn-soft);
}
.sd-score {
  font-size: 2rem;
  font-weight: 800;
  line-height: 1;
}
.sd-score small {
  font-size: 1rem;
  color: var(--sd-mut);
}

/* plan */
.sd-plan-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 1rem;
}
.sd-plan-grid--3 {
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
}
.sd-list {
  margin: 0;
  padding-left: 1.1rem;
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  line-height: 1.5;
  font-size: 0.93rem;
}
.sd-label {
  font-size: 0.78rem;
  font-weight: 700;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: var(--sd-mut);
}
.sd-timeline {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.sd-timeline li {
  display: flex;
  gap: 1rem;
  padding: 0.7rem 0;
  border-top: 1px solid var(--sd-line);
}
.sd-timeline li:first-child {
  border-top: 0;
}
.sd-timeline p {
  margin: 0.2rem 0 0;
  line-height: 1.55;
  font-size: 0.93rem;
}
.sd-tl-min {
  flex: none;
  width: 4rem;
  font-size: 0.8rem;
  font-weight: 700;
  color: var(--sd-acc);
  padding-top: 0.15rem;
}
.sd-table-wrap {
  overflow-x: auto;
}
.sd-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.88rem;
}
.sd-table th,
.sd-table td {
  border-bottom: 1px solid var(--sd-line);
  padding: 0.55rem 0.6rem;
  text-align: left;
  vertical-align: top;
}
.sd-table thead th {
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--sd-mut);
  background: var(--sd-soft);
}

/* quizzes, grades */
.sd-quiz {
  padding: 1.1rem;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  align-items: flex-start;
}
.sd-quiz .material-icons {
  font-size: 1.6rem;
  color: var(--sd-acc);
}
.sd-mastery {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}
.sd-grade-row {
  display: flex;
  gap: 0.7rem;
  align-items: center;
  padding: 0.55rem 0;
  border-top: 1px solid var(--sd-line);
  font-size: 0.92rem;
}
.sd-grade-row:first-of-type {
  border-top: 0;
}
.sd-grade-row .material-icons {
  color: var(--sd-mut);
}
.sd-report {
  flex-direction: row;
  gap: 1.2rem;
  align-items: flex-start;
}
.sd-report-grade {
  width: 3.5rem;
  height: 3.5rem;
  flex: none;
  border-radius: 14px;
  background: var(--sd-acc-soft);
  color: var(--sd-acc);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.6rem;
  font-weight: 800;
}
.sd-report p {
  margin: 0.35rem 0 0;
  line-height: 1.55;
}

/* schedule */
.sd-schedule {
  display: flex;
  flex-direction: column;
  gap: 0.7rem;
  border-top: 1px solid var(--sd-line);
  padding-top: 0.8rem;
}
.sd-days {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
}
.sd-days label {
  position: relative;
  padding: 0.35rem 0.6rem;
  border: 1px solid var(--sd-line);
  border-radius: 8px;
  font-size: 0.82rem;
  cursor: pointer;
}
.sd-days label.on {
  border-color: var(--sd-acc);
  background: var(--sd-acc-soft);
  color: var(--sd-acc);
  font-weight: 600;
}
.sd-days input {
  position: absolute;
  opacity: 0;
  pointer-events: none;
}
.sd-days label:focus-within {
  box-shadow: 0 0 0 3px var(--sd-acc-soft);
}

/* rendered syllabus */
.sd-md {
  line-height: 1.7;
  font-size: 0.98rem;
}
.sd-md :deep(h1) {
  font-size: 1.6rem;
  margin: 0 0 0.6rem;
}
.sd-md :deep(h2) {
  font-size: 1.2rem;
  margin: 1.6rem 0 0.5rem;
  padding-bottom: 0.3rem;
  border-bottom: 1px solid var(--sd-line);
}
.sd-md :deep(h3) {
  font-size: 1.02rem;
  margin: 1.2rem 0 0.4rem;
}
.sd-md :deep(table) {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.9rem;
  display: block;
  overflow-x: auto;
}
.sd-md :deep(th),
.sd-md :deep(td) {
  border-bottom: 1px solid var(--sd-line);
  padding: 0.45rem 0.6rem;
  text-align: left;
}
.sd-md :deep(ul),
.sd-md :deep(ol) {
  padding-left: 1.3rem;
}

.sd-handin {
  display: flex;
  gap: 0.6rem;
  align-items: center;
  padding: 0.55rem 0.8rem;
  border-radius: 10px;
  background: var(--sd-acc-soft);
}
.sd-handin small {
  display: block;
}
.sd-modal {
  position: fixed;
  inset: 0;
  z-index: 10000;
  background: rgba(10, 15, 25, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1rem;
}
.sd-modal-card {
  width: min(560px, 100%);
  max-height: min(640px, 90vh);
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  background: var(--sd-card);
  color: var(--sd-ink);
  border-radius: 16px;
  padding: 1.25rem;
  box-shadow: var(--shadow-lg, 0 20px 50px rgba(0, 0, 0, 0.25));
}
.sd-crumbs {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}
.sd-pick-list {
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  border: 1px solid var(--sd-line);
  border-radius: 12px;
}
.sd-pick {
  display: flex;
  gap: 0.7rem;
  align-items: center;
  padding: 0.65rem 0.9rem;
  border: 0;
  border-bottom: 1px solid var(--sd-line);
  background: none;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.sd-pick:last-child {
  border-bottom: 0;
}
.sd-pick:hover {
  background: var(--hover, rgba(17, 24, 39, 0.04));
}
.sd-pick .material-icons {
  color: var(--sd-mut);
}

.sd-addstudent {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
.sd-addstudent input {
  padding: 0.6rem 0.75rem;
  border: 1px solid var(--sd-line);
  border-radius: 10px;
  background: var(--sd-card);
  color: inherit;
  font: inherit;
  min-height: 44px;
}

@media (max-width: 720px) {
  .sd {
    padding: 1rem 0.75rem 3rem;
  }
  .sd-hero,
  .sd-banner {
    padding-left: 1.25rem;
    padding-right: 1.25rem;
  }
  .sd-hero h1 {
    font-size: 1.5rem;
  }
  .sd-banner-text h1 {
    font-size: 1.6rem;
  }
  .sd-rail {
    position: static;
    max-width: none;
    max-height: 16rem;
  }
  .sd-lrow {
    flex-wrap: wrap;
  }
  .sd-lrow-actions {
    width: 100%;
    justify-content: flex-end;
  }
  /* Phone reading: lesson first, lesson list underneath. */
  .sd-reader {
    gap: 1rem;
  }
  .sd-read {
    order: 1;
    flex-basis: 100%;
    max-width: 100%;
  }
  .sd-rail {
    order: 2;
    flex-basis: 100%;
    max-height: 14rem;
  }
  .sd-read > h1 {
    font-size: 1.5rem;
  }
  .sd-md {
    font-size: 1.05rem;
    line-height: 1.75;
    overflow-wrap: anywhere;
  }
  .sd-md :deep(pre) {
    overflow-x: auto;
    max-width: 100%;
  }
  .sd-md :deep(img) {
    max-width: 100%;
    height: auto;
  }
  .sd-rail-item,
  .sd-back {
    min-height: 44px;
  }
}
</style>
