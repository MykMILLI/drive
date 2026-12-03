<template>
  <aside class="drawer" :class="{ wide }" role="dialog" :aria-label="title">
    <div class="dh">
      <div>
        <b>{{ title }}</b>
        <div class="muted">{{ sub }}</div>
      </div>
      <button class="x" type="button" :aria-label="wide ? 'Make narrower' : 'Make wider'" :title="wide ? 'Make narrower' : 'Make wider'" @click="wide = !wide">{{ wide ? "⇥" : "⇤" }}</button>
      <button class="x" type="button" aria-label="Close" @click="emit('close')">✕</button>
    </div>

    <div class="db">
      <h4>Attachments · {{ links.length }}</h4>
      <attach-panel
        :links="attached"
        :dir="dir"
        empty="Nothing attached yet. Attach a file from Drive, upload one, drag in an email, or write a note."
        @add="(u, n, k) => emit('add-link', n, u, k)"
        @remove="(id) => emit('remove-link', id)"
      />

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
import { computed, ref } from "vue";
import type { ProjectComment, ProjectLink } from "@/types/projects";
import { normalizeLinks, type LinkKind } from "@/utils/links";
import AttachPanel from "@/components/attach/AttachPanel.vue";

const props = defineProps<{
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

const text = ref("");
const wide = ref(false);

const attached = computed(() => normalizeLinks(props.links));
// The folder prop is the Drive route (/files/Projects/<id>/); uploads go to the same folder.
const dir = computed(() => (props.folder || "/files/Projects/").replace(/^\/files/, "").replace(/\/+$/, "") || "/Projects");

const when = (at: number) =>
  new Date(at).toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "numeric",
    minute: "2-digit",
  });

function addComment() {
  const t = text.value.trim();
  if (!t) return;
  emit("add-comment", t);
  text.value = "";
}
</script>
