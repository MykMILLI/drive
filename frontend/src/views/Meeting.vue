<template>
  <div class="mt-root" :data-t="theme">
    <header-bar showMenu />

    <div v-if="loading" class="empty"><div class="spinner"><div class="bounce1"></div><div class="bounce2"></div><div class="bounce3"></div></div></div>

    <div v-else-if="!m" class="empty">
      <h2>Meeting not found</h2>
      <router-link class="btn" to="/meetings">Back to meetings</router-link>
    </div>

    <div v-else class="wrap">
      <!-- top bar -->
      <div class="top">
        <router-link to="/meetings" class="btn" aria-label="All meetings">←</router-link>
        <div>
          <h1><input :value="m.title" type="text" aria-label="Meeting name" style="font: inherit; background: transparent; border: 0; padding: 0; min-height: 0; width: min(520px, 70vw)" @change="rename" /></h1>
          <div class="sub">{{ m.date }}<span v-if="m.minutes"> · {{ m.minutes }} min</span><span v-if="m.audience"> · {{ m.audience }}</span></div>
        </div>
        <span class="sp"></span>
        <div class="prog">
          <span>{{ prog.done }}/{{ prog.total }} covered</span>
          <div class="bar"><i :style="{ width: pct + '%' }"></i></div>
        </div>
        <div class="seg" role="tablist">
          <button v-for="t in tabs" :key="t.id" :class="{ on: tab === t.id }" role="tab" :aria-selected="tab === t.id" type="button" @click="setTab(t.id)">{{ t.label }}</button>
        </div>
        <div class="seg" aria-label="Theme">
          <button v-for="t in themes" :key="t.id" :class="{ on: theme === t.id }" type="button" @click="setTheme(t.id)">{{ t.label }}</button>
        </div>
        <button class="btn mav" type="button" @click="toggleMav">Mavae</button>
      </div>

      <div class="layout">
        <div class="main">
          <!-- RUN -->
          <div v-if="tab === 'run'" class="run">
            <div class="list">
              <div class="seg" role="group" aria-label="Sort the runner" style="margin-bottom: 8px">
                <button :class="{ on: runBy === 'priority' }" type="button" @click="runBy = 'priority'">By priority</button>
                <button :class="{ on: runBy === 'section' }" type="button" @click="runBy = 'section'">By section</button>
              </div>
              <template v-for="g in groups" :key="g.id">
                <div class="sec"><span>{{ g.label }}</span><span>{{ g.items.filter((i) => i.done).length }}/{{ g.items.length }}</span></div>
                <div v-for="it in g.items" :key="it.id" class="row" :class="{ sel: cur && cur.id === it.id, dn: it.done }" role="button" tabindex="0" @click="select(it.id)" @keydown.enter="select(it.id)">
                  <button class="ck" :class="{ on: it.done, lock: !it.done && !!why(it), shake: shaking === it.id }" type="button" :aria-pressed="it.done" :aria-label="it.done ? 'Mark not covered' : 'Mark covered'" @click.stop="tap(it.id)">{{ it.done ? "✓" : "" }}</button>
                  <span class="dot" :style="{ background: `var(--p${it.priority})` }" :title="PRIORITY_LABEL[it.priority]"></span>
                  <span class="t">{{ it.name }}</span>
                  <span v-if="it.links.length" class="badge" :title="`${it.links.length} attached`">📎 {{ it.links.length }}</span>
                  <span v-if="openQs(it).length" class="badge">? {{ openQs(it).length }}</span>
                  <span v-if="it.needsFollowup" class="badge f">F/U</span>
                </div>
              </template>
              <form class="panel" style="margin-top: 10px; display: grid; gap: 8px" @submit.prevent="addItem">
                <div class="small">Add a point</div>
                <input v-model="draft.name" type="text" placeholder="What to cover" aria-label="What to cover" />
                <div class="form" style="grid-template-columns: 1fr 1fr auto">
                  <input v-model="draft.office" type="text" placeholder="Office" aria-label="Office" />
                  <select v-model="draft.priority" aria-label="Priority">
                    <option v-for="p in priorities" :key="p" :value="p">{{ PRIORITY_LABEL[p] }}</option>
                  </select>
                  <button class="btn" type="submit">Add</button>
                </div>
              </form>
              <div class="panel" style="margin-top: 10px; display: grid; gap: 8px">
                <div class="small">Meeting materials: links, documents and videos for the whole meeting</div>
                <link-list :links="m.links" empty="Nothing attached to the meeting yet." @add="(u, n, k) => apply(addMeetingLink(m!, u, n, k))" @remove="(id) => apply(removeMeetingLink(m!, id))" />
              </div>
            </div>

            <div v-if="cur" class="det">
              <div style="display: flex; gap: 12px; align-items: flex-start; flex-wrap: wrap">
                <div style="flex: 1; min-width: 0">
                  <h2>{{ cur.name }}</h2>
                  <div class="tk" style="margin-top: 6px">
                    <span class="chip"><span class="dot" :style="{ background: `var(--p${cur.priority})` }"></span>{{ PRIORITY_LABEL[cur.priority] }}</span>
                    <span v-if="cur.office" class="chip">{{ cur.office }}</span>
                    <span v-if="cur.due" class="chip">Due {{ cur.due }}</span>
                    <span v-if="cur.status" class="chip">{{ cur.status }}</span>
                  </div>
                </div>
                <button class="btn" type="button" @click="editing = !editing">{{ editing ? "Close editor" : "Edit" }}</button>
                <button class="btn" :class="{ pri: !cur.done && !why(cur) }" type="button" :disabled="!cur.done && !!why(cur)" @click="tap(cur.id)">{{ cur.done ? "Reopen" : "Cross off" }}</button>
              </div>
              <item-editor v-if="editing" :item="cur" @update="changeItem" @remove="dropItem(cur.id)" @done="editing = false" @add-link="(u, n, k) => m && apply(addItemLink(m, cur!.id, u, n, k))" @remove-link="(id) => m && apply(removeItemLink(m, cur!.id, id))" />
              <template v-if="!editing">
              <div v-if="why(cur) && !cur.done" class="why" :class="{ shake: shaking === cur.id }">{{ why(cur) }}</div>
              <div v-if="cur.roadblock" class="q" style="border-left: 5px solid var(--warn)"><h3>ROADBLOCK</h3><div>{{ cur.roadblock }}</div></div>

              <div v-if="cur.links.length || m.links.length" class="q">
                <h3>MATERIALS</h3>
                <link-list :links="[...cur.links, ...m.links]" hide-empty :editable="false" />
              </div>

              <div v-if="cur.lines.length">
                <h3 style="margin-bottom: 8px">WHAT I'LL SAY</h3>
                <ul class="beats">
                  <li v-for="(l, i) in cur.lines" :key="i">
                    <button class="beat" :class="{ dn: l.d, cur: nextLine === i }" type="button" @click="tick(cur.id, i)">
                      <span class="n">{{ l.d ? "✓" : i + 1 }}</span><span>{{ l.t }}</span>
                    </button>
                  </li>
                </ul>
              </div>

              <div v-for="q in cur.questions" :key="q.id" class="q">
                <b>{{ q.text }}</b>
                <div v-if="q.answer" class="saved"><span>Saved: {{ q.answer }}</span><button class="btn" type="button" @click="reopen(cur.id, q.id)">Change</button></div>
                <template v-else>
                  <label v-for="o in q.options" :key="o.t" class="opt" :class="{ sel: picks[cur.id + q.id] === o.t }">
                    <input type="radio" :name="cur.id + q.id" :value="o.t" v-model="picks[cur.id + q.id]" />
                    <span>{{ o.t }}<span v-if="o.fu" class="small"> · needs a follow-up</span></span>
                  </label>
                  <div><button class="btn pri" type="button" :disabled="!picks[cur.id + q.id]" @click="save(cur.id, q.id)">Save answer</button></div>
                </template>
              </div>

              <div class="q">
                <h3>FOLLOW-UP</h3>
                <label class="opt" style="min-height: 40px">
                  <input type="checkbox" :checked="cur.needsFollowup" @change="setFollowup(cur.id, ($event.target as HTMLInputElement).checked)" />
                  <span>This needs a follow-up</span>
                </label>
                <div v-for="f in followUpsFor(m, cur.id)" :key="f.id" class="fu" :class="{ un: !f.owner }">
                  <span style="flex: 1; min-width: 0">{{ f.text }} <span class="o">· {{ f.owner || "no owner yet" }}</span><span v-if="f.due" class="small"> · by {{ f.due }}</span><span v-if="f.place" class="small"> · at {{ f.place }}<template v-if="f.date"> on {{ f.date }}<template v-if="f.time"> {{ f.time }}</template></template></span><span v-if="f.calendar" class="badge f"> Family calendar</span></span>
                  <button class="btn" type="button" @click="dropFollowUp(f.id)">Remove</button>
                </div>
                <div v-if="cur.needsFollowup" class="form" style="grid-template-columns: 1fr 1fr 1fr auto">
                  <input v-model="fu.text" type="text" placeholder="What needs to happen" aria-label="Follow-up" />
                  <input v-model="fu.owner" type="text" placeholder="Who owns it" aria-label="Owner" />
                  <input v-model="fu.due" type="text" placeholder="By when" aria-label="Due" />
                  <button class="btn" type="button" :disabled="!fu.text.trim() || !fu.owner.trim()" @click="addFu(cur.id)">Add</button>
                </div>
                <div v-if="cur.needsFollowup" class="form" style="grid-template-columns: 2fr 1fr 1fr">
                  <input v-model="fu.place" type="text" placeholder="Somewhere to go? (optional)" aria-label="Place" />
                  <input v-model="fu.date" type="date" aria-label="Date" />
                  <input v-model="fu.time" type="time" aria-label="Time" />
                </div>
                <label v-if="cur.needsFollowup && fu.place.trim() && fu.date" class="opt" style="min-height: 40px">
                  <input v-model="fu.calendar" type="checkbox" />
                  <span>Show on the family calendar (the whole family will see it)</span>
                </label>
              </div>
              </template>
            </div>
            <div v-else class="det empty"><h2>Nothing to cover yet</h2><div class="small">Add a point on the left, or pick a project when you create the meeting.</div></div>
          </div>

          <!-- QUICK SHEET -->
          <div v-else-if="tab === 'sheet'" class="sheet">
            <div style="display: flex; gap: 10px; flex-wrap: wrap; align-items: center">
              <div class="seg">
                <button :class="{ on: group === 'office' }" type="button" @click="group = 'office'">By office</button>
                <button :class="{ on: group === 'priority' }" type="button" @click="group = 'priority'">By priority</button>
              </div>
              <button class="btn" :class="{ pri: must }" type="button" @click="must = !must">Must-cover only</button>
              <span class="small">Tap to cross off. Same rules as the runner.</span>
            </div>
            <template v-for="g in sheet" :key="g.label">
              <div class="g"><span>{{ g.label }}</span><span class="small">{{ g.items.filter((i) => i.done).length }}/{{ g.items.length }}</span></div>
              <div v-for="it in g.items" :key="it.id" class="sr" :class="{ dn: it.done }">
                <button class="ck" :class="{ on: it.done, lock: !it.done && !!why(it), shake: shaking === it.id }" type="button" :aria-pressed="it.done" @click="tap(it.id)">{{ it.done ? "✓" : "" }}</button>
                <div class="b">
                  <div class="h"><span class="nm">{{ it.name }}</span>
                    <span class="chip"><span class="dot" :style="{ background: `var(--p${it.priority})` }"></span>{{ PRIORITY_LABEL[it.priority] }}</span>
                    <span v-if="group === 'priority' && it.office" class="chip">{{ it.office }}</span>
                    <span v-if="it.due" class="chip">{{ it.due }}</span>
                    <span v-if="openQs(it).length" class="badge">? {{ openQs(it).length }}</span>
                  </div>
                  <ul v-if="it.lines.length"><li v-for="(l, i) in it.lines" :key="i">{{ l.t }}</li></ul>
                  <div v-if="why(it) && shaking === it.id" class="why">{{ why(it) }}</div>
                </div>
              </div>
            </template>
            <div v-if="!sheet.length" class="empty small">Nothing to show.</div>
          </div>

          <!-- DASHBOARD -->
          <div v-else-if="tab === 'dash'" class="dash" :class="{ big }">
            <div class="dtop">
              <svg class="ring" viewBox="0 0 100 100" role="img" :aria-label="`${pct}% covered`">
                <circle cx="50" cy="50" r="40" fill="none" stroke="var(--line)" stroke-width="10" />
                <circle cx="50" cy="50" r="40" fill="none" stroke="var(--acc)" stroke-width="10" stroke-linecap="round" :stroke-dasharray="`${(pct / 100) * 251.3} 251.3`" transform="rotate(-90 50 50)" />
                <text x="50" y="56" text-anchor="middle" font-size="22" font-weight="800">{{ pct }}%</text>
              </svg>
              <div class="strip">
                <h3>OPEN QUESTIONS</h3>
                <ul v-if="questionList.length"><li v-for="q in questionList" :key="q.id">{{ q.text }}</li></ul>
                <div v-else class="small">None open.</div>
              </div>
              <div class="strip">
                <h3>FOLLOW-UPS</h3>
                <ul v-if="openFollowUps.length"><li v-for="f in openFollowUps" :key="f.id">{{ f.text }} <span class="small">· {{ f.owner }}</span></li></ul>
                <div v-else class="small">None yet.</div>
              </div>
              <button class="btn" type="button" @click="big = !big">{{ big ? "Smaller text" : "Bigger text" }}</button>
            </div>
            <div class="grid">
              <div class="ch h0"></div>
              <div v-for="c in columns" :key="c.id" class="ch"><span class="dot" :style="{ background: `var(--p${c.id === 'X' ? 'L' : c.id})` }"></span>{{ c.label.toUpperCase() }}</div>
              <template v-for="r in rows" :key="r.office">
                <div class="oh">{{ r.office }}</div>
                <div v-for="c in columns" :key="c.id" class="cell">
                  <div v-for="it in r.cells[c.id]" :key="it.id" class="dc" :class="{ dn: it.done, open: openCard === it.id }" :style="{ '--pc': `var(--p${it.priority})` }" role="button" tabindex="0" @click="openCard = openCard === it.id ? '' : it.id" @keydown.enter="openCard = openCard === it.id ? '' : it.id">
                    <span class="nm">{{ it.name }}</span>
                    <span class="mt"><span v-if="it.due">{{ it.due }}</span><span v-if="openQs(it).length" class="badge">? {{ openQs(it).length }}</span><span v-if="it.done" class="badge f">Done</span></span>
                    <div class="xp"><div>
                      <ul><li v-for="(l, i) in it.lines" :key="i">{{ l.t }}</li></ul>
                      <button class="btn" type="button" @click.stop="tap(it.id)">{{ it.done ? "Reopen" : "Cross off" }}</button>
                      <div v-if="why(it) && shaking === it.id" class="why">{{ why(it) }}</div>
                    </div></div>
                  </div>
                </div>
              </template>
            </div>
            <div v-for="g in others" :key="g.label" class="strip">
              <h3>{{ g.label }}</h3>
              <ul><li v-for="it in g.items" :key="it.id"><b>{{ it.name }}</b><span v-for="(l, i) in it.lines" :key="i" class="small"> · {{ l.t }}</span></li></ul>
            </div>
          </div>

          <!-- FOLLOW-UPS and RECAP -->
          <div v-else class="det" style="max-width: 900px">
            <div class="panel">
              <h3 style="margin-bottom: 8px">FOLLOW-UPS</h3>
              <div v-if="!m.followups.length" class="small">None yet.</div>
              <div v-for="f in m.followups" :key="f.id" class="fu" :class="{ un: !f.owner }">
                <button class="ck" :class="{ on: f.done }" type="button" :aria-pressed="f.done" @click="flipFollowUp(f.id)">{{ f.done ? "✓" : "" }}</button>
                <span style="flex: 1; min-width: 0"><b>{{ f.text }}</b> <span class="o">· {{ f.owner || "no owner yet" }}</span><span v-if="f.due" class="small"> · by {{ f.due }}</span><span v-if="f.from" class="small"> · {{ f.from }}</span></span>
              </div>
            </div>
            <div v-if="m.followups.length || m.items.some((i) => i.needsFollowup)" class="panel">
              <h3 style="margin-bottom: 8px">TURN THEM INTO PROJECT WORK</h3>
              <div class="small" style="margin-bottom: 8px">Open follow-ups become tasks, grouped under the point they came from. Doing it twice never adds the same task again.</div>
              <div style="display: flex; gap: 8px; flex-wrap: wrap; align-items: center">
                <button class="btn pri" type="button" :disabled="busy" @click="makeProject">Make a project from these</button>
                <select v-model="targetProject" aria-label="Existing project">
                  <option value="">Add to an existing project…</option>
                  <option v-for="p in projects.items" :key="p.id" :value="p.id">{{ p.name }}</option>
                </select>
                <button class="btn" type="button" :disabled="busy || !targetProject" @click="addToProject">Add</button>
              </div>
              <div v-if="projectNote" class="small" style="margin-top: 8px" role="status">{{ projectNote }}</div>
            </div>
            <div class="panel">
              <h3 style="margin-bottom: 8px">WHO GETS THE RECAP</h3>
              <recipient-picker :model-value="m.recipients" :contacts="store.contacts" @update:model-value="setRecipients" @update:contacts="saveBook" />
            </div>
            <div class="panel">
              <h3 style="margin-bottom: 8px">RECAP</h3>
              <pre class="recap">{{ recap.body }}</pre>
              <div style="display: flex; gap: 8px; flex-wrap: wrap; margin-top: 10px">
                <a v-if="m.recipients.length" class="btn pri" :href="mailto" @click="remember">Email recap</a>
                <button class="btn" type="button" @click="copyRecap">{{ copied ? "Copied" : "Copy recap" }}</button>
                <button class="btn" type="button" @click="finish">{{ m.status === "done" ? "Reopen meeting" : "Mark meeting done" }}</button>
                <button v-if="project" class="btn" type="button" @click="refresh">Refresh from project</button>
                <button class="btn" :class="{ pri: armDelete }" type="button" @click="del">{{ armDelete ? "Click again to delete" : "Delete meeting" }}</button>
              </div>
              <div v-if="!m.recipients.length" class="small" style="margin-top: 8px">Pick who gets it, then email it from here.</div>
            </div>
          </div>
        </div>

        <!-- MAVAE -->
        <div v-if="mavOpen" class="aside">
          <div class="mav">
            <div class="hd"><span class="av">M</span><b style="flex: 1">Mavae</b><button class="btn" type="button" aria-label="Minimize Mavae" @click="toggleMav">–</button></div>
            <div class="small" style="color: var(--violhi)">Pick one. I'll open Mavae with this meeting already explained to her.</div>
            <button v-for="a in asks" :key="a.id" class="a" type="button" @click="askMavae(a.id)">{{ a.label }}</button>
            <div v-if="mavNote" class="out">{{ mavNote }}</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, inject, onMounted, reactive, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import HeaderBar from "@/components/header/HeaderBar.vue";
