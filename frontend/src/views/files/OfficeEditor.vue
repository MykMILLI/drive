<template>
  <div class="office">
    <header-bar>
      <action icon="close" :label="t('buttons.close')" @action="close()" />
      <title>{{ session?.name ?? fileStore.req?.name ?? "" }}</title>
      <span v-if="session && !session.can_write" class="office-ro"
        >Read only</span
      >
    </header-bar>
    <div v-if="error" class="office-msg" role="alert">
      <p>{{ error }}</p>
      <button type="button" class="button" @click="load">Try again</button>
    </div>
    <div v-else-if="!ready" class="office-msg" role="status">
      Opening the document...
    </div>
    <form
      v-if="session"
      ref="form"
      :action="session.url"
      method="post"
      target="office-frame"
      class="office-form"
    >
      <input type="hidden" name="access_token" :value="session.access_token" />
      <input
        type="hidden"
        name="access_token_ttl"
        :value="String(session.access_token_ttl)"
      />
    </form>
    <iframe
      v-show="ready && !error"
      name="office-frame"
      class="office-frame"
      title="Office editor"
      allow="clipboard-read; clipboard-write; fullscreen"
      allowfullscreen
    />
  </div>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import HeaderBar from "@/components/header/HeaderBar.vue";
import Action from "@/components/header/Action.vue";
import { useFileStore } from "@/stores/file";
import { openDocument, type OfficeSession } from "@/api/office";
import url from "@/utils/url";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const fileStore = useFileStore();

const session = ref<OfficeSession | null>(null);
const form = ref<HTMLFormElement | null>(null);
const ready = ref(false);
const error = ref("");

async function load() {
  error.value = "";
  ready.value = false;
  try {
    session.value = await openDocument(route.path);
    await nextTick();
    form.value?.submit();
  } catch (e) {
    const message = e instanceof Error ? e.message : String(e);
    try {
      error.value = (JSON.parse(message) as { error?: string }).error ?? "";
    } catch {
      /* not JSON */
    }
    error.value ||= "The document couldn't be opened. Please try again.";
  }
}

// Messages from the editor (same origin: Drive serves it).
function onMessage(e: MessageEvent) {
  if (e.origin !== window.location.origin) return;
  let msg: { MessageId?: string; Values?: { Status?: string } } = {};
  try {
    msg = typeof e.data === "string" ? JSON.parse(e.data) : e.data;
  } catch {
    return;
  }
  if (msg.MessageId === "App_LoadingStatus") ready.value = true;
  if (msg.MessageId === "UI_Close") close();
}

function close() {
  router.push({ path: url.removeLastDir(route.path) + "/" });
}

onMounted(() => {
  window.addEventListener("message", onMessage);
  // If the editor never says it's ready, show it anyway after a moment.
  setTimeout(() => (ready.value = true), 6000);
  void load();
});
onBeforeUnmount(() => window.removeEventListener("message", onMessage));
</script>

<style scoped>
.office {
  position: fixed;
  inset: 0;
  z-index: 100;
  display: flex;
  flex-direction: column;
  background: var(--background, #fff);
}
.office-frame {
  flex: 1;
  width: 100%;
  border: 0;
  background: #fff;
}
.office-form {
  display: none;
}
.office-msg {
  padding: 2rem;
  text-align: center;
}
.office-ro {
  margin-left: 0.5rem;
  font-size: 0.85em;
  opacity: 0.7;
}
</style>
