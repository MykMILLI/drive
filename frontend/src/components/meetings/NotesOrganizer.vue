<template>
  <section class="panel nz">
    <div>
      <h3>ORGANIZE NOTES</h3>
      <div class="small">
        Paste or upload messy notes. Mavae turns them into a meeting runner or a project, or do it here without her.
      </div>
    </div>

    <label class="small">Your notes
      <textarea v-model="notes" rows="8" placeholder="Paste anything: meeting notes, a brain dump, an email thread, a to-do list…" @input="clearResult"></textarea>
    </label>
    <div class="row2">
      <label class="btn" style="cursor: pointer">
        Upload a text file
        <input type="file" accept=".txt,.md,.markdown,.csv,.log,.json,text/plain,text/markdown" hidden @change="onFile" />
      </label>
      <div class="seg" aria-label="Make">
        <button v-for="o in wants" :key="o.id" type="button" :class="{ on: want === o.id }" @click="want = o.id">{{ o.label }}</button>
      </div>
    </div>
    <div v-if="fileNote" class="small" role="status">{{ fileNote }}</div>

    <div class="row2">
      <button class="btn mav" type="button" :disabled="!notes.trim()" @click="askMavae">Organize with Mavae</button>
      <button class="btn" type="button" :disabled="!notes.trim()" @click="organizeHere">Organize here</button>
    </div>
    <div v-if="mavNote" class="small" role="status" style="color: var(--violhi)">{{ mavNote }}</div>

    <label v-if="asked" class="small">Mavae's answer
      <textarea v-model="answer" rows="5" placeholder="Paste what Mavae sent back (the JSON)"></textarea>
    </label>
    <div v-if="asked" class="row2">
      <button class="btn pri" type="button" :disabled="!answer.trim()" @click="useAnswer">Use her answer</button>
    </div>
    <div v-if="problem" class="why" role="alert">{{ problem }}</div>

    <div v-if="result" class="q">
      <div class="row2">
        <input v-model="result.title" type="text" maxlength="120" aria-label="Name" placeholder="Name" />
        <div class="seg" aria-label="Create as">
          <button type="button" :class="{ on: result.kind === 'meeting' }" @click="result.kind = 'meeting'">Meeting runner</button>
          <button type="button" :class="{ on: result.kind === 'project' }" @click="result.kind = 'project'">Project</button>
        </div>
      </div>
      <div class="small">{{ result.topics.length }} point{{ result.topics.length === 1 ? "" : "s" }} found. Check them, then create. You can still edit everything afterwards.</div>
      <ul class="pv">
        <li v-for="(t, i) in result.topics" :key="i">
          <b>{{ t.name }}</b>
          <span class="small">
            {{ t.priority === "M" ? "" : PRIORITY_LABEL[t.priority] + " · " }}<template v-if="t.office">{{ t.office }} · </template>{{ t.say.length }} to say · {{ t.questions.length }} question{{ t.questions.length === 1 ? "" : "s" }} · {{ t.actions.length }} follow-up{{ t.actions.length === 1 ? "" : "s" }}
          </span>
        </li>
      </ul>
      <div class="row2">
        <button class="btn pri" type="button" :disabled="saving || !result.topics.length" @click="create">
          {{ result.kind === "meeting" ? "Create meeting runner" : "Create project" }}
        </button>
        <button class="btn" type="button" @click="clearResult">Start over</button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { inject, ref } from "vue";
import { useRouter } from "vue-router";
import { useMeetingsStore } from "@/stores/meetings";
import { useProjectsStore } from "@/stores/projects";
import { copy } from "@/utils/clipboard";
import { PRIORITY_LABEL } from "@/utils/meetingLogic";
import {
  fromMavaeJson,
  meetingFromOrganized,
  notesPrompt,
  parseNotes,
  projectFromOrganized,
} from "@/utils/notesOrganizer";
import type { Organized } from "@/utils/notesOrganizer";

// Where people talk to Mavae. The notes go in the address, so Drive never sees her answer.
const MAVAE_URL = "https://hub.millitop.net/mavae/app";
const MAX_FILE = 1024 * 1024;
const URL_LIMIT = 2200;

const $showError = inject<IToastError>("$showError")!;
const router = useRouter();
const meetings = useMeetingsStore();
const projects = useProjectsStore();

const wants = [
  { id: "either", label: "Let her decide" },
  { id: "meeting", label: "Meeting" },
  { id: "project", label: "Project" },
] as const;
const want = ref<"either" | "meeting" | "project">("either");

const notes = ref("");
const fileNote = ref("");
const mavNote = ref("");
const asked = ref(false);
const answer = ref("");
const problem = ref("");
const result = ref<Organized | null>(null);
const saving = ref(false);

const clearResult = () => {
  result.value = null;
  problem.value = "";
};

const onFile = async (e: Event) => {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  if (!file) return;
  if (file.size > MAX_FILE) {
    fileNote.value = "That file is over 1 MB. Paste the part you need instead.";
    return;
  }
  try {
    const text = await file.text();
    notes.value = notes.value.trim() ? `${notes.value.trim()}\n\n${text}` : text;
    fileNote.value = `Added ${file.name}. Word and PDF files are not read here; paste their text instead.`;
    clearResult();
  } catch {
    fileNote.value = "I couldn't read that file. Paste its text instead.";
  }
};

const organizeHere = () => {
  problem.value = "";
  const kind = want.value === "either" ? undefined : want.value;
  const o = parseNotes(notes.value, kind);
  if (!o.topics.length) {
    problem.value = "I couldn't find any points in those notes. Try Mavae, or put each topic on its own line.";
    return;
  }
  result.value = o;
};

const askMavae = async () => {
  problem.value = "";
  const full = notesPrompt(notes.value, want.value, 20000);
  const short = notesPrompt(notes.value, want.value, URL_LIMIT);
  try {
    await copy({ text: full });
  } catch {
    /* copying is only a convenience */
  }
  window.open(`${MAVAE_URL}?ask=${encodeURIComponent(short)}`, "_blank", "noopener");
  asked.value = true;
  mavNote.value =
    notes.value.length > URL_LIMIT
      ? "Opened Mavae. Your notes are long, so the whole request is copied: paste it into her chat if it looks cut off. Then paste her answer below."
      : "Opened Mavae in a new tab (the request is also copied). Paste her answer below when she replies.";
};

const useAnswer = () => {
  problem.value = "";
  const o = fromMavaeJson(answer.value);
  if (!o) {
    problem.value = "I couldn't find the organized notes in that. Paste her whole reply, or use Organize here.";
    return;
  }
  if (want.value !== "either") o.kind = want.value;
  result.value = o;
};

const create = async () => {
  const o = result.value;
  if (!o) return;
  saving.value = true;
  try {
    await Promise.all([meetings.load(), projects.load()]);
    if (o.kind === "meeting") {
      const m = meetingFromOrganized(o, meetings.takenIds, o.title || "Meeting");
      await meetings.add(m);
      router.push({ path: `/meetings/${m.id}` });
    } else {
      const p = projectFromOrganized(o, projects.takenIds, o.title || "New project");
      await projects.create(p);
      router.push({ path: `/projects/${p.id}` });
    }
  } catch (e: any) {
    $showError(e);
  } finally {
    saving.value = false;
  }
};
</script>

<style scoped>
.nz {
  display: grid;
  gap: 12px;
}
.row2 {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}
.pv {
  margin: 0;
  padding-left: 18px;
  display: grid;
  gap: 6px;
}
.pv li {
  min-width: 0;
}
.pv .small {
  display: block;
}
</style>
