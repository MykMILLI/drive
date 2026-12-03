<template>
  <teleport to="body">
    <div class="dp-back" @click.self="emit('close')" @keydown.esc="emit('close')">
      <div class="dp" role="dialog" aria-label="Attach from Drive" tabindex="-1" ref="box">
        <header>
          <b>Attach from Drive</b>
          <button class="dp-x" type="button" aria-label="Close" @click="emit('close')">✕</button>
        </header>
        <nav class="dp-crumbs" aria-label="Folder">
          <button type="button" class="dp-crumb" :disabled="path === '/'" @click="up">↑ Up</button>
          <button v-for="(c, i) in crumbs" :key="c.path" type="button" class="dp-crumb" :class="{ cur: i === crumbs.length - 1 }" @click="go(c.path)">{{ c.name }}</button>
        </nav>
        <input v-model="filter" class="dp-filter" type="text" placeholder="Filter this folder" aria-label="Filter this folder" />
        <div class="dp-list">
          <div v-if="loading" class="dp-note">Loading…</div>
          <div v-else-if="error" class="dp-note dp-err" role="alert">{{ error }}</div>
          <div v-else-if="!shown.length" class="dp-note">Nothing here{{ filter ? " matches" : "" }}.</div>
          <template v-else>
            <button v-for="e in shown" :key="e.path" type="button" class="dp-row" :class="{ sel: chosen.has(e.path) }" @click="e.isDir ? go(e.path) : toggle(e.path)">
              <span class="dp-ic" aria-hidden="true">{{ e.isDir ? "📁" : icon(e.name) }}</span>
              <span class="dp-name">{{ e.name }}</span>
              <small v-if="!e.isDir">{{ sizeLabel(e.size) }}</small>
              <span v-if="!e.isDir" class="dp-ck" aria-hidden="true">{{ chosen.has(e.path) ? "✓" : "" }}</span>
              <span v-else class="dp-go" aria-hidden="true">›</span>
            </button>
          </template>
        </div>
        <footer>
          <small>{{ chosen.size ? `${chosen.size} selected` : "Open folders, then tick the files to attach." }}</small>
          <button class="dp-pri" type="button" :disabled="!chosen.size" @click="emit('pick', [...chosen])">Attach {{ chosen.size || "" }}</button>
        </footer>
      </div>
    </div>
  </teleport>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { listDir, sizeLabel, type DriveEntry } from "@/api/attachments";
import { KIND_ICON, linkKind } from "@/utils/links";

const props = defineProps<{ start?: string }>();
const emit = defineEmits<{ (e: "pick", paths: string[]): void; (e: "close"): void }>();

const box = ref<HTMLElement | null>(null);
const path = ref("/");
const items = ref<DriveEntry[]>([]);
const loading = ref(false);
const error = ref("");
const filter = ref("");
const chosen = ref(new Set<string>());

const icon = (name: string) => KIND_ICON[linkKind(name)] === "🔗" ? "📄" : KIND_ICON[linkKind(name)];
const crumbs = computed(() => {
  const parts = path.value.split("/").filter(Boolean);
  return [{ name: "Drive", path: "/" }, ...parts.map((p, i) => ({ name: p, path: "/" + parts.slice(0, i + 1).join("/") }))];
});
const shown = computed(() => {
  const q = filter.value.trim().toLowerCase();
  return q ? items.value.filter((i) => i.name.toLowerCase().includes(q)) : items.value;
});

async function go(p: string) {
  loading.value = true;
  error.value = "";
  filter.value = "";
  try {
    items.value = await listDir(p);
    path.value = p;
  } catch (e) {
    error.value = "Could not open that folder.";
    if (p !== "/" && !items.value.length) path.value = "/";
  } finally {
    loading.value = false;
  }
}
const up = () => go("/" + path.value.split("/").filter(Boolean).slice(0, -1).join("/"));
const toggle = (p: string) => {
  const next = new Set(chosen.value);
  next.has(p) ? next.delete(p) : next.add(p);
  chosen.value = next;
};

onMounted(async () => {
  box.value?.focus();
  // Start in the folder for this meeting or project when it exists, otherwise at the top.
  const first = props.start && props.start !== "/" ? props.start : "/";
  await go(first);
  if (error.value && first !== "/") await go("/");
});
</script>

<style scoped>
.dp-back {
  position: fixed;
  inset: 0;
  z-index: 9500;
  background: rgba(16, 24, 40, 0.55);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}
.dp {
  width: min(560px, 100%);
  max-height: min(80vh, 640px);
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 16px;
  border-radius: 16px;
  background: var(--surfaceRaised);
  color: var(--textSecondary);
  border: 1px solid var(--borderPrimary);
  box-shadow: var(--shadow-lg);
  outline: none;
}
.dp header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 1.1em;
}
.dp-x {
  border: 0;
  background: none;
  color: var(--textPrimary);
  min-width: 36px;
  min-height: 36px;
  font-size: 16px;
  cursor: pointer;
}
.dp-crumbs {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
.dp-crumb {
  border: 0;
  background: var(--surfaceSecondary);
  color: var(--textSecondary);
  border-radius: 8px;
  padding: 4px 10px;
  font: inherit;
  font-size: 0.9em;
  cursor: pointer;
}
.dp-crumb.cur {
  font-weight: 700;
}
.dp-crumb[disabled] {
  opacity: 0.4;
  cursor: default;
}
.dp-filter {
  min-height: 38px;
  padding: 0 12px;
  border-radius: 8px;
  border: 1px solid var(--borderSecondary);
  background: var(--surfacePrimary);
  color: var(--textSecondary);
  font: inherit;
}
.dp-list {
  flex: 1;
  min-height: 160px;
  overflow: auto;
  border: 1px solid var(--borderPrimary);
  border-radius: 10px;
  display: flex;
  flex-direction: column;
}
.dp-note {
  padding: 18px;
  color: var(--textPrimary);
}
.dp-err {
  color: var(--red);
}
.dp-row {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 44px;
  padding: 0 12px;
  border: 0;
  border-bottom: 1px solid var(--borderPrimary);
  background: none;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.dp-row:hover {
  background: var(--hover);
}
.dp-row.sel {
  background: var(--accent-soft);
}
.dp-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.dp-row small {
  color: var(--textPrimary);
}
.dp-ck {
  width: 22px;
  height: 22px;
  border-radius: 6px;
  border: 2px solid var(--borderSecondary);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-weight: 800;
  color: var(--accent);
  flex: none;
}
.dp-row.sel .dp-ck {
  border-color: var(--accent);
}
.dp-go {
  color: var(--textPrimary);
  font-size: 18px;
}
.dp footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.dp footer small {
  color: var(--textPrimary);
}
.dp-pri {
  min-height: 40px;
  padding: 0 18px;
  border: 0;
  border-radius: 8px;
  background: var(--accent);
  color: var(--accent-contrast);
  font: inherit;
  font-weight: 700;
  cursor: pointer;
}
.dp-pri[disabled] {
  opacity: 0.45;
  cursor: not-allowed;
}
</style>