import ItemEditor from "@/components/meetings/ItemEditor.vue";
import LinkList from "@/components/meetings/LinkList.vue";
import RecipientPicker from "@/components/meetings/RecipientPicker.vue";
import { useMeetingsStore } from "@/stores/meetings";
import { useProjectsStore } from "@/stores/projects";
import { copy } from "@/utils/clipboard";
import {
  DASH_COLUMNS,
  MAVAE_ASKS,
  PRIORITIES,
  PRIORITY_LABEL,
  addFollowUp,
  blankItem,
  buildRecap,
  clearAnswer,
  coverBlock,
  dashboardRows,
  followUpsFor,
  mailtoLink,
  mavaePrompt,
  openQuestions,
  otherSections,
  progress,
  removeFollowUp,
  removeItem,
  replaceItem,
  rememberContacts,
  saveAnswer,
  setNeedsFollowup,
  sheetGroups,
  syncItemsWithProject,
  toggleDone,
  toggleFollowUp,
  toggleLine,
  addItemLink,
  removeItemLink,
  addMeetingLink,
  removeMeetingLink,
  runnerGroups,
} from "@/utils/meetingLogic";
import type { MavaeAsk } from "@/utils/meetingLogic";
import { mergeFollowUpsIntoProject, projectFromMeeting } from "@/utils/meetingProject";
import { THEMES, readPref, readTheme, writePref } from "@/utils/meetingPrefs";
import type { Contact, Meeting, MeetingItem, MeetingPriority, MeetingTheme } from "@/types/meetings";
import "@/css/meetings.css";

