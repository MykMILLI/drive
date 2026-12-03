<template>
  <section class="mavae-page">
    <div class="card">
      <div class="card-title"><h2>Mavae</h2></div>
      <div class="card-content">
        <p>
          Mavae is the family assistant from MILLITOP TV and Home Hub. Once she
          is linked to your Drive she can find files, tell you what is in them,
          play them on the TV, and save notes and playlists for you.
        </p>

        <p v-if="error" class="mavae-error" role="alert">{{ error }}</p>
        <p v-if="notice" role="status">{{ notice }}</p>

        <div v-if="loading" class="mavae-status">Checking…</div>
        <div v-else-if="link" class="mavae-status mavae-linked">
          <strong>Linked to your Drive</strong>
          <small>
            Her access {{ expired(link) ? "expired" : "expires" }}
            {{ formatDate(link.expiresAt) }}.
          </small>
          <div class="mavae-actions">
            <a class="button" :href="mavaeUrl" target="_blank" rel="noopener">
              Open Mavae
            </a>
            <button
              type="button"
              class="button"
              :disabled="busy"
              @click="revoke"
            >
              Unlink Mavae
            </button>
          </div>
        </div>
        <div v-else class="mavae-status">
          <strong>Connecting you to Mavae…</strong>
          <p>
            You signed in with your MILLITOP account, so there is nothing to
            approve. Open Mavae once and she links herself to your Drive. This
            page updates on its own when she is ready.
          </p>
          <p v-if="waiting" role="status" class="mavae-hint">Waiting for Mavae…</p>
          <div class="mavae-actions">
            <a
              class="button"
              :href="mavaeUrl"
              target="_blank"
              rel="noopener"
              @click="startWatching"
            >
              Open Mavae
            </a>
            <button
              type="button"
              class="button"
              :disabled="busy"
              @click="refresh"
            >
              Check again
            </button>
          </div>
          <small>
            Signed in with a local Drive account instead? Open Mavae and say
            <em>“link my Drive”</em>; she gives you a link to approve.
          </small>
        </div>
      </div>
    </div>

    <div class="card">
      <div class="card-title"><h3>What she can and can't do</h3></div>
      <div class="card-content">
        <p>She acts as you, so your permissions apply to everything she does.</p>
        <ul>
          <li>Search file and folder names, and read plain-text files you ask about.</li>
          <li>Play video, music and pictures on the TV.</li>
          <li>Save notes in <code>/Notes</code> and playlists in <code>/Playlists</code>.</li>
          <li>Create folders and move or rename files.</li>
          <li><strong>She never deletes or overwrites anything.</strong></li>
        </ul>
        <p class="mavae-hint">
          You can unlink her here at any time. Her access also stops if your
          password changes.
        </p>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { listDevices, revokeDevice, type SyncDevice } from "@/api/desktopSync";

// Where people talk to Mavae. Drive itself never sees what they say to her.
const mavaeUrl = "https://hub.millitop.net/mavae/app";

const devices = ref<SyncDevice[]>([]);
const loading = ref(true);
const busy = ref(false);
const error = ref("");
const notice = ref("");

const link = computed(
  () =>
    devices.value
      .filter((d) => d.mavae && !expired(d))
      .sort(
        (a, b) =>
          new Date(b.expiresAt).getTime() - new Date(a.expiresAt).getTime()
      )[0] ?? null
);

function expired(device: SyncDevice): boolean {
  return new Date(device.expiresAt).getTime() <= Date.now();
}

function formatDate(value: string): string {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleDateString();
}

async function refresh() {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    devices.value = await listDevices();
  } catch {
    error.value = "I couldn't check Mavae's link just now. Try again.";
  } finally {
    busy.value = false;
    loading.value = false;
  }
}

async function revoke() {
  if (!link.value || busy.value) return;
  if (!window.confirm("Unlink Mavae from your Drive?")) return;
  const id = link.value.id;
  busy.value = true;
  error.value = "";
  try {
    await revokeDevice(id);
    devices.value = devices.value.filter((d) => d.id !== id);
    notice.value = "Mavae is unlinked.";
  } catch {
    error.value = "I couldn't unlink Mavae. Try again.";
  } finally {
    busy.value = false;
  }
}

// After she is opened, check every few seconds for a couple of minutes so the
// page flips to "Linked" without a reload.
const waiting = ref(false);
let timer: ReturnType<typeof setInterval> | undefined;

function stopWatching() {
  if (timer) clearInterval(timer);
  timer = undefined;
  waiting.value = false;
}

function startWatching() {
  stopWatching();
  waiting.value = true;
  const until = Date.now() + 2 * 60 * 1000;
  timer = setInterval(async () => {
    try {
      devices.value = await listDevices();
    } catch {
      /* try again on the next tick */
    }
    if (link.value || Date.now() > until) stopWatching();
  }, 4000);
}

onMounted(refresh);
onBeforeUnmount(stopWatching);
</script>

<style scoped>
.mavae-page {
  max-width: 760px;
  margin: 0 auto;
  padding: 1rem;
}
.mavae-status {
  margin: 1rem 0;
  padding: 1rem;
  border: 1px solid #8884;
  border-radius: 12px;
}
.mavae-status small {
  display: block;
  margin-top: 0.3rem;
  opacity: 0.8;
}
.mavae-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  margin-top: 1rem;
}
.mavae-actions .button {
  text-decoration: none;
}
.mavae-error {
  color: #c62828;
}
.mavae-hint {
  opacity: 0.8;
}
</style>
