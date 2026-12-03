<template>
  <div class="proj-root">
    <header-bar showMenu />

    <div class="page-head">
      <div>
        <h1>Meetings</h1>
        <p class="muted">Set up a meeting and pick a project: your runner builds itself.</p>
      </div>
      <div class="pj-actions">
        <button class="pb pri" type="button" @click="showForm = !showForm">
          {{ showForm ? "Close" : "New meeting" }}
        </button>
      </div>
    </div>

    <form v-if="showForm" class="mt-form" @submit.prevent="create">
      <label>
        Meeting name
        <input v-model="form.title" required maxlength="120" placeholder="IT priorities" />
      </label>
      <div class="row">
        <label>Date <input v-model="form.date" type="date" required /></label>
        <label>Time <input v-model="form.time" type="time" /></label>
      </div>
      <label>
        Project
        <select v-model="form.projectId">
          <option value="">None. I'll add the points myself</option>
          <option v-for="p in projects.items" :key="p.id" :value="p.id">{{ p.name }}</option>
        </select>
      </label>
      <label v-if="!form.projectId">
        Paste your list (optional)
        <textarea
          v-model="form.paste"
          rows="5"
          placeholder="Main office > Core switches!&#10;- cutover date&#10;Wi-Fi survey ~"
        ></textarea>
        <span class="muted">Office > Topic. End with ! for must-cover or ~ for FYI. Lines starting with - are the bullet points.</span>
      </label>
      <div class="pj-actions">
        <button class="pb pri" type="submit" :disabled="saving">Create and open runner</button>
      </div>
    </form>

    <div v-if="loading" class="empty-state">
      <div class="spinner"><div class="bounce1"></div><div class="bounce2"></div><div class="bounce3"></div></div>
    </div>
    <div v-else-if="!store.items.length && !showForm" class="empty-state">
      <h3>No meetings yet</h3>
      <p>Create one and pick a project. The talking points, questions and follow-ups are filled in for you.</p>
    </div>

    <div class="cards-grid">
      <div v-for="m in store.items" :key="m.id" class="pcard" @click="open(m.id)">
        <h3>{{ m.title }}</h3>
        <div class="muted">{{ m.date }}<span v-if="m.time"> · {{ m.time }}</span></div>
        <div class="mt-bar"><i :style="{ width: pct(m) + '%' }"></i></div>
        <div class="muted">
          {{ prog(m).covered }} of {{ prog(m).total }} covered
          <span v-if="prog(m).followUps"> · {{ prog(m).followUps }} follow-up{{ prog(m).followUps === 1 ? "" : "s" }}</span>
        </div>
        <div>
          <span class="badge" :class="m.status === 'done' ? 's-done' : m.status === 'running' ? 's-prog' : 's-todo'">{{ m.status.toUpperCase() }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { inject, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import HeaderBar from "@/components/header/HeaderBar.vue";
import { useMeetingsStore } from "@/stores/meetings";
import { useProjectsStore } from "@/stores/projects";
import { itemsFromProject, itemsFromText, newId, progress } from "@/utils/meetingLogic";
import type { Meeting } from "@/types/meetings";
import "@/css/projects.css";
import "@/css/meetings.css";

const $showError = inject<IToastError>("$showError")!;
const router = useRouter();
const store = useMeetingsStore();
const projects = useProjectsStore();
const loading = ref(true);
const saving = ref(false);
const showForm = ref(false);

const today = () => {
  const d = new Date();
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
};
const form = ref({ title: "", date: today(), time: "", projectId: "", paste: "" });

const prog = (m: Meeting) => progress(m);
const pct = (m: Meeting) => {
  const p = progress(m);
  return p.total ? Math.round((p.covered / p.total) * 100) : 0;
};
const open = (id: string) => router.push({ path: `/meetings/${id}` });

const create = async () => {
  saving.value = true;
  try {
    const pr = projects.byId(form.value.projectId);
    const now = Date.now();
    const m: Meeting = {
      id: newId("m", store.takenIds),
      title: form.value.title.trim() || "Meeting",
      date: form.value.date,
      time: form.value.time,
      location: "",
      projectId: pr ? pr.id : "",
      attendees: [],
      // The runner is generated here, from the project (or the pasted list).
      items: pr ? itemsFromProject(pr) : itemsFromText(form.value.paste),
      recipients: [],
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
