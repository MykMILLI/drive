# Mavae in Drive

Mavae is the MILLITOP family assistant. She already lives in MILLITOP TV and Home Hub; this lets her work with a person's Drive too, so the same Mavae can find a file, play it on the TV, save a note, or save a playlist from whichever app you're in.

## Linking (once per person)

Each person links Mavae to their own Drive.

**If you sign in with your MILLITOP account (Supabase), there is nothing to do.** The first time you open Mavae in Home Hub or ask her about your Drive, MILLITOP signs in as you with a one-time link, approves her own pairing request, and collects the credential. It is the same flow below with the approve step done for you, and the sign-in session is dropped straight after. If that cannot happen (Drive has no Supabase sign-in, or you use a local Drive account) she falls back to the manual steps. Drive's **Mavae** page shows "Linked" as soon as it works.

Manual steps, which use the same pairing flow as Drive Desktop:

1. In MILLITOP TV or Home Hub, ask Mavae to link your Drive. She starts a pairing request and gives you a link.
2. The link opens **Settings → Connect** in Drive. Sign in as yourself and check the request says it is from Mavae.
3. Press **Link Mavae to my Drive**. Drive hands the credential to Mavae directly (the browser never sees it).

Her credential starts with `mv1.`, belongs to one Drive user, expires after 90 days, and appears in **Settings → Desktop sync → Registered devices** as "Mavae assistant". Revoke it there at any time. It also stops working if that user's password or scope changes.

The credential only works on the routes below. Desktop sync credentials (`ds1.`) are rejected here, and `mv1.` credentials are rejected by the sync routes.

## What she can and can't do

She acts as the linked user, so that user's permissions and rules apply on every call.

| Can | Can't |
| --- | --- |
| Search file and folder names | Delete anything |
| Read a plain-text file when asked about it (first 64 KiB) | Replace or overwrite an existing file |
| Hand the TV a short-lived link to play video, music or a picture | Read inside PDFs, Office files or other binary files |
| Create notes in `/Notes` and playlists in `/Playlists` | Follow symlinks, or touch hidden (dot-prefixed) files and folders |
| Create folders; move or rename files and folders | Move `/Projects`, `/Notes` or `/Playlists` themselves |

New notes and playlists never replace a file: if the name is taken she saves `Name (2)`, `Name (3)`, and so on.

## API

All routes are under `/api/mavae` and use `Authorization: Bearer mv1.…`, except the stream route, which is authorised by its signed link.

| Route | Purpose |
| --- | --- |
| `GET /whoami` | Which user she is acting as, and whether they can create and organize |
| `GET /search?q=&kind=&limit=` | `kind` is `any`, `video`, `audio`, `image`, `text`, `document` or `folder`; at most 25 results |
| `GET /file?path=` | Details, plus the text of a plain-text file |
| `POST /note` `{title, body}` | Saves `/Notes/<title>.md` |
| `POST /playlist` `{name, items:[{title, ref}]}` | Saves `/Playlists/<name>.m3u8`; `ref` is a Drive path or an http(s) link |
| `POST /folder` `{path}` | Creates a folder |
| `POST /move` `{from, to}` | Moves or renames; refuses if the target exists |
| `POST /stream-url` `{path}` | Returns `{url, expiresAt, …}` valid for 6 hours |
| `GET /stream?t=` | Serves the file (range requests supported) |

Errors come back as `{"error": "…"}` with a message that is safe to show the person.

## Ask Mavae from any page

Once you are signed in, an **Ask Mavae** button sits at the bottom right of every Drive page. It knows where you are: the file you have open, the files you have selected, the folder, the project or the meeting. It offers a few questions that fit (for a file: what is in it, summarize it, what should I do with it, find related files) and a box for your own. Choosing one opens Mavae in a new tab with the path and your question already written, and says she has access to your Drive so she looks at the file herself. The question is also copied, in case the tab does not carry it. Mavae's answers stay in Mavae, not in Drive.

## Meeting context and the family calendar

- **Meeting summaries.** Each time a meeting is saved, Drive also writes `/Meetings/<id>.brief.txt`: a small JSON summary (title, date, status, points, decisions, follow-ups; no email addresses). Mavae reads these to answer questions about meetings from the Mavae app, MILLITOP TV or Home Hub. Meetings saved before this update get their summary the next time they are saved.
- **Follow-up place, date and time.** A follow-up can carry a place, date and time, and a "Show on the family calendar" box. Ticking the box counts as consent to share it.
- **Writes.** From the Home Hub Mavae app, Mavae can add follow-ups to your Daily Agenda or to-dos (`todo.add`, `agenda.add`). A dated agenda entry with a place also appears on the family calendar, and she tells you so before she does it. TV and the Mavae app can answer meeting questions but do not write to Home Hub.
- **Professional depth.** When a question calls for it she draws on thirty-plus years as an executive assistant, underwriter, English teacher, business executive and lawyer, on top of CIO/CTO and project management. She says once that she is not a licensed attorney or underwriter of record, and when a professional is needed.

