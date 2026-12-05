<template>
  <section class="panel vc">
    <div class="vc-head">
      <div>
        <h2>Video meetings</h2>
        <div class="small">
          Private, protected calls on your own server. Only people you invite
          (or give a guest link) can get in.
        </div>
      </div>
      <span class="sp"></span>
      <button class="btn pri" type="button" :disabled="busy" @click="startNow">
        Start a meeting now
      </button>
      <button class="btn" type="button" @click="scheduling = !scheduling">
        Schedule
      </button>
    </div>

    <form v-if="scheduling" class="vc-form" @submit.prevent="schedule">
      <label class="small"
        >Title
        <input
          v-model="form.title"
          type="text"
          maxlength="160"
          placeholder="Weekly check-in"
        />
      </label>
      <div class="vc-row">
        <label class="small"
          >When
          <input v-model="form.start" type="datetime-local" required />
        </label>
        <label class="small"
          >Minutes
          <input
            v-model.number="form.minutes"
            type="number"
            min="5"
            max="720"
          />
        </label>
      </div>
      <label class="small"
        >Invite (email addresses, separated by commas)
        <input
          v-model="form.invitees"
          type="text"
          placeholder="rachel@example.com, melody@example.com"
        />
      </label>
      <label class="small"
        >Notes (optional)
        <textarea v-model="form.notes" rows="2" maxlength="4000" />
      </label>
      <div>
        <button class="btn pri" type="submit" :disabled="busy">
          Schedule meeting
        </button>
      </div>
    </form>

    <p v-if="error" class="why" role="alert">{{ error }}</p>
    <p v-if="notice" class="small" role="status">{{ notice }}</p>

    <div v-if="!items.length && !loading" class="small vc-none">
      Nothing scheduled. Start one now, or schedule a meeting and invite people.
    </div>
    <ul v-else class="vc-list">
      <li v-for="c in items" :key="c.id" :class="{ live: isLive(c) }">
        <div class="vc-info">
          <strong>{{ c.title }}</strong>
          <span class="small">
            {{ when(c) }}
            <template v-if="c.invitees.length">
              · {{ c.invitees.length }} invited
            </template>
            <template v-if="!c.isHost">
              · hosted by {{ short(c.host) }}</template
            >
          </span>
        </div>
        <span class="sp"></span>
        <button
          class="btn pri"
          type="button"
          :disabled="busy"
          @click="joinCall(c)"
        >
          {{ c.isHost ? "Host" : "Join" }}
        </button>
        <button
          v-if="c.isHost"
          class="btn"
          type="button"
          :disabled="busy"
          title="A link for someone without a Drive account. It expires."
          @click="guest(c)"
        >
          Guest link
        </button>
        <button
          v-if="c.isHost"
          class="btn"
          type="button"
          :disabled="busy"
          @click="cancel(c)"
        >
          Cancel
        </button>
      </li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref } from "vue";
import * as calls from "@/api/calls";
import type { Call } from "@/api/calls";

const items = ref<Call[]>([]);
const loading = ref(true);
const busy = ref(false);
const scheduling = ref(false);
const error = ref("");
const notice = ref("");
const form = reactive({
  title: "",
  start: "",
  minutes: 60,
  invitees: "",
  notes: "",
});

const short = (e: string) => e.split("@")[0];
const isLive = (c: Call) => {
  const now = Date.now();
  return (
    new Date(c.start).getTime() - 15 * 60000 <= now &&
    now <= new Date(c.end).getTime()
  );
};
function when(c: Call): string {
  const s = new Date(c.start);
  if (c.instant && isLive(c)) return "Happening now";
  return s.toLocaleString(undefined, {
    weekday: "short",
    month: "short",
    day: "numeric",
    hour: "numeric",
    minute: "2-digit",
  });
}

async function load() {
  try {
    items.value = await calls.list();
  } catch {
    error.value = "Couldn't load your meetings.";
  } finally {
    loading.value = false;
  }
}

async function act(work: () => Promise<void>) {
  busy.value = true;
  error.value = notice.value = "";
  try {
    await work();
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e);
  } finally {
    busy.value = false;
  }
}

function open(url: string) {
  // A new tab keeps Drive open and lets the browser ask for the camera and microphone.
  const w = window.open(url, "_blank", "noopener");
  if (!w) window.location.href = url;
}

const startNow = () =>
  act(async () => {
    const c = await calls.create({
      title: form.title || "Quick meeting",
      instant: true,
      minutes: 120,
    });
    const r = await calls.join(c.id);
    await load();
    if (r.url) open(r.url);
    else error.value = r.error ?? "Couldn't start the meeting.";
  });

const schedule = () =>
  act(async () => {
    const start = new Date(form.start);
    if (Number.isNaN(start.getTime())) throw new Error("Pick a date and time.");
    await calls.create({
      title: form.title || "Meeting",
      start: start.toISOString(),
      minutes: form.minutes || 60,
      invitees: form.invitees.split(/[,;\s]+/).filter(Boolean),
      notes: form.notes,
    });
    form.title = form.invitees = form.notes = "";
    scheduling.value = false;
    notice.value =
      "Scheduled. Invited people see it in their Meetings and Calendar.";
    await load();
  });

const joinCall = (c: Call) =>
  act(async () => {
    const r = await calls.join(c.id);
    if (r.url) open(r.url);
    else error.value = r.error ?? "Couldn't join.";
  });

const guest = (c: Call) =>
  act(async () => {
    const g = await calls.guestLink(c.id);
    const link = `${window.location.origin}${g.path}`;
    try {
      await navigator.clipboard.writeText(link);
      notice.value = `Guest link copied. It expires ${new Date(g.expires).toLocaleString()}. Guests wait for you to let them in.`;
    } catch {
      notice.value = `Guest link: ${link}`;
    }
  });

const cancel = (c: Call) =>
  act(async () => {
    if (!window.confirm(`Cancel "${c.title}"?`)) return;
    await calls.remove(c.id);
    await load();
  });

let timer: ReturnType<typeof setInterval>;
onMounted(() => {
  void load();
  timer = setInterval(load, 60000);
});
onBeforeUnmount(() => clearInterval(timer));
</script>

<style scoped>
.vc {
  margin-bottom: 1.2rem;
}
.vc-head {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  align-items: center;
}
.vc-head h2 {
  margin: 0;
}
.vc-form {
  display: grid;
  gap: 0.6rem;
  margin: 0.8rem 0;
}
.vc-row {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 0.6rem;
}
.vc-list {
  list-style: none;
  padding: 0;
  margin: 0.8rem 0 0;
  display: grid;
  gap: 0.5rem;
}
.vc-list li {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
  padding: 0.6rem 0.8rem;
  border: 1px solid #8884;
  border-radius: 10px;
}
.vc-list li.live {
  border-color: #2e7d32;
  background: #2e7d3214;
}
.vc-info {
  display: grid;
}
.vc-none {
  margin-top: 0.8rem;
}
</style>