// Where people talk to Mavae. The brief is passed in the address, so Drive never sees her answers.
const MAVAE_URL = "https://hub.millitop.net/mavae/app";

type Tab = "run" | "sheet" | "dash" | "recap";

const $showError = inject<IToastError>("$showError")!;
const route = useRoute();
const router = useRouter();
const store = useMeetingsStore();
const projects = useProjectsStore();

const loading = ref(true);
const tabs: { id: Tab; label: string }[] = [
  { id: "run", label: "Run" },
  { id: "sheet", label: "Quick sheet" },
  { id: "dash", label: "Dashboard" },
  { id: "recap", label: "Follow-ups" },
];
const savedTab = readPref("mr-tab", "run");
const tab = ref<Tab>(tabs.some((x) => x.id === savedTab) ? (savedTab as Tab) : "run");
const setTab = (t: Tab) => {
  tab.value = t;
  writePref("mr-tab", t);
};
const themes = THEMES;
const theme = ref<MeetingTheme>(readTheme());
const setTheme = (t: MeetingTheme) => {
  theme.value = t;
  writePref("mr-theme", t);
};
const priorities = PRIORITIES;
const columns = DASH_COLUMNS;
const asks = MAVAE_ASKS;

const m = computed(() => store.byId(String(route.params.id)));
const project = computed(() => (m.value ? projects.byId(m.value.projectId) : undefined));