## Notes for operators

- Pairing requests are held in memory for 5 minutes, as with Drive Desktop. Restarting Drive cancels pending links but not issued credentials.
- There is no rate limit on these routes yet. Put one at the edge if Drive is exposed to the internet.
- Stream links are bearer links: anyone who has one can fetch that single file until it expires, the password changes, or the user is removed.

## Study

**Study** (in the sidebar) is Mavae as your teacher: she plans a class and syllabus from a subject or a book you add (EPUB, PDF or text), teaches lessons at your pace, answers questions about a lesson, checks what you learned and re-teaches when needed, writes quizzes and tests, sets and grades assignments, and writes report cards. Her brain lives in MILLITOP; Drive passes your requests on as you and keeps a readable copy in your `/Study/<Class>/` folder: `Syllabus.md`, `Lessons/`, `Graded work/` and `Report cards/`.

- `POST /api/study` `{action, args, copy?}` and `POST /api/study/upload?name=&audience=` (raw file body), for signed-in users.
- `POST /api/study/submit?assignmentId=&course=&title=` hands in work as a file: either the raw file body (`&name=`) or a file already in the person's Drive (`&path=`, read as them and under their rules; needs download permission). PDF, Word (.docx/.odt) and text or code files, up to 25 MB; Mavae reads the text out and grades it like typed work.
- **In class** Mavae talks like a professor: she answers what the student actually said, marks their answers to her quick checks (a hint first, the answer after a second miss), remembers what was said earlier in the class, and opens with a recap of last class. When a lesson calls for homework she sets it after the exit ticket, due when the next class meets (or in two days with no class times), puts it on the student's Home Hub to-dos and the family calendar (and says so), and asks about it at the start of the next class.
- Drive reaches MILLITOP at `/config/mavae/millitop_url` (or `MAVAE_STUDY_URL`) with the shared key `/config/mavae/drive_bridge_key` (or `MAVAE_STUDY_KEY`); the same key is the dashboard's `drive_bridge_key` secret. Set both with `tools\setup-drive-study-key.ps1` in the MILLITOPTV repo.
- Your MILLITOP sign-in email is who you are to Mavae, so classes and grades are the same in Home Hub's Kids' corner and on the TV.
### Importing a finished class

Library has an **Import a finished class** card. Choose a class file (`.json`, up to 6 MB) written outside Mavae and it becomes a normal class under My learning, with its lessons, readings, discussions, quizzes, midterm and final, assignments and your enrolment. The class is checked against the same standard as one Mavae writes; one that falls short is refused with the reasons (`course.import`, admins only). Importing a class with the same name as one you already have is refused.

### School: readings, discussions, exams and a certificate

Each class has a **School** tab with the full school experience, held to a standard for its level (early learning, elementary, middle, high school, college, graduate, professional/adult). The standard sets minimums such as the length of the reading, the depth of the lesson, the rigor of the objectives, the rubric, the exam size, and which parts a class must have. It is enforced when Mavae writes: a draft that falls short is rewritten with the reviewer's notes (up to three tries), and anything that still fails is kept but marked as a draft, never passed off as finished.

- **Course standard**: *Check this course* audits the class and lists what is missing. *Upgrade this class* rewrites lessons written before the standards, and writes the missing readings and discussions, in the background (it can take a long time for a big class; run it again to carry on).
- **Readings and discussions**: one reading per lesson (a textbook-style chapter, saved to `/Study/<Class>/Readings/`) and discussion prompts you answer in writing. Mavae grades each post against a rubric.
- **Exams**: a midterm (first half of the class) and a final (everything), unlocked as you finish lessons, then taken in *Quizzes & tests*.
- **Certificate**: issued only when every lesson is done, the discussions are posted, the work is handed in, the final is passed and the overall grade meets the bar for the level (80% for professional/adult classes). Overall grade = exams 40% (midterm 15, final 25), assignments 30%, quizzes 15%, discussions 15%; a category with no work yet is left out. It is a certificate of completion from this household school, not accredited credit or an industry certification. A copy is saved to `/Study/<Class>/Certificate.md`.
- Writing a reading or an exam takes minutes, so the page starts it and checks back on its own. Use a larger model for course writing by setting `MAVAE_COURSE_MODEL` on the MILLITOP server (chat in class keeps using the faster model).
