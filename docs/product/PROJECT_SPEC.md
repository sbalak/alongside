# The World with Me — App Project Specification

**Document purpose:** Starting specification and implementation instructions for Cursor / Claude Code  
**Product:** The World with Me  
**Document status:** MVP baseline — decisions are explicit unless marked as future scope  
**Primary goal:** Build a calm, parent-facing discovery journal that helps parents create meaningful learning experiences and preserve memories with their children.

---

## 1. Product vision

The World with Me is a parent-facing digital discovery journal for mothers and fathers who want to build a meaningful relationship with their children through curiosity, conversation, stories, observation and practical exploration.

It is **not a learning app for children**, an online classroom, a tutoring product, a gamified curriculum or a screen-time activity. The parent uses the app to prepare and reflect. The child should be able to participate in the real-world conversation or activity without needing to use a phone or tablet.

The app should help a parent:

1. Maintain a separate discovery journey for each child.
2. See one thoughtful, age-appropriate topic suggestion at a time.
3. Open a ready-to-use parent-led lesson generated with AI.
4. Reuse existing generated lesson content instead of repeatedly paying for AI generation.
5. Record questions, discoveries and memories from their time together.
6. Revisit the journey years later as a personal family archive.

The emotional value is as important as the educational value. The app should help preserve moments such as:

> November 2026 — Why does my heart beat?  
> My child wondered whether there was a little machine inside his body. We felt our heartbeats before and after jumping.

The product should feel like opening a beautifully typeset personal journal or an e-ink Kindle reader: quiet, warm, minimal, readable and distraction-free.

### Guiding principle

**One question can lead to a thousand discoveries.**

---

## 2. Product principles — non-negotiable

1. **Parent-facing first.** Children do not have accounts and are not expected to operate the app.
2. **Relationship before curriculum.** The product supports shared time, not academic performance.
3. **Curiosity before memorisation.** Encourage questions, predictions and observations.
4. **No pressure.** Never use streaks, leaderboards, scores, grades, child rankings, mastery percentages or attendance pressure.
5. **One suggestion, not an assignment.** A daily topic is an invitation. Parents can skip it, defer it or choose another.
6. **Physical journal remains essential.** The notebook *My Questions About the World* is not replaced by this app. The app complements it.
7. **Minimal preparation.** A parent should be able to open a lesson and start within a few minutes.
8. **Audio-first content.** Lessons should read naturally aloud and work with device Read Aloud / accessibility tools.
9. **Text-first presentation.** No images are required for the MVP. Optional monochrome illustrations may be considered later.
10. **Privacy by default.** Store only the information needed to support the parent's journey. Do not collect children's photos, voice recordings or precise location in the MVP.
11. **Simple architecture.** Prefer a small number of clear database tables and straightforward services. Do not introduce microservices, event buses, complex recommendation systems or unnecessary infrastructure.
12. **Completion is not mastery.** A completed session only means that the parent and child explored the topic.

---

## 3. Learning framework

The programme runs from the fourth birthday until the eighteenth. A topic is offered in a one-year window: 4–5, 5–6, 6–7, and so on through 17–18. A child is in 4–5 from the day they turn 4 until the day they turn 5. These windows are guidance for which topic to offer, not milestones. The child's readiness, interests, enjoyment and questions determine the pace.

Use these six learning worlds consistently:

1. **The Human World** — human body, anatomy, biology, senses, brain, emotions, psychology and behaviour.
2. **The World of Machines** — vehicles, engines, machines, electricity, electronics, robotics, engineering, inventions, computers and AI.
3. **The World of Stories and History** — stories, people, explorers, ancient civilisations, Indian and world history, discoveries and biographies.
4. **The World of Numbers** — counting, patterns, logic, puzzles, arithmetic, geometry, probability, algebra, statistics and mathematical reasoning.
5. **The World Around Us** — animals, plants, Earth, oceans, weather, space, physics, chemistry, energy and ecosystems.
6. **The Human Society** — family, friendship, empathy, communities, cultures, money, economics, governments, ethics, fairness and decision-making.

The initial programme should give additional attention to common early interests such as the human body, vehicles and machines, stories and history. These are example defaults, not assumptions about every family. Each parent must be able to configure interests for each child.

### Daily discovery rhythm — interest-weighted shuffle

Parents should not be locked into a rigid weekly timetable (for example, a 9-year-old does not want to learn about robots every Monday). Instead, daily discovery is **shuffled based on the child's selected interests**:

- **Interest-weighted daily shuffle (default):** Parents select interests for each child. Each new day the app shuffles among eligible topics for the child's age window, leaning toward the child's active interests while still weaving across the six learning worlds so the same world is not repeated back-to-back.
- **Skip anytime:** Parents can **skip immediately** from the Today card, or **open and explore first and then skip** if the topic is not right for that day.
- **Optional rhythm & weekday pins:** If a family explicitly wants to pin a world to a specific day (for example, *The World Around Us* on Saturday for outdoor walks) or adjust their 7-slot order, `ChildRhythmSlots` supports optional overrides. When no weekday pin is set for today, the app uses the interest-weighted shuffle.
- **No pressure:** Skipping a day never creates a backlog or missed-day indicator.

### Age windows

Suggest a topic only from the child's current one-year window. Depth still grows with age: at 4–5, concrete things a child can see or try; toward 17–18, a fuller explanation and a question they can pursue themselves. The catalogue does not use the older multi-year bands.

Store the child's date of birth. Calculate the window on the backend when selecting or generating content. Do not store a manually maintained age as the source of truth. Define the window boundaries in one documented backend function so the start age can move later. The starting window is 4–5. Do not offer topics before the fourth birthday.

---

## 4. MVP scope

Build a small but complete vertical slice. The first version should support one parent account, one family and multiple children. The database model should allow multiple parent members in a family later, but family invitations and shared access are not part of the MVP.

### Included in MVP

- Placeholder registration / development sign-in and sign-out.
- Parent profile and one family per parent account.
- Add, edit and select multiple children.
- Child name, date of birth and gender (optional / prefer not to say must be available).
- Per-child interests with add, remove and activate/deactivate controls.
- Six learning worlds shuffled daily based on each child's selected interests (with optional per-child rhythm ordering / weekday pins if a parent wants them).
- A simple age-aware topic catalogue.
- One daily topic suggestion per child, with a way to show another suggestion.
- Topic actions: explore, too advanced, too easy, already explored, try another day.
- AI lesson generation on first open when cached content is unavailable.
- Shared lesson-content cache, reused across families and children for the same topic, age band, language and prompt version.
- Refresh lesson content when it is more than six calendar months old.
- Parent journal entries linked to a child and optionally to a topic/session.
- Simple child-specific history / timeline.
- Kindle-inspired reading interface.
- Basic loading, empty, error and offline/network error states.
- Backend validation, ownership checks, secure configuration and tests.

### Explicitly out of scope for MVP

