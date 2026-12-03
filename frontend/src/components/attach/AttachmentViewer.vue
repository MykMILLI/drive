<template>
  <div class="av" :class="{ tall }">
    <div v-if="loading" class="av-note">Opening…</div>
    <div v-else-if="error" class="av-note av-err" role="alert">{{ error }}</div>

    <!-- an email, shown like a message -->
    <article v-else-if="email" class="av-mail">
      <h4>{{ email.subject || "(no subject)" }}</h4>
      <dl>
        <template v-if="email.from"><dt>From</dt><dd>{{ email.from }}</dd></template>
        <template v-if="email.to"><dt>To</dt><dd>{{ email.to }}</dd></template>
        <template v-if="email.cc"><dt>Cc</dt><dd>{{ email.cc }}</dd></template>
        <template v-if="when"><dt>Date</dt><dd>{{ when }}</dd></template>
      </dl>
      <pre class="av-body">{{ email.text || "(no text in this message)" }}</pre>
      <div v-if="email.attachments.length" class="av-atts">
        <span v-for="(a, i) in email.attachments" :key="i" class="av-chip">📎 {{ a.name }}<small v-if="a.size"> · {{ sizeLabel(a.size) }}</small></span>
      </div>
    </article>

    <div v-else-if="kind === 'text'">
      <pre class="av-body av-file">{{ text }}</pre>
      <div v-if="truncated" class="av-note">Only the start is shown. Open the file in Drive to see all of it.</div>
    </div>
    <img v-else-if="kind === 'image'" class="av-img" :src="src" :alt="link.name" />
    <video v-else-if="kind === 'video'" class="av-media" :src="src" controls preload="metadata"></video>
    <audio v-else-if="kind === 'audio'" class="av-audio" :src="src" controls preload="metadata"></audio>
    <iframe v-else-if="kind === 'pdf'" class="av-pdf" :src="src" :title="link.name"></iframe>

    <div v-else class="av-note">
      <template v-if="isDrive">This kind of file can't be shown here yet. Open it in Drive, or download it.</template>
      <template v-else>Web pages open in their own tab.</template>
    </div>

    <div class="av-actions">
      <router-link v-if="isDrive" class="av-btn" :to="link.url">Open in Drive</router-link>
      <a v-if="isDrive" class="av-btn" :href="download" :download="link.name">Download</a>
      <a v-if="!isDrive" class="av-btn" :href="link.url" target="_blank" rel="noopener noreferrer">Open link</a>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { drivePath, isDriveLink, viewKind, type AttachedLink } from "@/utils/links";
import { parseEmail, type ParsedEmail } from "@/utils/emailParse";
import { rawUrl, readBuffer, readText, sizeLabel } from "@/api/attachments";

const props = defineProps<{ link: AttachedLink; tall?: boolean }>();

const isDrive = computed(() => isDriveLink(props.link.url));
const kind = computed(() => viewKind(props.link.url));
const path = computed(() => (isDrive.value ? drivePath(props.link.url) : ""));
const src = computed(() => (isDrive.value ? rawUrl(path.value, true) : ""));
const download = computed(() => (isDrive.value ? rawUrl(path.value, false) : ""));

const loading = ref(false);
const error = ref("");
const email = ref<ParsedEmail | null>(null);
const text = ref("");
const truncated = ref(false);

const when = computed(() => {
  const d = email.value?.date ? new Date(email.value.date) : null;
  return d && !isNaN(d.getTime())
    ? d.toLocaleString(undefined, { weekday: "short", month: "short", day: "numeric", year: "numeric", hour: "numeric", minute: "2-digit" })
    : "";
});

async function load() {
  email.value = null;
  text.value = "";
  truncated.value = false;
  error.value = "";
  const k = kind.value;
  if (!isDrive.value || (k !== "eml" && k !== "msg" && k !== "text")) return;
  loading.value = true;
  try {
    if (k === "text") {
      const r = await readText(path.value);
      text.value = r.text;
      truncated.value = r.truncated;
    } else {
      email.value = parseEmail(k, await readBuffer(path.value));
    }
  } catch (e: any) {
    error.value =
      k === "text"
        ? "Could not open this file."
        : `Could not read this email${e?.message ? ` (${e.message})` : ""}. Open or download it instead.`;
  } finally {
    loading.value = false;
  }
}
watch(() => props.link.url, load, { immediate: true });
</script>

<style scoped>
.av {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}
.av-note {
  color: var(--textPrimary);
  font-size: 0.92em;
}
.av-err {
  color: var(--red);
}
.av-mail {
  border: 1px solid var(--borderPrimary);
  border-radius: 10px;
  background: var(--surfacePrimary);
  padding: 14px;
  min-width: 0;
}
.av-mail h4 {
  margin: 0 0 8px;
  font-size: 1.1em;
  color: var(--textSecondary);
  overflow-wrap: anywhere;
}
.av-mail dl {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 2px 12px;
  margin: 0 0 10px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--borderPrimary);
  font-size: 0.92em;
}
.av-mail dt {
  color: var(--textPrimary);
}
.av-mail dd {
  margin: 0;
  color: var(--textSecondary);
  overflow-wrap: anywhere;
}
.av-body {
  margin: 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font: inherit;
  line-height: 1.5;
  color: var(--textSecondary);
  max-height: 420px;
  overflow: auto;
}
.tall .av-body {
  max-height: 70vh;
}
.av-file {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 0.88em;
  border: 1px solid var(--borderPrimary);
  border-radius: 10px;
  background: var(--surfacePrimary);
  padding: 12px;
}
.av-atts {
  margin-top: 10px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.av-chip {
  padding: 4px 10px;
  border-radius: 99px;
  background: var(--surfaceSecondary);
  color: var(--textSecondary);
  font-size: 0.88em;
  overflow-wrap: anywhere;
}
.av-img {
  max-width: 100%;
  max-height: 520px;
  object-fit: contain;
  align-self: flex-start;
  border-radius: 10px;
  border: 1px solid var(--borderPrimary);
  background: var(--surfacePrimary);
}
.tall .av-img {
  max-height: 75vh;
}
.av-media {
  width: 100%;
  max-height: 520px;
  border-radius: 10px;
  background: #000;
}
.tall .av-media {
  max-height: 75vh;
}
.av-audio {
  width: 100%;
}
.av-pdf {
  width: 100%;
  height: 520px;
  border: 1px solid var(--borderPrimary);
  border-radius: 10px;
  background: #fff;
}
.tall .av-pdf {
  height: 75vh;
}
.av-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.av-btn {
  display: inline-flex;
  align-items: center;
  min-height: 36px;
  padding: 0 14px;
  border-radius: 8px;
  border: 1px solid var(--borderSecondary);
  background: var(--surfacePrimary);
  color: var(--textSecondary);
  text-decoration: none;
  font: inherit;
  font-size: 0.92em;
  font-weight: 600;
}
.av-btn:hover {
  border-color: var(--accent);
}
</style>
