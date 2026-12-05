<template>
  <div class="guest">
    <div class="guest-card">
      <h1>Drive meeting</h1>
      <p v-if="loading" class="small">Checking your invite...</p>
      <template v-else-if="info?.error">
        <p class="why" role="alert">{{ info.error }}</p>
        <p class="small">Ask the person who invited you for a new link.</p>
      </template>
      <template v-else>
        <h2>{{ info?.title }}</h2>
        <p class="small">
          {{ info?.host }} invited you. When you join, you may wait for them to
          let you in.
        </p>
        <form @submit.prevent="go">
          <label class="small"
            >Your name
            <input
              v-model="name"
              class="input input--block"
              type="text"
              maxlength="60"
              required
              autofocus
            />
          </label>
          <button
            class="button"
            type="submit"
            :disabled="joining || !name.trim()"
          >
            {{ joining ? "Joining..." : "Join the meeting" }}
          </button>
        </form>
        <p v-if="error" class="why" role="alert">{{ error }}</p>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import * as calls from "@/api/calls";

const route = useRoute();
const token = String(route.params.token ?? "");
const loading = ref(true);
const joining = ref(false);
const name = ref("");
const error = ref("");
const info = ref<{ title?: string; host?: string; error?: string } | null>(
  null
);

onMounted(async () => {
  try {
    info.value = await calls.guestInfo(token);
  } catch {
    info.value = { error: "This invite couldn't be opened." };
  } finally {
    loading.value = false;
  }
});

async function go() {
  joining.value = true;
  error.value = "";
  try {
    const r = await calls.guestJoin(token, name.value.trim());
    if (r.url) window.location.href = r.url;
    else error.value = r.error ?? "Couldn't join.";
  } catch {
    error.value = "Couldn't join. Please try again.";
  } finally {
    joining.value = false;
  }
}
</script>

<style scoped>
.guest {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 1rem;
}
.guest-card {
  width: min(28rem, 100%);
  padding: 1.5rem;
  border-radius: 16px;
  border: 1px solid #8884;
  background: var(--surface, #fff);
}
.guest-card form {
  display: grid;
  gap: 0.8rem;
  margin-top: 1rem;
}
</style>