- Real Google, Apple, Facebook or other social login implementation.
- Password reset and production account recovery.
- Parent invitations, family sharing workflows and roles UI.
- Child accounts or child-facing interface.
- Payments, subscriptions or advertising.
- Public profiles, community, comments, likes or social feeds.
- Push notifications and daily reminders.
- Streaks, points, badges, leaderboards or gamification.
- Image generation, image uploads, voice recording or video.
- Complex AI personalisation or machine-learning recommendation engine.
- Offline-first synchronisation.
- Full curriculum authoring/admin portal.
- Multi-language UI and translated lesson catalogues (keep locale fields / design extensible).

Do not implement out-of-scope features “just in case”. Keep extension points where they are cheap and do not compromise the MVP.

---

## 5. User journeys and application flow

### 5.1 First launch and development authentication

The first screen should offer:

- Sign in
- Create account

For the development MVP, use a clearly labelled **Development sign-in** flow. It may accept an email address and create or retrieve a local development user without password verification, but this mode must only run in local development and must never be exposed as a production authentication mechanism.

Requirements:

- Create an `AuthProvider` / authentication service boundary in the frontend.
- The backend must resolve the current user through middleware, not trust a `userId` supplied in request bodies.
- In development, use an explicit development-only middleware / configuration flag to identify the test user.
- If the development auth mode is enabled in a non-development environment, the backend must fail to start.
- Do not create fake password fields, store plaintext passwords or imply that email-only access is secure.
- Keep future identity-provider integration possible through a stable internal user ID and provider identity mapping strategy. Do not implement OAuth now.

Future production authentication should support email verification and OAuth / OpenID Connect providers such as Google and Apple (and Facebook only if product requirements justify it). The backend should issue its own application session after verifying a provider identity. Mobile tokens should be stored using platform-secure storage; web should use secure, HTTP-only cookies where applicable. Do not build social-login buttons that appear functional when they are not.

### 5.2 Family and child setup

After first sign-in:

1. Create or retrieve the parent's family.
2. Ask the parent to add the first child.
3. Capture:
   - Child's name (required)
   - Date of birth (required)
   - Gender (optional; include “Prefer not to say”)
4. Let the parent add another child or continue.
5. Ask for the child's current interests. Allow multiple selections and custom interests.
6. Make it clear that all details can be edited later.

A parent may have multiple children. The selected child is a global application context, not a separate account.

### 5.3 Child switcher

Place a clear child selector in the top application header. It should show the selected child's name and allow switching between children.

When the selected child changes, all child-specific content must change together:

- Today's suggestion
- Interests
- Topic history
- Journal entries
- Child profile / age

Never show one child's journal or topic progress while another child is selected. Persist the selected child locally for convenience, but verify access through the API on every request.

### 5.4 Home / Today screen

The home screen should be calm and editorial. It should show:

- Selected child and current age (derived from date of birth).
- Date.
- One suggested topic for today.
- Learning world and a short topic introduction.
- Primary action: **Explore this question**.
- Secondary actions: **Try another topic** and **Not today** / skip reasons.
- A quiet link to the child's journal / journey.

Do not display a busy dashboard, multiple competing cards, statistics, progress rings or a large list of tasks.

If the parent has already explored today's topic, show that state and allow them to revisit the lesson or choose another topic. Do not pressure the parent to complete it.

### 5.5 Topic selection and skip behaviour

Provide these actions:

| Parent action | What the parent is told | Stored outcome | Effect |
|---|---|---|---|
| Explore | Open this question together | `explored` | Open the shared lesson or generate it once. Never suggest this topic to this child again. |
| Too advanced for us | This says the topic is ahead for your child right now. It does not mean the topic is too hard for every child this age. If many parents say the same, the topic may be offered a year later. | `too_advanced` | Never suggest it to this child again. Count the mark toward moving the shared window up one year. |
| Too easy for us | This says your child is ready for something further on. It does not mean the topic is too easy for every child this age. If many parents say the same, the topic may be offered a year earlier. | `too_easy` | Never suggest it to this child again. Count the mark toward moving the shared window down one year. |
| Already knows | Your child has already met this idea. It will not be suggested again. This does not change the age offered to other families. | `already_knows` | Never suggest it to this child again. Do not move the shared window. |
| Not today | Leave it for another day. This does not change the topic's age, and this question will not be suggested again. | `deferred` | Retire it for this child. Do not move the shared window. Do not immediately choose a replacement. |
| Show another topic | Choose a different question for today. | `replaced` | Retire today's suggestion for this child and select another eligible topic. |

Show that explanation in the moment of skipping. Do not ask the parent to write a paragraph. The structured reason is the record.

One child's mark never moves the catalogue. Move a topic's window by one year only after at least 10 responses from children who were inside its current window, with at least two-thirds of those responses in the same direction. `already_knows`, `deferred`, and `replaced` do not vote. A topic in 4–5 cannot move below 4. A topic in 17–18 cannot move past 18; leave it for a person to review. Record the shift. Children who already received the topic do not receive it again after the window moves.

Do not treat these actions as mastery. A parent can reopen a lesson already opened, from the child's journey. The daily suggestion never offers the same topic twice.

### 5.6 Lesson reading screen

Topic metadata lives in `Topics`, while full lesson content is **not** pre-generated in bulk. Actual lesson content is generated on the fly when a parent clicks **Explore together** and that topic is explored for the first time for that cache key:

1. Check for existing current lesson content in `TopicLessons` for the topic, age band, locale and prompt version.
2. If it exists and is not stale, return it immediately.
3. If it does not exist, generate it on the fly through the configured backend AI provider, validate the response, save it to `TopicLessons` (including the provider and exact AI model used), then return it.
4. Store and render the lesson in a scannable, WYSIWYG-friendly structure (clear section titles, concise body paragraphs, and bullet points) so a parent can quickly understand the idea and explain it naturally to their child.
5. If generation fails, show a friendly retry state. Do not save malformed or incomplete content as a successful lesson.
6. Prevent simultaneous requests from creating duplicate generation work for the same cache key where practical. Use a database uniqueness constraint and safe insert/update handling.

The parent can read the lesson, use device Read Aloud, and optionally create a journal entry afterwards.

### 5.7 Journal entry flow

After a lesson, offer **Record a memory**. This must be optional and should not block leaving the lesson.

A journal entry may contain:

- Date / session date (default now; editable)
- Child (inherited from current selection)
- Optional linked topic
- Questions the child asked
- What the child found interesting
- What we discovered together
- Activity / observation
- What surprised us
- Parent's personal note / memory
- Optional next question

Keep the form short. All fields except date and child association should be optional. The parent can write naturally; do not force a questionnaire-like entry.

The journal must be searchable / browsable chronologically for that child. A simple timeline is enough for MVP. Do not call it a replacement for the physical notebook.

### 5.8 Child journey / history

Provide a simple chronological view showing:

- Journal entries first (the emotional record).
- Explored topics as secondary history.
- Date and learning world.

Allow opening an old lesson. If its cached content has since been refreshed, show the current lesson in MVP; preserve the journal entry as the historical memory. Do not build lesson-version history unless later product needs justify it.

---

## 6. Lesson content contract — fixed AI output format

