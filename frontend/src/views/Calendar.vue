<template>
  <div class="cal-root">
    <header-bar showMenu />
    <div class="cal-wrap">
      <div class="cal-top">
        <div>
          <h1>Calendar</h1>
          <div class="cal-sub">
            Your meetings, your Home Hub calendar and any calendars you add.
          </div>
        </div>
        <span class="cal-sp"></span>
        <button class="button button--flat" type="button" @click="shift(-1)">
          ‹
        </button>
        <strong class="cal-month">{{ monthLabel }}</strong>
        <button class="button button--flat" type="button" @click="shift(1)">
          ›
        </button>
        <button class="button button--flat" type="button" @click="today">
          Today
        </button>
        <router-link class="button" to="/meetings"
          >Schedule a meeting</router-link
        >
      </div>

      <p v-for="n in notes" :key="n" class="cal-note" role="status">{{ n }}</p>

      <div class="cal-grid" role="grid" :aria-label="monthLabel">
        <div v-for="d in weekdays" :key="d" class="cal-dow">{{ d }}</div>
        <button
          v-for="cell in cells"
          :key="cell.key"
          type="button"
          class="cal-cell"
          :class="{
            out: !cell.inMonth,
            today: cell.isToday,
            sel: cell.key === selected,
          }"
          @click="selected = cell.key"
        >
          <span class="cal-num">{{ cell.day }}</span>
          <span
            v-for="e in cell.events.slice(0, 3)"
            :key="e.id"
            class="cal-chip"
            :style="{ background: e.color }"
            >{{ e.title }}</span
          >
          <span v-if="cell.events.length > 3" class="cal-more"
            >+{{ cell.events.length - 3 }} more</span
          >
        </button>
      </div>

      <section class="cal-day">
        <h2>{{ selectedLabel }}</h2>
        <p v-if="!dayEvents.length" class="cal-sub">Nothing on this day.</p>
        <ul v-else class="cal-list">
          <li v-for="e in dayEvents" :key="e.id">
            <span class="dot" :style="{ background: e.color }"></span>
            <div class="cal-info">
              <strong>{{ e.title }}</strong>
              <span class="cal-sub">
                {{ timeLabel(e)
                }}<template v-if="e.location"> · {{ e.location }}</template> ·
                {{ sourceName(e) }}
              </span>
            </div>
            <span class="cal-sp"></span>
            <button
              v-if="e.callId"
              class="button"
              type="button"
              @click="joinCall(e.callId)"
            >
              {{ e.hosting ? "Host" : "Join" }}
            </button>
          </li>
        </ul>
      </section>

      <section class="cal-src">
        <h2>Calendars</h2>
        <label class="cal-check">
          <input
            type="checkbox"
            :checked="src.hub"
            @change="toggleHub(($event.target as HTMLInputElement).checked)"
          />
          Home Hub (linked to your sign-in)
        </label>
        <ul class="cal-feeds">
          <li v-for="f in src.feeds" :key="f.id">
            <span class="dot" :style="{ background: f.color }"></span>
            {{ f.name }}
            <button
              class="button button--flat"
              type="button"
              @click="removeFeed(f.id)"
            >
              Remove
            </button>
          </li>
        </ul>
        <form class="cal-add" @submit.prevent="addFeed">
          <input
            v-model="feed.name"
            class="input"
            type="text"
            maxlength="60"
            placeholder="Name (Work, School...)"
          />
          <input
            v-model="feed.url"
            class="input"
            type="url"
            required
            placeholder="Calendar link (https:// or webcal://...ics)"
          />
          <button class="button" type="submit" :disabled="adding">
            Add calendar
          </button>
        </form>
        <p class="cal-sub">
          In Google Calendar, Outlook or iCloud, choose "Secret address in iCal
          format" (or "Publish calendar") and paste that link here. It stays
          private to your Drive.
        </p>
        <p class="cal-sub">
          To see this calendar on your phone, or to bring in iCloud, Fastmail or
          Nextcloud calendars,
          <router-link to="/settings/connect-apps">connect apps</router-link>.
        </p>
        <p v-if="error" class="cal-err" role="alert">{{ error }}</p>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import HeaderBar from "@/components/header/HeaderBar.vue";
import * as cal from "@/api/calendar";
import * as calls from "@/api/calls";

