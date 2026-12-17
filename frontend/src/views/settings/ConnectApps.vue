<template>
  <section class="connect-apps">
    <p v-if="error" class="connect-error" role="alert">{{ error }}</p>

    <div v-if="secret" class="card connect-secret">
      <div class="card-title"><h3>Your new app password</h3></div>
      <div class="card-content">
        <p>
          Type this into the app, along with your Drive name
          <strong>{{ data?.username }}</strong
          >. It is shown only now; Drive keeps no copy you could look up later.
          If you lose it, remove it and make a new one.
        </p>
        <code class="connect-big">{{ secret }}</code>
        <div class="connect-actions">
          <button type="button" class="button" @click="copy(secret)">
            Copy password
          </button>
          <button type="button" class="button" @click="secret = ''">Done</button>
        </div>
      </div>
    </div>

    <div class="card">
      <div class="card-title"><h2>Connect apps to Drive</h2></div>
      <div class="card-content">
        <p>
          Phone and computer apps sign in with an <strong>app password</strong>,
          not your Drive sign-in. Make one for each device, and remove it
          when you lose or sell the device.
        </p>
        <form class="connect-form" @submit.prevent="makePassword">
          <label for="pw-name">Device or app</label>
          <input
            id="pw-name"
            v-model="pwName"
            class="input"
            maxlength="60"
            required
            placeholder="My iPhone"
          />
          <label for="pw-scope">It can reach</label>
          <select id="pw-scope" v-model="pwScope" class="input">
            <option value="all">Files and calendars</option>
            <option value="files">Files only</option>
            <option value="calendar">Calendars only</option>
          </select>
          <button type="submit" class="button" :disabled="busy">
            Make an app password
          </button>
        </form>

        <p v-if="data && !data.passwords.length">No app passwords yet.</p>
        <ul class="connect-list">
          <li v-for="p in data?.passwords ?? []" :key="p.id">
            <div>
              <strong>{{ p.name }}</strong>
              <code>{{ scopeName(p.scope) }}</code>
              <small>
                Made {{ day(p.createdAt) }} ·
                {{ p.lastUsed ? "last used " + day(p.lastUsed) : "never used" }}
              </small>
            </div>
            <button
              type="button"
              class="button"
              :disabled="busy"
              @click="removePassword(p)"
            >
              Remove
            </button>
          </li>
        </ul>
      </div>
    </div>

    <div class="card">
      <div class="card-title"><h3>Your files as a network drive (WebDAV)</h3></div>
      <div class="card-content">
        <label>Address</label>
        <div class="connect-row">
          <code class="connect-addr">{{ data?.webdav }}</code>
          <button type="button" class="button" @click="copy(data?.webdav)">
            Copy
          </button>
        </div>
        <p>
          Name: <strong>{{ data?.username }}</strong> · Password: an app password
          that reaches files.
        </p>
        <ul class="connect-tips">
          <li>
            <strong>Windows:</strong> File Explorer → This PC → Map network
            drive → paste the address.
          </li>
          <li>
            <strong>Mac:</strong> Finder → Go → Connect to Server → paste the
            address.
          </li>
          <li>
            <strong>iPhone / iPad:</strong> Files → ••• → Connect to Server.
          </li>
          <li>
            <strong>Android:</strong> a file app that supports WebDAV (for
            example Solid Explorer or FolderSync).
          </li>
          <li>
            <strong>Any computer:</strong> rclone, Cyberduck or WinSCP, using
            the WebDAV type.
          </li>
        </ul>
        <p class="connect-hint">
          You only see what you can see in Drive, with the same permissions.
        </p>
      </div>
    </div>

    <div class="card">
      <div class="card-title"><h3>Calendar apps (CalDAV)</h3></div>
      <div class="card-content">
        <label>Address</label>
        <div class="connect-row">
          <code class="connect-addr">{{ data?.caldav }}</code>
          <button type="button" class="button" @click="copy(data?.caldav)">
            Copy
          </button>
        </div>
        <p>
          Name: <strong>{{ data?.username }}</strong> · Password: an app password
          that reaches calendars. Two calendars appear:
          <strong>Drive</strong> (add and change events from your phone) and
          <strong>Drive meetings and projects</strong> (read only; your video
          meetings and project dates show up on their own).
        </p>
        <ul class="connect-tips">
          <li>
            <strong>iPhone / iPad:</strong> Settings → Calendar → Accounts →
            Add Account → Other → Add CalDAV Account.
          </li>
          <li>
            <strong>Mac:</strong> Calendar → Add Account → Other CalDAV
            Account.
          </li>
          <li>
            <strong>Android:</strong> install DAVx5, add an account with a URL
            and your name.
          </li>
          <li>
            <strong>Thunderbird / Outlook add-ins:</strong> New Calendar → On
            the Network → CalDAV.
          </li>
        </ul>
      </div>
    </div>

    <div class="card">
      <div class="card-title"><h3>Subscribe with a private link</h3></div>
      <div class="card-content">
        <p>
          A read-only copy of your meetings and project dates, for any
          calendar app that can subscribe to a web calendar. Anyone with the
          link can see it, so keep it private. Making a new link stops the
          old one.
        </p>
        <div v-if="feedLink" class="connect-secret-box">
          <code class="connect-addr">{{ feedLink.url }}</code>
          <div class="connect-actions">
            <button type="button" class="button" @click="copy(feedLink.url)">
              Copy link
            </button>
            <a class="button" :href="feedLink.webcal">Open in calendar app</a>
            <button type="button" class="button" @click="feedLink = null">
              Done
            </button>
          </div>
          <p class="connect-hint">
            This is the only time the link is shown.
          </p>
        </div>
        <p v-else-if="data?.feed">
          A link has been made ({{ day(data.feed.createdAt) }}). It can't be
          shown again.
        </p>
        <div class="connect-actions">
          <button type="button" class="button" :disabled="busy" @click="makeFeed">
            {{ data?.feed ? "Make a new link" : "Make a link" }}
          </button>
          <button
            v-if="data?.feed"
            type="button"
            class="button"
            :disabled="busy"
            @click="stopFeed"
          >
            Turn the link off
          </button>
        </div>
      </div>
    </div>

    <div class="card">
      <div class="card-title"><h3>Bring in another calendar account</h3></div>
      <div class="card-content">
        <p>
          Connect iCloud, Fastmail, Nextcloud or any CalDAV account, and its
          events show up in your Drive calendar (read only). Use an app
          password from that service.
        </p>
        <form class="connect-form" @submit.prevent="addAccount">
          <label for="acc-name">Name</label>
          <input
            id="acc-name"
            v-model="acc.name"
            class="input"
            maxlength="60"
            placeholder="Personal iCloud"
          />
          <label for="acc-url">Server address</label>
          <input
            id="acc-url"
            v-model="acc.url"
            class="input"
            required
            placeholder="https://caldav.icloud.com"
          />
          <label for="acc-user">Username</label>
          <input
            id="acc-user"
            v-model="acc.username"
            class="input"
            required
            autocomplete="off"
          />
          <label for="acc-pass">App password</label>
          <input
            id="acc-pass"
            v-model="acc.password"
            class="input"
            type="password"
            required
            autocomplete="new-password"
          />
          <button type="submit" class="button" :disabled="busy">
            {{ busy ? "Connecting…" : "Connect" }}
          </button>
        </form>
        <p class="connect-hint">
          iCloud: https://caldav.icloud.com with an app-specific password.
          Fastmail: https://caldav.fastmail.com/dav/. Nextcloud:
          https://your-server/remote.php/dav. The server must be reachable on
          the public internet.
        </p>
        <ul class="connect-list">
          <li v-for="a in data?.accounts ?? []" :key="a.id">
            <div>
              <strong>{{ a.name }}</strong>
              <code>{{ a.username }}</code>
              <small>{{ a.calendars.join(", ") }}</small>
            </div>
            <button
              type="button"
              class="button"
              :disabled="busy"
              @click="removeAccount(a)"
            >
              Disconnect
            </button>
          </li>
        </ul>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { onBeforeRouteLeave } from "vue-router";