Every generated lesson must follow this structure. The format is stored in `TopicLessons` as structured JSON containing rich, WYSIWYG-ready reading sections (with clear **titles**, **body** paragraphs, and **bullet points** for easy scanning so a parent can quickly understand and explain the concept to their child). The frontend renders each section cleanly in a Kindle-inspired reading layout without requiring raw arbitrary Markdown from the model.

### Lesson fields

1. `title` — short, intriguing title.
2. `learning_world` — one of the six canonical learning worlds.
3. `subject` — concise subject label.
4. `topic_summary` — one or two sentences for the parent.
5. `learning_intention` — what the child may begin to understand; never a test objective.
6. `opening_question` — an intriguing question to say aloud.
7. `prediction_prompt` — ask what the child thinks might happen / why.
8. `narration` — natural spoken-language explanation suitable for a parent to read aloud. Use age-appropriate vocabulary, humour where natural, relatable analogies and accurate explanations.
9. `sections` (WYSIWYG-friendly breakdown) — 2–4 structured scannable blocks, each with a `heading` (title), short `body`, and `bullets` (list of crisp talking points / analogies) so the parent can explain the concept effortlessly without reading a wall of text.
10. `conversation_questions` — 3–4 open-ended questions, each with:
   - `question`
   - `possible_child_responses` (examples, not expected answers)
   - `parent_explanation` (optional prompt for the parent)
11. `everyday_connection` — connect the concept to ordinary life.
12. `activity` — one small practical activity or observation, with:
   - `name`
   - `materials` (minimal; may be empty)
   - `steps` (short numbered steps)
   - `what_to_notice`
13. `cross_world_connections` — one or two connections to other learning worlds.
14. `journal_prompt` — one optional drawing, question or discovery to record in the physical notebook *My Questions About the World*.
15. `safety_guidance` — clear and proportionate precautions. If no special precautions, say ordinary adult supervision is sufficient.
16. `what_next` — one or two possible next discoveries.
17. `parent_guide` — short preparation notes for the parent, separate from the child's narration:
   - `say`
   - `ask`
   - `prepare`
   - `how_to_run`

### Content rules

- Default session length: approximately 15 minutes. Do not pad content to hit an exact word count.
- Audio-first: narration must make sense when heard without diagrams, images or tables.
- Distinguish narration for the child from parent-only guidance.
- Start with an intriguing question.
- Invite a prediction before explaining.
- Include 3–4 conversational questions, not a quiz.
- Include one tiny activity or observation.
- Use analogies and everyday examples, but do not let analogies introduce false scientific claims.
- Connect to another learning world naturally.
- Include safety guidance for all activities involving tools, heat, electricity, chemicals, food, animals, water or outdoor exploration.
- Never instruct a child to perform an unsafe activity independently.
- Avoid medical diagnosis or treatment advice. Health topics are educational, not medical guidance.
- Do not assume the child can read independently.
- Do not include compulsory homework or worksheets.
- Do not use grades, marks, tests, mastery labels or comparisons with other children.
- Keep the explanation accurate. If a simplification is used, avoid presenting it as the complete scientific explanation.
- Do not include image URLs or require images.

### Age and locale

For MVP, generate content in English. Store a locale field (default `en`) to support future language expansion.

Use the age band calculated on the lesson generation date. The AI prompt should receive the age band and exact age in years/months where useful, but avoid exposing the child's name, email, exact date of birth or other identifying data to the AI provider. The lesson cache should be reusable by other families.

---

## 7. Topic catalogue and daily suggestion logic

Separate the reusable topic catalogue from child-specific topic history and from generated lesson content.

### Topic catalogue

A topic is a reusable idea, for example:

- Learning world: The Human World
- Subject: Human body
- Title: Why does our heart beat?
- Summary: Discover how the heart moves blood around the body.
- Minimum age / maximum age or age-band eligibility
- Difficulty / complexity band (simple controlled value)
- Optional interest tags
- Active flag

Initial topic batches may be drafted locally in `topics/`, one file per topic under its age window and learning world, using `.cursor/rules/topic-generation.mdc` and seeded via `cmd/seedtopics`. However, topic generation is **not** assumed to stay local-only: the system should also support generating new batches of topics via the backend AI provider (e.g., an admin/CLI batch job) directly against the database.

Whether run locally or via backend AI:
- Generate one month for one age window at a time (up to 30 topics, spread across the six worlds). Do not draft thousands of topics in one pass.
- **Always read existing topics first** (all existing rows in `Topics` / catalogue files across all age windows, plus age-adjustment feedback) and generate only **unique** topics for the target age window. The same question in different words, in any age window, is a duplicate.
- Stage newly generated topics as drafts for review/approval before they become active for families. Only approved topics are active in SQL Server.
- Topic generation is always separate from lesson generation; full lesson content is generated on the fly only when a topic is explored for the first time.

After families have used the app, export age-window shifts into `topics/feedback/age-adjustments.json` (or read directly from `ChildTopicEvents` when running server-side). The next generation run reads that feedback together with all existing topics.

### Daily suggestion algorithm — MVP

Use a simple, understandable backend algorithm. No embeddings, vector database, recommender model or complex AI ranking.

1. Determine the child's current one-year age window from date of birth.
2. Load active topics eligible for the child's age window, excluding any topic this child has already been suggested, explored, marked too advanced, marked too easy, marked as already known, or deferred with "not today". A topic is never offered twice to the same child.
3. Check for an explicit optional weekday pin in `ChildRhythmSlots`:
   - If the parent explicitly pinned a slot to today's local weekday, narrow candidates to that pinned learning world (or interest-matched topics if `child_interest` is pinned), falling back to the full eligible pool if none remain.
4. Otherwise (the default behaviour), **shuffle based on the child's active interests**:
   - Prefer eligible topics whose `Subject` or `InterestTagsJson` match the child's active interests, while avoiding repeating yesterday's learning world where possible so the week stays varied instead of feeling like a fixed timetable.
   - Shuffle randomly within the preferred candidate set (and fall back to a random eligible topic from a different world than yesterday if no interest-matched topic remains).
5. Save the daily suggestion so reopening the app on the same local date returns the same suggestion.
6. Allow the parent to **skip immediately** on Today or **open/explore and skip** if the topic is not right for that day, recording the skip reason for that child only and optionally offering another shuffled topic when requested.
7. If no eligible topic exists, show a friendly empty state and allow the parent to broaden interests or browse all age-appropriate topics.

Do not use an AI call to select a topic every day. AI should generate lesson content only when a topic is opened and no reusable content exists (or a refresh is explicitly requested).

### Daily date handling

Store timestamps in UTC. Use the family's configured timezone for determining the local calendar date. For MVP, default to the device / family timezone and allow the backend to receive and validate an IANA timezone identifier. Do not assume all users are in India.

---

## 8. Lesson caching and refresh policy

This is a core cost and performance requirement.

### Cache key

A generated lesson is reusable when these values match:

- `topic_id`
- `age_band`
- `locale`
- `prompt_version`

Do not include child name, parent name, family ID or child ID in the cache key. Do not send identifying child information to the AI provider.

### Cache behaviour