const apply = (next: Meeting) => {
  store.replace(next).catch((e: any) => $showError(e));
};

const prog = computed(() => (m.value ? progress(m.value) : { total: 0, done: 0, openQs: 0, followUps: 0 }));
const pct = computed(() => (prog.value.total ? Math.round((prog.value.done / prog.value.total) * 100) : 0));

const runBy = ref<"priority" | "section">("priority");
const groups = computed(() => (m.value ? runnerGroups(m.value, runBy.value) : []));

const openQs = openQuestions;
const why = (it: MeetingItem) => (m.value ? coverBlock(m.value, it) : null);

// ---- run
const selId = ref("");
const cur = computed(() => {
  if (!m.value) return undefined;
  return m.value.items.find((i) => i.id === selId.value) || groups.value.flatMap((g) => g.items)[0];
});
const select = (id: string) => {
  selId.value = id;
  editing.value = false;
};
const nextLine = computed(() => (cur.value ? cur.value.lines.findIndex((l) => !l.d) : -1));

const shaking = ref("");
const tap = (id: string) => {
  if (!m.value) return;
  const r = toggleDone(m.value, id);
  if (r.why) {
    // Refused: shake it and say why, right there.
    shaking.value = id;
    window.setTimeout(() => (shaking.value = ""), 3500);
    return;
  }
  shaking.value = "";
  apply(r.meeting);
};
const tick = (id: string, i: number) => m.value && apply(toggleLine(m.value, id, i));

