<template>
  <div v-if="visible" class="ask-mavae">
    <section v-if="open" class="am-panel" role="dialog" aria-label="Mavae">
      <header>
        <strong>Mavae</strong>
        <a class="am-chip am-link" :href="appUrl" target="_blank" rel="noopener" title="Open the Mavae app">App</a>
        <a class="am-chip am-link" :href="tvUrl" target="_blank" rel="noopener" title="MILLITOP TV">TV</a>
        <button class="am-icon" type="button" aria-label="Close Mavae" @click="open = false">&times;</button>
      </header>
      <div class="am-log" aria-live="polite">
        <div class="am-msg">
          {{ greeting }}
          <div class="am-actions">
            <button v-for="a in asks" :key="a.id" type="button" class="am-chip" @click="send(a.text)">{{ a.label }}</button>
          </div>
        </div>
      </div>
      <form class="am-form" @submit.prevent="send(question)">
        <input v-model="question" type="text" maxlength="1500" placeholder="Talk to Mavae…" aria-label="Talk to Mavae" />
        <button type="submit">Send</button>
      </form>
    </section>
    <button class="am-fab" type="button" aria-label="Ask Mavae" :aria-expanded="open" @click="open = !open">
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M12 3l1.8 4.8L18.6 9.6l-4.8 1.8L12 16.2l-1.8-4.8L5.4 9.6l4.8-1.8z" /><path d="M19 15l.8 2.2L22 18l-2.2.8L19 21l-.8-2.2L16 18l2.2-.8z" /></svg>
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
import { MAVAE_ASK_URL, askPrompt, askUrl, describeContext, quickAsks } from "@/utils/askMavae";

const route = useRoute();
const auth = useAuthStore();
const files = useFileStore();

const open = ref(false);
const question = ref("");

const appUrl = MAVAE_ASK_URL;
const tvUrl = "https://hub.millitop.net/go/millitop";

// On every page once signed in (not the login page or a public share).
const visible = computed(() => auth.isLoggedIn && route.name !== "Login");

const ctx = computed(() => describeContext({ route: route.path, req: files.req, selected: files.selected }));
const asks = computed(() => quickAsks(ctx.value));

const first = computed(() => {
  const n = (auth.user?.username || "").split("@")[0].split(/[._\s-]/)[0];
  return n ? n.charAt(0).toUpperCase() + n.slice(1) : "there";
});
const greeting = computed(() => {
  const c = ctx.value;
  const about =
    c.kind === "page"
      ? "I can see your Drive."
      : c.kind === "file" || c.kind === "selection" || c.kind === "folder"
      ? `I can see ${c.title} in your Drive.`
      : `I can see ${c.title}.`;
  return `Hi ${first.value}! ${about} What can I do for you?`;
});

watch(
  () => route.fullPath,
  () => (open.value = false)
);

async function send(text: string) {
  const prompt = askPrompt(ctx.value, text);
  try {
    await copy({ text: prompt });
  } catch (e) {
    /* copying is only a convenience */
  }
  window.open(askUrl(prompt), "_blank", "noopener");
  question.value = "";
}
</script>

<style scoped>
/* Same look as the Ask Mavae button and panel in Home Hub and MILLITOP TV. */
.ask-mavae {
  font-family: Inter, "Segoe UI", system-ui, sans-serif;
}
.am-fab {
  position: fixed;
  right: 18px;
  bottom: 18px;
  z-index: 9000;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  border: 0;
  border-radius: 999px;
  background: #8b5cf6;
  color: #fff;
  font: inherit;
  font-weight: 700;
  font-size: 15px;
  box-shadow: 0 10px 30px rgba(76, 29, 149, 0.45);
  cursor: pointer;
}
.am-fab:focus-visible,
.am-panel button:focus-visible,
.am-panel a:focus-visible {
  outline: 3px solid #fff;
  outline-offset: 2px;
}
.am-panel {
  position: fixed;
  right: 18px;
  bottom: 84px;
  z-index: 9001;
  width: min(390px, calc(100vw - 24px));
  max-height: min(580px, calc(100vh - 110px));
  display: flex;
  flex-direction: column;
  background: #15172e;
  color: #e8e9f7;
  border: 1px solid #2a2d52;
  border-radius: 18px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.5);
  font-size: 14px;
  overflow: hidden;
}
.am-panel header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 14px;
  border-bottom: 1px solid #2a2d52;
}
.am-panel header strong {
  flex: 1;
  font-size: 16px;
}
.am-log {
  flex: 1;
  overflow-y: auto;
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  line-height: 1.45;
}
.am-msg {
  align-self: flex-start;
  max-width: 88%;
  padding: 9px 12px;
  border-radius: 14px;
  border-bottom-left-radius: 4px;
  background: #1f2244;
  white-space: pre-wrap;
}
.am-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 8px;
}
.am-chip {
  display: inline-block;
  padding: 6px 10px;
  border-radius: 999px;
  border: 1px solid #4c4f86;
  color: #ddd6fe;
  text-decoration: none;
  font: inherit;
  font-size: 13px;
  background: none;
  cursor: pointer;
}
.am-chip:hover {
  background: #272a52;
}
.am-link {
  border-color: #8b5cf6;
}
.am-icon {
  width: 34px;
  height: 34px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  border: 1px solid #4c4f86;
  background: none;
  color: #ddd6fe;
  font-size: 18px;
  cursor: pointer;
}
.am-form {
  display: flex;
  gap: 8px;
  padding: 10px;
  border-top: 1px solid #2a2d52;
}
.am-form input {
  flex: 1;
  min-width: 0;
  padding: 10px 12px;
  border-radius: 12px;
  border: 1px solid #2a2d52;
  background: #0f1126;
  color: #e8e9f7;
  font: inherit;
  font-size: 14px;
}
.am-form button {
  padding: 10px 14px;
  border: 0;
  border-radius: 12px;
  background: #8b5cf6;
  color: #fff;
  font: inherit;
  font-weight: 700;
  cursor: pointer;
}
@media (max-width: 640px) {
  .am-fab {
    bottom: 76px;
    right: 12px;
    padding: 12px;
  }
  .am-label {
    display: none;
  }
  .am-panel {
    right: 12px;
    bottom: 136px;
  }
}
</style>
