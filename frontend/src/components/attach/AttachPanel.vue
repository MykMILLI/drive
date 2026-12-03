<template>
  <div
    class="ap"
    :class="{ over: dragging }"
    @dragover.prevent="editable && (dragging = true)"
    @dragleave.self="dragging = false"
    @drop.prevent="onDrop"
  >
    <div v-for="l in links" :key="l.id" class="ap-card">
      <div class="ap-head">
        <span class="ap-ic" aria-hidden="true">{{ icon[l.kind] }}</span>
        <div class="ap-name">
          <b>{{ l.name }}</b>
          <small>{{ label[l.kind] }}<template v-if="!drive(l.url)"> · {{ host(l.url) }}</template></small>
        </div>
        <button v-if="viewable(l)" class="ap-btn" type="button" :aria-expanded="isOpen(l)" @click="toggle(l)">{{ isOpen(l) ? "Hide" : "View" }}</button>
        <button v-if="viewable(l)" class="ap-btn" type="button" @click="full = l">Full screen</button>
        <a v-if="!drive(l.url)" class="ap-btn" :href="l.url" target="_blank" rel="noopener noreferrer">Open</a>
        <button v-if="editable" class="ap-btn" type="button" :aria-label="`Remove ${l.name}`" @click="emit('remove', l.id)">Remove</button>
      </div>
      <attachment-viewer v-if="isOpen(l)" :link="l" />
    </div>

    <div v-if="!links.length && (editable || !hideEmpty)" class="ap-empty">{{ empty }}</div>

    <template v-if="editable">
      <div class="ap-bar">
        <button class="ap-btn pri" type="button" @click="picking = true">Attach from Drive</button>
        <button class="ap-btn" type="button" :disabled="busy" @click="fileInput?.click()">Upload files</button>
        <button class="ap-btn" type="button" @click="mode = mode === 'note' ? '' : 'note'">New note</button>
        <button class="ap-btn" type="button" @click="mode = mode === 'link' ? '' : 'link'">Web link</button>
        <input ref="fileInput" type="file" multiple hidden @change="onPick" />
      </div>
      <div class="ap-hint">
        Drop files here, or drag an email straight from Outlook. Emails (.msg or .eml) open right here in the meeting.
        Files are kept in your Drive folder <code>{{ dir }}</code>.
      </div>

      <form v-if="mode === 'note'" class="ap-form" @submit.prevent="makeNote">
        <input v-model="noteTitle" type="text" maxlength="120" placeholder="Title, such as Cutover plan" aria-label="Note title" />
        <textarea v-model="noteText" rows="5" placeholder="Write the note. It is saved in Drive as a file you can open and edit." aria-label="Note text"></textarea>
        <div><button class="ap-btn pri" type="submit" :disabled="busy || !noteTitle.trim()">Save and attach</button></div>
      </form>

      <form v-if="mode === 'link'" class="ap-form row" @submit.prevent="addWeb">
        <input v-model="webUrl" type="text" placeholder="Paste a web link or video address" aria-label="Web link" />
        <input v-model="webName" type="text" placeholder="Name (optional)" aria-label="Link name" />
        <button class="ap-btn pri" type="submit" :disabled="!webUrl.trim()">Add</button>
      </form>

      <div v-if="status" class="ap-status" role="status">{{ status }}</div>
      <div v-if="error" class="ap-error" role="alert">{{ error }}</div>
    </template>

    <drive-picker v-if="picking" :start="dir" @close="picking = false" @pick="attachPaths" />

    <teleport to="body">
      <div v-if="full" class="ap-full" @click.self="full = null" @keydown.esc="full = null">
        <div class="ap-fullbox" role="dialog" :aria-label="full.name" tabindex="-1" ref="fullBox">
          <header>
            <b>{{ full.name }}</b>
            <button class="ap-btn" type="button" @click="full = null">Close</button>
          </header>
          <attachment-viewer :link="full" tall />
        </div>
      </div>
    </teleport>
  </div>
</template>

<script setup lang="ts">
import { nextTick, ref, watch } from "vue";
import AttachmentViewer from "./AttachmentViewer.vue";
import DrivePicker from "./DrivePicker.vue";
import { createText, upload } from "@/api/attachments";
import { KIND_ICON, KIND_LABEL, isDriveLink, parseLink, viewKind, type AttachedLink, type LinkKind } from "@/utils/links";

const props = withDefaults(
  defineProps<{
    links: AttachedLink[];
    /** Drive folder that uploads and new notes are saved in. */
    dir: string;
    editable?: boolean;
    empty?: string;
    hideEmpty?: boolean;
  }>(),
  { editable: true, empty: "Nothing attached yet.", hideEmpty: false }
);
const emit = defineEmits<{
  (e: "add", url: string, name: string, kind?: LinkKind): void;
  (e: "remove", id: string): void;
}>();

const icon = KIND_ICON;
const label = KIND_LABEL;
const drive = isDriveLink;
const host = (u: string) => {
  try {
    return new URL(u).hostname.replace(/^www\./, "");
  } catch (e) {
    return u;
  }
};
const viewable = (l: AttachedLink) => isDriveLink(l.url);

// Show what is attached, not a little icon: a few items open on their own, the rest open on a click.
const expanded = ref<Record<string, boolean>>({});
const isOpen = (l: AttachedLink) => expanded.value[l.id] ?? (viewable(l) && viewKind(l.url) !== "none" && props.links.length <= 3);
const toggle = (l: AttachedLink) => (expanded.value = { ...expanded.value, [l.id]: !isOpen(l) });

