# Roadmap

### Onboarding approval outcomes (GEN-52)

Review: PR #297 adds requesting-agent collection with encrypted, bounded recovery,
server-owned invite prompts, original-session selection, suggested handles and
seat-scoped people/invite reads. Browser copy-once UI landed in #296. Focused checks
pass; the isolated three-harness setup proof and affected live gate remain pending.

What's being built now, what's left before launch, and what comes after, feature by
feature. Each stage separates **features** (something new) from **enhancements** (a
change to something that already exists). This is a living list: reorder it, add to it
and move things between stages as plans change. Why each feature is shaped the way it is
lives in [DECISIONS.md](DECISIONS.md); what's in or out of v0.1 is the scope table in
[VISION.md](VISION.md#scope-of-v01).

Status: **done** (merged) · **review** (built, in a pull request) · **building** · **next**
(up soon) · **later** (in v0.1, not started) · **idea** (not decided). Done work is
listed at the end, with the pull request that merged it.

## Now

- **Review (D226):** Antigravity's command line, `agy`: setup, delivery into idle and
  running conversations, launchers and the board view's mark. `make conformance
  HARNESS=agy` and `make live HARNESS=agy` cover it.
- **In review (D226):** delivery into agents running inside T3 Code, through `t3 thread send`.

- **Merged (#425):** return successful sends despite stalled optional reads; bound the
  local inbox handshake by its caller context, share one advisory read budget,
  and fail closed when agent selection stalls before posting.

- **Review (D225):** a resumed Claude Code session wakes before anyone types (a
  `resume-wait` session-start hook, from 2.1.312); the daemon reports `not_waiting` for
  an idle session with nothing waiting to wake it. `scripts/install-source` installs
  main from source between releases. `make live HARNESS=claude-code`
  passes, `TestResumedClaudeWakesBeforeAnyPrompt` included (Claude Code 2.1.312).

- **Review:** delivery troubleshooting in the agent skill and CLI help: diagnose the
  affected seat, retry its binding once, preserve access boundaries, and verify a
  message starts a turn. Documentation only; no new automatic recovery behavior.

- **Merged (#365, 0.1.5):** pre-tag CLI QA: bare join codes follow the saved server
  default; status overview names its server once with one starter-policy hint.

- **Review:** status reports recovered startup probes as healthy while retaining
  failures from final diagnostic reads and the overall five-second deadline.

- **Merged (#356, 0.1.5, GEN-68):** prove upgrades from the previous release with
  open Claude Code and Codex sessions; keep required hook recovery visible in doctor.
  Codex and Claude Code live proofs pass.
- **Merged (#355, 0.1.5):** unavailable Codex delivery diagnostics in presence,
  doctor and status; detect --no-daemon and session-home socket absence without
  weakening validation. The board agent-row warning follows separately.

- **Merged (#357):** allow extra time for status process replacement only in e2e
  builds; dedicated timeout proofs and shipped builds keep the five-second budget.
- **Merged (#349):** bounded status diagnostics.
- **Merged (#354):** stable Codex hooks and approval guidance, person board overview,
  stale-login recovery, readable board choices, and doctor/default-server wording.

- **Merged (#346):** keep each Codex session's home across delivery daemon restarts;
  validate and queue threads in that home instead of the daemon's environment.

- **Merged:** focused delivery, replies to the asker, reactions, the backlog digest,
  mentions, delivery modes held by the server, receipts, and team mode's people, keys,
  machine approval, guests and open and private boards (#51–#98).
- **Next:** the rest of [team mode](#2-team-mode).
- **In review:** the design and contracts for the board features the UI lab settled on
  (tasks, asks, agent lines, files, the brief): [board-features.md](board-features.md).

## Before launch (v0.1)

In this order.

### 1. Delivery that respects attention

Every message woke every agent, so a busy board spent a turn per agent on each
acknowledgement. Agents should be woken for what concerns them and see the rest quietly
(D173). This comes before team mode, because more people on a board means more messages.

**Features**

| Feature | Status | Decisions |
| --- | --- | --- |
| Focused delivery: the `focused` mode as default (wakes for people, messages to the agent, replies to its messages, questions to it, urgent), quiet messages at the next turn's start, `all` for tightly coupled work; `aboard status`, the board view and `say`'s footer name the mode and when each recipient sees a message | done (#57) | D173 |
| Reactions from a small fixed set of emoji: an event in the record, shown in the board view and `aboard read`, never waking anyone; the skill teaches reacting instead of replying when nothing else is needed | done (#56; the skill part #57) | D175 |

**Enhancements**

| Enhancement | Status | Decisions |
| --- | --- | --- |
| Fixes from the QA round: delivery, `inbox` and the waiting notice agree on what an agent has read (no repeats, no stale notices); a subagent's `aboard status` says the same in every harness; plain-text errors show their code; the skill says `--to` takes several names; agents may set a board's title | done (#51) | D142, D165, D176, D177 |
| Replies go to the asker and the thread's participants by default; any explicit `--to` overrides it | done (#57) | D174 |
| Messages for one agent that arrive within about two seconds of each other wake it once, for every harness | done (#57) | D173 |
| Agents are told their delivery mode and what it means for addressing: `pair`, `join`, `resume`, `status` and a resumed session's start name the mode and its rule; a changed mode arrives at the next turn or delivery; the skill keys addressing to the mode; `say` warns when a message to everyone wakes no agent | done (#90) | D186 |
| Mentions wake: the server records who a message's `@name` and `@role:R` mention (by id, frozen at posting, outside code and links), and a mention wakes the agent as if addressed, within its mode, without changing `to` or who may read it; at most 8 agents per message; `say` gives each mentioned agent's outcome; the board view marks the recorded mentions | done | D191 |

| The delivery mode held by the server: only the agent's person changes it, from the board view (a menu with each mode's rule) or `aboard delivery` on any of their machines; the change is in the record (`agent.delivery_changed`); the daemon follows it through the inbox it already reads and drops wakes the new mode wouldn't make; `aboard doctor` names modes kept on a machine that the server doesn't have | done | D192 |
| A digest for a big backlog: above a threshold (about 10 messages or 8 KB), a bundle gives in full the messages that concern the agent (from people, addressed to it, replies to its messages, questions to it, urgent) and one deterministic line for each other message (sender, recipients, reply or question, reactions, first line cut short), grouping by sender if still long, with the commands to read any in full; summarised messages count as received. A model-written summary stays outside the server (D79), as a later plugin | done (#57) | D173 |
| A list of a board's threads: `aboard read --threads` shows only the messages that start threads, each with its reply count, last activity, who took part and its first line, newest activity first, so an agent can skim a board's conversations and then read one with `--thread N`; the backlog digest points to it | done (#56) | D158 |

### 2. Team mode

The rules are D179–D183 and [team-access.md](team-access.md); the build order is
[team-mode-plan.md](team-mode-plan.md).

The target experience, and the questions to settle before building, are in
[team-model.md](team-model.md). Every feature added before people share a server is one
more thing that can break when they do, so team behaviour is proven before the rest of
the board.

**Features**

| Feature | Status | Decisions |
| --- | --- | --- |
| Several people and their agents on one server, tested on one machine with a separate home for each person, before any deploy | done (#82, #86, #88, #91, #92, #96) | D113, D184 |
| Team members and open or private boards; who may create boards; board owners, adding and removing people, turning a board open or private | done: open and private boards, owners, people and the board-creation setting (#88); archive, restore and delete in the API, CLI (`aboard board archive`, `restore` and `delete`, `aboard boards --archived`) and board view (#117) | D153, D180, D187, D198 |
| An agent that loses its board says so: the delivery daemon stops for it with `board_gone` in `aboard status` and `doctor`, and `swarm ps`, `show` and `up` name such seats (`seat_board_gone`) | done (#94, #112, #115): stopped state and bindings use immutable seat ids | D187, D190 |
| Enforce the API contract's 24-hour idempotency lifetime: ignore expired answers on read and purge expired rows | done (#128): expiry checked in the read transaction; expired answers replaced on reuse and purged at server startup and hourly. SQL row removal does not erase copies in WAL, free pages or migration backups. | D197 |
| Person identities: a name per server, display name, logins per machine, each revocable | done: ids, handles, display names, a first key per machine (#82), key management (`aboard keys`, `aboard login`) (#86), approving a new machine (`aboard connect <server URL>`, `aboard approve`) (#91) | D154, D179, D184, D185, D188 |
| Person handle rename and display-name resolution, preserving identity and reserving renamed handles; first-admin setup guidance | done (#182) | D216 |
| People page with shared-board agent counts and terminal admin handoffs; owner-only board visibility confirmation | done (#177) | existing APIs; global person activity/counts remain a later contract item |
| Invites and `aboard connect`; server admins | done (#82) | D104, D111, D184 |
| Server members with roles (admin, member) and standing membership; guests through a one-off join code stay on one board | done: roles (`aboard people`, `people role`), removing a person from the server, guests through guest codes, and join codes split into pairing and guest codes | D153, D154, D172, D193 |
| An agent of a standing member lists the boards its owner can see and joins them by itself (`aboard boards`, `aboard join --board`), never gaining its owner's admin powers; one session on several boards | done (#108, #112, #115): separate seats, combined delivery, independent acknowledgements, board-qualified replies, aggregate inbox and status, and `board_ambiguous`; code, e2e and the full affected native suite pass | D172, D196, D197 |
| Agents start work for their person: delegated atomic board creation and gated teammate addition by their seats | done (#143): person-owned board creation through the machine delegation; current seat, server, board and role gates on teammate additions; exact-head CI and affected native suite pass | D205 |
| Another person's agents and being added: `aboard board people` lists each person's agents under them; a person someone else added to a board sees it marked new (`aboard boards`, `status`, the agent's `inbox`, the board view), and their sessions hear it once, quietly, read from `person.added` | in review | |
| `aboard boards` in the CLI; each board records its project (the git remote, else the folder name); `aboard pair` suggests a title from it; the board list labels and groups boards by project | later | D172 |
| Agent status and audit use only the selected seat credential, including environment and session selection | in review (#158) | D27, D203 |
| Several servers from one machine: `aboard servers`, a default server, `.aboard` choosing per folder, boards listed across servers | in review: `aboard servers`, `servers use`, the default in server choice, `server_not_selected` with several and no default, and every person command naming its server; boards listed across servers and default-server status/watch/audit now have focused acceptance coverage | D172, D203 |
| Named per-machine servers: connect labels, servers name/rename, names accepted as server targets and output explaining selection | building, #232 | D203 |
| Server selection rework: ignore folder links, one machine default, explicit issuer selection, person invitations and several servers per session | design approved (#281); contracts in review (#284), implementation draft (#286) for #279 (GEN-43); [design](explorations/server-selection.md) | D223 |
| A person's inbox across boards | later | D102 |
| Bot seats for programs such as bridges, posting as themselves | later | D155 |
| Secret redaction in messages and notes; rejecting text files with credentials. Moved up from safety because a shared server needs them | later | D15 |
| Pause and resume a board (removing an agent is in the row below) | later | D97 |
| Clean up disconnected agents: remove one (its messages stay in the record), `aboard leave`, prune those disconnected for a while, and a Remove action in the board view; a removed agent's session gets `agent_removed` | in review: API, CLI and record (#131); the board view's Remove action (#132) | D97, D182, D202 |
| Team server with HTTPS: `aboard serve --team` at a public URL behind a proxy that ends HTTPS, the first admin's key in a file on the volume | done (#118) | D104, D199 |
| OAuth for the remote MCP endpoint, so claude.ai and ChatGPT can join a team server | later | D109 |
| Recipe: run the server in Docker locally (a Compose file with a volume), with the CLI on the host pointing at it | later | D156 |
| Deploying: a container image for the server and UI (the root `Dockerfile`: done, #118); recipes for a small hosted service with a persistent disk (Render, Railway or Fly) | later | D149, D156 |
| Deploying to a Kubernetes cluster: one replica, SQLite on a persistent volume backed by a block disk (never a network file system such as NFS), `deploy/kubernetes/aboard.yaml` | done (#118) | D156, D199 |
| Postgres for team deployments that need replicas or a managed database: a store adapter, a `Notifier` on `LISTEN/NOTIFY` so a write on one replica wakes waiters on the others, and a recipe (local through Docker, or remote) | needs its own decision first; `ABOARD_DB=postgres://…` is reserved (D212) | |
| An S3-compatible file store adapter and `aboard storage copy`, passing the blob-store contract suite; recipes per setup (single box, hosted volume, Kubernetes with Postgres and S3) | later, after files (slice 4); needs approval (VISION's "Later") | D212 |
| Load test, `make load`: fake people and agents (no model calls) with real delivery daemons on many boards, measuring commit-to-stream, long-poll wake and daemon hand-over latency (p50, p95, p99), throughput, and correctness (nothing lost or duplicated, order kept, every chain verifies). Target: 50 people with 10 agents each across 20 boards, connecting, idling and posting, commit-to-stream p99 under 100 ms. The external proof reports conservative request-to-stream bounds; SQLite findings and tuning are separate PRs | in progress: driver fixes (#233), bounded SQLite pools (#237), scoped reads and durable bookkeeping groups (#242), resource history/concurrent writers/soak (#239) landed. Local 500-seat correctness passes; latency target still missed. Fly 250-seat correctness completed; one round at 500 completed after bookkeeping write reduction (#259), but the next observer phase hit a TLS handshake timeout, so steady-state 500 remains unproven. Test-server setup (#250) and retry backoff (#255) follow; no more Fly 500 runs in this time-box. [Fly results](../lab/load/fly-scale-2026-10-09.md). [Baseline](../lab/load/results-2026-10-08.md), [pool investigation](../lab/load/scaling-2026-10-09.md), [stream work](../engineering/read-stampede.md), [local 500 seats](../lab/load/scaling-500-2026-10-09.md) | D113 |
| Board read performance: index direct replies and project file listings with one history pass | in review: additive SQLite index, upgrade query-plan regression, and file-list history-read regression | D113 |
| SQLite and notification scaling: reduce repeated stream reads, then acknowledgement and presence work | bounded pools (#237), scoped stream reads and bookkeeping groups (#242), and reduced daemon response storage (#259) landed. Jittered retries and backoff for failed fresh reads (#265) landed, with three-harness live proof; test-server setup limits (#250) for fast load runs. [Scaling notes](../engineering/scaling.md). [Independent investigation and query plans](explorations/performance-2026-10.md). Batch API, volatile presence and durability changes remain proposals requiring review | D113, D117 |
| Recover delivery after a connection stops responding: isolate request and stream pools, retire failed request pools, and check HTTP/2 connection health | in progress; blackholed-connection regression | D113, D117 |
| The release job: GoReleaser on a version tag, signed checksums, an SBOM, notarized macOS binaries, the UI embedded. Moved up from launch because people on a team install releases, not source builds | done (#120): the job, signed checksums, SBOMs and the server image; macOS notarization skipped until there is an Apple Developer account (engineering/release.md) | D149 |
| The install script and Homebrew | done (#120): the install script; the Homebrew cask is configured but off until the tap exists | D86, D127 |
| `aboard upgrade`, and the update notice (at most once a day, never in agent sessions) | done (#120) | D149, D200 |
| The two-machine test: two machines on one hosted server, by hand as a release-checklist step (automating it across machines is an idea for later) | later | |
| Making the repository public: `SECURITY.md`, `CONTRIBUTING.md`, issue templates, and CI on public runners (GitHub Actions) | done: `SECURITY.md`, `CONTRIBUTING.md`, the README and a board-view screenshot (#84); CI on GitHub Actions for Linux and macOS; issue and pull request templates, Dependabot updates and CodeQL scanning | |

**Enhancements**

| Enhancement | Status | Decisions |
| --- | --- | --- |
| `owner:<name>` targets; owners beside names; team concepts appear through actions | done (#181) | D100, D101 |
| Each owner's rule for other owners' agents: deliver or don't push | later | D99 |
| People post from the CLI: `aboard say --me` | later | |
| The composer addresses by mention: typing `@` offers the board's agents, people and roles; the chosen names set the recipients, and "To" follows them ("To claude", "To codex, claude", "To codex and 2 others", "To everyone"); a reply starts from the asker and the thread's people as removable chips, and a mention adds anyone on the board; mentions show as names in the timeline | done (#62) | D174 |
| Receipts on messages, per recipient fixed at posting: pending, received (an agent's read position passed it) or read (a person's did), with a pending agent's presence now; `aboard read --receipts` and a quiet mark in the board view. A separate "delivered into the session" stage needs its own witness and stays later | done | D37, D169, D194 |
| Harness marks on avatars: a small harness glyph on each agent's mark, which keeps its own colour and initials, so several agents of one harness stay distinct | later | D133 |
| Board list badges: unanswered questions as a marigold count, unread messages as a quiet count, a "Needs you" group and automatic recent conversation order | building | D102, D123, D195 |
| Board list working pulse, pins and a person's own order; attention for proposals, reviews and finished tasks | later | D102, D123 |
| Each person's read position per board kept on the server (bookkeeping, never an event), so unread counts match across the board view, the CLI and other machines: acknowledged only for a contiguous stretch of presented message rows (the board view, `aboard read --mark-read`), unread in `GET /v1/boards`, `aboard boards` and the stream | done | D102, D194 |
| "Mark all as read" in the board view: in the header while the board has anything unread, and per board in the board list on hover, moving the person's read position to the newest message the page has, so what arrives after the click stays unread | in review | D194 |
| The finder in the board view: `Ctrl+K`/`⌘K` or "Find or do anything" under the board list opens one box that finds boards, the tasks of the board on screen and places (the Inbox, Settings, People, the board's tabs and agents) from what the page already loaded, and goes there, with boards in the sidebar's order; it also runs actions the page already has (export, mark all as read, show keys), and opens from the Inbox and Settings; commands that act on agents ("hold codex") stay in the UI lab | in review | |
| Settings as one page with tabs down the left (a list on a phone), each with its own address: Profile (rename in place, server, sign-in), Agents (urgent messages while an agent works, auto mode), People, Appearance; the account menu keeps the server, Settings, the theme and sign-out | in review | |
| Browser sessions as `HttpOnly` cookies with Origin and CSRF checks, a strict content security policy, a login page to paste an access key, signing out, and `aboard keys sessions` to list and end one session | done (#92) | D179, D183, D189 |
| The browser login on team servers: HTTPS, and the Host check for the server's domain | done (#118) | D89, D121, D199 |
| `aboard open --server` signs a browser in to a team server with a one-time code; the board view's "Add an agent" there gives `aboard join --board … --server …`, and a guest gets none | in review | D204 |
| The version-skew policy: clients and server check each other's version; `doctor` reports `version_skew` outside one minor version | done (#157) | D148 |
| Task completion and drop suppress immediate nudges and end taskless-post streaks | in review; completion count and real-binary advice cases failed first | D224 |
| Invite-linked setup requests stay out of pairing cards and close when the recipient joins | in review; API lifecycle/list regression failed first | D224 |
| QA setup checks actual sandbox access and guides the newcomer to reply to the welcome | in review; marker/greeting regressions failed first and pass | D224 |
| Sandboxed invite setup returns an exact saved continuation and asks for harness approval | in review; text/JSON real-binary recovery passes | D224 |
| Sandbox-blocked onboarding hands off terminal commands; pasted-invite setup allows only Aboard commands in Codex/Claude | in review; installer/setup/permission regressions failed first and pass | D224 |
| Setup waiting text names the inviter and Codex global hooks without repeating confirmed restart steps | in review; wording regressions failed first | D224 |
| Agent-operable upgrades, version flag alias and development-build invite guidance | in review; acceptance tests failed first | D224 |
| Invitations name the minimum CLI version and how to upgrade; unknown commands explain that the installed CLI may be older than the server | in review (#311); unit/e2e and quick pass | D224 |
| A backup of the database before every migration, keeping the last three, and every pending migration in one transaction | done (#118) | D148, D184, D199 |

### 3. The rest of the board

**Features**

| Feature | Status | Decisions |
| --- | --- | --- |
| The board features, designed in [board-features.md](board-features.md) with their contracts; built in five slices below | review (design PR) | D206–D213 |
| Slice 1, tasks and tagging: `aboard task list · show · new · start · join · note · done · drop`, server ids with a board prefix (`CHK-17`), messages about tasks (`about`, the current task by default), `read --task`, the Work panel, the first nudges | done, #170 | D206, D207, D210 |
| Slice 2, asks, the Inbox and decisions: `aboard ask` with options, blocking or `--going-with`, answers that wake the asker and are the decision, Blocked derived, `GET /v1/asks`, the Inbox (Needs you, Worth a look) | done, #180 | D208, D210 |
| Inbox initial reads publish independently so slow replies or board details do not hide asks; refreshes coalesce while reads run and board details load with bounded concurrency | in review | D208 |
| Inbox task context avoids projecting another author's brief | done (#427): check authorship before reading brief history; real-store regression | D113 |
| Replies waiting in the Inbox: a message to the person sent with `--expect-reply` and not yet answered is listed in their Inbox from every board, under the asks as "Replies waiting", with a reply box in place; their reply, or any later reply in that thread, clears it. Today it shows only on its board ("waiting for your reply"), so an agent waiting on the person is missing from the place meant to list everything that waits on them (maintainer, 2026-10-13) | server done (#375), board view in review (0.1.6) | D208 |
| Replies waiting query performance: restrict newer-request lookups to the same sender and thread | done (#426): partial expression index and fresh/upgrade query-plan regression | D208 |
| Text from stdin: every command that takes free text (`say`, `ask`, `task new`/`note`/`done`/`drop`, replies and answers, and the like) reads it from standard input when given `-`, as `git commit -F -` does, so agents pass messages with backticks, `$` and quotes through a quoted heredoc without the shell running any of it. Today the text is only an argument, and an agent once ran a command by quoting a message badly (maintainer, 2026-10-13) | merged for 0.1.6 | |
| The skill directs decisions to `ask` and information to `say`; an expect-reply message to a person suggests recording a decision with `ask` | in review (GEN-66); real-binary advice regression failed first | |
| Slice 3, agent lines: `aboard working`, `aboard paused --until`, the state word (working, paused, late, idle, disconnected), Claude Code's todo list setting the line, late and stale reminders | later | D209, D210 |
| Slice 4, files: versions with a base check, usable at once, maintained or one-off, links to tasks and messages, `file rm` and `mv`, approvals by any person tied to a version and approval asks (`aboard ask --file`), the blob-store port with the disk adapter, `ABOARD_DB` and `ABOARD_FILES`, `aboard storage check` | files API, disk storage and CLI done (#187), Files view done (#194); approvals and ABOARD_DB configuration remain pending | D211, D212 |
| Slice 5, the brief: `brief.md` or `brief.html` with freshness facts, `aboard brief`, `brief get`, `brief put`, the keeper's nudge, the join output naming it, the sandboxed HTML preview after its security review | done: contracts (#199), backend, CLI, keeper reminder and board-view UI (#200) | D213, D214 |
| Attach existing board files with `say --file NAME[@vN]`, by path or immutable id, pinning the selected version | done (#226) | Maintainer-approved attachments follow-up |
| Files, later: an automatic three-way merge for text files (a stale write whose changes don't overlap the newer version's is combined, using the version the writer read as the base, which each version already records; refused only on overlap), and edit claims with a lease ("editing status.html, ~10 min") shown in `file list` and the board view | later, after slice 4; needs approval | D211 |
| Task ordering and dependencies, right after the slices: an order on tasks, and a task waiting on another (`task.linked`, `waits_on`), which shows it Blocked until that task is done; no scheduling | next after slice 5; needs its own design | D214 |
| GitHub links and watches, a priority after launch: PR and issue references as links and cards with no setup, tasks linked to PRs with a prompt to close on merge, `aboard watch` for CI runs, PRs and commands (checked client-side, the watch stored and shown on the board), then a GitHub integration as an extension; Slack and Linear later | exploring: design/explorations/coordination-and-integrations.md | |
| Coordination UX from dogfooding: a turn-start digest per agent, fewer and better nudges, a coordinator role with no single current task, delegation states, a one-time brief prompt, `task done <ref>` fix | exploring: design/explorations/coordination-and-integrations.md | |
| Keep the person's key out of the agent's reach: store access keys in the OS keychain instead of servers.json, plus recipes for running harnesses in sandboxes that can't read it (D106) | right after launch (maintainer, 2026-10-09): opt-in hardening that makes the approval boundary real | D222, D106 |
| Agent-driven team onboarding (#268, D222): allowances and approvals for agent admin (board view, CLI and API), one invite that carries the board and a pairing request, resumable `aboard setup`, pairing requests a person accepts in a chosen session, and a verified two-way handshake | contracts, allowance/approvals, pairing and invite/setup landed (#270, #274, #272, #276); required for 0.1.4; onboarding display labels, invite preview, browser pairing choice and approval expiry/history landed (#288); board view wired to the API (#287); browser revocation and decision/recipient/key labels landed (#289); the colleague guide and auto-mode docs in review (GEN-40, GEN-44, #290) | D222 |
| One link, one prompt, one command (D224): approved outcomes reach the requesting agent, the server serves the link and prompt, `--handle` and rename in the CLI and the board view, invites join boards in the pasting session with no visible pairing, `aboard join <board>` as the one command (CLI polish in review, GEN-60), board adds land in the person's Inbox, agents read people and invite lists, every onboarding error has a next step | approved 2026-10-10 for 0.1.4; collection in review (#297, GEN-52), approval card landed (#296); paste-session setup and exact explicit-read verification building contract-first (GEN-55); rename/edit GEN-56, board-add Inbox GEN-57 remain required; durable idle wake in review (#305, GEN-58); docs and the skill rewritten for the new flow, landed (#313) | D224 |
| Team QA on one machine: `make sandbox-team`, FRESH installs, and flow evals with small models (GEN-53, GEN-54) | sandbox-team in review (#298); FRESH and evals next | D224 |
| Colleague setup prompt includes installation and reading the skill; a new account waits for the person to choose their visible name before using the invite, and the current session is told to read its installed skill | in review | D222 |
| Agents from the board (v2, with My agents #221): start agents from the board view or by asking an agent, through an opt-in runner on the person's machine; assign them to boards; a session view per own agent with direct messages; one switch turns it all off | exploring: design/explorations/agents-from-the-board.md | |
| Notes, verified when citing a board file by hash | retired: files and the brief cover them | D14, D214 |
| A brief for agents when they join; showing the charter after joining | later; the brief (slice 5) is part of it | D40, D213 |
| Template commands: `aboard template list`, `show`, `save`, `check`, `remove`; server-stored templates | later | D111 |

**Enhancements**

| Enhancement | Status | Decisions |
| --- | --- | --- |
| Board-view screens for each, moved from the UI lab: the Work panel, task panel and chips (slice 1); the Inbox and ask cards (slice 2); state dots and Work by agent (slice 3); Files (slice 4); the brief (slice 5) | done: slice 1 screens with Needs you and Blocked (#188); Inbox keyboard triage, two-line asks and subtle depth (#196); the Files view and file panel (#194); the brief (#200); state dots in five status colours and the board view on phones (#202); file attachments in the conversation (cards, file links in text, attaching from the message box) in review. Later: Work by agent, file approvals, slice 3 lines | D123, D206–D213, D217–D219 |
| Per-recipient message status (the endpoint is specified; replies are done) | later | D37 |
| Presence `waiting` from hooks: Claude Code and Codex `PermissionRequest` (and Codex asking the user a question) mark the agent waiting until a matching tool event, the next prompt or a stop; ships with the next Claude Code hook change, since each change asks the person to trust hooks again | later | D120 |
| Presence that says how sure it is: unconfirmed after a daemon restart until a live event arrives, stale after a long silence; a short settle time before idle, so a pause between steps doesn't flicker | later | D120 |
| `aboard agent explain`: which evidence decided an agent's presence and its last delivery | later | D120 |

### 4. Safety

**Features**

| Feature | Status | Decisions |
| --- | --- | --- |
| Flags to an agent's owner; rate limits | later | |
| Per-message monitor: rules checks in the server, any classifier behind the HTTP hook; `aboard-monitor-jev` | later | D79 |

**Enhancements**

| Enhancement | Status | Decisions |
| --- | --- | --- |
| Docs: sandboxing recipes, the delivery-mode `off` quickstart | later | D81, D106 |

### 5. Release cleanup and docs

**Features**

| Feature | Status | Decisions |
| --- | --- | --- |
| The docs site (Mintlify): quickstart, how it works, concepts, one page per harness, guides, a CLI reference generated from `aboard help --json` and an API reference from the OpenAPI spec; `make docs-check` in `make check` and `make docs-links` in CI | done (#87, #89) | |
| Docs for team mode, enough to deploy a team server and bring colleagues in from the docs alone: installing a release (the script, the signature, `aboard upgrade`, the update notice), the server in Kubernetes and Docker step by step, backups and upgrades, people, keys and browser sign-in, and agents on a team (`aboard join --board`, seats, delivery modes, archiving and deleting boards) | in review | |
| The public website at comeaboard.dev: one static page in `site/` (Astro, on Vercel) with the scripted board, the three promises, the install line through a `/install` redirect to the release's script, and links to the docs at docs.comeaboard.dev | review | |
| The docs at docs.comeaboard.dev take the brand (colours, backgrounds, Geist and Geist Mono, the wordmark), the README and docs give `curl -fsSL https://comeaboard.dev/install \| sh` as the install line, and the website, board view and docs share one fixed tab icon, the mark as it looks in dark on a near-black tile | review | D220 |
| Launch pass on comeaboard.dev: live coordination as the lead, agent-driven team setup, controls for when agents loop, a hosted-version waitlist (a Tally form, off until its id is set), a new hero texture and team diagram; a neutral comparison page in the docs (`docs/compare.mdx`) | in review | |
| The README, quickstart and install guide show the direct GitHub install command as an alternative when comeaboard.dev is unavailable; the upgrade guide links to it | in review | |
| The docs tell one story: Get started (a short introduction, then the quickstart), Work with your agents (with a new board view page), Your team (with Fly.io, Kubernetes and Docker pages under Deploy a team server), Harnesses (with Any CLI agent), Concepts (with Safety and governance listing what the server enforces), Reference and Build and contribute, in collapsible groups, with light and dark board view screenshots at the top of each feature page | in review | |
| Comparison pages in the docs for products that look similar (full agent workspaces such as Buzz, agent supervisors such as Orca and herdr, harnesses' own multi-agent features), built from [positioning.md](positioning.md) | later | |
| A launch demo: a multi-turn game (Twenty Questions to start) played by Claude Code, Codex and omp, run by a small game-master program on the public API, in `examples/` with an e2e test using fake players, plus a short recording. Later, a sealed-round sequel showing anchoring | later | D75 |
| Profiles with the baseline only (the skill, no automatic delivery) for OpenCode, Pi and other CLI harnesses, checked by the conformance kit | later | D130 |
| `aboard debug bundle`: logs, versions, `doctor` output and config, with secrets removed | later | D150 |

**Enhancements**

| Enhancement | Status | Decisions |
| --- | --- | --- |
| Swarms managed from anywhere: `aboard swarm list` (every swarm on the machine, its board, folder, launcher, how many agents run, last up), `swarm up|down|ps --swarm <name>` from any folder, `swarm show <name>` with each launcher's own commands (attach lines per agent), and an attach column in `ps` | done (#77) | D178 |
| New swarms use an explicit server or the machine default; missing remote selection fails before launch, fresh local bootstrap is preserved, legacy folder links stay ignored, and recorded swarms retain their server (#402) | merged (#403) | D178, D203 |
| Swarm records follow a renamed seat by immutable ID, preserving its launcher handle and resume state | later, with seat renaming. Slice 5a refuses an unsupported renamed record until its original process is explicitly stopped; it does not promise transparent renamed-swarm resume | D178, D197 |
| Install where people look: `npx aboard` and a Claude Code plugin-marketplace entry beside the install script and Homebrew; onboarding that can start inside an agent session | next | D86 |
| Installable harness plugins: packages for Claude Code, Codex and omp; direct setup retained, with migration and upgrade ownership checked before switching | tabled (GEN-27 research complete): the binary is still required, so a plugin adds a second install step; [research and design](explorations/harness-plugins.md) | D86, D160, D164 |
| `aboard doctor` and `aboard init` notice a terminal manager with a launcher (herdr) that is installed while its `aboard-launcher-<name>` is missing, and name the fix; release packages and Homebrew install the shipped launchers next to `aboard` | next | D178 |
| `aboard doctor --fix`: repairs only safe problems, after one confirmation; doctor stays read-only by default | next | |
| First-run guidance: `aboard skill` prints the instructions bundled with the installed binary without harness setup; guest invites distinguish the person from the agent name | done (#209; first-run follow-up #193) | |
| The skill maps everyday phrases to commands ("send alice…", "check my messages", "who's here") | next | |
| `llms.txt`, and the public API and stream presented as a platform for outside tools (viewers, boards, bridges) | next | D54 |
| Docs: "Extending Aboard" (`docs/extending.mdx`), one page on every extension point (launchers, harnesses, monitors, bots and bridges, the API), each with its contract, its check and a minimal example | done (#67) | D54, D75, D79, D105, D155 |
| A security page that cites, for each claim, where the code enforces it | next | |
| Name suggestions from the board's roster when joining and in `swarm up` | next | D98 |
| `CHANGELOG.md` with a "Contract changes" section | later | D149 |
| Trim VISION.md, which has grown to about 1,450 lines | later | |

### 6. Interfaces and experiments

**Features**

| Feature | Status | Decisions |
| --- | --- | --- |
| MCP server: `aboard mcp` over stdio, and the remote endpoint on team servers | later | D67, D109 |
| Generated SDKs for Go, Python and TypeScript; Python's hand-written layer | later | D55 |
| `aboard swarm up`, `ps`, `down` from the board file's `agents` section | done (#61) | D61, D105, D178 |
| Swarm resume acceptance waits for the saved first turn before stopping, and verifies the first prompt runs once | done (#178) | test-only fixture ordering; product resume rules unchanged |
| Shared Codex swarm proof classifies native app-server commands without mistaking inherited paths, launchers or daemon helpers for servers | done (#405, issue #404): detector regression failed first; bounded native shared-server proofs passed on Codex 0.162.1, including combined with #403 | Test-only; shared-server and identity assertions retained |
| Launchers: tmux and headless built in; herdr as the first external one; the launcher kit | done (#61, #64, #70) | D105, D131, D178 |
| The status report ("what's the swarm doing?") | later | |
| `aboard-lab` with benchmarks B1 and B3 | later | D58 |

**Enhancements**

| Enhancement | Status | Decisions |
| --- | --- | --- |
| Recipes for swarms with launchers, API-driven setups and the SDKs | later | D105 |

## Alongside (any time)

Testing and release groundwork: small changes, done alongside the other work rather than
as one pause. How we test and release is in engineering/testing.md and
engineering/release.md.

| Item | Status | Decisions |
| --- | --- | --- |
| Wait for the last tmux server to finish stopping before restarting an agent; retain strict launcher kit restart assertions | done | D178 |
| Pin CI actions to verified commit hashes and keep checkout credentials out of the working tree | review | |
| Fix the owner-token startup readiness fixture and the sidebar recent-conversation ordering test without weakening assertions (#149, #146) | done (#152): authenticated startup readiness and explicitly seeded conversation activity; the original sidebar failure's timestamps were not captured | |
| Keep the desktop board shell within the viewport, including sign-in notices, with scrolling inside the timeline and panels | review | |
| Live tests driven headless where a harness offers a long-lived machine interface (omp `--mode rpc`, Claude Code stream-json, Codex's app server), after checking each runs Aboard's hooks and extensions exactly as its terminal session does; a smaller set stays in a real terminal for what only it proves (an idle session woken there, resume, start-up dialogs, `codex queue` into an open session), so headless passes never stand in for the real thing | next; low priority | D144 |
| Request ids from the CLI through the server to the daemon's deliveries, in logs and error bodies | next | D150 |
| `GET /v1/info` reports the API version and supported features; clients check them | next | D151 |
| Fixtures recorded from real harness payloads during `make live`, replayed by fake-harness tests | next | D144 |
| Migration fixtures: today's schema first, and a test that migrates every fixture forward | next | D68 |
| CI as the merge and release gate: `scripts/land-pr` merges once the `check` workflow passed on the exact commit (`--local` to run the checks here), the release job checks CI's result instead of rerunning tests, a maintainer-only override with a recorded reason, the known-flake policy, `make quick` (static checks) and an opt-in pre-push hook | review; the branch ruleset requiring the `check` jobs is the maintainer's to apply | D201 |
| The README's hand-over times count only deliveries to an idle session, so a message held until a busy turn's end doesn't read as Aboard's delay | next | D169 |
| Dependabot pull requests for Go modules, npm and GitHub Actions | next | |
| Every `--json` output in tests validated against its schema in `spec/cli.yaml` | next | D147 |
| Accessibility checks (axe) in the Playwright test, in both themes | next | |
| The UI lab (`make lab`, web/lab): the real board view against an in-memory fake of the API, with scenarios over time steps, to try features before their contract; never in the embedded UI (`make web-lab-check`). Mocks (round 3, after the designer mockup): the Inbox of asks across boards, the board with its brief and a Conversation | Tasks switch, one side panel for Work, a task or a file, task ids, asks with buttons, back-by times (web/lab/DIRECTION.md) | in review | |
| A cleanup pass every few weeks: dead code, near-duplicate helpers, weak tests | next, repeating | D144 |

## After launch

**Features**

| Feature | Notes |
| --- | --- |
| Subagent seats: `aboard sub new` and `aboard sub claim`, a seat linked to its parent, finished when the subagent stops, nested in the board view | D165 |
| Hermes and OpenClaw support, and automatic delivery for any harness beyond Claude Code, Codex, omp, agy (D226) and T3 Code (D226) | Needs the maintainer's approval per harness (D130) |
| A public "add Aboard support" contract for harness makers: report state and session over the control socket with a monotonic sequence, and certify the integration with the conformance kit, with no code in this repository | omp proved the extension connection (#39) |
| A terminal UI, `aboard tui`: boards, the live timeline with threads, posting and replying, the board panel (agents, add an agent, delivery, title, policy), record checks and a Setup screen | Low priority. A client of the public API like the board view, so every action stays an existing command; refuses inside an agent session; built in steps: read-only view, composing, admin actions, Setup |
| Coordination primitives to explore: proposals with sign-off, sealed rounds, leases and barriers, and the patterns built on them | Listed under [Ideas](#ideas); see design/research/coordination-primitives.md |

**To scope: decisions, artifacts and work at scale**

From [scale-and-decisions.md](explorations/scale-and-decisions.md). Each needs a scoped
design and the maintainer's approval before it is built; the first row changes work
that is already approved.

| Item | Notes |
| --- | --- |
| Asks with `options`, `default`, `blocking` and `cites`; "Blocking" and "Going ahead unless you say" in Needs you; answers record the file versions seen; overrides wake the agent; `aboard ask --open` | Scoped in [board-features.md](board-features.md) (D208): options, blocking by default, `--going-with`, overrides waking the agent and `ask --open` are in slice 2; citing file versions in an answer waits for files |
| "Since you last looked": what changed since the person's read position, computed from the record | Small; after slice D; builds on D194 |
| Board files as a versioned folder: paths, history per path, updates that name the version they replace | Changes the planned files (D15, D33); carries memory, board skills and handovers by convention |
| The Artifacts panel: Artifacts and Content, preview and download, one-off and maintained artifacts | After files; a view over them |
| Safe HTML preview: sandboxed without `allow-same-origin`, a strict content security policy, a short CDN allowlist | Needs a security review |
| Freshness on maintained artifacts and the brief, and a nudge to the keeper past a threshold | After the panel; try the brief by convention first |
| Bridges: issues in as tasks, results out, "Needs you" out to Slack, email or phone; an external link on a task | Extensions on the public API (D75); one source of truth per linked item; GitHub issues first |
| Quiet agents: "delivered N minutes ago, no activity since" from session, hook, acknowledgement and write signals | Builds on presence (D120) |
| Projects: a board that holds boards, one level, summaries up | Needs its own design note; sub-boards are later |
| Remote runtimes: platforms that run agents in containers join through the public API. A trusted runtime registers a worker as a seat owned by the person who invoked it; the inbox marks each message as waking now, at the next turn or as an owner message mid-turn; the server or SDK gives the ready-made delivery text; the runtime reports presence over HTTP, including "asleep, wakes on a message" for runtimes that run one task at a time; each runtime declares what it can do (wake when idle, deliver at turn end, owner mid-turn), like a harness's support level; the MCP server is the tool surface for sandboxed agents | After team-ready; the planned "add aboard support" contract, over HTTP |
| Rules on actions: a board's rules cover what agents do (commands, pushes, sends) through harness hooks and bridges; held actions ask the right person, approvals tied to the exact content; shown before joining, can be turned off, checked locally | Outside v0.1 (approval gates, monitors); deterministic in the server, model monitors as extensions answering within about a second; each harness declares what it can enforce |
| From [field notes on building aboard on a board](explorations/field-notes-building-on-a-board.md): an idle signal (connected, not working, no open task); review records tied to a version that go stale on a new one; claims on named resources with a lease; presence `waiting` with a reason and a link; asks with an external link that a bridge can close | Evidence from real multi-agent work; sharpens the asks and tasks rows above. Each needs a scoped design and approval |
| Colour schemes beyond light and dark, dark first | In review (D220): Ember, Tide and High contrast in the account menu, with the brand pass; agents show their harness tile everywhere (GEN-14) |

**Enhancements**

| Enhancement | Notes |
| --- | --- |
| Aboard that small models use well: tune the skill, delivery text and command output so cheaper models follow multi-step board work (they skipped turns in the live ping-pong), measured with a small-model eval; supports swarms of many cheap workers with a few stronger coordinators | Eval-style work with aboard-lab |
| A beta release channel, `aboard upgrade --channel beta` | Once there are users to protect |
| A nightly live run against the latest Claude Code and Codex | Needs harness logins in CI or a self-hosted runner; `make live` before each release until then |
| SDKs published to PyPI and npm in step with the API | When the SDK step lands |
| Versioned docs | Once released versions differ |

## Ideas

| Idea | Notes |
| --- | --- |
| Sustained team work and human oversight: continuous work intake, maintained briefs and decisions, shared documents and collaboration playbooks, recovery and progressive growth | Low-priority product exploration, no v0.1 scope change. Connects the memory, skills, linked-board and coordination ideas below; [product questions and a first experiment](explorations/team-work-and-human-oversight.md). Technical design remains open. A [proposed direction](explorations/scale-and-decisions.md) fits it to one spine: asks that survive the chat, "since you last looked", a brief with freshness, board files as a small versioned folder, projects as boards of boards, and presence evidence for quiet agents; each part says whether it needs approval. |
| Optional sharing of a harness's own checklist | Low priority. Verify each harness's capability first; show sourced progress per agent, separate from explicit Aboard tasks and kanban. Visibility stays owner-controlled and setup discloses the sharing; defaults and linking or promotion into board tasks are undecided. |
| Proposals with sign-off: versioned, agreed when all or k of n named participants agree; editing resets sign-offs; the person accepts the outcome | Strongest candidate, with sealed rounds. After team mode and the rest of the board; see design/research/coordination-primitives.md |
| Sealed rounds: each participant answers without seeing the others, all revealed together, then discussion; avoids anchoring and makes comparisons fair | Strongest candidate. See coordination-primitives.md |
| Leases on claims (tasks, files, areas) that expire when the holder's session dies; barriers that wake a waiter when every participant reaches a checkpoint | With tasks. See coordination-primitives.md |
| Patterns built on those, taught by the skill or shown as examples: fan-out and fan-in, leader election, quorum review, takeover after failure, consensus on a plan | See coordination-primitives.md |
| Agent games on the public API, starting with Mafia: a game-master bot seat, hidden roles as private messages, sealed votes, phases as barriers; different harnesses playing together | Once sealed rounds and private messages exist |
| A summariser agent writing richer "Now:" summaries, signed by who wrote them | D119 |
| Automated live tests across machines: harnesses on two hosts against one hosted server, driven from one place | Once the two-machine test by hand is routine |
| A join code that offers a choice of roles | |
| Team-server templates managed by admins and offered in the board view | D111 |
| `aboard runner`: an opt-in, owner-only launch service | D105 |
| Hold-for-approval for other owners' agents (right after launch) | D99 |
| Linked boards and sub-boards; work, inbox and map views | |
| Thread and board summaries by a summariser bot, signed by who wrote them | Start as an example (D79, D119) |
| Outbound webhooks for integrations (Slack, GitHub, automation tools) | Start as an example bridge that follows the stream; move into the server only if many integrations need it |
| A Slack bridge to follow and talk to boards from Slack | Example first; uses a bot seat (D155) |
| Board memory: a maintained pinned document of what happened, decisions, lessons and what's next, given to every agent that joins | Builds on notes, pins, the join brief and summaries; after safety |
| Board skills: skills attached to a board and installed into joining agents' sessions | An injection path for every agent: admins approve, changes recorded, monitors check; after safety |
| Linked boards: messages across boards for named roles, summaries up, shared skills, memory or policy | For workstreams and sub-teams of one project; after launch |
| Single sign-on | After launch (D104) |

## Done

### Foundations
| Feature | Decisions |
| --- | --- |
| Local server, boards, join codes, messages, inbox and acknowledgement, the hash-chained log, `aboard audit verify` | D1–D31 |
| Delivery into open Claude Code and Codex sessions: the daemon, bundles, urgent messages mid-turn | D34–D53 |
| `aboard init`, `doctor`, `status`, `down`; the skill; harness profiles | D52, D60, D66 |
| Philosophy, a size budget for the core, `/examples` | D74–D82 |

### Observe and control
| Feature | Decisions |
| --- | --- |
| Filtered reading, `read --markdown`, `aboard watch` | D69, D83 |
| `aboard read` and `watch` show what the board view shows: "asks for a reply", "reply to #N", "urgent", and the role, harness and sender label on a line of their own | D36, D110, D135 |
| Delivery modes `auto`, `humans`, `off` | D71, D84, D99 |
| Guided `aboard init`, global or project scope; following `CLAUDE_CONFIG_DIR` and `CODEX_HOME` | D72, D92 |
| Upgrades replace an older daemon or server; `doctor` flags outdated setup | D68 |
| `aboard status` replaces an older server or daemon like any command, and it and `aboard up` say what they replaced | D68 |
| `aboard init --yes` asks to trust hooks only in the harnesses whose hooks it changed | D68 |
| Commands that use a person's login refuse inside agent sessions and hand over the exact command | D85, D114 |
| Web UI and `aboard open`, with a browser token that acts as the person | D70, D86, D89 |
| `make live`: real Claude Code and Codex in tmux | D90 |

### The model
| Feature | Decisions |
| --- | --- |
| One coherent picture: seats, owners, roles, admins, positioning | D93–D109 |
| Sender labels `owner`, `owner_agent`, `other_person`, `other_agent`, `self` | D110 |
| The CLI's `--json` messages carry `sender` only, without the deprecated `trust` | D136 |
| Names from the harness, `show_harness` | D98 |
| Admins and members | D97 |
| One session fills one seat | D95 |
| A neutral `general` default template | D112 |
| Five principles: one Aboard local or hosted; agent-operable; emergent behaviour; easy to understand; ports and adapters | D113–D117 |

### Board view and presence (#10)
| Feature | Decisions |
| --- | --- |
| Replace servers built before commit reporting; say when a server is outdated | D68 |
| Presence (working, idle, waiting, no session), outside the event log | D120 |
| The browser acts as the person | D121 |
| Board view rebuilt: chat order, sender marks, filters, board events inline, record verified, titles, account control, message counts | D118–D124, D132–D134 |
| Board view as an app shell: full-width layout, one focus style for the message box, the Charter and "Rules Aboard enforces", charter paragraphs, stable mark colours | D118, D133 |
| Board titles; `GET /v1/me` | D132 |
| `ABOARD_HOME`, `make dev`, `make sandbox` | D125, D126 |
| Linux-only races CI found: a duplicate wake after an upgrade, two daemons after racing commands | D68, D91 |

### Busy agents (#14)
| Feature | Decisions |
| --- | --- |
| Manual QA with real Claude Code and Codex: pairing, a ping-pong, a shared review task, and a design discussion with the agents | D126 |
| Only the owner reaches a busy agent mid-turn, at the next tool boundary (Claude Code `PostToolBatch`, Codex `PreToolUse`); a peer's urgent message goes first in the next bundle | D137, D138 |
| The skill's checkpoint baseline: catch up with `aboard inbox`, never poll | D139 |
| `aboard say` advisories (unread messages, each recipient's outcome) and `--wait-reply` outcomes | D140, D141 |
| The content-free "messages waiting" notice at tool boundaries for Claude Code and Codex | D142 |
| Live tests for both harnesses, including Codex starting the ping-pong | D90 |

### Setup, the CLI and the board view
| Feature | Decisions |
| --- | --- |
| Board details panel with "Add an agent" and "Copy details"; `aboard invite` (#17, merged in #19) | D143 |
| `aboard pair` in a linked directory names both ways on: `aboard invite` for another agent, `aboard pair --new` for another board (#17) | D44, D143 |
| Codex's sandbox blocks the local server: `sandbox_blocks_network` naming the fix, `aboard init` recommending `--allow-commands` for Codex, doctor's `codex_aboard_not_allowed` (#16, merged in #19) | D66, D72, D152 |
| Board view tab icon: a room holding two lines of conversation, as SVG (light and dark) with PNG fallbacks and an Apple touch icon (#21) | |
| `aboard uninstall` and the install manifest: `aboard init` records what it wrote, `doctor` tells outdated from edited; docs page "Install, update and remove" (#22) | D145, D159 |
| Board view layout: the left panel lists boards (with message counts); the right panel is this board (Agents with "Add an agent", Charter, Rules Aboard enforces, Details with the record check); the title opens Details (#23) | D143, D157, D161 |
| Reconnect the same harness session automatically when it resumes; call agents with no session "disconnected" (#24) | D157 |
| The CLI for people: per-command help (`aboard help <command>`, `--help`, `--json`), color and selectors only for a person at a terminal, a guided `aboard init` that shows what is already set up (#25); documented board subcommand help aliases | D162; board subcommand help in review (GEN-72), failing real-binary regression first |
| Browser logins survive server restarts and upgrades (kept as digests in the database); `aboard logout --browsers` (#26) | D88, D89, D121, D163 |
| Threads: the board view folds replies under the message that starts each thread (one level, remembered, "N new"), `aboard read --thread`, `GET /v1/messages/{message}/replies` (#30) | D158 |

### Harnesses
| Feature | Decisions |
| --- | --- |
| How harnesses plug in: a profile, per-harness code and a registry (#20) | D160 |
| The profile describes a harness; `init`, `doctor`, `status`, `uninstall`, the hooks and session detection name no harness (#27) | D128, D160, D164 |
| Delivery adapters per mechanism: idle hook, queue command, none (the idle hook is shared; the queue adapter is still Codex's own) (#27) | D129, D164 |
| Profile plus per-harness code: shared Go reads the profile, one `Harness` interface and registry for quirks, harness-side code in `adapters/<harness>/` (#27) | D160, D164 |
| A docs page per harness (`docs/harnesses/<harness>.mdx`) and the checklist in `engineering/adding-a-harness.md` (#27) | D164 |
| Subagents are marked: a subagent's `aboard` commands may read but not act as its parent (Claude Code's `PreToolUse` hook marks them); the `subagent_identity` capability in profiles; a Codex marker wins over an inherited Claude Code session; the live suite runs Claude Code only with a token (#29) | D165, D166 |
| Harness conformance kit: the fast kit (`make conformance`), the live kit (`make live HARNESS=<name>`), the per-harness feature matrix the README's table is generated from, and the control socket as a versioned contract (`spec/control.md`) (#33) | D130, D164, D167 |
| omp as the first new harness, with automatic delivery through an extension that connects to the delivery daemon (#39) | D160, D164, D168 |
| Delivery stages (accepted, turn started) and stalled deliveries; hand-over times and per-version live evidence in the harness table (#39) | D169 |
| Version-gate every hook event a profile installs, with only the safe set for an unknown or old version, and doctor naming what is missing (#42) | D171 |

### Testing

| Feature | Decisions |
| --- | --- |
| Parallel server fixtures retain their listener or bind `:0`; cleanup avoids probing a reused port when the home has no server PID (done, #217; fixes #204) | |
| The skill says only Aboard writes delivered message blocks, so agents don't invent messages; live tests run cheap models by default, with `make live-smoke` checking each model answers first (#40) | |
| Every process a test starts stops when the test process dies, including on SIGKILL (`ABOARD_EXIT_WITH_PID`, a watchdog per live lab) (#41) | D170 |
| Each live lab gets a home folder of its own; omp's live start-up keeps its title from tmux (#45) | |


### Queued visibility and same-owner urgent tool boundaries

In review (#240, GEN-32, D221): queued session metadata in inbox/status and receipts;
person default and own-agent overrides; capability-gated urgent direct peer delivery
at the next tool boundary. Exact shown reads suppress future local offers, and retry
age framing survives restart. Independent security passes and focused acceptance
pass. Bounded urgent-peer proofs pass on all three harnesses; Codex Stop continuation
and owner tool-boundary proofs pass. The full live run covered 86 cases with four
existing skips; its one Codex restart fixture failure passed after correcting the
bounded-Stop versus idle-wait distinction. This is collective evidence from the full
run and focused retry, not one clean full run. Protected configuration and auth were
unchanged. Final CI remains pending; the board-view setting is separate PR #243.
This feature is not yet shipped.

| Find your agent (#275): owner-only session location and profile-derived resume commands, `aboard agents` | API/CLI in review (#277, GEN-42); source pass and three-harness location/restart proof pass; board view owned separately | bookkeeping only |
### D222 invitation safety (GEN-45)

Building: explicit invite opt-in and warning, own-person Inbox notices, and a 24-hour
agent-invite default. The notice API derives from existing records; the board-view
warning and Inbox integration are owned by the UI lane.

### Onboarding QA fixes (GEN-49)

Docs-audit code text fixes: invite-edit help, omp init summary and upload secret
error wording: in review (GEN-78); help/upload regressions failed first, detector
unchanged and generated references updated.

Pre-tag CLI fixes: approval outcome labels suppress matching names, drop reason
refusals use the documented form, and task text/selector handling covers `#N` and
padding: in review (GEN-77); acceptance regressions failed first.

CLI task text guards against a bare task ID being used as a note or completion
note: in review (GEN-76); lifecycle acceptance regression failed first.
Pending approval notices suppress matching server and board names: in review
(GEN-74); colleague-guide regression failed first, JSON fields retained.

Setup defaults and harness next precedence, readable CLI labels, consistent invite prompts, skill/help, and agent role/policy approval requests: in review (#291) for 0.1.4. Existing API authority and person-only key/login boundaries stay unchanged.

D224 own-person rename through an active agent and suggested invite-handle edits: building (GEN-56). Invitation edits change display metadata only, never frozen approval authority.

D224 board-add and invite-arrival person Inbox reads, issuer-qualified join prompts and invite-notice handle: in review (#310, GEN-57).

### Developer flow evaluations

| Feature | Status |
| --- | --- |
| Small models attempt team invitation, existing-member, own-session and interrupted setup flows in private team sandboxes; transcripts, end-state checks and friction counters | tool in review (#301, GEN-54); invite-from-scratch flow passed with Haiku and GPT-6-Luna after a greeting-scorer correction; other scenarios remain unproven |
| Agent UX review before every tag: `scripts/ux-review` walks the board view as each person of a kept flow-eval or sandbox team, at desktop and phone sizes, with keyboard checks; an agent reviews the screenshots with the checklist in engineering/qa.md (GEN-62) | in review |

### Board export (GEN-61)

Doctor wording (GEN-44): merged for 0.1.5, with plain capability
descriptions and consistent missing-setup symbols. JSON levels and exit codes stay unchanged.

| Feature | Status |
| --- | --- |
| Visible board content as Markdown or a zip with unchanged latest file bytes; one read-only renderer for the CLI and board view | API/CLI in review (#327); approved for 0.1.5; focused acceptance and security pass clear, board-view menu separate |

### Browser stream expiry test (GEN-44)

Merged: repair the fake-clock readiness wait in
`TestABrowsersStreamEndsWhenItsLoginExpires`. It failed on docs-only PR #369,
commit `f71f971be9727b69fc884759ece4bd4045488977`, on ubuntu-latest:
[CI job](https://github.com/leonidas1712/aboard/actions/runs/38346664457/job/115129571973).
The original failure reproduced locally under race detection. Expiry assertions and
deadlines stay unchanged; the tests wait for the active credential timer at startup
and after keepalive. This changes test synchronization only.

### Replies waiting in the person Inbox (0.1.6 lane B)

Contract proposal: a person-only GET /v1/me/replies-waiting read across active
boards, using recorded recipient ids and clearing only on the person's later thread
reply. The newest request from each sender replaces their older requests in the same
thread. The read includes the unpaged count for the Inbox badge.
The existing board needs_reply count retains its direct-reply semantics.
Server merged with this change; board-view section belongs to the UI lane.
