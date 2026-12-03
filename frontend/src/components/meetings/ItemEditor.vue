<template>
  <form class="panel ied" @submit.prevent>
    <div class="form" style="grid-template-columns: 2fr 1fr 1fr">
      <label class="small">What to cover
        <input :value="item.name" type="text" maxlength="160" @change="set({ name: val($event) || item.name })" />
      </label>
      <label class="small">Office
        <input :value="item.office" type="text" maxlength="60" @change="set({ office: val($event) })" />
      </label>
      <label class="small">Priority
        <select :value="item.priority" @change="set({ priority: val($event) as MeetingPriority })">
          <option v-for="p in priorities" :key="p" :value="p">{{ PRIORITY_LABEL[p] }}</option>
        </select>
      </label>
    </div>
    <div class="form" style="grid-template-columns: 1fr 1fr 1fr">
      <label class="small">Due
        <input :value="item.due" type="text" maxlength="40" placeholder="Dec 20" @change="set({ due: val($event) })" />
      </label>
      <label class="small">Status
        <input :value="item.status" type="text" maxlength="60" placeholder="In progress" @change="set({ status: val($event) })" />
      </label>
      <label class="small">Section
        <select :value="item.section" @change="set({ section: val($event) as MeetingSection })">
          <option v-for="s in sections" :key="s.id" :value="s.id">{{ s.label }}</option>
        </select>
      </label>
    </div>
    <label class="small">Roadblock
      <textarea :value="item.roadblock" rows="2" maxlength="300" placeholder="What is in the way" @change="set({ roadblock: val($event) })"></textarea>
    </label>

    <div>
      <h3 style="margin-bottom: 6px">WHAT I'LL SAY</h3>
      <div v-for="(l, i) in item.lines" :key="i" class="form" style="grid-template-columns: 1fr auto; margin-bottom: 6px">
        <input :value="l.t" type="text" :aria-label="`Line ${i + 1}`" @change="emit('update', editLine(item, i, val($event)))" />
        <button class="btn" type="button" :aria-label="`Remove line ${i + 1}`" @click="emit('update', removeLine(item, i))">Remove</button>
      </div>
      <div class="form" style="grid-template-columns: 1fr auto">
        <input v-model="newLine" type="text" placeholder="Add a line to say" aria-label="New line" @keydown.enter.prevent="pushLine" />
        <button class="btn" type="button" :disabled="!newLine.trim()" @click="pushLine">Add</button>
      </div>
    </div>

    <div>
      <h3 style="margin-bottom: 6px">QUESTIONS</h3>
      <div v-for="q in item.questions" :key="q.id" class="q" style="margin-bottom: 8px">
        <div class="form" style="grid-template-columns: 1fr auto">
          <input :value="q.text" type="text" aria-label="Question" @change="emit('update', editQuestion(item, q.id, val($event) || q.text))" />
          <button class="btn" type="button" @click="emit('update', removeQuestion(item, q.id))">Remove question</button>
        </div>
        <div v-for="(o, i) in q.options" :key="i" class="form" style="grid-template-columns: 1fr auto auto">
          <input :value="o.t" type="text" :aria-label="`Answer ${i + 1}`" @change="emit('update', editOption(item, q.id, i, { t: val($event) || o.t }))" />
          <label class="opt" style="min-height: 40px">
            <input type="checkbox" :checked="o.fu" @change="emit('update', editOption(item, q.id, i, { fu: ($event.target as HTMLInputElement).checked }))" />
            <span>Needs a follow-up</span>
          </label>
          <button class="btn" type="button" :aria-label="`Remove answer ${i + 1}`" @click="emit('update', removeOption(item, q.id, i))">×</button>
        </div>
        <div class="form" style="grid-template-columns: 1fr auto">
          <input v-model="newOption[q.id]" type="text" placeholder="Add an answer" aria-label="New answer" @keydown.enter.prevent="pushOption(q.id)" />
          <button class="btn" type="button" :disabled="!(newOption[q.id] || '').trim()" @click="pushOption(q.id)">Add</button>
        </div>
      </div>
      <div class="form" style="grid-template-columns: 1fr auto">
        <input v-model="newQuestion" type="text" placeholder="Add a question to settle in the meeting" aria-label="New question" @keydown.enter.prevent="pushQuestion" />
        <button class="btn" type="button" :disabled="!newQuestion.trim()" @click="pushQuestion">Add</button>
      </div>
      <div class="small" style="margin-top: 6px">A new question starts with the usual answers. Edit them, and tick the ones that mean a follow-up is needed.</div>
    </div>

    <div>
      <h3 style="margin-bottom: 6px">ATTACHMENTS: FILES, EMAILS, DOCUMENTS, VIDEOS AND LINKS</h3>
      <attach-panel :links="item.links" :dir="dir" empty="Nothing attached to this point yet." @add="(u, n, k) => emit('add-link', u, n, k)" @remove="(id) => emit('remove-link', id)" />
    </div>

    <div style="display: flex; gap: 8px; flex-wrap: wrap">
      <button class="btn pri" type="button" @click="emit('done')">Done editing</button>
      <button class="btn" :class="{ pri: armDelete }" type="button" @click="drop">{{ armDelete ? "Click again to remove" : "Remove this point" }}</button>
    </div>
  </form>
</template>

<script setup lang="ts">
import { reactive, ref } from "vue";
import {
  PRIORITIES,
  PRIORITY_LABEL,
  SECTIONS,
  addLine,
  addOption,
  addQuestion,
  editLine,
  editOption,
  editQuestion,
  removeLine,
  removeOption,
  removeQuestion,
} from "@/utils/meetingLogic";
import type { MeetingItem, MeetingPriority, MeetingSection } from "@/types/meetings";
import type { LinkKind } from "@/utils/links";
import AttachPanel from "@/components/attach/AttachPanel.vue";

const props = defineProps<{ item: MeetingItem; dir: string }>();
const emit = defineEmits<{
  (e: "update", item: MeetingItem): void;
  (e: "remove"): void;
  (e: "done"): void;
  (e: "add-link", url: string, name: string, kind?: LinkKind): void;
  (e: "remove-link", id: string): void;
}>();

const priorities = PRIORITIES;
const sections = SECTIONS;
const val = (e: Event) => (e.target as HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement).value.trim();
const set = (patch: Partial<MeetingItem>) => emit("update", { ...props.item, ...patch });

const newLine = ref("");
const pushLine = () => {
  emit("update", addLine(props.item, newLine.value));
  newLine.value = "";
};
const newQuestion = ref("");
const pushQuestion = () => {
  emit("update", addQuestion(props.item, newQuestion.value));
  newQuestion.value = "";
};
const newOption = reactive<Record<string, string>>({});
const pushOption = (qid: string) => {
  emit("update", addOption(props.item, qid, newOption[qid] || ""));
  newOption[qid] = "";
};

const armDelete = ref(false);
const drop = () => {
  if (!armDelete.value) {
    armDelete.value = true;
    window.setTimeout(() => (armDelete.value = false), 4000);
    return;
  }
  emit("remove");
};
</script>

<style scoped>
.ied {
  display: grid;
  gap: 12px;
}
@media (max-width: 700px) {
  .ied .form {
    grid-template-columns: 1fr !important;
  }
}
</style>
