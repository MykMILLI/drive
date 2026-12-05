<template>
  <div class="mt-root">
    <header-bar showMenu />
    <div class="wrap">
      <div class="top">
        <div>
          <h1>Meetings</h1>
          <div class="sub">
            Set up a meeting and pick a project. Your runner builds itself.
            Saved in {{ auth.user?.username || "your" }} Drive, folder Meetings.
          </div>
        </div>
        <span class="sp"></span>
        <button
          class="btn mav"
          type="button"
          @click="mode = mode === 'notes' ? '' : 'notes'"
        >
          Organize notes
        </button>
        <button
          class="btn"
          type="button"
          @click="mode = mode === 'import' ? '' : 'import'"
        >
          Import
        </button>
        <button
          class="btn pri"
          type="button"
          @click="mode = mode === 'new' ? '' : 'new'"
        >
          New meeting
        </button>
      </div>

      <video-calls />

      <notes-organizer v-if="mode === 'notes'" />

      <form v-if="mode === 'new'" class="panel ibox" @submit.prevent="create">
        <label class="small"
          >Meeting name
          <input
            v-model="form.title"
            type="text"
            required
            maxlength="120"
            placeholder="IT priorities review"
          />
        </label>
        <div class="form" style="grid-template-columns: 1fr 1fr 1fr">
          <label class="small"
            >Date
            <input
              v-model="form.date"
              type="text"
              placeholder="Thu Dec 3, 2026"
          /></label>
          <label class="small"
            >Minutes
            <input
              v-model.number="form.minutes"
              type="text"
              inputmode="numeric"
              placeholder="30"
          /></label>
          <label class="small"
            >Audience
            <input v-model="form.audience" type="text" placeholder="Leadership"
          /></label>
        </div>
        <label class="small"
          >Project
          <select v-model="form.projectId">
            <option value="">None. I'll add the points myself</option>
            <option v-for="p in projects.items" :key="p.id" :value="p.id">
              {{ p.name }}
            </option>
          </select>
        </label>
        <label v-if="!form.projectId" class="small"
          >Paste your list (optional)
          <textarea
            v-model="form.paste"
            placeholder="Main office > Core switches!&#10;- cutover date&#10;Wi-Fi survey ~"
          ></textarea>
          <span
            >One topic per line, or a heading with bullets under it. End with !
            for High or ~ for Low. Lines ending in ? become questions; "TODO:
            Name to do it by Dec 10" becomes a follow-up. For bigger notes use
            Organize notes.</span
          >
        </label>
        <div>
          <button class="btn pri" type="submit" :disabled="saving">
            Create and open runner
          </button>
        </div>
      </form>

      <form
        v-if="mode === 'import'"
        class="panel ibox"
        @submit.prevent="importJson"
      >
        <label class="small"
          >Paste a meeting file (JSON) saved from Drive or exported from the
          runner
          <textarea
            v-model="json"
            placeholder='{ "id": "m-…", "title": … }'
          ></textarea>
        </label>
        <div class="why" v-if="importError">{{ importError }}</div>
        <div>
          <button
            class="btn pri"
            type="submit"
            :disabled="saving || !json.trim()"
          >
            Import meeting
          </button>
        </div>
      </form>

      <div v-if="loading" class="empty">
        <div class="spinner">
          <div class="bounce1"></div>
          <div class="bounce2"></div>
          <div class="bounce3"></div>
        </div>
      </div>
      <div v-else-if="!store.items.length && !mode" class="empty">
        <h2>No meetings yet</h2>
        <div class="small">
          Create one and pick a project. The talking points, questions and
          follow-ups fill in for you.
        </div>
      </div>

      <div class="pgrid">
        <button
          v-for="m in store.items"
          :key="m.id"
          class="mcard"
          type="button"
          @click="open(m.id)"
        >
          <h3>{{ m.title }}</h3>
          <div class="small">
            {{ m.date }}<span v-if="m.minutes"> · {{ m.minutes }} min</span>
          </div>
          <div class="bar" style="width: 100%">
            <i :style="{ width: pct(m) + '%' }"></i>
          </div>
          <div class="small">
            {{ prog(m).done }} of {{ prog(m).total }} covered
            <span v-if="prog(m).openQs">
              · {{ prog(m).openQs }} question{{
                prog(m).openQs === 1 ? "" : "s"
              }}
              open</span
            >
            <span v-if="prog(m).followUps">
              · {{ prog(m).followUps }} follow-up{{
                prog(m).followUps === 1 ? "" : "s"
              }}</span
            >
          </div>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { inject, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import HeaderBar from "@/components/header/HeaderBar.vue";
import NotesOrganizer from "@/components/meetings/NotesOrganizer.vue";
import VideoCalls from "@/components/meetings/VideoCalls.vue";
import { useAuthStore } from "@/stores/auth";
import { useMeetingsStore } from "@/stores/meetings";
import { useProjectsStore } from "@/stores/projects";
import {
  itemsFromProject,
  newId,
  normalizeMeeting,
  progress,
} from "@/utils/meetingLogic";
import { meetingFromOrganized, parseNotes } from "@/utils/notesOrganizer";
import type { Meeting } from "@/types/meetings";
import "@/css/meetings.css";

const $showError = inject<IToastError>("$showError")!;
const router = useRouter();
const route = useRoute();
const store = useMeetingsStore();
const projects = useProjectsStore();
const auth = useAuthStore();
const loading = ref(true);
const saving = ref(false);
const mode = ref<"" | "new" | "import" | "notes">(
  route.query.notes ? "notes" : ""
);

const form = ref({
  title: "",
  date: "",
  minutes: 30 as number | string,
  audience: "",
  projectId: "",
  paste: "",
});
const json = ref("");
const importError = ref("");

const prog = (m: Meeting) => progress(m);
const pct = (m: Meeting) => {
  const p = progress(m);
  return p.total ? Math.round((p.done / p.total) * 100) : 0;
};
const open = (id: string) => router.push({ path: `/meetings/${id}` });

const create = async () => {
  saving.value = true;
  try {
    const pr = projects.byId(form.value.projectId);
    const now = Date.now();
    const title = form.value.title.trim() || "Meeting";
    // The runner is generated here: from the project, or from the pasted list
    // (questions, roadblocks and follow-ups in it come across, like the mockups).
    const base = pr
      ? null
      : meetingFromOrganized(
          parseNotes(form.value.paste, "meeting"),
          store.takenIds,
          title,
          now
        );
    const m: Meeting = {
      id: base ? base.id : newId("m", store.takenIds),
      title,
      date:
        form.value.date.trim() ||
        (base && base.date) ||
        new Date().toDateString(),
      time: "",
      minutes: Number(form.value.minutes) || 0,
      audience: form.value.audience.trim() || (base ? base.audience : ""),
      projectId: pr ? pr.id : "",
      items: pr ? itemsFromProject(pr) : base ? base.items : [],
      followups: base ? base.followups : [],
      recipients: [],
      links: [],
      status: "draft",
      createdAt: now,
      updatedAt: now,
    };
    await store.add(m);
    router.push({ path: `/meetings/${m.id}` });
  } catch (e: any) {
    $showError(e);
  } finally {
    saving.value = false;
  }
};

const importJson = async () => {
  importError.value = "";
  let raw: unknown;
  try {
    raw = JSON.parse(json.value);
  } catch {
    importError.value = "That isn't valid JSON. Paste the whole file.";
    return;
  }
  const m = normalizeMeeting(raw);
  if (!m) {
    importError.value = "That doesn't look like a meeting file.";
    return;
  }
  if (store.takenIds.includes(m.id)) m.id = newId("m", store.takenIds);
  saving.value = true;
  try {
    await store.add(m);
    router.push({ path: `/meetings/${m.id}` });
  } catch (e: any) {
    $showError(e);
  } finally {
    saving.value = false;
  }
};

onMounted(async () => {
  try {
    await Promise.all([store.load(), projects.load()]);
  } catch (e: any) {
    $showError(e);
  } finally {
    loading.value = false;
  }
});
</script>