- First parent to open a topic/age-band/locale/prompt-version combination triggers generation if no current lesson exists.
- Save the validated structured JSON lesson in SQL Server.
- Other parents opening the same cache key reuse the stored content.
- Store `generated_at` and `last_refreshed_at` / equivalent timestamp.
- If the current content is less than six calendar months old, reuse it.
- If it is more than six calendar months old, the system may refresh it. For MVP, refresh when a parent opens the topic and the cached lesson is stale; do not run scheduled background refresh jobs.
- A manual refresh control is not required for MVP. If added, show that it regenerates shared content for that cache key, not just one family's private copy.
- Refresh should replace the current cached content, as requested for MVP. Do not add complex version history initially.
- Use a transaction or safe upsert pattern to avoid duplicate current rows.
- If AI is unavailable and stale content exists, return the stale content with a non-blocking notice rather than making the lesson unavailable.

Moving a topic from one year-window to another is a catalogue change, not a lesson refresh. The shared lesson for the old window stays stored and is no longer offered. The next open in the new window uses the lesson for that new window, generating one if it is missing. Children who already received the topic do not receive it again.

### Prompt versioning

Keep a constant such as `LESSON_PROMPT_VERSION = "v1"`. Changing the prompt format or core generation rules requires incrementing the version. This naturally creates a new cache key and avoids mixing incompatible content formats.

### AI provider abstraction

Implement a provider-agnostic interface so switching between top-tier models and hosting options requires **only environment variable changes** (no changes to lesson service, handlers, or UI):

```go
type LessonGenerator interface {
    ProviderName() string
    ModelName() string
    GenerateLesson(ctx context.Context, input LessonGenerationInput) (LessonContent, error)
}
```

Supported providers selectable via `AI_PROVIDER`:

- `mock` — deterministic local development and automated test generator (zero cost).
- `anthropic` — direct Anthropic Messages API (e.g., Claude Sonnet / Opus models).
- `openai` — direct OpenAI API (e.g., GPT-4.1 / GPT-5 series).
- `azure_openai` — Azure OpenAI / Azure AI Foundry OpenAI-compatible deployment using an Azure subscription (`AI_BASE_URL` / endpoint, deployment name as `AI_MODEL`, and API version).
- `azure_anthropic` — Anthropic Claude models hosted via Azure AI Foundry (Messages API endpoint on Azure), allowing seamless switching between Azure-hosted Claude and direct `anthropic`.

The application service must depend only on the `LessonGenerator` interface, never a specific vendor SDK. Persist both `GenerationProvider` and `GenerationModel` on every generated `TopicLessons` row so we always know which provider and exact model produced the lesson.

AI provider API keys must only exist in backend environment variables / secret storage. Never put provider keys in Expo environment variables that are bundled into the client.

Validate AI output against the expected schema before saving. Retry malformed JSON a limited number of times. Apply request timeouts and reasonable token / output limits. Log provider errors without logging personal journal content or secrets.

---

## 9. Data model — keep SQL schema small

Use Microsoft SQL Server / Azure SQL. Use migrations checked into source control. Use UUIDs (`uniqueidentifier`) for public entity IDs. Use UTC `datetime2` timestamps. Use foreign keys, unique constraints and indexes. Avoid storing JSON for ordinary relational data; JSON is appropriate for the fixed AI lesson content payload.

The following ten tables are sufficient for the MVP. Do not create a separate table for every small lookup or status unless there is a demonstrated need.

### 9.1 `Users`

Represents a parent account.

Suggested fields:

- `Id` uniqueidentifier primary key
- `Email` nvarchar(320) unique, required
- `DisplayName` nvarchar(150) nullable
- `CreatedAtUtc` datetime2
- `UpdatedAtUtc` datetime2
- `IsActive` bit

Do not store a plaintext password. Future external identities can be added through a separate identity mapping table when social login is implemented. Do not implement that table in MVP unless needed by the selected authentication library.

### 9.2 `Families`

Represents the parent's family workspace.

- `Id` uniqueidentifier primary key
- `Name` nvarchar(150) nullable
- `TimeZone` nvarchar(100) required (IANA identifier)
- `CreatedAtUtc` datetime2
- `UpdatedAtUtc` datetime2

### 9.3 `FamilyMembers`

Allows a family to support multiple parent / guardian accounts in future, while MVP creates one owner membership.

- `Id` uniqueidentifier primary key
- `FamilyId` uniqueidentifier foreign key
- `UserId` uniqueidentifier foreign key
- `Role` nvarchar(30) (`owner`, `parent`, `guardian`)
- `CreatedAtUtc` datetime2
- Unique constraint on (`FamilyId`, `UserId`)

Do not build invitations or membership management UI in MVP.

### 9.4 `Children`

- `Id` uniqueidentifier primary key
- `FamilyId` uniqueidentifier foreign key
- `Name` nvarchar(100) required
- `DateOfBirth` date required
- `Gender` nvarchar(30) nullable; controlled values should include `male`, `female`, `other`, `prefer_not_to_say`, `not_specified`
- `CreatedAtUtc` datetime2
- `UpdatedAtUtc` datetime2
- `IsActive` bit

A child belongs to a family, not directly to a user. All child access must be checked through family membership.

### 9.5 `ChildInterests`

- `Id` uniqueidentifier primary key
- `ChildId` uniqueidentifier foreign key
- `Name` nvarchar(100) required
- `NormalizedName` nvarchar(100) required
- `IsActive` bit
- `CreatedAtUtc` datetime2
- Unique constraint on (`ChildId`, `NormalizedName`)

Store interests as simple strings for MVP. Do not build a global interest taxonomy service yet.

### 9.6 `ChildRhythmSlots`

Stores each child's 7-slot learning rhythm (6 learning worlds + 1 Child's Interest slot), allowing parents to reorder slots and optionally pin specific slots to a weekday.

- `Id` uniqueidentifier primary key
- `ChildId` uniqueidentifier foreign key
- `Position` tinyint required (`1` through `7`)
- `SlotType` nvarchar(30) required (`learning_world` or `child_interest`)
- `LearningWorld` nvarchar(50) nullable (required when `SlotType = 'learning_world'`, null when `child_interest`)
- `PinnedWeekday` tinyint nullable (`0` = Sunday through `6` = Saturday; `NULL` means the slot floats in the ordered cycle)
- `UpdatedAtUtc` datetime2

Unique constraint on (`ChildId`, `Position`), plus a filtered unique index on (`ChildId`, `PinnedWeekday`) where `PinnedWeekday IS NOT NULL`. If a child has no rows yet, fall back to the default 7-slot order (six canonical worlds + `child_interest`, all unpinned).

### 9.7 `Topics`

A global reusable catalogue; not owned by a family.

- `Id` uniqueidentifier primary key
- `LearningWorld` nvarchar(50) required (one of the six canonical values)
- `Subject` nvarchar(100) required
- `Title` nvarchar(200) required
- `Summary` nvarchar(500) nullable
- `MinAgeMonths` smallint required
- `MaxAgeMonths` smallint required
- `Difficulty` nvarchar(30) nullable
- `InterestTagsJson` nvarchar(max) nullable (small tag array only; alternatively use simple matching against topic subject/title for MVP)
- `IsActive` bit
- `CreatedAtUtc` datetime2
- `UpdatedAtUtc` datetime2