const full = ref<AttachedLink | null>(null);
const fullBox = ref<HTMLElement | null>(null);
watch(full, async (v) => {
  if (v) {
    await nextTick();
    fullBox.value?.focus();
  }
});

const picking = ref(false);
const dragging = ref(false);
const busy = ref(false);
const status = ref("");
const error = ref("");
const mode = ref<"" | "note" | "link">("");
const fileInput = ref<HTMLInputElement | null>(null);

const noteTitle = ref("");
const noteText = ref("");
const webUrl = ref("");
const webName = ref("");

const attachPaths = (paths: string[]) => {
  picking.value = false;
  for (const p of paths) {
    const parsed = parseLink(p);
    if (parsed) emit("add", parsed.url, parsed.name, parsed.kind);
  }
  status.value = paths.length === 1 ? "Attached 1 file." : `Attached ${paths.length} files.`;
};

async function saveFiles(list: File[]) {
  if (!list.length) return;
  busy.value = true;
  error.value = "";
  let done = 0;
  try {
    for (const f of list) {
      status.value = `Saving ${f.name} (${done + 1} of ${list.length})…`;
      const path = await upload(props.dir, f);
      const parsed = parseLink(path);
      if (parsed) emit("add", parsed.url, parsed.name, parsed.kind);
      done++;
    }
    status.value = done === 1 ? "Saved to Drive and attached." : `Saved ${done} files to Drive and attached them.`;
  } catch (e: any) {
    error.value = `Could not save ${list[done]?.name || "the file"}${e?.message ? ` (${e.message})` : ""}.`;
    status.value = "";
  } finally {
    busy.value = false;
  }
}

const onPick = async (e: Event) => {
  const el = e.target as HTMLInputElement;
  await saveFiles(Array.from(el.files || []));
  el.value = "";
};
const onDrop = async (e: DragEvent) => {
  dragging.value = false;
  if (!props.editable) return;
  await saveFiles(Array.from(e.dataTransfer?.files || []));
};

async function makeNote() {
  busy.value = true;
  error.value = "";
  try {
    const path = await createText(props.dir, noteTitle.value, noteText.value);
    const parsed = parseLink(path);
    if (parsed) emit("add", parsed.url, parsed.name, "doc");
    noteTitle.value = "";
    noteText.value = "";
    mode.value = "";
    status.value = "Note saved to Drive and attached.";
  } catch (e: any) {
    error.value = `Could not save the note${e?.message ? ` (${e.message})` : ""}.`;
  } finally {
    busy.value = false;
  }
}

function addWeb() {
  const p = parseLink(webUrl.value, webName.value);
  if (!p) {
    error.value = "That is not a web address (http or https).";
    return;
  }
  if (p.url.startsWith("/files/")) {
    error.value = "To attach a file from Drive, use Attach from Drive.";
    return;
  }
  error.value = "";
  emit("add", p.url, p.name, p.kind);
  webUrl.value = "";
  webName.value = "";
  mode.value = "";
}
</script>

<style scoped>
.ap {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
  border-radius: 12px;
  outline: 2px dashed transparent;
  outline-offset: 4px;
}
.ap.over {
  outline-color: var(--accent);
  background: var(--accent-softer);
}
.ap-card {
  border: 1px solid var(--borderPrimary);
  border-radius: 12px;
  background: var(--surfaceSecondary);
  padding: 10px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}
.ap-head {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.ap-ic {
  font-size: 22px;
}
.ap-name {
  flex: 1 1 180px;
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.ap-name b {
  overflow-wrap: anywhere;
  color: var(--textSecondary);
}
.ap-name small {
  color: var(--textPrimary);
}
.ap-empty,
.ap-hint {
  color: var(--textPrimary);
  font-size: 0.9em;
  line-height: 1.4;
}
.ap-hint code {
  overflow-wrap: anywhere;
}
.ap-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.ap-btn {
  display: inline-flex;
  align-items: center;
  min-height: 38px;
  padding: 0 14px;
  border-radius: 8px;
  border: 1px solid var(--borderSecondary);
  background: var(--surfacePrimary);
  color: var(--textSecondary);
  font: inherit;
  font-size: 0.92em;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
}
.ap-btn:hover {
  border-color: var(--accent);
}
.ap-btn.pri {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--accent-contrast);
}
.ap-btn[disabled] {
  opacity: 0.5;
  cursor: not-allowed;
}
.ap-form {
  display: grid;
  gap: 8px;
}
.ap-form.row {
  grid-template-columns: 3fr 2fr auto;
}
.ap-form input,
.ap-form textarea {
  min-height: 40px;
  padding: 8px 12px;
  border-radius: 8px;
  border: 1px solid var(--borderSecondary);
  background: var(--surfacePrimary);
  color: var(--textSecondary);
  font: inherit;
  width: 100%;
  min-width: 0;
}
.ap-status {
  color: var(--green);
  font-size: 0.9em;
}
.ap-error {
  color: var(--red);
  font-size: 0.9em;
}
@media (max-width: 700px) {
  .ap-form.row {
    grid-template-columns: 1fr;
  }
}
.ap-full {
  position: fixed;
  inset: 0;
  z-index: 9500;
  background: rgba(16, 24, 40, 0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}
.ap-fullbox {
  width: min(1000px, 100%);
  max-height: 92vh;
  overflow: auto;
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
  border-radius: 16px;
  background: var(--surfaceRaised);
  color: var(--textSecondary);
  border: 1px solid var(--borderPrimary);
  box-shadow: var(--shadow-lg);
  outline: none;
}
.ap-fullbox header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
</style>
