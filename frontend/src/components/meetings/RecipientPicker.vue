<template>
  <div class="picker">
    <div class="chips">
      <span v-for="e in modelValue" :key="e" class="pchip">
        {{ label(e) }}
        <button type="button" :aria-label="`Remove ${e}`" @click="remove(e)">×</button>
      </span>
      <span v-if="!modelValue.length" class="muted">Nobody picked yet.</span>
    </div>
    <input
      v-model="query"
      type="text"
      placeholder="Type a name or email, then Enter"
      aria-label="Add a recipient"
      style="width: 100%"
      @keydown.enter.prevent="addTyped"
    />
    <div v-if="suggestions.length" class="sug">
      <button v-for="c in suggestions" :key="c.email" type="button" @click="add(c.email)">
        {{ c.name }} <span class="muted">{{ c.email }}</span>
      </button>
    </div>
    <p class="muted" style="font-size: 0.8em; margin: 0.5em 0 0">
      Your address book remembers everyone you send a recap to, most used first.
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import type { Contact } from "@/types/meetings";
import { addContact, parseEmails, suggestContacts } from "@/utils/meetingLogic";

const props = defineProps<{ modelValue: string[]; contacts: Contact[] }>();
const emit = defineEmits<{
  (e: "update:modelValue", v: string[]): void;
  (e: "update:contacts", v: Contact[]): void;
}>();

const query = ref("");

const label = (email: string) => {
  const c = props.contacts.find((x) => x.email === email);
  return c ? c.name : email;
};

const suggestions = computed(() =>
  suggestContacts(props.contacts, query.value, 8).filter(
    (c) => !props.modelValue.includes(c.email)
  )
);

const add = (email: string) => {
  const e = email.toLowerCase();
  if (!props.modelValue.includes(e)) emit("update:modelValue", [...props.modelValue, e]);
  query.value = "";
};

const remove = (email: string) =>
  emit("update:modelValue", props.modelValue.filter((e) => e !== email));

const addTyped = () => {
  const emails = parseEmails(query.value);
  if (emails.length) {
    let book = props.contacts;
    emails.forEach((e) => (book = addContact(book, e)));
    if (book !== props.contacts) emit("update:contacts", book);
    const next = [...props.modelValue];
    emails.forEach((e) => {
      if (!next.includes(e)) next.push(e);
    });
    emit("update:modelValue", next);
    query.value = "";
    return;
  }
  // A name typed on its own picks the best match from the address book.
  const top = suggestions.value[0];
  if (top) add(top.email);
};
</script>
