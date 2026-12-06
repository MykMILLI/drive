# Drive: modern UI, custom share links, and Supabase auth

Drive is a modern cloud-storage app built from the open-source File Browser project, with meetings, office editing, a calendar and Mavae's Study classroom added on top.

## What's new

- **Modern UI.** New sidebar with a "New" menu (folder, file, file upload, folder upload), a storage meter, a user menu with a Light/Dark/Auto theme switch, list/grid/gallery views, an empty state, a drop overlay for uploads, and a responsive drawer on mobile.
- **Personal share links.** When you share, you can pick your own slug, such as `/share/q4-report`, instead of a random hash. The dialog checks availability while you type. Leave the slug blank to get a random link as before. It also includes expiry presets, an optional password, auto-copy, and a QR code.
- **Starred.** You can star files and folders from the toolbar, the context menu, or the mobile action bar. Stars are saved per user.
- **Recent.** Shows recently modified files across your scope, grouped by date.
- **Shared links.** One page that lists every link you've shared.
- **Supabase sign-in.** Sign in with email and password, OAuth providers (Google, GitHub, and others), or a magic link, all through your own Supabase/GoTrue instance.

## Supabase setup

1. Set the auth method (stop the server first, or run against a copy of the database):

   ```sh
   filebrowser config set \
     --auth.method=supabase \
     --auth.supabaseUrl=https://base.millitop.net \
     --auth.supabaseAnonKey=<ANON_KEY> \
     --auth.supabaseAdmins=you@example.com \
     --auth.supabaseProviders=google \
     --auth.supabaseMagicLink
   ```

   Optional flags:

   | Flag | Default | Purpose |
   | --- | --- | --- |
   | `--auth.supabaseAllowedDomains=example.com,other.com` | (any) | Only these email domains can sign in |
   | `--auth.supabaseAllowLocal` | `true` | Keeps local Drive accounts working as a break-glass login. Set it to `false` once Supabase sign-in works. |
   | `--auth.supabaseAdmins` | (none) | Comma-separated emails that get admin |

   Each flag can also be set as an environment variable with the `FB_` prefix.

2. In Supabase/GoTrue, add the Drive login URL to the redirect allow-list. On self-hosted Docker this is `ADDITIONAL_REDIRECT_URLS` (`GOTRUE_URI_ALLOW_LIST`):

   ```
   https://<drive-host>/login
   ```

   If you serve Drive under a base URL, include it, e.g. `https://host/drive/login`.

3. Enable the OAuth providers you listed in GoTrue (for example `GOTRUE_EXTERNAL_GOOGLE_ENABLED=true` plus client ID and secret). For magic links, SMTP must be configured.

4. Restart Drive. The login page now shows the provider buttons and an "Email me a link instead" option.

### How users and admins map

- The first time someone signs in with Supabase, Drive creates a matching user keyed by their lowercased email. New users get the default user settings.
- A user is an admin if their email is in `auth.supabaseAdmins`, **or** their Supabase `app_metadata.drive_admin` is `true`.
- Magic links are sent with `create_user: false`, so the user must already exist in Supabase. Drive won't create Supabase accounts on its own.
- OAuth and magic-link logins come back to `/login#access_token=...`. Drive checks the token against `GET /auth/v1/user` and then issues its own session.

### One sign-in for Drive, Home Hub and MILLITOP TV

All three use the same Supabase accounts, so a person signed in to one opens the others without typing a password:

- **Home Hub:** the sidebar's **Open Drive** link (`/go/drive`, optionally `?to=/meetings`). Set `DRIVE_APP_URL` on Home Hub if Drive is not at `https://files.millitop.net` (`https://drive.millitop.net` reaches the same app). Home Hub needs its Supabase service role key (it already has one for "Open MILLITOP TV").
- **MILLITOP TV server:** `POST /api/device/drive/handoff` returns the one-time Drive link for the signed-in device. Set `DRIVE_PUBLIC_URL` if Drive is elsewhere.
- **Drive:** `/login?sso=<one-time token>&redirect=/meetings`. The token is a Supabase magic-link token hash. Drive redeems it once against `POST /auth/v1/verify`, removes it from the address bar, and signs the person in.

### When someone can't sign in

Drive now logs the reason Supabase gave (never the password), for example `drive: supabase refused sign-in for you@x.com: HTTP 400 email_not_confirmed`, and shows the person a reason when it is safe to: "email not confirmed", "account disabled", "too many tries", or "your email domain is not allowed". A wrong password and an unknown email still look the same.

To test an account without Drive in the way:

```sh
SUPABASE_URL=https://base.millitop.net SUPABASE_ANON_KEY=<anon key> scripts/check-login.sh you@millitop.net
```

It asks for the password without echoing it, and tells you whether Supabase accepts it, whether the email is confirmed, and what to fix. If Supabase accepts it but Drive refuses, check `auth.supabaseAllowedDomains` and the Drive log.

## Meetings

**Meetings** (sidebar) is the Meeting Runner inside Drive, with the MILLITOP, CDM and Light themes. Create a meeting, pick a project, and the runner builds itself:

- every in-scope project parent becomes an item, with a priority (High, Med-High, Medium, Med-Low, Low, None set), an office, a due date, a status and a roadblock;
- the tasks become short "What I'll say" lines you tick off one by one;
- every open roadblock becomes a question with radio options. Pick one and press **Save answer**. Some answers need a follow-up;
- tap an item to cross it off. It stays locked while a question is unanswered or a needed follow-up has no what and who;
- **Quick sheet** is a one-page list by office or by priority, with a "must-cover only" switch;
- **Dashboard** shows offices by priority. Tap a card to expand it; there is a progress ring, the open questions and follow-ups, and a bigger-text switch for the room;
- **Follow-ups** collects owners and due dates and builds the recap;
- the **Mavae** panel (collapsible) opens Mavae with the meeting already explained: prep, likely questions, check the numbers, draft the recap. Email addresses are never included;
- opening a meeting (or **Refresh from project**) brings it up to date with its project and keeps your ticks, answers and follow-ups.

**Edit any point.** Press **Edit** on a point to change its name, office, priority, due date, status, section and roadblock, add or remove the lines you will say, and add questions with their own answers. Tick **Needs a follow-up** on an answer and picking it flags the point. This is the full mockup model, so a meeting you build by hand can match one you imported.

**Projects and Meetings work together.**

- On a project, **Create meeting** builds a runner from its in-scope parents.
- In a meeting's **Follow-ups** tab, **Make a project from these** turns the open follow-ups (and points flagged "needs follow-up") into a project: one parent per point, one task per follow-up with its owner and due date.
- **Add to an existing project** puts them under the matching parent (or makes one). Doing it twice never adds the same task again.

**Organize notes** (Meetings, or from Projects) takes pasted or uploaded notes (.txt, .md, .csv, .json) and makes a meeting runner or a project:

- **Organize with Mavae** opens her with the notes and a strict JSON format, and copies the request. Paste her reply back and press **Use her answer**. She decides meeting or project unless you choose.
- **Organize here** does it with simple rules and no Mavae: headings or top-level bullets become points; `?` lines become questions; `TODO:`, `Action:` and `Follow up:` lines become follow-ups (with `@Name` or "Name to…" as the owner and "by Dec 10" as the due date); `Blocker:` lines become roadblocks; "urgent", "ASAP" or a trailing `!` mean High, and a trailing `~` means Low.
- Check the preview, rename it, switch Meeting/Project if you like, then create. Nothing is saved until you do.

Without a project you can also paste a list straight into **New meeting**; it uses the same rules. **Import** takes a saved meeting file (JSON).

**Recap recipients are picked every time**, from an address book that remembers everyone you have sent a recap to (most used first). Meetings are JSON files in your Drive under `/Meetings`; the address book is `/Meetings/contacts.json`. Mavae can read them but never delete or overwrite the folder.

### One look

Meetings uses Drive's own colors and follows the theme you pick in Settings, like every other page. There is no separate meetings theme.

### Attachments

Projects and meetings can carry real files, not just links. On a meeting point, on the whole meeting ("Meeting materials") or on a project item (the side panel, which can be widened):

- **Attach from Drive** opens a picker. Browse folders, tick files, attach.
- **Upload files**, or drop files on the panel. They are saved in Drive under `/Meetings/<meeting id>/` or `/Projects/<project id>/`, never replacing a file with the same name, and attached.
- **New note** writes a file (`.md`) into that folder and attaches it.
- **Web link** adds a web page or video address (these open in their own tab).
- **Emails.** Drag an email from Outlook onto the panel, or save it as `.msg` (Outlook for Windows) or `.eml` (Outlook on the web, Apple Mail, Thunderbird) and attach it. Emails open inside the meeting or project with subject, people, date, body and the names of their attachments. Message text is shown as text; scripts and remote images are never loaded.

Attached files show where you work, not as a thumbnail: PDFs, images, video, audio, text and emails open inline, with **Full screen**, **Open in Drive** and **Download**. Other types (Word, Excel, ...) show Open in Drive and Download. In the runner, the point's and the meeting's attachments appear under MATERIALS while you run it. Mavae's meeting summary lists the attached files and their Drive paths.

A project's parent attachments carry over to the matching meeting point when a runner is built from the project. Only http(s) addresses and Drive paths are kept.

The runner list is sorted by priority (High first) by default; "By section" gives the old PRIORITIES / WINS / ... layout.

## Custom share slugs

- Allowed format: `^[a-z0-9][a-z0-9_-]{2,63}$`. Input is lowercased, and spaces become `-`.
- A slug that's already taken returns `409`. An invalid slug returns `400`.
- The public URL is `/share/<slug>`. Downloads and passwords work the same as random links.

## New API endpoints

| Method | Path | Notes |
| --- | --- | --- |
| `POST` | `/api/auth/magic-link` | `{ "email": "..." }` |
| `GET` | `/api/share-slug/{slug}` | Availability check |
| `GET` | `/api/starred` | Starred entries `{path,name,size,modified,isDir}` |
| `PUT` | `/api/starred` | `{ "path": "/x", "starred": true }` returns the new list of paths |
| `GET` | `/api/recent?limit=50` | `{ items, partial }` |
| `POST` | `/api/share/{path}` | Now accepts an optional `slug` field |