const weekdays = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
const ymd = (d: Date) =>
  `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;

const cursor = ref(
  new Date(new Date().getFullYear(), new Date().getMonth(), 1)
);
const selected = ref(ymd(new Date()));
const items = ref<cal.CalEvent[]>([]);
const notes = ref<string[]>([]);
const src = ref<cal.CalSources>({ hub: true, feeds: [] });
const feed = reactive({ name: "", url: "" });
const adding = ref(false);
const error = ref("");

const monthLabel = computed(() =>
  cursor.value.toLocaleDateString(undefined, { month: "long", year: "numeric" })
);

/** Which local days an event touches. */
function daysOf(e: cal.CalEvent): string[] {
  const start = e.allDay ? new Date(`${e.start}T00:00:00`) : new Date(e.start);
  let end = e.allDay ? new Date(`${e.end}T00:00:00`) : new Date(e.end);
  if (e.allDay || end <= start)
    end = new Date(end.getTime() - (e.allDay ? 1 : 0));
  const out: string[] = [];
  const d = new Date(start.getFullYear(), start.getMonth(), start.getDate());
  for (let i = 0; i < 40 && d <= end; i++) {
    out.push(ymd(d));
    d.setDate(d.getDate() + 1);
  }
  return out.length ? out : [ymd(start)];
}

const byDay = computed(() => {
  const map = new Map<string, cal.CalEvent[]>();
  for (const e of items.value)
    for (const key of daysOf(e)) {
      if (!map.has(key)) map.set(key, []);
      map.get(key)!.push(e);
    }
  return map;
});

const cells = computed(() => {
  const first = cursor.value;
  const start = new Date(
    first.getFullYear(),
    first.getMonth(),
    1 - first.getDay()
  );
  const todayKey = ymd(new Date());
  return Array.from({ length: 42 }, (_, i) => {
    const d = new Date(
      start.getFullYear(),
      start.getMonth(),
      start.getDate() + i
    );
    const key = ymd(d);
    return {
      key,
      day: d.getDate(),
      inMonth: d.getMonth() === first.getMonth(),
      isToday: key === todayKey,
      events: byDay.value.get(key) ?? [],
    };
  });
});

const dayEvents = computed(() => byDay.value.get(selected.value) ?? []);
const selectedLabel = computed(() =>
  new Date(`${selected.value}T00:00:00`).toLocaleDateString(undefined, {
    weekday: "long",
    month: "long",
    day: "numeric",
  })
);

const timeLabel = (e: cal.CalEvent) =>
  e.allDay
    ? "All day"
    : `${new Date(e.start).toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" })} – ${new Date(e.end).toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" })}`;

function sourceName(e: cal.CalEvent): string {
  if (e.source === "calls") return "Video meeting";
  if (e.source === "hub") return "Home Hub";
  if (e.source === "own") return "Drive calendar (phone and desktop apps)";
  if (e.source.startsWith("dav:")) return "Linked calendar account";
  return (
    src.value.feeds.find((f) => `feed:${f.id}` === e.source)?.name ?? "Calendar"
  );
}

async function load() {
  const first = cells.value[0].key;
  const last = cells.value[cells.value.length - 1].key;
  try {
    const r = await cal.events(first, last);
    items.value = r.events;
    notes.value = r.notes;
  } catch {
    notes.value = ["Couldn't load the calendar."];
  }
}

function shift(n: number) {
  cursor.value = new Date(
    cursor.value.getFullYear(),
    cursor.value.getMonth() + n,
    1
  );
  void load();
}
function today() {
  const t = new Date();
  cursor.value = new Date(t.getFullYear(), t.getMonth(), 1);
  selected.value = ymd(t);
  void load();
}

async function joinCall(id: string) {
  const r = await calls.join(id);
  if (r.url) window.open(r.url, "_blank", "noopener");
  else error.value = r.error ?? "Couldn't join.";
}

async function toggleHub(on: boolean) {
  src.value = await cal.setHub(on);
  await load();
}
async function addFeed() {
  adding.value = true;
  error.value = "";
  try {
    const r = await cal.addFeed({ name: feed.name, url: feed.url });
    if (r.error) error.value = r.error;
    else {
      src.value = r;
      feed.name = feed.url = "";
      await load();
    }
  } catch {
    error.value = "Couldn't add that calendar.";
  } finally {
    adding.value = false;
  }
}
async function removeFeed(id: string) {
  src.value = await cal.removeFeed(id);
  await load();
}

onMounted(async () => {
  src.value = await cal.sources().catch(() => src.value);
  await load();
});
</script>

<style scoped>
.cal-wrap {
  max-width: 1100px;
  margin: 0 auto;
  padding: 1rem;
}
.cal-top {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
}
.cal-top h1 {
  margin: 0;
}
.cal-sp {
  flex: 1;
}
.cal-month {
  min-width: 9rem;
  text-align: center;
}
.cal-sub {
  opacity: 0.75;
  font-size: 0.9em;
}
.cal-note,
.cal-err {
  color: #ef6c00;
}
.cal-grid {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 1px;
  margin-top: 0.8rem;
  background: #8883;
  border: 1px solid #8883;
  border-radius: 10px;
  overflow: hidden;
}
.cal-dow {
  padding: 0.3rem;
  text-align: center;
  font-size: 0.8em;
  background: var(--surfaceSecondary, #f5f5f5);
}
.cal-cell {
  min-height: 5.6rem;
  display: flex;
  flex-direction: column;
  gap: 2px;
  align-items: stretch;
  text-align: left;
  padding: 0.25rem;
  border: 0;
  background: var(--surface, #fff);
  color: inherit;
  cursor: pointer;
  overflow: hidden;
}
.cal-cell.out {
  opacity: 0.45;
}
.cal-cell.sel {
  outline: 2px solid #1e88e5;
  outline-offset: -2px;
}
.cal-cell.today .cal-num {
  background: #1e88e5;
  color: #fff;
  border-radius: 999px;
  padding: 0 0.4em;
}
.cal-num {
  font-size: 0.8em;
  align-self: flex-start;
}
.cal-chip {
  color: #fff;
  font-size: 0.72em;
  padding: 0 0.3em;
  border-radius: 4px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.cal-more {
  font-size: 0.7em;
  opacity: 0.7;
}
.cal-day,
.cal-src {
  margin-top: 1.2rem;
}
.cal-list,
.cal-feeds {
  list-style: none;
  padding: 0;
  display: grid;
  gap: 0.4rem;
}
.cal-list li {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.5rem 0.7rem;
  border: 1px solid #8884;
  border-radius: 10px;
}
.cal-info {
  display: grid;
}
.dot {
  width: 0.7rem;
  height: 0.7rem;
  border-radius: 50%;
  flex: none;
  display: inline-block;
}
.cal-check {
  display: flex;
  gap: 0.4rem;
  align-items: center;
}
.cal-add {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin: 0.6rem 0;
}
.cal-add input[type="url"] {
  flex: 1;
  min-width: 14rem;
}
</style>