const picks = reactive<Record<string, string>>({});
const save = (id: string, qid: string) => {
  const pick = picks[id + qid];
  if (!m.value || !pick) return;
  apply(saveAnswer(m.value, id, qid, pick));
  delete picks[id + qid];
};
const reopen = (id: string, qid: string) => m.value && apply(clearAnswer(m.value, id, qid));

const fu = reactive({ text: "", owner: "", due: "", place: "", date: "", time: "", calendar: false });
const setFollowup = (id: string, on: boolean) => m.value && apply(setNeedsFollowup(m.value, id, on));
const addFu = (id: string) => {
  if (!m.value) return;
  apply(
    addFollowUp(m.value, id, {
      text: fu.text,
      owner: fu.owner,
      due: fu.due,
      place: fu.place,
      date: fu.date,
      time: fu.time,
      // Only a place with a day can go on the calendar, and only if they ticked it.
      calendar: fu.calendar && !!fu.place.trim() && !!fu.date,
    })
  );
  fu.text = fu.owner = fu.due = fu.place = fu.date = fu.time = "";
  fu.calendar = false;
};
const dropFollowUp = (id: string) => m.value && apply(removeFollowUp(m.value, id));
const flipFollowUp = (id: string) => m.value && apply(toggleFollowUp(m.value, id));

