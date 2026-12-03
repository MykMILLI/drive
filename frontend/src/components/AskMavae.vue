<template>
  <div v-if="visible" class="ask-mavae">
    <div v-if="open" class="am-panel" role="dialog" aria-label="Ask Mavae">
      <div class="am-head">
        <span class="am-av" aria-hidden="true">M</span>
        <div class="am-title">
          <b>Ask Mavae</b>
          <small>About {{ ctx.title }}</small>
        </div>
        <button class="am-x" type="button" aria-label="Close" @click="open = false">✕</button>
      </div>
      <button v-for="a in asks" :key="a.id" class="am-ask" type="button" @click="send(a.text)">{{ a.label }}</button>
      <form class="am-form" @submit.prevent="send(question)">
        <input v-model="question" type="text" maxlength="1500" placeholder="Ask her anything about this" aria-label="Your question" />
        <button class="am-go" type="submit">Ask</button>
      </form>
      <small class="am-note">
        She has access to your Drive and knows what you are looking at. This opens her in a new tab with it
        already explained.<span v-if="copied"> The question was copied too.</span>
      </small>
    </div>
    <button class="am-fab" type="button" :aria-expanded="open" @click="open = !open">
      <span class="am-av" aria-hidden="true">M</span>
      <span class="am-label">Ask Mavae</span>
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { useAuthStore } from "@/stores/auth";
import { useFileStore } from "@/stores/file";
import { copy } from "@/utils/clipboard";
import { askPrompt, askUrl, describeContext, quickAsks } from "@/utils/askMavae";

const route = useRoute();
const auth = useAuthStore();
const files = useFileStore();

const open = ref(false);
const question = ref("");
const copied = ref(false);

// On every page once signed in (not the login page or a public share).
const visible = computed(
  () => auth.isLoggedIn && route.name !== "Login" && !(route.name === "Share" && !auth.isLoggedIn)
);

const ctx = computed(() =>
  describeContext({ route: route.path, req: files.req, selected: files.selected })
);
const asks = computed(() => quickAsks(ctx.value));

watch(
  () => route.fullPath,
  () => {
    open.value = false;
    copied.value = false;
  }
);

async function send(text: string) {
  const prompt = askPrompt(ctx.value, text);
  copied.value = false;
  try {
    await copy({ text: prompt });
    copied.value = true;
  } catch (e) {
    /* copying is only a convenience */
  }
  window.open(askUrl(prompt), "_blank", "noopener");
  question.value = "";
}
</script>

<style scoped>
.ask-mavae {
  position: fixed;
  right: max(16px, env(safe-area-inset-right, 0px));
  bottom: max(16px, env(safe-area-inset-bottom, 0px));
  z-index: 40;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 10px;
  max-width: calc(100vw - 32px);
}
.am-fab {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 44px;
  padding: 0 16px 0 8px;
  border-radius: 99px;
  border: 1px solid var(--borderPrimary);
  background: var(--surfaceRaised);
  color: var(--textSecondary);
  font: inherit;
  font-weight: 600;
  cursor: pointer;
  box-shadow: var(--shadow-md);
}
.am-fab:hover {
  border-color: #8e4ec6;
}
.am-av {
  width: 30px;
  height: 30px;
  border-radius: 50%;
  background: #8e4ec6;
  color: #fff;
  font-weight: 800;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
}
.am-panel {
  width: min(360px, calc(100vw - 32px));
  max-height: min(70vh, 560px);
  overflow: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 14px;
  border-radius: var(--radius-lg, 16px);
  border: 1px solid var(--borderPrimary);
  background: var(--surfaceRaised);
  color: var(--textSecondary);
  box-shadow: var(--shadow-lg);
}
.am-head {
  display: flex;
  align-items: center;
  gap: 10px;
}
.am-title {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.am-title small {
  color: var(--textPrimary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.am-x {
  border: 0;
  background: none;
  color: var(--textPrimary);
  font-size: 16px;
  min-width: 36px;
  min-height: 36px;
  cursor: pointer;
}
.am-ask {
  text-align: left;
  min-height: 42px;
  padding: 0 12px;
  border-radius: 10px;
  border: 1px solid rgba(142, 78, 198, 0.35);
  background: rgba(142, 78, 198, 0.1);
  color: var(--textSecondary);
  font: inherit;
  font-weight: 600;
  cursor: pointer;
}
.am-ask:hover {
  background: rgba(142, 78, 198, 0.18);
}
.am-form {
  display: flex;
  gap: 8px;
}
.am-form input {
  flex: 1;
  min-width: 0;
  min-height: 42px;
  padding: 0 12px;
  border-radius: 10px;
  border: 1px solid var(--borderSecondary);
  background: var(--surfacePrimary);
  color: var(--textSecondary);
  font: inherit;
}
.am-go {
  min-height: 42px;
  padding: 0 16px;
  border-radius: 10px;
  border: 0;
  background: var(--accent);
  color: var(--accent-contrast);
  font: inherit;
  font-weight: 700;
  cursor: pointer;
}
.am-note {
  color: var(--textPrimary);
  line-height: 1.4;
}
@media (max-width: 600px) {
  .am-label {
    display: none;
  }
  .am-fab {
    padding: 0 8px;
  }
}
</style>