Add an index for active topics and age range / learning world. Seed a manageable initial catalogue.

### 9.8 `TopicLessons`

Stores the current reusable AI-generated lesson for a topic cache key.

- `Id` uniqueidentifier primary key
- `TopicId` uniqueidentifier foreign key
- `AgeBand` nvarchar(30) required
- `Locale` nvarchar(10) required
- `PromptVersion` nvarchar(20) required
- `ContentJson` nvarchar(max) required (structured WYSIWYG-ready lesson JSON with titles, body paragraphs, and bullets)
- `GeneratedAtUtc` datetime2 required
- `UpdatedAtUtc` datetime2 required
- `GenerationProvider` nvarchar(50) nullable (provider identifier, e.g. `anthropic`, `openai`, `azure_openai`, `azure_anthropic`, `mock` — never a secret)
- `GenerationModel` nvarchar(100) nullable (exact model or deployment identifier used to generate the content, e.g. `claude-sonnet-4-5`, `gpt-4.1`)

Unique constraint on (`TopicId`, `AgeBand`, `Locale`, `PromptVersion`). Validate JSON in Go before insert/update. Consider a SQL `ISJSON` check constraint if supported by the target SQL Server version.

### 9.9 `ChildTopicEvents`

Stores child-specific suggestion and parent decisions. This table is also the basis for daily suggestion persistence and topic history.

- `Id` uniqueidentifier primary key
- `ChildId` uniqueidentifier foreign key
- `TopicId` uniqueidentifier foreign key
- `LocalDate` date required (family-local date of suggestion)
- `EventType` nvarchar(30) required (`suggested`, `explored`, `too_advanced`, `too_easy`, `already_knows`, `deferred`, `replaced`)
- `ReasonNote` nvarchar(500) nullable
- `AvailableAgainAtUtc` datetime2 nullable
- `CreatedAtUtc` datetime2 required

Add indexes on (`ChildId`, `LocalDate`), (`ChildId`, `TopicId`, `CreatedAtUtc`) and the fields needed for exclusions. Enforce one primary daily suggestion per child and local date using a filtered unique index or an equivalent transaction-safe application rule. A replacement topic can be represented by a second `suggested` event with an appropriate sequence / replacement relation if required; keep the implementation simple and document the chosen approach.

### 9.10 `JournalEntries`

The parent's personal record of shared experiences.

- `Id` uniqueidentifier primary key
- `ChildId` uniqueidentifier foreign key
- `TopicId` uniqueidentifier nullable foreign key
- `SessionDate` date required
- `Title` nvarchar(200) nullable
- `ChildQuestions` nvarchar(max) nullable
- `InterestingMoment` nvarchar(max) nullable
- `Discovery` nvarchar(max) nullable
- `ActivityNotes` nvarchar(max) nullable
- `WhatSurprisedUs` nvarchar(max) nullable
- `ParentReflection` nvarchar(max) nullable
- `NextQuestion` nvarchar(max) nullable
- `CreatedAtUtc` datetime2 required
- `UpdatedAtUtc` datetime2 required

Journal content is private family data. Do not send it to AI providers in the MVP. Do not log journal text. Add indexes on (`ChildId`, `SessionDate DESC`).

### Data ownership rules

- Global catalogue: `Topics`, `TopicLessons`.
- Family-owned: `Children`, `ChildInterests`, `ChildTopicEvents`, `JournalEntries`.
- Account / family: `Users`, `Families`, `FamilyMembers`.
- Every child-specific query must verify that the authenticated user is a member of the child's family.
- Never trust a client-provided `FamilyId` or `UserId` as proof of access.

---

## 10. Backend architecture — Go

Use a modular monolith, not microservices.

The API is the backend package in the alongside monorepo. Paths below are from that repository root.

Suggested structure:

```text
backend/
  /cmd
    /api
      main.go
  /internal
    /config
    /http
      /middleware
      /handlers
      /routes
      /response
    /auth
    /families
    /children
    /interests
    /topics
    /lessons
    /journal
    /ai
    /database
    /clock
  /migrations
  /seed
  go.mod
  .env.example
```

Keep package boundaries understandable. Avoid creating abstractions for every function. Use constructor injection for database, services, AI provider and clock where useful.

### Backend rules

- Use Go modules.
- Use `net/http` or a small, well-supported HTTP router. Do not introduce a large framework without a clear benefit.
- Use `database/sql` with Microsoft's `go-mssqldb` driver.
- Use parameterised SQL queries only. Never concatenate user input into SQL.
- Use context-aware database calls and request timeouts.
- Configure connection pool limits and connection lifetime.
- Use migrations; do not rely on auto-migration at application startup.
- Return consistent JSON error envelopes.
- Validate request bodies and enum values.
- Use structured logging.
- Add health endpoint and readiness / database check endpoint.
- Keep secrets in environment variables / hosting secret manager.
- Use UTC internally; format local dates intentionally.
- Keep AI calls outside HTTP handlers in a lesson service.
- Add tests for access control, topic selection, age-band calculation, caching and refresh logic.

### API response convention

Use a consistent shape, for example:

```json
{
  "data": {},
  "error": null
}
```

For errors:

```json
{
  "data": null,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Please check the supplied details."
  }
}
```

Do not expose stack traces, SQL errors, provider responses, secrets or internal implementation details to clients.

### Suggested API endpoints

All endpoints are versioned under `/api/v1`.

**Development auth / account**

- `POST /api/v1/dev/session` — development only; create/retrieve dev user by email.
- `GET /api/v1/me` — current authenticated parent and family summary.
- `POST /api/v1/auth/logout` — clear development session / future session.

**Family / children**

- `GET /api/v1/family`
- `GET /api/v1/children`
- `POST /api/v1/children`
- `GET /api/v1/children/{childId}`
- `PATCH /api/v1/children/{childId}`
- `GET /api/v1/children/{childId}/interests`
- `POST /api/v1/children/{childId}/interests`
- `PATCH /api/v1/children/{childId}/interests/{interestId}`
- `DELETE /api/v1/children/{childId}/interests/{interestId}` (soft deactivate is preferred)

**Today / topics**

- `GET /api/v1/children/{childId}/today`
- `POST /api/v1/children/{childId}/today/another`
- `POST /api/v1/children/{childId}/topics/{topicId}/events` — record parent action / skip reason
- `GET /api/v1/children/{childId}/topics/history`
- `GET /api/v1/topics` — age-appropriate browse/search; validate age context server-side

**Lessons**

- `GET /api/v1/topics/{topicId}/lesson` — resolve cache or generate if missing/stale
- `POST /api/v1/topics/{topicId}/lesson/refresh` — optional admin/dev-only endpoint for testing; protect it and document that it refreshes shared cached content

**Journal**

- `GET /api/v1/children/{childId}/journal`
- `POST /api/v1/children/{childId}/journal`
- `GET /api/v1/children/{childId}/journal/{entryId}`
- `PATCH /api/v1/children/{childId}/journal/{entryId}`
- `DELETE /api/v1/children/{childId}/journal/{entryId}`

