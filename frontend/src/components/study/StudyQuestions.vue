<template>
  <ol class="study-questions">
    <li v-for="q in questions" :key="q.id" class="study-question">
      <p>{{ q.prompt }}</p>
      <template v-if="choicesFor(q)">
        <label
          v-for="choice in choicesFor(q)"
          :key="choice"
          class="study-choice"
        >
          <input
            type="radio"
            :name="q.id"
            :value="choice"
            :checked="modelValue[q.id] === choice"
            @change="set(q.id, choice)"
          />
          {{ choice }}
        </label>
      </template>
      <textarea
        v-else
        class="input input--block"
        rows="2"
        maxlength="2000"
        :value="modelValue[q.id] ?? ''"
        @input="set(q.id, ($event.target as HTMLTextAreaElement).value)"
      />
      <p
        v-if="resultFor(q.id)"
        :class="resultFor(q.id)!.credit >= 0.75 ? 'study-ok' : 'study-no'"
      >
        {{ resultFor(q.id)!.credit >= 0.75 ? "✓" : "✗" }}
        {{ resultFor(q.id)!.feedback }}
        <template
          v-if="resultFor(q.id)!.credit < 0.75 && resultFor(q.id)!.answer"
        >
          (Answer: {{ resultFor(q.id)!.answer }})
        </template>
      </p>
    </li>
  </ol>
</template>

<script setup lang="ts">
import type { StudyQuestion, StudyResult } from "@/api/study";

const props = defineProps<{
  questions: StudyQuestion[];
  modelValue: Record<string, string>;
  results?: StudyResult[];
}>();
const emit = defineEmits<{
  (e: "update:modelValue", value: Record<string, string>): void;
}>();

function choicesFor(q: StudyQuestion): string[] | null {
  if (q.type === "truefalse") return ["True", "False"];
  if (q.type === "choice" && q.choices?.length) return q.choices;
  return null;
}

function set(id: string, value: string) {
  emit("update:modelValue", { ...props.modelValue, [id]: value });
}

function resultFor(id: string): StudyResult | undefined {
  return props.results?.find((r) => r.id === id);
}
</script>

<style scoped>
.study-questions {
  list-style: none;
  counter-reset: q;
  padding: 0;
  margin: 0.5rem 0;
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
}
.study-question {
  counter-increment: q;
}
.study-question > p:first-child {
  font-weight: 600;
  margin: 0 0 0.6rem;
  line-height: 1.5;
}
.study-question > p:first-child::before {
  content: counter(q) ". ";
  color: var(--accent, #2f6fed);
}
.study-choice {
  display: flex;
  gap: 0.75rem;
  align-items: center;
  margin: 0.4rem 0;
  padding: 0.7rem 0.9rem;
  border: 1px solid var(--borderPrimary, #e3e7ee);
  border-radius: 12px;
  cursor: pointer;
  line-height: 1.4;
  transition: border-color 0.15s, background 0.15s;
}
.study-choice:hover {
  border-color: var(--accent, #2f6fed);
}
.study-choice:has(input:checked) {
  border-color: var(--accent, #2f6fed);
  background: var(--accent-soft, rgba(47, 111, 237, 0.1));
}
.study-choice input {
  accent-color: var(--accent, #2f6fed);
  margin: 0;
}
.study-question textarea {
  width: 100%;
  box-sizing: border-box;
  border-radius: 10px;
}
.study-ok,
.study-no {
  margin: 0.5rem 0 0;
  padding: 0.6rem 0.8rem;
  border-radius: 10px;
  font-size: 0.92rem;
  line-height: 1.5;
}
.study-ok {
  color: #1f8a55;
  background: rgba(48, 164, 108, 0.14);
}
.study-no {
  color: #c2410c;
  background: rgba(245, 165, 36, 0.16);
}
</style>