// ---- edit a point (name, priority, lines, questions and their follow-up flags)
const editing = ref(false);
const changeItem = (next: MeetingItem) => m.value && apply(replaceItem(m.value, next));
const dropItem = (id: string) => {
  if (!m.value) return;
  apply(removeItem(m.value, id));
  selId.value = "";
  editing.value = false;
};

// ---- follow-ups into projects
const busy = ref(false);
const targetProject = ref("");
const projectNote = ref("");
const makeProject = async () => {
  if (!m.value) return;
  const p = projectFromMeeting(m.value, projects.takenIds);
  if (!p) {
    projectNote.value = "There is nothing open to carry over yet.";
    return;
  }
  busy.value = true;
  try {
    await projects.create(p);
    router.push({ path: `/projects/${p.id}` });
  } catch (e: any) {
    $showError(e);
  } finally {
    busy.value = false;
  }
};
const addToProject = async () => {
  const pr = projects.byId(targetProject.value);
  if (!m.value || !pr) return;
  const r = mergeFollowUpsIntoProject(pr, m.value);
  if (!r.added) {
    projectNote.value = "Those follow-ups are already in that project.";
    return;
  }
  busy.value = true;
  try {
    Object.assign(pr, r.project);
    await projects.persist(pr.id);
    projectNote.value = `Added ${r.added} task${r.added === 1 ? "" : "s"} to ${pr.name}.`;
  } catch (e: any) {
    $showError(e);
  } finally {
    busy.value = false;
  }
};