Use pagination for journal/history lists. Do not return unbounded collections.

---

## 11. Frontend architecture — React Native + Expo

Use React Native, Expo, TypeScript and Expo Router. The same application code should target Android, iOS and web where practical. Do not build a separate web frontend for the MVP.

The app is `mobile/` in the alongside monorepo. Paths below are from this repository root. The current app keeps routes in `src/app`.

Suggested structure:

```text
mobile/
  app/
    _layout.tsx
    index.tsx
    (auth)/
      sign-in.tsx
      register.tsx
    (app)/
      _layout.tsx
      today.tsx
      children/
        index.tsx
        [childId]/
          profile.tsx
          interests.tsx
          journey.tsx
          journal/
            index.tsx
            new.tsx
            [entryId].tsx
      topics/
        [topicId].tsx
      settings.tsx
  src/
    components/
    features/
      auth/
      children/
      interests/
      today/
      topics/
      lessons/
      journal/
    lib/
      api/
      theme/
      validation/
    hooks/
    types/
  assets/
  app.json
  package.json
```

Adjust the structure if the Expo Router conventions or current Expo SDK make a slightly different layout more appropriate. Keep route files thin and put reusable logic in `src`.

### Frontend requirements

- TypeScript strict mode.
- Central API client with typed request / response contracts.
- Centralised error handling and loading states.
- Do not duplicate business logic that belongs on the backend.
- Selected child context must be shared across screens.
- Clear empty states for no children, no interests and no available topics.
- Forms should have validation and accessible labels.
- Support larger system text / accessibility font scaling where practical.
- Ensure screen-reader labels and sensible focus order.
- Avoid unnecessary state-management libraries; use React state/context initially unless complexity proves otherwise.
- Do not store journal content or child personal data in insecure local storage unnecessarily.
- Never store access tokens in AsyncStorage. When real mobile auth is introduced, use Expo SecureStore or an equivalent platform-secure store. For web, use an appropriate secure cookie/session approach.
- No offline sync in MVP. Show a clear network error and retry action.

---

## 12. Visual design system — e-ink / Kindle-inspired

The app should resemble a calm reading environment, not a colourful children's product.

### Visual direction

- Background: warm paper / ivory, not bright pure white by default.
- Text: near-black / charcoal.
- Secondary text: muted grey.
- Dividers: very light grey, thin and restrained.
- Accent: one restrained monochrome accent only if needed.
- No gradients.
- No bright saturated colours.
- No decorative illustrations in the MVP.
- No emoji used as navigation icons.
- No excessive cards, shadows, rounded colourful containers or animated transitions.
- Generous whitespace and comfortable line length.

### Appearance

Provide light and dark reading modes, plus a setting that follows the device. Light is warm ivory paper and charcoal text. Dark is warm near-black paper and off-white text. Keep the same type, spacing, and structure in both. Do not use pure black, pure white, saturated colours, or a separate colourful theme.

### Typography

- Use a book serif for lesson titles, narration, and journal reading. Literata is the intended face: it is licensed under the Open Font License and can be bundled. Until the files are added, fall back to Georgia on iOS and web, and the platform serif on Android.
- Use a plain system sans for navigation, labels, forms, and controls.
- Use a small, deliberate type scale with strong hierarchy.
- Body copy should be comfortably readable on a phone; avoid tiny text.
- Use generous line height for narration.
- Avoid all-caps headings except very small metadata where appropriate.

### Reading screen layout

- Narrow, comfortable reading column on wide screens.
- Clear title and learning-world / subject metadata.
- Narration as the dominant content.
- Distinct but understated sections for questions, activity, parent guide and safety.
- Simple previous / next or back navigation; no gamified progress indicator.
- A discreet action to record a journal memory.
- Support device Read Aloud / screen reader behaviour; do not make the lesson depend on visual media.

### Image policy

No images are needed for the MVP. Do not use image search or image generation as part of lesson generation. A future optional feature may generate simple black-and-white line illustrations for concepts that genuinely benefit from visual explanation. If introduced, illustrations must be non-distracting, optional, high-contrast and never required to understand the narration.

---

## 13. Security, privacy and child-safety requirements

This is a parent account product that stores information about children. Treat the data carefully even during development.

### MVP security baseline

- Development authentication must be impossible to enable in production.
- Do not store passwords in MVP.
- Backend must authenticate every non-public API request.
- Enforce family / child ownership on every read, update and delete.
- Do not trust client-supplied user or family identifiers.
- Validate and limit all request bodies.
- Use parameterised SQL.
- Use TLS for all hosted API and database connections.
- Never commit `.env`, API keys, connection strings or signing secrets.
- Provide `.env.example` with placeholders only.
- Do not log email addresses unnecessarily, journal text, child names, dates of birth, tokens or AI secrets.
- Avoid sending personally identifying child data to AI providers.
- Do not send journal entries to AI providers in MVP.
- Provide parent-facing account / child data deletion design notes, even if a full self-service deletion workflow is deferred.
- Use dependency updates and basic vulnerability checks.
- Apply rate limits to AI generation and development endpoints before any public deployment.

### Production authentication later

Design for an identity provider boundary. Future flow:

1. Parent authenticates with email verification or Google / Apple OAuth / OIDC.
2. Backend validates provider identity and maps it to an internal `Users.Id`.
3. Backend creates its own short-lived access session and refresh mechanism (or secure server-side web session).
4. Client stores credentials securely according to platform.
5. Every API request is authorised against internal user / family membership.

Do not trust a provider's client-side response without backend token verification. Do not treat a social login button as authentication by itself.

### Child privacy

- Do not create child login credentials.
- Do not expose children's names, interests or journal entries publicly.
- Do not collect child's photos, biometrics, voice, video or precise location in MVP.
- Do not use child-specific content to train or fine-tune models.
- Avoid third-party analytics that capture journal text or child identifiers.
- Make the parent the controller of the child's profile and records.

Before launching publicly in any country, review applicable privacy, children's data, consumer protection and app-store requirements with qualified counsel. Do not claim that the MVP is legally compliant globally merely because these technical safeguards exist.

---

## 14. Performance and reliability

Keep the application fast through simple engineering, not premature optimisation.

- Add database indexes for family-child lookup, daily suggestions, topic cache lookup and journal timeline.
- Use connection pooling and request timeouts.
- Paginate journal and history endpoints.
- Return cached lesson content without an AI round trip.
- Do not call AI for daily topic selection.
- Avoid loading all topics / journal entries on the home screen.
- Avoid large client bundles and unnecessary dependencies.
- Keep AI generation asynchronous only if the provider latency makes a synchronous request unsuitable. For the first version, a bounded request with a clear loading state is acceptable; design a job pattern only when needed.
- Add basic request IDs and structured logs for troubleshooting.
- Add health and readiness endpoints.
- Gracefully handle SQL Server unavailable, AI provider unavailable, timeouts and invalid AI output.

---

## 15. Hosting and environments

Keep the app portable. Do not tightly couple the Go application to a single hosting provider.

### Local development

