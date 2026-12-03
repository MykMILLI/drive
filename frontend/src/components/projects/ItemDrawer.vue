<template>
  <aside class="drawer" role="dialog" :aria-label="title">
    <div class="dh">
      <div>
        <b>{{ title }}</b>
        <div class="muted">{{ sub }}</div>
      </div>
      <button class="x" type="button" aria-label="Close" @click="emit('close')">✕</button>
    </div>

    <div class="db">
      <h4>Links and files · {{ links.length }}</h4>
      <p v-if="folder" class="muted">
        Upload files to
        <router-link :to="folder">this project's Drive folder</router-link>
        to get previews and share links. Add web links, documents and videos here, or link a Drive file by its path.
      </p>
      <div class="lk">
        <input v-model="url" placeholder="Paste a web link, video, or a Drive file like /Documents/plan.pdf" @keyup.enter="addLink" />
        <input v-model="label" placeholder="Label (optional)" @keyup.enter="addLink" />
        <button class="pb" type="button" @click="addLink">Add</button>
      </div>
      <p v-if="linkError" class="warn">{{ linkError }}</p>
      <div v-for="l in links" :key="l.id" class="lnk">
        <router-link v-if="drive(l.url)" :to="l.url">{{ icon(l) }} {{ l.name }}</router-link>
        <a v-else :href="l.url" target="_blank" rel="noopener noreferrer">{{ icon(l) }} {{ l.name }}</a>
        <button class="x" type="button" aria-label="Remove link" @click="emit('remove-link', l.id)">✕</button>
      </div>

      <h4>Comments · {{ cm.length }}</h4>
      <div v-for="c in cm" :key="c.id" class="cm" :class="{ act: c.activity }">
        <div class="h">
          <span>{{ c.activity ? "Hub activity" : c.by }} · {{ when(c.at) }}</span>
          <button class="x" type="button" aria-label="Delete comment" @click="emit('remove-comment', c.id)">✕</button>
        </div>
        <p>{{ c.text }}</p>
      </div>
      <div class="cf">
        <textarea
          v-model="text"
          placeholder="Write a comment... (Ctrl+Enter to post)"
          @keydown.ctrl.enter="addComment"
          @keydown.meta.enter="addComment"
        ></textarea>
        <button class="pb pri" type="button" @click="addComment">Post comment</button>
      </div>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { ref } from "vue";
import type { ProjectComment, ProjectLink } from "@/types/projects";
import { KIND_ICON, isDriveLink, linkKind, parseLink, type LinkKind } from "@/utils/links";

const drive = isDriveLink;
const icon = (l: ProjectLink) => KIND_ICON[l.kind || linkKind(l.url)];

defineProps<{
  title: string;
  sub: string;
  links: ProjectLink[];
  cm: ProjectComment[];
  folder?: string;
}>();

const emit = defineEmits<{
  (e: "close"): void;
  (e: "add-link", name: string, url: string, kind?: LinkKind): void;
  (e: "remove-link", id: string): void;
  (e: "add-comment", text: string): void;
  (e: "remove-comment", id: string): void;
}>();

const url = ref("");
const label = ref("");
const text = ref("");
const linkError = ref("");

const when = (at: number) =>
  new Date(at).toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "numeric",
    minute: "2-digit",
  });

function addLink() {
  const p = parseLink(url.value, label.value);
  if (!p) {
    linkError.value = "Enter a web link (http or https) or a Drive path starting with /.";
    return;
  }
  linkError.value = "";
  emit("add-link", p.name, p.url, p.kind);
  url.value = "";
  label.value = "";
}

function addComment() {
  const t = text.value.trim();
  if (!t) return;
  emit("add-comment", t);
  text.value = "";
}
</script>