const draft = reactive<{ name: string; office: string; priority: MeetingPriority }>({ name: "", office: "", priority: "M" });
const addItem = () => {
  if (!m.value || !draft.name.trim()) return;
  const it = blankItem(draft.name.trim(), draft.office, draft.priority, [], m.value.items.length + 1);
  apply({ ...m.value, items: [...m.value.items, it] });
  selId.value = it.id;
  draft.name = "";
};

const rename = (e: Event) => {
  if (!m.value) return;
  const title = (e.target as HTMLInputElement).value.trim();
  if (title) apply({ ...m.value, title });
};

// ---- sheet and dashboard
const group = ref<"office" | "priority">("office");
const must = ref(false);
const sheet = computed(() => (m.value ? sheetGroups(m.value, group.value, must.value) : []));
const rows = computed(() => (m.value ? dashboardRows(m.value) : []));
const others = computed(() => (m.value ? otherSections(m.value) : []));
const openCard = ref("");
const big = ref(false);
const questionList = computed(() =>
  m.value ? m.value.items.flatMap((i) => openQuestions(i).map((q) => ({ id: i.id + q.id, text: `${i.name}: ${q.text}` }))) : []
);
const openFollowUps = computed(() => (m.value ? m.value.followups.filter((f) => !f.done) : []));

// ---- recap
const recap = computed(() => (m.value ? buildRecap(m.value) : { subject: "", body: "" }));
const mailto = computed(() => (m.value ? mailtoLink(m.value.recipients, recap.value.subject, recap.value.body) : "#"));
const copied = ref(false);
const setRecipients = (list: string[]) => m.value && apply({ ...m.value, recipients: list });
const saveBook = (book: Contact[]) => {
  store.setContacts(book).catch((e: any) => $showError(e));
};
// Everyone picked comes back first next time.
const remember = () => {
  if (m.value && m.value.recipients.length) {
    saveBook(rememberContacts(store.contacts, m.value.recipients.map((email) => ({ email }))));
  }
};
const copyRecap = async () => {
  try {
    await copy({ text: `${recap.value.subject}\n\n${recap.value.body}` });
    copied.value = true;
    window.setTimeout(() => (copied.value = false), 2000);
    remember();
  } catch (e: any) {
    $showError(e);
  }
};
const finish = () => m.value && apply({ ...m.value, status: m.value.status === "done" ? "running" : "done" });
const refresh = () => {
  if (m.value && project.value) apply({ ...m.value, items: syncItemsWithProject(m.value.items, project.value) });
};
const armDelete = ref(false);
const del = async () => {
  if (!m.value) return;
  if (!armDelete.value) {
    armDelete.value = true;
    window.setTimeout(() => (armDelete.value = false), 4000);
    return;
  }
  try {
    await store.remove(m.value.id);
    router.push({ path: "/meetings" });
  } catch (e: any) {
    $showError(e);
  }
};

// ---- Mavae
const mavOpen = ref(readPref("mr-mav", "1") === "1");
const mavNote = ref("");
const toggleMav = () => {
  mavOpen.value = !mavOpen.value;
  writePref("mr-mav", mavOpen.value ? "1" : "0");
};
const askMavae = async (kind: MavaeAsk) => {
  if (!m.value) return;
  const prompt = mavaePrompt(m.value, kind);
  try {
    await copy({ text: prompt });
  } catch {
    /* copying is only a convenience */
  }
  window.open(`${MAVAE_URL}?ask=${encodeURIComponent(prompt.slice(0, 3500))}`, "_blank", "noopener");
  mavNote.value = "Opened Mavae in a new tab. The brief is also copied, in case you want to paste it.";
};

onMounted(async () => {
  try {
    await Promise.all([store.load(), projects.load()]);
    // A meeting made from a project opens up to date with it.
    if (m.value && project.value && m.value.status !== "done") {
      apply({ ...m.value, items: syncItemsWithProject(m.value.items, project.value) });
    }
  } catch (e: any) {
    $showError(e);
  } finally {
    loading.value = false;
  }
});
</script>