- React Native / Expo frontend runs locally.
- Go API runs locally.
- SQL Server Developer Edition runs locally, preferably through Docker if suitable for the developer's machine, or through a local SQL Server installation.
- AI provider can be replaced with a deterministic mock generator.

### Initial hosted testing

- Deploy the Expo web build to Azure Static Web Apps (same pattern as Quack).
- Deploy the Go API as a container on Azure Container Apps.
- Use Azure SQL Database for hosted SQL Server.
- Configure database firewall / network access deliberately. Do not expose SQL Server publicly without restrictions.
- Use separate development / staging / production settings and databases when moving beyond local experiments.

### Mobile distribution

Use Expo's build and submission services to create Android and iOS binaries when ready. The mobile app communicates with the configured HTTPS Go API and does not depend on the Static Web Apps host.

### Environment variables

Provide `.env.example` for backend and frontend. Example backend variables:

```env
APP_ENV=development
HTTP_PORT=8080
DATABASE_URL=
SQLSERVER_HOST=localhost
SQLSERVER_PORT=1433
SQLSERVER_DATABASE=alongside-db
SQLSERVER_USER=sa
SQLSERVER_PASSWORD=
SQLSERVER_ENCRYPT=false
DEV_AUTH_ENABLED=true
AI_PROVIDER=mock              # mock | anthropic | openai | azure_openai | azure_anthropic
AI_API_KEY=
AI_MODEL=                     # e.g. claude-sonnet-4-5, gpt-4.1, or Azure deployment name
AI_BASE_URL=                  # optional override; required for Azure OpenAI / Azure AI Foundry endpoints
AI_API_VERSION=               # optional; used by Azure OpenAI (e.g. 2024-10-21)
LESSON_PROMPT_VERSION=v1
LOG_LEVEL=debug
```

These are illustrative names. Use a single clear connection configuration approach; do not maintain conflicting `DATABASE_URL` and individual connection settings unless the implementation needs both. For hosted Azure SQL, require encrypted connections and certificate validation. Never commit real values.

Frontend example:

```env
EXPO_PUBLIC_API_BASE_URL=http://localhost:8080/api/v1
```

Only public, non-secret configuration may use the `EXPO_PUBLIC_` prefix. Never put AI keys, SQL credentials or signing secrets in frontend environment variables.

---

## 16. Testing strategy

Do not postpone testing until the end.

### Backend unit tests

- Age-band calculation at boundaries.
- Daily topic selection and interest weighting.
- Learning-world rotation.
- Skip / defer exclusion windows.
- Same local date returns same daily suggestion.
- Cache key generation.
- Six-month stale calculation.
- AI JSON schema validation.

### Backend integration tests

- Database migrations apply cleanly.
- Parent can create and list multiple children.
- Parent can only access children belonging to their family.
- Parent A cannot read or modify Parent B's child or journal.
- Child switch context returns the correct records.
- First topic open generates and stores one lesson.
- Second topic open reuses cached lesson without calling AI.
- Stale lesson refreshes and updates the cache.
- AI failure returns stale content when available.
- Journal create / update / delete is scoped to the correct child.

### Frontend checks

- TypeScript type check.
- Lint / formatting.
- Basic navigation and form tests.
- Child switching updates all child-specific screens.
- Loading, empty, error and retry states.
- Lesson reading layout at phone and tablet widths.
- Accessibility labels and text scaling.

Use mocks for AI tests. Automated tests must not incur real AI costs.

---

## 17. Implementation roadmap — build in small vertical slices

Do not ask the coding agent to generate the entire application in one giant pass. Implement, run, test and review each phase before moving on.

### Phase 0 — repository and architecture foundation

- Inspect the existing repository before changing anything.
- If the repository is empty, initialise a clean project.
- The Expo app is this repository, alongside-client. The Go API is the backend package in the alongside monorepo. Each package root is that project (`backend/` or `mobile/`).
- Add README, `.gitignore`, `.env.example` files and architecture notes.
- Create a minimal Go health endpoint.
- Create a minimal Expo Router app with the design tokens and placeholder screens.
- Confirm both applications run locally.

**Acceptance:** frontend opens; backend health endpoint responds; no secrets are committed.

### Phase 1 — SQL Server and family setup

- Configure SQL Server connection using `database/sql` and `go-mssqldb`.
- Add migrations for `Users`, `Families`, `FamilyMembers`, `Children` and `ChildInterests`.
- Add development-only authentication middleware.
- Implement create / retrieve family and child CRUD.
- Build sign-in placeholder, onboarding, child setup and child switcher.

**Acceptance:** a development parent can sign in, create a family, add multiple children, edit them and switch between them. A parent cannot access another family's children.

### Phase 2 — interests, topics and daily suggestions

- Add `Topics` and `ChildTopicEvents` migrations.
- Seed a small topic catalogue covering all six learning worlds and multiple age bands.
- Add interest editing.
- Implement age-band calculation and daily suggestion selection.
- Persist the daily suggestion by child and local date.
- Implement skip reasons, defer and show-another behaviour.

**Acceptance:** two children can receive different age-appropriate suggestions; reopening Today returns the same suggestion for that local date; skip actions affect only the selected child.

### Phase 3 — AI lesson generation and cache

- Add `TopicLessons` migration.
- Define the fixed lesson JSON schema and prompt version.
- Implement mock lesson generator and tests first.
- Implement one real AI provider adapter behind the `LessonGenerator` interface.
- Validate and persist generated content.
- Implement cache lookup and six-month refresh policy.
- Build the Kindle-inspired lesson reader.

**Acceptance:** first open generates and stores a lesson; subsequent opens reuse it; a stale lesson refreshes; AI failure is handled gracefully; lesson content is audio-first and follows the fixed contract.

### Phase 4 — journal and journey timeline

- Add `JournalEntries` migration.
- Build optional journal entry creation / edit / delete.
- Build child-specific chronological timeline.
- Link entries to topics when relevant.
- Ensure journal text never enters application logs or AI requests.

**Acceptance:** a parent can record a memory, leave the app, return later and find it under the correct child. Switching children never mixes records.

### Phase 5 — polish and deployment readiness

- Refine typography, spacing, accessibility and responsive layout.
- Add pagination and database indexes as needed.
- Add rate limiting for AI generation.
- Review privacy and security controls.
- Configure hosted API and Azure SQL environment.
- Configure Expo app identifiers, icons and build profiles.
- Test Android and iOS builds.
- Document deployment and rollback steps.

**Acceptance:** app works against staging services, no development auth is possible in production, secrets are configured securely, and store builds can be produced.

---

## 18. Development conventions for Cursor / Claude Code

The coding agent must follow these instructions throughout implementation.

