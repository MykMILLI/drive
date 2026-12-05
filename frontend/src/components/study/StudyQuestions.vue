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
  padding-left: 1.2rem;
}
.study-question {
  margin-bottom: 0.9rem;
}
.study-choice {
  display: block;
  margin: 0.2rem 0;
  cursor: pointer;
}
.study-ok {
  color: #2e7d32;
}
.study-no {
  color: #c62828;
}
</style>