import * as api from "@/api/connect";

const data = ref<api.ConnectInfo | null>(null);
const busy = ref(false);
const error = ref("");
const secret = ref("");
const feedLink = ref<{ url: string; webcal: string } | null>(null);
const pwName = ref("");
const pwScope = ref<api.PasswordScope>("all");
const acc = reactive({ name: "", url: "", username: "", password: "" });

function message(e: unknown): string {
  return e instanceof Error ? e.message : "The request failed.";
}

function day(v: string): string {
  const d = new Date(v);
  return Number.isNaN(d.getTime()) ? v : d.toLocaleDateString();
}

function scopeName(s: api.PasswordScope): string {
  return s === "files" ? "Files" : s === "calendar" ? "Calendars" : "Files and calendars";
}

async function copy(text?: string) {
  if (!text) return;
  try {
    await navigator.clipboard.writeText(text);
  } catch {
    error.value = "Couldn't copy; select the text and copy it.";
  }
}

async function load() {
  try {
    data.value = await api.info();
  } catch (e) {
    error.value = message(e);
  }
}

async function run(fn: () => Promise<void>) {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    await fn();
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}

const makePassword = () =>
  run(async () => {
    const r = await api.createPassword(pwName.value.trim(), pwScope.value);
    if (r.error || !r.secret) {
      error.value = r.error ?? "Couldn't make the password.";
      return;
    }
    secret.value = r.secret;
    pwName.value = "";
    await load();
  });

const removePassword = (p: api.AppPassword) =>
  run(async () => {
    await api.revokePassword(p.id);
    await load();
  });

const makeFeed = () =>
  run(async () => {
    feedLink.value = await api.createSubscription();
    await load();
  });

const stopFeed = () =>
  run(async () => {
    await api.removeSubscription();
    feedLink.value = null;
    await load();
  });

const addAccount = () =>
  run(async () => {
    const r = await api.addAccount({ ...acc });
    if (r.error) {
      error.value = r.error;
      return;
    }
    acc.name = acc.url = acc.username = acc.password = "";
    await load();
  });

const removeAccount = (a: api.LinkedAccount) =>
  run(async () => {
    await api.removeAccount(a.id);
    await load();
  });

onMounted(load);
// Secrets are shown once; leaving the page clears them.
onBeforeRouteLeave(() => {
  secret.value = "";
  feedLink.value = null;
  acc.password = "";
});
</script>

<style scoped>
.connect-apps .card {
  margin-bottom: 1rem;
}
.connect-form {
  display: grid;
  gap: 0.4rem;
  max-width: 28rem;
  margin: 0.5rem 0 1rem;
}
.connect-list {
  list-style: none;
  padding: 0;
  margin: 0.5rem 0 0;
}
.connect-list li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  padding: 0.5rem 0;
  border-top: 1px solid var(--borderPrimary, rgba(128, 128, 128, 0.3));
}
.connect-list li > div {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
}
.connect-row {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
}
.connect-addr {
  word-break: break-all;
  user-select: all;
}
.connect-big {
  display: block;
  font-size: 1.4rem;
  letter-spacing: 0.05em;
  margin: 0.75rem 0;
  user-select: all;
}
.connect-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-top: 0.5rem;
}
.connect-tips {
  padding-left: 1.2rem;
}
.connect-hint {
  font-size: 0.9em;
  opacity: 0.8;
}
.connect-error {
  color: #b3261e;
}
</style>