1. **Inspect before editing.** Read the existing repository, project instructions, package files and current implementation before making changes. Do not overwrite working code without understanding it.
2. **Plan the current phase.** State the files / modules to change and the acceptance criteria before substantial implementation.
3. **Work phase by phase.** Do not jump ahead or generate future features before the current phase passes its acceptance criteria.
4. **Explain meaningful decisions.** This project is also a learning exercise for the owner. Explain important Go, SQL Server, React Native and Expo decisions briefly and clearly.
5. **Prefer simple code.** Avoid over-engineering, premature abstractions, unnecessary dependencies and microservices.
6. **Keep frontend and backend responsibilities clear.** Business rules, authorisation, topic selection and AI generation belong on the backend.
7. **Use migrations.** Every database change must have a migration. Never silently alter a database schema outside migrations.
8. **Use types.** Define request / response DTOs and frontend TypeScript types. Avoid untyped maps except for controlled JSON payloads.
9. **Validate at boundaries.** Validate incoming API requests and AI-generated JSON.
10. **Secure by default.** Enforce family ownership in the backend. Never trust IDs from the client. Never commit secrets.
11. **Do not fake completion.** If a feature is a placeholder, label it as such. Do not show Google / Apple / Facebook login as working before implemented.
12. **Run checks.** After each meaningful change, run relevant tests, linting, formatting and type checks. Report commands and results accurately.
13. **No destructive actions without approval.** Do not delete user files, reset databases, discard local changes or overwrite existing project assets without explicit approval.
14. **Keep documentation current.** Update README and implementation notes when commands, environment variables, API routes or architecture change.
15. **Do not invent credentials.** Ask the owner to configure secrets locally; never place sample real-looking secrets in code.
16. **Keep AI costs controlled.** Use the mock generator by default in local development. Real AI generation must be explicitly configured.
17. **No image work in MVP.** Do not generate or fetch images unless the owner explicitly changes this requirement.
18. **Preserve product philosophy.** Do not add gamification, child-facing screens, notifications, streaks or academic scoring.

### Required response after each phase

At the end of each phase, report:

- What was implemented.
- Important files created / changed.
- Database migrations added.
- Commands run and whether they passed.
- What remains incomplete.
- Any decisions that require the owner's input.
- The exact next recommended step.

Do not claim the phase is complete if its acceptance criteria have not been met.

---

## 19. Initial product screens

Keep the first UI small. These are the MVP screens, not a demand to build them all in the first commit.

1. **Welcome / sign in** — quiet, simple development sign-in.
2. **Create account** — placeholder email flow, explicitly marked development-only.
3. **Add child** — name, date of birth and optional gender.
4. **Choose interests** — simple editable list and custom interest input.
5. **Today** — one suggested topic for the selected child.
6. **Lesson reader** — structured lesson with narration-first layout.
7. **Record a memory** — optional journal entry form.
8. **Journey** — chronological journal and explored-topic history.
9. **Child profile** — edit child details and interests.
10. **Settings** — account / family basics, timezone and sign out.

### Suggested navigation

A simple bottom navigation may contain:

- Today
- Journey
- Children / Profile
- Settings

The selected child switcher remains in the top header across child-specific areas. Avoid adding a separate tab for every feature.

---

## 20. Product decisions deliberately deferred

Do not block the MVP on these decisions. Keep the design extensible and revisit only when there is a real need.

- Final production identity provider and social login order.
- Whether a family can have multiple parents with full shared access in the first public release.
- Whether topics are centrally curated, AI-assisted, or both at scale.
- Whether parents can create their own custom topics.
- Whether lesson refresh is automatic, parent-triggered or editorially managed after MVP.
- Whether old lesson versions should be retained permanently.
- Whether the journal can export to PDF / print as a keepsake.
- Whether optional monochrome AI illustrations add enough value.
- Whether the app should support multiple languages and localised curricula.
- Subscription / pricing model.
- Analytics and product metrics, subject to privacy review.

One future feature worth considering is a parent-controlled export of the child's journey as a printable keepsake. It is not part of the MVP, but it aligns strongly with the product's long-term emotional value.

---

## 21. Open questions and assumptions

The following defaults are chosen to allow development to begin without a long requirements exercise:

1. **Account model:** one parent account creates one family; the schema supports multiple family members later.
2. **Gender:** optional, with “Prefer not to say”. It must not affect topic eligibility or lesson quality in MVP.
3. **Language:** English initially; store locale for future expansion.
4. **Timezone:** family timezone, initially derived from device / setup.
5. **Daily schedule:** one suggested topic per child per local day; no push notifications.
6. **Initial catalogue:** a small, curated set of topics across all six learning worlds and age bands, expanded gradually.
7. **AI:** one provider adapter initially, mock by default in development.
8. **Lesson cache:** shared globally for matching topic, age band, locale and prompt version.
9. **Refresh:** refresh when content is older than six calendar months; replace the current cached lesson.
10. **Journal:** private parent-authored entries, never sent to AI in MVP.
11. **Images:** none in MVP.
12. **Hosting:** Azure Static Web Apps for the Expo web UI; Azure Container Apps for the Go API; Azure SQL for hosted SQL.
13. **Authentication:** development-only email placeholder now; real verified email / OAuth before public production use.

---

## 22. Definition of MVP success

The MVP is successful when a parent can:

1. Open the app and sign in through the development-only flow.
2. Add two or more children with different dates of birth.
3. Configure interests separately for each child.
4. Switch children without mixing their data.
5. Receive one sensible age-appropriate daily topic suggestion.
6. Skip or defer a topic without creating a complicated workflow.
7. Open a topic and receive a useful, structured, parent-ready lesson.
8. Reopen that topic and receive cached content without another AI generation call.
9. Refresh stale content after the six-month threshold.
10. Record a personal journal memory for the correct child.
11. Revisit that child's journey as a simple timeline.
12. Use an interface that feels calm, readable and distraction-free.

The MVP is **not** successful merely because all screens exist. The end-to-end journey must work, the data must remain correctly separated, and the app must preserve the product philosophy.

---

## 23. Useful official technical references

Use current official documentation when implementing. Verify SDK versions and commands at implementation time rather than hardcoding versions from this document.

- Expo documentation: https://docs.expo.dev/
- Expo Router: https://docs.expo.dev/router/introduction/
- Expo Build: https://docs.expo.dev/build/
- Expo authentication guidance: https://docs.expo.dev/guides/authentication/
- Expo SecureStore: https://docs.expo.dev/versions/latest/sdk/securestore/
- Microsoft Go SQL driver: https://learn.microsoft.com/en-us/sql/connect/golang/microsoft-go-mssqldb-driver
- Microsoft Go driver installation: https://learn.microsoft.com/en-us/sql/connect/golang/installation
- Go `database/sql`: https://pkg.go.dev/database/sql
- Azure Static Web Apps: https://learn.microsoft.com/en-us/azure/static-web-apps/
- Azure Container Apps: https://learn.microsoft.com/en-us/azure/container-apps/
- Azure SQL with Go: https://learn.microsoft.com/en-us/sql/connect/golang/azure-sql

---

# First instruction to the coding agent

Read this entire specification before changing any files.

Then inspect the existing repository and report:

1. Current folder structure and existing code, if any.
2. Whether Go, Node.js, npm and Docker are installed and their versions.
3. Whether a local SQL Server instance is available (do not attempt destructive changes).
4. Any existing project instructions or environment configuration.
5. A concise Phase 0 implementation plan.

Do not start implementing Phase 1 or later. Do not overwrite or delete existing files. Wait for the owner to approve the Phase 0 plan before making substantial changes.
