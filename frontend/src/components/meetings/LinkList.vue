<template>
  <div class="lkl">
    <div v-for="l in links" :key="l.id" class="lk-row">
      <router-link v-if="drive(l.url)" class="lk-a" :to="l.url"><span aria-hidden="true">{{ icon[l.kind] }}</span> {{ l.name }}</router-link>
      <a v-else class="lk-a" :href="l.url" target="_blank" rel="noopener noreferrer"><span aria-hidden="true">{{ icon[l.kind] }}</span> {{ l.name }}</a>
      <span class="small">{{ label[l.kind] }}</span>
      <button v-if="editable" class="btn" type="button" :aria-label="`Remove ${l.name}`" @click="emit('remove', l.id)">Remove</button>
    </div>
    <div v-if="!links.length && !hideEmpty" class="small">{{ empty }}</div>
    <div v-if="editable" class="form lk-add">
      <input v-model="url" type="text" placeholder="Paste a web link, video, or a Drive file like /Documents/plan.pdf" aria-label="Link or Drive file" @keydown.enter.prevent="add" />
      <input v-model="name" type="text" placeholder="Name (optional)" aria-label="Link name" @keydown.enter.prevent="add" />
      <select v-model="kind" aria-label="Type">
        <option value="">Auto</option>
        <option value="web">Web link</option>
        <option value="doc">Document</option>
        <option value="video">Video</option>
      </select>
      <button class="btn" type="button" :disabled="!url.trim()" @click="add">Add</button>
    </div>
    <div v-if="error" class="small" style="color: var(--warn)" role="alert">{{ error }}</div>
  </div>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { KIND_ICON, KIND_LABEL, isDriveLink, parseLink, type AttachedLink, type LinkKind } from "@/utils/links";

withDefaults(defineProps<{ links: AttachedLink[]; empty?: string; hideEmpty?: boolean; editable?: boolean }>(), {
  editable: true,
  empty: "No links yet.",
  hideEmpty: false,
});
const emit = defineEmits<{
  (e: "add", url: string, name: string, kind?: LinkKind): void;
  (e: "remove", id: string): void;
}>();

const icon = KIND_ICON;
const label = KIND_LABEL;
const drive = isDriveLink;
const url = ref("");
const name = ref("");
const kind = ref<"" | LinkKind>("");
const error = ref("");

function add() {
  if (!parseLink(url.value)) {
    error.value = "That is not a web address (http or https) or a Drive path starting with /.";
    return;
  }
  error.value = "";
  emit("add", url.value, name.value, kind.value || undefined);
  url.value = "";
  name.value = "";
  kind.value = "";
}
</script>

<style scoped>
.lkl {
  display: grid;
  gap: 8px;
}
.lk-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.lk-a {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}
.lk-add {
  grid-template-columns: 3fr 2fr auto auto;
}
@media (max-width: 700px) {
  .lk-add {
    grid-template-columns: 1fr !important;
  }
}
</style>
