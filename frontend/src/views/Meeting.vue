<template>
  <div class="proj-root">
    <header-bar showMenu />

    <div v-if="loading" class="empty-state">
      <div class="spinner"><div class="bounce1"></div><div class="bounce2"></div><div class="bounce3"></div></div>
    </div>

    <div v-else-if="!meeting" class="empty-state">
      <h3>Meeting not found</h3>
      <router-link to="/meetings">Back to meetings</router-link>
    </div>

    <template v-else>
      <div class="page-head">
        <div>
          <router-link to="/meetings" class="back">← Meetings</router-link>
          <div><input v-model="meeting.title" class="title-input" aria-label="Meeting name" @change="save" /></div>
          <div class="muted">
            {{ meeting.date }}<span v-if="meeting.time"> · {{ meeting.time }}</span>
            <span v-if="project"> · from <router-link :to="`/projects/${project.id}`">{{ project.name }}</router-link></span>
          </div>
        </div>
        <div class="pj-actions">
          <button v-if="project" class="pb" type="button" @click="refresh">Refresh from project</button>
          <button class="pb" :class="{ danger: armDelete }" type="button" @click="del">
            {{ armDelete ? "Click again to confirm" : "Delete" }}
          </button>
        </div>
      </div>

      <div class="mt-bar"><i :style="{ width: pct + '%' }"></i></div>
      <div class="muted">
        {{ prog.covered }} of {{ prog.total }} covered<span v-if="prog.mustLeft"> · {{ prog.mustLeft }} must-cover left</span>
        <span v-if="prog.followUps"> · {{ prog.followUps }} follow-up{{ prog.followUps === 1 ? "" : "s" }}</span>
      </div>

      <div class="mt-tabs" role="tablist">
        <button v-for="t in tabs" :key="t.id" class="mt-tab" :class="{ on: tab === t.id }" role="tab" :aria-selected="tab === t.id" type="button" @click="tab = t.id">{{ t.label }}</button>
      </div>

      <!-- RUN: tap to cross off; locked while a question or follow-up is open -->
      <div v-show="tab === 'run'">
        <div v-if="!meeting.items.length" class="empty-state">
          <h3>Nothing to cover yet</h3>
          <p>Add a point below, or pick a project when you create the meeting.</p>
        </div>
        <div v-for="it in ordered" :key="it.id" class="it" :class="[it.priority, { done: it.covered }]">
          <button class="tick" :class="{ locked: !it.covered && !!block(it) }" type="button" :aria-pressed="it.covered" :aria-label="it.covered ? 'Mark not covered' : 'Mark covered'" @click="tap(it)">
            <span v-if="it.covered">✓</span>
          </button>
          <div class="body">
            <div class="tp">{{ it.topic }}</div>
            <div class="meta">
              <span class="chip" :class="it.priority">{{ label(it.priority) }}</span>
              <span>{{ it.office }}</span>
            </div>
            <ul v-if="it.points.length" class="pts">
              <li v-for="(p, i) in it.points" :key="i">{{ p }}</li>
            </ul>

            <div v-for="q in it.questions" :key="q.id" class="qbox">
              <div class="q">{{ q.text }}</div>
              <label v-for="o in q.options" :key="o" class="opt">
                <input type="radio" :name="`${it.id}-${q.id}`" :value="o" v-model="picks[`${it.id}-${q.id}`]" />
                {{ o }}
              </label>
              <div class="pj-actions" style="margin-top: 0.3em">
                <button class="pb" type="button" :disabled="!picks[`${it.id}-${q.id}`]" @click="answer(it, q.id)">Save</button>
                <span v-if="q.saved" class="saved">Saved: {{ q.answer }}</span>
              </div>
            </div>

            <label class="opt" style="display: flex; gap: 0.5em; align-items: center; margin-top: 0.5em">
              <input type="checkbox" v-model="it.followUp.needed" @change="save" />
              Needs a follow-up
            </label>
            <div v-if="it.followUp.needed" class="fbox">
              <div class="row">
                <input v-model="it.followUp.text" placeholder="What needs to happen" aria-label="Follow-up" @change="save" />
              </div>
              <div class="row">
                <input v-model="it.followUp.owner" placeholder="Who owns it" aria-label="Owner" @change="save" />
                <input v-model="it.followUp.due" type="date" aria-label="Due date" @change="save" />
              </div>
            </div>
            <div v-if="lock[it.id]" class="lockmsg">{{ lock[it.id] }}</div>
          </div>
        </div>

        <form class="pj-actions" style="margin-top: 1em" @submit.prevent="addItem">
          <input v-model="newTopic" placeholder="Add a point" aria-label="New point" style="flex: 1 1 200px" />
          <input v-model="newOffice" placeholder="Office" aria-label="Office" style="flex: 0 1 140px" />
          <select v-model="newPriority" aria-label="Priority">
            <option value="must">Must cover</option>
            <option value="should">Should cover</option>
            <option value="fyi">FYI</option>
          </select>
          <button class="pb" type="submit">Add</button>
        </form>
      </div>

      <!-- QUICK SHEET: one page, by office and priority -->
      <div v-show="tab === 'sheet'">
        <label class="opt" style="display: flex; gap: 0.5em; align-items: center; margin-bottom: 0.8em">
          <input type="checkbox" v-model="mustOnly" /> Must-cover only (short on time)
        </label>
        <div v-for="g in sheet" :key="g.office" class="og">
          <h3><span>{{ g.office }}</span><span class="muted">{{ g.covered }}/{{ g.count }}</span></h3>
          <template v-for="p in priorities" :key="p">
            <template v-if="g.byPriority[p].length">
              <div class="pr">{{ label(p) }}</div>
              <div v-for="it in g.byPriority[p]" :key="it.id" class="qrow" :class="{ done: it.covered }" @click="tap(it)">
                <span class="tickm"><template v-if="it.covered">✓</template></span>
                <span class="t">{{ it.topic }}</span>
              </div>
            </template>
          </template>
        </div>
        <p v-if="!sheet.length" class="muted">Nothing to show.</p>
      </div>

      <!-- DASHBOARD: office x priority, tap a cell to expand -->
      <div v-show="tab === 'dash'">
        <table class="dash">
          <thead>
            <tr>
              <th class="off">Office</th>
              <th v-for="p in priorities" :key="p">{{ label(p) }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="g in offices" :key="g.office">
              <td class="off">{{ g.office }}</td>
              <td v-for="p in priorities" :key="p">
                <button
                  class="cell"
                  type="button"
                  :class="{ empty: !g.byPriority[p].length, on: open.office === g.office && open.priority === p, allDone: g.byPriority[p].length > 0 && g.byPriority[p].every((i) => i.covered) }"
                  :disabled="!g.byPriority[p].length"
                  @click="toggleCell(g.office, p)"
                >
                  <div class="n">{{ g.byPriority[p].length }}</div>
                  <div class="s">{{ g.byPriority[p].filter((i) => i.covered).length }} covered</div>
                </button>
              </td>
            </tr>
          </tbody>
        </table>
        <div class="drill" :class="{ open: !!drill.length }">
          <div class="og">
            <h3><span>{{ open.office }} · {{ open.priority ? label(open.priority) : "" }}</span></h3>
            <div v-for="it in drill" :key="it.id">
              <div class="qrow" :class="{ done: it.covered }" @click="tap(it)">
                <span class="tickm"><template v-if="it.covered">✓</template></span>
                <span class="t">{{ it.topic }}</span>
              </div>
              <ul class="pts" style="margin-left: 2em"><li v-for="(p, i) in it.points" :key="i">{{ p }}</li></ul>
            </div>
          </div>
        </div>
      </div>

      <!-- FOLLOW-UPS and RECAP -->
      <div v-show="tab === 'recap'">
        <h2 class="pj-h">Follow-ups</h2>
        <div v-if="!followUps.length" class="muted">No follow-ups yet.</div>
        <div v-for="it in followUps" :key="it.id" class="qrow" style="cursor: default">
          <span class="t"><b>{{ it.followUp.text || it.topic }}</b>
            <span class="muted"> · {{ it.followUp.owner || "no owner yet" }}<span v-if="it.followUp.due"> · by {{ it.followUp.due }}</span></span>
          </span>
        </div>

        <h2 class="pj-h">Who gets the recap</h2>
        <recipient-picker v-model="meeting.recipients" :contacts="store.contacts" @update:modelValue="save" @update:contacts="saveBook" />

        <h2 class="pj-h">Recap</h2>
        <pre class="recap">{{ recap.body }}</pre>
        <div class="pj-actions" style="margin-top: 0.6em">
          <a v-if="meeting.recipients.length" class="pb pri" :href="mailto" @click="sent">Email recap</a>
          <button class="pb" type="button" @click="copyRecap">{{ copied ? "Copied" : "Copy recap" }}</button>
          <button class="pb" type="button" @click="finish">{{ meeting.status === "done" ? "Reopen meeting" : "Mark meeting done" }}</button>
        </div>
        <p v-if="!meeting.recipients.length" class="muted">Pick who gets it, then email it from here.</p>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, inject, onMounted, reactive, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import HeaderBar from "@/components/header/HeaderBar.vue";
import RecipientPicker from "@/components/meetings/RecipientPicker.vue";
import { useMeetingsStore } from "@/stores/meetings";
import { useProjectsStore } from "@/stores/projects";
import { copy } from "@/utils/clipboard";
import {
  PRIORITIES,
  PRIORITY_LABEL,
  blankItem,
  buildRecap,
  coverBlock,
  groupByOffice,
  mailtoLink,
  progress,
  rememberContacts,
  saveAnswer,
  syncItemsWithProject,
  toggleCovered,
} from "@/utils/meetingLogic";
import type { Contact, MeetingItem, MeetingPriority } from "@/types/meetings";
import "@/css/projects.css";
import "@/css/meetings.css";

const $showError = inject<IToastError>("$showError")!;
const route = useRoute();
const router = useRouter();
const store = useMeetingsStore();
const projects = useProjectsStore();

const loading = ref(true);
const tab = ref<"run" | "sheet" | "dash" | "recap">("run");
const tabs = [
  { id: "run", label: "Run" },
  { id: "sheet", label: "Quick sheet" },
  { id: "dash", label: "Dashboard" },
  { id: "recap", label: "Follow-ups & recap" },
] as const;
const priorities = PRIORITIES;
const label = (p: MeetingPriority) => PRIORITY_LABEL[p];

const meeting = computed(() => store.byId(String(route.params.id)));
const project = computed(() => (meeting.value ? projects.byId(meeting.value.projectId) : undefined));

const prog = computed(() =>
  meeting.value ? progress(meeting.value) : { total: 0, covered: 0, mustLeft: 0, followUps: 0 }
);
const pct = computed(() => (prog.value.total ? Math.round((prog.value.covered / prog.value.total) * 100) : 0));

const rank: Record<MeetingPriority, number> = { must: 0, should: 1, fyi: 2 };
// Stable: items of the same priority keep the order they were added in.
const ordered = computed(() =>
  meeting.value
    ? meeting.value.items
        .map((it, i) => ({ it, i }))
        .sort((a, b) => rank[a.it.priority] - rank[b.it.priority] || a.i - b.i)
        .map((x) => x.it)
    : []
);

const picks = reactive<Record<string, string>>({});
const lock = reactive<Record<string, string>>({});
const block = (it: MeetingItem) => coverBlock(it);

let timer: number | undefined;
const save = () => {
  const m = meeting.value;
  if (!m) return;
  window.clearTimeout(timer);
  timer = window.setTimeout(() => {
    store.persist(m.id).catch((e: any) => $showError(e));
  }, 300);
};

const replaceItem = (next: MeetingItem) => {
  const m = meeting.value;
  if (!m) return;
  const i = m.items.findIndex((x) => x.id === next.id);
  if (i >= 0) m.items[i] = next;
  if (m.status === "draft") m.status = "running";
  save();
};

const tap = (it: MeetingItem) => {
  const next = toggleCovered(it);
  if (next === it) {
    // Refused: say why, right there.
    lock[it.id] = coverBlock(it) || "";
    window.setTimeout(() => delete lock[it.id], 3500);
    return;
  }
  delete lock[it.id];
  replaceItem(next);
};

const answer = (it: MeetingItem, qid: string) => {
  const pick = picks[`${it.id}-${qid}`];
  if (!pick) return;
  replaceItem(saveAnswer(it, qid, pick));
  delete lock[it.id];
};

const newTopic = ref("");
const newOffice = ref("");
const newPriority = ref<MeetingPriority>("should");
const addItem = () => {
  const m = meeting.value;
  if (!m || !newTopic.value.trim()) return;
  m.items.push(blankItem(newTopic.value.trim(), newOffice.value, newPriority.value));
  newTopic.value = "";
  save();
};

const mustOnly = ref(false);
const sheet = computed(() => (meeting.value ? groupByOffice(meeting.value.items, mustOnly.value) : []));
const offices = computed(() => (meeting.value ? groupByOffice(meeting.value.items) : []));

const open = reactive<{ office: string; priority: MeetingPriority | "" }>({ office: "", priority: "" });
const toggleCell = (office: string, p: MeetingPriority) => {
  if (open.office === office && open.priority === p) {
    open.office = "";
    open.priority = "";
  } else {
    open.office = office;
    open.priority = p;
  }
};
const drill = computed(() => {
  if (!open.priority) return [];
  const g = offices.value.find((x) => x.office === open.office);
  return g ? g.byPriority[open.priority] : [];
});

const followUps = computed(() => (meeting.value ? meeting.value.items.filter((i) => i.followUp.needed) : []));
const recap = computed(() => (meeting.value ? buildRecap(meeting.value) : { subject: "", body: "" }));
const mailto = computed(() =>
  meeting.value ? mailtoLink(meeting.value.recipients, recap.value.subject, recap.value.body) : "#"
);
const copied = ref(false);

const saveBook = (book: Contact[]) => {
  store.setContacts(book).catch((e: any) => $showError(e));
};
// Everyone picked comes back first next time.
const remember = () => {
  const m = meeting.value;
  if (!m || !m.recipients.length) return;
  saveBook(rememberContacts(store.contacts, m.recipients.map((email) => ({ email }))));
};
const sent = () => remember();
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
const finish = () => {
  const m = meeting.value;
  if (!m) return;
  m.status = m.status === "done" ? "running" : "done";
  save();
};

const refresh = () => {
  const m = meeting.value;
  const pr = project.value;
  if (!m || !pr) return;
  m.items = syncItemsWithProject(m.items, pr);
  save();
};

const armDelete = ref(false);
const del = async () => {
  const m = meeting.value;
  if (!m) return;
  if (!armDelete.value) {
    armDelete.value = true;
    window.setTimeout(() => (armDelete.value = false), 4000);
    return;
  }
  try {
    await store.remove(m.id);
    router.push({ path: "/meetings" });
  } catch (e: any) {
    $showError(e);
  }
};

onMounted(async () => {
  try {
    await Promise.all([store.load(), projects.load()]);
    // Open the runner up to date with its project.
    const m = meeting.value;
    const pr = project.value;
    if (m && pr && m.status !== "done") {
      m.items = syncItemsWithProject(m.items, pr);
      save();
    }
  } catch (e: any) {
    $showError(e);
  } finally {
    loading.value = false;
  }
});
</script>
