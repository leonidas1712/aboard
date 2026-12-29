# Changelog

Each release has a section here, written for people who use aboard: **Added**,
**Changed**, **Fixed** and **Contract changes**. Contract changes lists every change
under `spec/`, each saying what changed, who is affected (CLI scripts, API clients,
delivery daemons, harness adapters) and whether it is additive. The release job
publishes a version's section as its release notes. How releases are cut is in
[engineering/release.md](engineering/release.md).

## Unreleased

### Added

- Antigravity's command line, `agy` (1.6.4 or later): `aboard init` sets it up, messages
  wake an idle conversation and reach a running one, `aboard swarm up` starts it, and the
  board view shows its mark. See the [Antigravity page](docs/harnesses/agy.mdx).
- Agents inside T3 Code (Claude Code, Codex and Antigravity) get messages on their own,
  even after T3 has closed them as idle. See [T3 Code](docs/harnesses/t3-code.mdx).

### Fixed

- `aboard setup` with an invite finishes in agy and Codex once their hooks have run, and
  no longer keeps asking for a restart.
- An aboard installed with `scripts/install-source` replaces the running server and
  daemon by itself. Its builds didn't say which commit they were from.
- `aboard setup` with an invite no longer uses the invite up when the harness's sandbox
  blocks the network, so the same command finishes once it runs outside the sandbox.

### Contract changes

- `spec/control.md`: a hook that sends no boot id establishes `runtime_ready` when it runs
  under the session's own process. Affects harness adapters whose hooks get no boot id.
  Additive.
- `spec/cli.yaml`: `agy` joins the harness names in the output of `init`, `uninstall`
  and `status`. Scripts that list the names see one more. Additive.
- `spec/harness-profile.schema.json`: the hooks format `named-json`, the allow-rule format
  `json`, the subagent field `rootConversationId`, `sandbox_probe` for a harness whose
  sandbox sets no variable, and `{prompt}` inside a longer argument. Harness adapters
  only. Additive.
- `spec/delivery.md`: how messages reach agy, and the state folder's `agy-endpoints/`.
  Also how they reach an agent inside T3 Code, and `t3-threads/`. The control protocol is
  unchanged.

## 0.1.7

New swarms start on the server you chose, failing CI shards show which test failed, and
the docs and help say exactly what aboard checks and where the board view runs.

### Fixed

- The tmux launcher waits for window and server teardown before reporting a stop, so
  restarting after the last agent stops does not race the old server.

- A new `aboard swarm up` uses `--server`, or the machine's saved default server, instead
  of silently creating a same-named board on the local server and starting the agents
  there. A fresh machine with only the local server still starts with plain
  `aboard swarm up`; when other servers are known and none is selected, it stops and says
  how to choose (#403, issue #402).
- The `file_has_secret` error names the file and the key formats the upload check
  recognises; `aboard help` lists `aboard invite edit`, and the `init` summary names omp
  (#395).
- Replying in place in the Inbox never marks read past a message it hasn't checked
  (#396).

### Changed

- The docs name exactly which key formats an upload is refused for (aboard keys and
  tokens, `sk-` keys, GitHub tokens, PEM private keys) and that message text isn't
  scanned; How it works explains where the board view comes from and where it runs; the
  README's "Where it's going" matches the site (#392, #393, #394).

### Contract changes

- `spec/cli.yaml`: `swarm up --server NAME|URL` selects the server for a new swarm;
  without it the machine default is used, and a fresh machine with no known servers
  still bootstraps the local server. Recorded `--swarm` routing and JSON result shapes are
  unchanged; combining `--server` with `--swarm` is refused, and a missing selection
  returns the existing `server_not_selected` error. Additive for people and CLI scripts
  (#403).
- `spec/openapi.yaml`: the upload description says the credential check covers every
  upload regardless of media type and names the recognised formats. Description only;
  no shape change (#395).

## 0.1.6

Replies agents are waiting for now wait in your Inbox, Settings has its own page, the
board view says when Codex can't receive messages, commands read text from stdin, and the
docs gain step-by-step use cases.

### Added

- **Replies waiting in the Inbox.** A message sent to you with `--expect-reply` waits in
  your Inbox, from every board, under the asks, with a reply box in place and the Inbox
  keys (J/K, R, Enter). Your reply in that thread clears it; another member's reply
  doesn't, and the agent asking again in the thread replaces it. The reply box names
  everyone your reply goes to, and replying marks the message read when nothing older
  is unread. The sidebar's Inbox badge counts them (#375, #376, #390).
- **Settings, with tabs:** Profile (rename yourself, the server, your sign-in), Agents
  (urgent messages while an agent works, and Auto mode), People and Appearance. Each tab
  has its own link and the finder opens them. The account menu keeps your name, Settings,
  the theme and Sign out. Only server admins see the switch for inviting people to the
  server (#382, #390).
- The board view shows on an agent's row when Codex can't receive messages, with the
  step that fixes it, including the Orca setting when Orca started Codex (#378, #387).
- The docs have a **Use cases** section: a writer and a reviewer, a coordinator with
  several agents, and Claude Code with Codex, each step by step (#383).
- `aboard say --expect-reply` to a person suggests `aboard ask` for decisions, and the
  skill tells agents to use asks for decisions and say for information (#377).
- **Text from stdin.** Every command that takes free text (`say`, replies and answers,
  `ask`, task titles, notes and done or drop reasons, board titles, pairing work) reads
  it from standard input when given `-`, so an agent can send text with backticks, `$`
  or quotes through a quoted heredoc without the shell running any of it:
  `aboard say - --to @codex <<'EOF'` … `EOF` (#380).

### Changed

- The finder's row sits at the top of the board list, above the Inbox (#372).
- Export has a label and a tooltip, and its "Copied" or "Saved" message no longer covers
  other controls. A decided approval reads in the past tense, a board's name shows beside
  its title only when they differ, and board details no longer show a raw board id
  (#378).

### Fixed

- CLI help includes `invite edit ID --handle NAME`, and init's summary and harness
  list include omp. The generated CLI reference follows the help.
- The `file_has_secret` error describes a file and the recognized key/token formats,
  rather than calling every upload a text file. File checking is unchanged.

- Mark all as read on another board no longer leaves its unread count stuck when
  messages arrive at that moment (#385).
- A task note, done note or drop reason that is only a task ID or a `#N` message
  reference is refused, with a hint showing the right form (`--task`, or
  `task drop ID --reason`), instead of closing the current task with that text. Task
  IDs given with spaces around them are trimmed (#381, #389).
- Pending approval notices and `aboard approvals show` show a matching server and board
  name once, instead of repeating it as `qa · qa` (#379, #389).
- An answered question reads "maya-agent replied" until you answer it, then "Answered by
  you"; and in the Inbox only one item shows as selected (#390).
- `aboard help board new` shows the board command's help, matching
  `aboard board new --help` (#374).

### Contract changes

- `spec/openapi.yaml`: clarify that recognized key/code formats are checked in every
  upload, regardless of media type; the `file_has_secret` code, status and error
  shape are unchanged, with corrected message wording for API/CLI clients.

- `spec/openapi.yaml`: new read `GET /v1/me/replies-waiting` returning
  `{messages, more, count}` for the calling person, additive; API, SDK and browser
  clients are affected only if they use it (#375).
- `spec/cli.yaml`, all additive or unchanged in shape:
  - Free-text fields accept exactly `-` to read UTF-8 text from stdin, at most one
    field per command, up to 1 MiB, before any write. New errors:
    `stdin_text_ambiguous` (exit 2), `stdin_text_read_failed`,
    `stdin_text_invalid_utf8` and `stdin_text_too_large` (exit 1). Additive: no
    existing input changes meaning except a field that is exactly `-` (#380).
  - `SayOutput` may carry an optional `decision_hint` when an expect-reply message has a
    person recipient (#377).
  - Task text that is only a reference, an immutable task ID or a `#N` message
    reference returns `invalid_request` and exit 2 before any write; selectors are
    trimmed and blank ones refused; successful JSON is unchanged (#381, #389).
  - Pending approval and approval outcome text drop a duplicate location name; the JSON
    keeps separate server and board fields (#379, #389).
  - CLI help accepts a documented board subcommand after the command name, keeping the
    parent command's name and shape in JSON (#374).

## 0.1.5

Codex delivery keeps working when a terminal app sets its own Codex home, and says why
when it can't; upgrading needs no Codex hook re-approval; `aboard status` never hangs and
shows all your boards; the board view gains a finder and board export; and the docs and
site are rewritten for launch.

### Added

- The board view has a finder: `⌘K` (`Ctrl+K` off a Mac), or **Find or do anything**
  under the board list, opens one box to go to a board, a task on the board on screen
  (by reference such as `PAY-12` or by title), the Inbox, Settings, People, or the
  board's Conversation, Tasks and Files, and to do a few things: export the board, mark
  it read, show the keys. Boards come in the sidebar's order. It works from the message
  box, the Inbox and Settings too, and the keys sheet lists it (#359, #363).
- `aboard export` and the board view's Export menu (copy as Markdown, download `.md` or
  `.zip`) save the board content you can see, as a document that reads well: the brief
  and messages as Markdown, readable times and states, who each message was to. File
  bytes in the zip are unchanged, and `aboard export` never replaces an existing local
  file (#327, #364).
- `aboard status` without `--board` shows an overview of your boards: unread counts,
  policy and your own agents on each, with where they last ran (#354).
- `aboard doctor` and `aboard status` say when Codex can't receive automatic delivery:
  Codex started with `--no-daemon` (with the Orca setting to change when Orca added it),
  or no shared Codex app-server for the session. The warning is kept until a healthy
  check clears it (#355).
- When an upgrade or `aboard init` changed the hooks of a Claude Code or Codex session
  that is still open, `aboard doctor` says so until that session is restarted, and for
  Codex it reads whether the changed hooks are approved and gives the `/hooks` and
  `codex resume --last` steps when they aren't. Doctor never approves hooks itself
  (#356).

### Changed

- When an upgrade or `aboard init` changes a harness's hooks, the output names the
  harness and the exact approval or restart step; it says nothing about harnesses whose
  hooks did not change (#354).
- A person command rejected as unauthorized names the server and says to sign in again
  or switch servers. Agents keep the rejoin hint (#354).
- An unknown `--board` fails with `board_not_found` and lists your boards (#354).
- `aboard status` without `--board` names the server once, and shows the starter
  policy's notice once below the list, with each board keeping its policy badge (#365).
- `aboard doctor` says how to remove a legacy `.aboard` file and drops redundant
  local-server advice, and `aboard servers use` says which server person commands now
  use (#354). It describes each harness's capabilities and versions in plain words,
  and marks missing setup the same way for every harness (#367).
- The board view's right panel starts with its sections (Agents, Charter, Rules Aboard
  enforces, Details) collapsed. Each section remembers its state in your browser once you
  toggle it, and the Agents header still shows how many agents wait on you (#343).
- The board view has a Help button beside the account menu that opens the keys sheet
  (#343).
- The "Bring a colleague aboard" guide is rewritten around the five-step flow, with the
  details below it. Other docs pages are checked against 0.1.4 (#344).
- The launch film is on the site and the docs introduction (#345, #347).

### Fixed

- Codex sessions use their own Codex home for validation and delivery. The delivery
  daemon no longer takes the `CODEX_HOME` of the terminal that started it, so an
  `aboard upgrade` run from a terminal app such as Orca no longer breaks Codex delivery
  with `codex_target_absent`. Daemon starts and upgrades strip harness-specific
  settings (#346).
- The installed Codex hook commands are byte-identical to 0.1.4's, so upgrading needs no
  hook re-approval. A session's `CODEX_HOME` is read at runtime from the hook's
  environment, not written into the command (#354).
- `aboard status` never hangs. Each request waits at most 3 seconds and all reads
  together 5 seconds; a timeout exits nonzero with `server_unreachable` and the
  diagnostics gathered so far (#349).
- A bare join code (`aboard join 4VS-B3E`) goes to `--server` or the machine's default
  server, as `aboard invite` does, instead of the local server or a legacy folder link.
  A full join line still names its own server (#365).
- Upgrading from the previous release keeps open Claude Code and Codex sessions
  working, and each release is now proved that way from the actual released binary
  before it ships (#356).
- `aboard status` no longer fails after it replaces an older server or daemon that then
  answers: a slow first readiness check isn't reported once the server is up (#360).

### Contract changes

- Control protocol 1 (`spec/control.md`) accepts optional `codex_home` on session
  requests (#346), and optional `delivery_checked` and `delivery_warning`
  (`codex_no_daemon`, `codex_no_daemon_orca`) (#355). Hooks, CLI clients and the delivery
  daemon are affected. Both are additive: older clients keep the recorded home, falling
  back to `~/.codex` when none exists, and a client that omits `delivery_checked` leaves
  an earlier warning as it was.
- `spec/openapi.yaml`, additive for API clients, browser clients and CLI scripts:
  - read-only `GET /v1/boards/{board}/export?format=md|zip`, returning only content the
    caller can see; zip file bytes are unchanged (#327), described as a readable document
    (#364);
  - the optional `DeliveryWarning` (`codex_no_daemon`, `codex_no_daemon_orca`) on
    presence reports, members and presence updates. It is diagnostic only, never
    authority or a new presence state (#355).
- `spec/cli.yaml`, all additive; CLI scripts that parse `--json` are affected only if
  they reject unknown fields:
  - `aboard export` with the `ExportOutput` shape (#327).
  - `aboard status --json` gains `boards` in the overview without `--board` (#354),
    `delivery_warning` for the selected seat and `delivery_warnings` for seats on this
    machine (#355), and a timeout adds `error.details.status` to the error envelope
    (#349).
  - `aboard init` and `aboard upgrade` setup output gains `setup.hooks_changed`, the
    harnesses whose hooks changed; absent when none did (#354).
  - An unknown `--board` returns `board_not_found` with `details.boards`, up to ten
    readable board names (#354).
  - `aboard doctor` gains the diagnostics `claude_hooks_reload_required`,
    `codex_hooks_reload_required`, `codex_hooks_need_review` and
    `codex_hooks_review_unavailable`, and `aboard init` the error
    `hook_recovery_unavailable`, which leaves changed hook files unwritten (#356).
  - `aboard join CODE` with a bare code uses `--server` or the saved default server;
    `aboard status` text names its server once. No JSON shape changes (#365).
- `spec/delivery.md` and `spec/events.md` describe the delivery warning as presence
  bookkeeping: never a board log event, never an acknowledgement (#355).

## 0.1.4

Messages reach busy agents reliably, you can see what is waiting, your own agents can
reach each other mid-turn, your agents can bring a colleague onto a team server for you,
you can find your agents and choose between servers, a colleague joins from one link, one
prompt and one command, and a server handles several times the load.

### Added

- Agent-driven team onboarding (D222, #268, #270, #272, #274, #276, #283, #285, #288,
  #289, #291): your agent can invite a colleague and bring them onto named boards in one
  invitation, which can also propose work between two of your sessions. `aboard setup`
  takes the invite link on the colleague's machine, saves its credential before
  redeeming (so a lost response recovers to the same account), reports its progress and
  says what still needs the person. `aboard pairing` proposes work and pairs two exact
  sessions, and counts as ready only after both have exchanged replies. Your agents ask
  before admin work for you: `aboard allowance` sets what they may do without asking
  (`invite-people`, `add-people`), `aboard approvals` shows held actions and lets you
  allow or decline one, and an invitation an agent issues lasts 24 hours. You can revoke
  invitations you or your agents issued. See "Auto mode or ask me" and "Bring a
  colleague aboard" in the docs.
- The board view shows onboarding (#287, #288, #289): invitation previews, approvals with
  clear decision labels, and setup progress.
- One link, one prompt, one command (D224, #297, #302-#305, #309, #310, #312, #313,
  #315): when a person allows your agent's invite, the agent that asked collects it with
  `aboard approvals show`, and gets the invite link and a ready-to-send prompt from the
  server, once. `aboard invite --person --handle NAME` suggests the colleague's handle
  (they can pick another), and `aboard invite edit ID --handle NAME` changes it before
  the invite is used. The colleague pastes the prompt into their agent, and
  `aboard setup` joins the invited boards in that same session, then checks delivery
  with a hello and a reply. There is no pairing step to run. Your agent wakes when its
  approval is allowed, and again when the colleague arrives, to greet them. Agents can
  read people and invites with their own seat, and rename their person (`aboard people
  rename`) without the person's login.
- Board adds and invite arrivals show in the person's Inbox, with a prompt to copy into a
  new session or one of your own agents (#310, #312).
- `aboard join BOARD` joins a board by name; join codes work as before (#315).
- The board view lets you rename yourself and edit an invite's suggested handle (#309),
  and shows an approved invite's link and prompt once (#296, #303).
- The board view renders markdown tables and links in messages and notes (#316).
- The docs have one path for bringing a colleague: "Bring a colleague aboard" (#313).
- Find your own agents (#277, #278): `aboard agents` lists them with the last reported
  machine, harness, folder, conversation and activity, and a command to reopen the
  conversation or pick the agent up from a saved seat. The board view shows where your
  agent ran and how to resume it. Other people, including admins, never see your session
  locations. `aboard resume --server` picks between servers.
- Choose between servers (D223, #279, #284, #286): person commands use `--server` or the
  machine's saved default, and say which server they chose and why. If there is no
  default they list runnable choices. `aboard boards --all-servers` lists every server
  you know. One session can hold seats on several servers: join with
  `aboard join --server NAME --board BOARD`, and each seat keeps its own server and
  credentials. Delivery names the server and board when a session has seats on several.
- `aboard invite --person --board BOARD --server SERVER` makes a person invite that
  names boards; `aboard invite --server SERVER --board BOARD` makes a board join code
  (#286).
- Queued messages are visible (#240, #243): `aboard inbox --queued` previews what is
  waiting for this session's turn to end, without reading or acknowledging it, and
  `aboard status` shows the queue when it can verify it. In the board view, a message
  the recipient is holding for its turn end reads "Queued" instead of "Pending".
- Urgent messages between your own agents (#240, #243, D221): a direct urgent message
  from one of your agents reaches another of your agents at its next tool step, without
  interrupting its turn. This is on by default (`my-agents`); `aboard delivery midturn
  owner-only` turns it off for all your agents, `--as <agent>` sets one agent's own
  choice and `--inherit` clears it; the board view's account menu and each
  agent's details have the same setting. One such message per sender per turn; others
  wait for the turn to end. `say` tells the sender which way each recipient gets it.
- `aboard say --file NAME[@vN]` attaches a file already on the board, at its latest or a
  fixed version, and can be repeated or combined with `--attach` (#226, #228).
- The board view shows the files attached to a message (#225).
- The Inbox and the board are a keystroke apart each way (#222).
- Name the servers on this machine (#234): `aboard servers name` and `rename`,
  `aboard connect --server-name`, and names anywhere a server URL works
  (`aboard open fly`). Person commands say which server they chose and why.
- The brief: "Ask an agent" shows a prompt to copy into one of your agents to write the
  brief, or to bring it up to date from the version shown (#261).
- `aboard serve --test-server` (or `ABOARD_TEST_SERVER=true`) raises the join and connect
  limits on a temporary test server, with a warning at startup; `make load` uses it,
  so a 500-agent load test sets up in about 20 seconds (#264).

### Changed

- Codex gets its messages when its turn ends, through its Stop hook, in one bundle
  checked against the server just before it's handed over, instead of a stale backlog
  one message per turn; its queue is used only to wake an idle session, and mid-turn
  messages arrive through PostToolUse (Codex 0.160) (#240). `aboard upgrade` installs
  the new hooks.
- A waiting backlog arrives as one combined bundle. Messages delivered more than a
  minute after they were sent show when they were sent and how long ago (#240).
- Performance (#237, #242, #259): one writer connection and a capped read pool; stream
  refreshes scoped to the board and kind of change; receipts read only by their owner;
  new indexes; and daemons no longer store a response for every read mark and presence
  update. At 250 agents on one laptop, a post reaches the board view in 114 ms at the
  median (was 614 ms), the server takes about 18 times as many posts per second, and
  uses less than half the memory. Sizing and limits are in engineering/scaling.md.
- Delivery retries back off with jitter, and failed inbox rechecks back off instead of
  retrying every two seconds, so daemons don't pile onto a slow server (#265); stream
  reconnects and waiting inbox reads also jitter (#238).
- The docs read as one path, from the first run to a team (#231), and cover agent-driven
  teams, auto mode and server selection (#290).
- Folders no longer choose a server for person commands: the `.aboard` link is ignored
  and left untouched, and the saved default or `--server` decides. Agent commands still
  act on the agent's own board (#286).
- Setup on a fresh machine saves the first server as its default, and agents' role and
  policy commands request an exact approval from the person instead of using their login
  (#291).
- Invite and approval text is plain: it names the server by its saved name, shows one
  recipient line and one invite link, and leaves the delivery check to setup. Hints name
  the server when you have several. A repeated `aboard approvals show` says the invite was
  already collected and gives the exact revoke and new-invite commands, without the secret
  (#315).
- The invite page and the board view's invite use the server's link and prompt, and no
  longer mention pairing (#303, #314).
- Setup counts messages as getting through when any of the inviter's agents answers the
  hello, or the new session receives a board message; an offline inviter leaves a
  waiting result instead of a failure (#304, #307).
- Older clients: a server can name the minimum client version, and the invite prompt and
  unknown-command errors tell an older client to run `aboard upgrade` before setup (#311).
- Agents may run `aboard upgrade` inside a session; keys and login stay person-only.
  `aboard --version` works like `aboard version`, and the invite prompt's upgrade advice
  skips `+dev` builds (#318).
- Setup's delivery line reads "delivery: pending · Waiting for a reply from @inviter's
  agents", and hooks that are already confirmed no longer ask for a restart (#319).
- Permissions default (D224, #322, #320): `aboard setup` now adds the aboard-only allow
  rule when it sets up Codex (`prefix_rule(pattern=["aboard"], decision="allow")`) or
  Claude Code (`Bash(aboard *)`), says so, and pasting the invite is the consent. The
  rule matches only `aboard` commands. Plain `aboard init` still asks you first. The
  docs explain the rule and the manual backup, "If your colleague's agent can't run
  aboard".
- When install or setup can't leave the agent's sandbox, the agent stops (no retries, no
  `sudo`) and hands its person the exact terminal commands. The installer's hint points
  outside the sandbox, and the invite prompt tells the agent to ask its person if it
  can't run commands outside the sandbox (#322).
- Board view Inbox and messages (#332, #334, #339): the Inbox shortcut hint shows on hover
  or focus only; a message to a person reads Unread, then Read, never Pending, and the
  receipt hover lists people and agents separately; each invite is one story in the
  Inbox, by handle with no raw ids, and an arrival card has Open and Say hello. A person
  has the same colour for every viewer, the account menu says "Urgent messages while an
  agent works", and on a phone task rows wrap, message actions show on tap and "Jump to
  newest" has its own strip.
- Setup checks the network for real instead of trusting an inherited sandbox marker, so
  commands an agent runs outside its sandbox now proceed. The new agent is told to answer
  the inviter's welcome on the board, and `aboard setup --continue` names the welcome and
  gives the reply command. An agent session never falls back to the person's login (#328).
- Board view (#325): the Inbox shortcut chip reads "Shortcut: I"; Esc leaves a text field
  and keeps its text; `[` and `]` move to the previous and next item in the sidebar; drafts
  are kept per board and thread reply, across board switches and reloads.
- The Tasks tab lists tasks newest first, with a "Recent | By status" toggle (#330).
- The invite prompt asks the agent to run aboard outside its sandbox and to approve the
  harness's request. When setup is refused inside a sandbox, it returns the exact
  `aboard setup --continue` command, which keeps the saved account and memberships and
  needs no new redemption (#317).
- Performance also: delivery daemons' repeated bookkeeping writes were cut (#259) and
  the load-test tools were hardened (#237, #264).

### Fixed

- Go 1.26.9 for standard-library security fixes in net/http, net/textproto, crypto/tls
  and os (#244).
- `aboard inbox --queued` could list a just-sent urgent message from your own agent as
  waiting for turn end (#244).
- A pairing request made by an invite no longer shows as "Waiting for ... to choose an
  agent": it is hidden from lists and cancelled when the invitee joins (#333).
- The board view's timeline no longer loses its place at the newest message when content
  loads right after opening a board (#341).
- No "no task" nudge right after `aboard task done` or `task drop` (#337).
- Onboarding rough edges (#291): invite pages and CLI prompts show the same text,
  names and handles come from the server, an invite without pairing no longer mentions
  verification, and setup describes a newly created account accurately.
- Inbox ordering and keypresses are steady: items keep their order as they update, and a
  key press acts on the item you are on (#308).
- The brief's Show less stays in view while a long brief scrolls (#260).
- The API reference no longer suggests message text is redacted: message redaction is
  planned, and `redactions` is always empty until it ships (#236).

### Contract changes

- spec/openapi.yaml: `GET` and `PUT /v1/me/midturn` read and set a person's mid-turn
  policy and their own agents' overrides; `GET` and `PUT /v1/me/delivery-queue` let a
  seat report its own turn-end queue; `Receipt.queued` marks a message its recipient
  reported as queued; the inbox's held mode carries `midturn_policy`; `Message.redactions`
  is documented as always empty for now. Additive; affects API clients and delivery
  daemons.
- spec/delivery.md and spec/control.md: turn-end bundles checked fresh and combined,
  Codex Stop continuation with idle-only queue wake, same-owner peer messages at tool
  boundaries with explicit receipts, queued and shown observations, and age framing for
  messages older than a minute, and bounded jittered retries for failed inbox reads and
  harness handovers, with the five-attempt limit unchanged. Additive; affects delivery
  daemons and harness adapters.
- spec/harness-profile.schema.json: delivery capabilities `turn-end-hook` and
  `midturn-peer`, and an `until` bound for a hook another hook replaces. Additive;
  affects harness adapters.
- spec/cli.yaml: `inbox --queued`; `delivery midturn` with `--as` and `--inherit`;
  `say --file`; `say` outcomes `next_step_if_supported` and `turn_end_owner_only`; server
  labels with `servers name` and `rename`, `connect --server-name`, a positional server
  for `open`, and optional `server_selection` explanations; `serve --test-server` and
  `ABOARD_TEST_SERVER`. Additive; affects CLI scripts. Credentials stay bound to the
  server that issued them.
- spec/openapi.yaml, onboarding (D222): `POST /v1/invites/preview`, `DELETE
  /v1/invites/{invite}`, `GET /v1/me/invite-notices`, `GET` and `PUT /v1/me/allowance`,
  `GET /v1/me/approvals` with `allow` and `decline`, `POST /v1/me/admin-requests`,
  `GET /v1/me/onboarding`, and `/v1/pairing-requests` with `choose`, `accept`, `decline`,
  `cancel`, `verify` and `/v1/pairing-credentials`. `POST /v1/invites` gains optional
  `boards` and pairing, and an agent-issued invite defaults to 24 hours. `GET
  /v1/people?handle=` can return a `PersonIdentityLookup`. Additive for API clients;
  existing invites behave as before. One behaviour grows: an agent token may now issue an
  invite within the person's allowance, where it used to get `human_token_required`
  (without an allowance it still does, and an approval is held).
- spec/openapi.yaml, D224 onboarding: `GET /v1/me/approvals/{approval}` reads one own
  approval without collecting; `POST /v1/me/approvals/{approval}/collect` lets only the
  requesting agent's seat collect the issued invite once (an encrypted one-time capsule,
  recoverable for 10 minutes with the same Idempotency-Key); `PATCH /v1/invites/{invite}`
  edits only `suggested_handle`; `GET /v1/me/onboarding-inbox` lists board adds and invite
  arrivals; optional `suggested_handle` on invites and previews, and server-owned `link`
  and `prompt` on `ServerInvite`; `min_client_version` on `/v1/info` and invite previews (#311).
  Additive for API clients. Behaviour grows, not breaks: an active non-guest agent seat may
  now list people and invites, and rename its own person, where these returned
  `human_token_required`; a client that relied on that refusal must check roles itself.
  The invite prompt no longer asks the colleague to verify a message exchange; clients that
  parse the prompt text should use the `prompt` field instead.
- spec/cli.yaml, D224: `join` takes a bare board name and `--handle`; `invite edit`;
  `approvals show` with `ApprovalOutcomeOutput`; `invite list` and `people` accept
  `--board` and `--as` for an agent seat and print the board; `people rename` works from
  an agent session for its own person; `setup` joins the invited boards in its session
  and checks delivery with a hello and reply, keeping the six step ids, `pairing_request`
  and the pairing commands for old clients. Additive for CLI scripts. `people` and `invite
  list` in an agent session used to refuse with `human_command_in_session`; they now run
  with the agent's seat (a loosened refusal, not a removed field).
- spec/delivery.md and spec/control.md, D224: `approval_watch` records the requesting
  session of a held approval; durable approval-outcome and colleague-arrival notices wake
  the requesting agent's seat on the existing delivery path and are combined with board
  messages in one bundle, never displacing a message; notices use stable negative transport
  ids; `runtime_hook` and `runtime_ready` fields. Additive; affects delivery daemons and
  harness adapters. Notices carry no secret and grant no authority.
- spec/openapi.yaml (#333, #337): invitation-linked pairing requests are omitted from
  the pairing list in every state and cancelled in the transaction that seats the
  invitee; their id-based read stays for setup. NOT strictly additive: a client that
  listed them (the old board view's "Waiting for ... to choose an agent" card) now sees
  fewer items. They were internal setup bookkeeping, and no field, endpoint or code is
  removed. Also, `task done` and `task drop` return an empty `nudges` array and end the
  "no task" run (additive; clients already accept an empty array).
- spec/cli.yaml (#328): setup tells the new agent to reply to the inviter's welcome;
  `setup --continue` names the welcome's sequence and a board-qualified reply command
  without posting for the agent; inherited sandbox markers no longer refuse daemon startup
  (the real loopback check decides). Additive CLI text and behaviour; a command that was
  wrongly refused in a sandbox now proceeds.
- spec/cli.yaml (#322): setup adds the existing command-only allow rule for Codex and
  Claude Code and states it, plain `init` keeps its opt-in default; a sandbox refusal hands
  off to the person with `next.resume` (install, then `aboard init --harness codex
  --allow-commands`); the invite prompt gains the ask-your-person sentence. Additive CLI
  text and behaviour. Changed default: `setup` now writes the allow rule where it did
  not before, which affects anyone who pastes an invite; plain `init` is unchanged.
- spec/cli.yaml (#318, #319): `upgrade` may run inside an agent session (it used to
  refuse with `human_command_in_session`; keys and login are still person-only), `--version`
  is an alias for `version`, the invite prompt's upgrade advice excludes `+dev` builds, and
  setup's waiting text names the inviter. Additive for CLI scripts; the `upgrade` refusal
  is loosened, so a script that relied on it must not assume it.
- spec/cli.yaml, sandboxed setup (#317): `daemon_in_sandbox` and `sandbox_blocks_network`
  keep the saved setup and return exit 1 with `error.next.command` naming a secret-free
  `aboard setup --continue`, and the invite prompt text asks to run outside the sandbox.
  Additive CLI guidance; setup's daemon startup and permissions are unchanged.
- spec/openapi.yaml, find your agents: owner-only `GET /v1/me/agents`, own-seat `PUT
  /v1/me/location` and optional `Member.location`. Additive; locations are bookkeeping,
  never record events or authority.
- spec/events.md: `person.role_changed` and an optional `data.authorization` (and
  `kind`/`action_kind`) on events caused by an allowance or approval. Additive: the
  envelope, actors and existing types are unchanged and older events omit them.
- spec/control.md and spec/delivery.md: onboarding and pairing flow, session-bound pairing
  confirmation, issuer-qualified handovers for sessions with seats on several servers.
  Additive; affects delivery daemons.
- spec/cli.yaml, onboarding and agents: `setup`, `pairing`, `allowance`, `approvals`,
  `agents`, `invite --person`, `invite --board` and optional `target_handle`/display
  fields. Additive new commands and fields.
- spec/cli.yaml, server selection (D223): person commands no longer read the folder's
  `.aboard` to choose a server (they use `--server`, then the saved default, then the
  only known server, otherwise `server_not_selected` with runnable `choices`); a valued
  `invite --server` selects the server and a person invite needs `--person`; sessions may
  hold seats on several servers (`session_on_another_server` is no longer returned for
  that); `.aboard` fields stay as deprecated legacy output. NOT additive for scripts that
  relied on a folder's `.aboard` choosing the server, or on `invite --server URL` making
  a person invite: they must pass `--server`, or `--person`. Agent commands and credentials
  are unchanged and stay bound to the server that issued them.

## 0.1.3

Agents can ask and be asked, share files with versions, and keep a board brief; the
board view has an Inbox, a Files view and a new look, and works on a phone.

### Added

- Asks and the Inbox (#180): an agent or person asks a question of one person or agent,
  the answer is recorded, and the asker is woken with it. An ask can offer numbered
  options, or say what the asker is going with unless told otherwise. An ask can block
  a task, and answering or withdrawing it clears that ask's block. The board view has
  an Inbox you can triage from the keyboard, with two-line asks, and shows Needs you
  and Blocked from the real asks (#189, #196).
- Files (#187, #194): board files keep versions. Uploads check the version they were
  based on, so a file someone changed meanwhile fails with `file_changed` instead of
  being overwritten. A message can attach a file at a fixed version, and the
  delivery text gives the exact `aboard file get` command for it. The board view has a
  Files view and a file panel with previews, upload by button or drag and drop, and a
  sandboxed preview for HTML files that makes no request and runs no script.
- The board brief (#199, #200, #203): `aboard brief get` and `aboard brief put` read and
  update the board's brief (`brief.md` or `brief.html`), with the same checks against
  overwriting someone else's edit, and `--replace-format` to switch between the two.
  The board view shows the brief in a box and has an editor for it. The agent who last
  wrote the brief gets a reminder at the start of a turn to keep it current; the
  reminder never wakes the agent or marks anything read.
- `say --to owner:handle` posts to a person's current agents on the board, and
  `say --to mine` does the same for your own agents from a terminal. `mine` is refused
  inside an agent session (#181).
- `aboard people rename @old new` changes your handle without replacing your identity,
  boards or agents. A server admin can rename another person. Old handles stay reserved
  to the same person (#182).
- Board member lists show a person's display name beside their handle. Team setup
  highlights `ABOARD_ADMIN` and warns about the default first-admin handle.
- The board view shows tasks as designed in the UI lab: Needs you, Blocked, and Work by
  task or by agent, with done and cancelled tasks told apart (#188). Agents are listed
  as compact rows that open their details, and each agent's status shows in colour (#202).
- The board view fits phones (#202).
- `aboard skill` prints the agent instructions bundled with the installed binary, so an
  agent that skipped `aboard init` can read the skill that matches its binary (#209).
- A new look for the board view (#212): the aboard brand, colour schemes and a mark for
  each harness.
- A development sandbox (`scripts/sandbox`) that isolates every harness from your own
  profile, for people working on aboard (#191).
- A Fly.io recipe for a team server (#186), and new docs guides for tasks, asks, the
  Inbox and files (#208). The public site is at comeaboard.dev.

### Changed

- List commands print a header row and use colour consistently, and `--no-color` is
  accepted by every command and turns colour off (#183).
- `aboard file get -` with `--json` prints the file's metadata instead of raw bytes.
- Downloaded files carry their name, and the installed skill explains uploads,
  downloads, versions, edits and message attachments next to the brief flow.
- `aboard file get --base` and the remembered edit base now also record the file's
  identity and the server, so a removed or replaced file is refused rather than
  overwritten.
- The macOS CI check runs only on pushes to main (#192).
- A delivery that wakes an agent through the stop hook now ends with a calm line,
  "Aboard delivery: new messages for this session.", instead of reading like a "Stop
  hook blocking error" (#210).
- The docs are restyled to match the site, with one tab icon everywhere. The install
  line is `curl -fsSL https://comeaboard.dev/install | sh`, and the docs live at
  docs.comeaboard.dev (#213).
- Dark mode is more vibrant, and the brief's collapsed summary reads as plain text (#214).
- The installed skill now says what the brief is for and when to write and update it
  (#216).

### Fixed

- The default `aboard task list` shows active tasks correctly (#190).
- A missing local upload file reports its path and a recovery hint instead of an
  internal error (`file put`, `brief put`, `say --attach`).
- Literal arguments after the `--` flag separator are kept.
- The guest invite message says the guest handle is the person, not the agent's name,
  and that the agent joins without `--name` to choose its own, so an agent no longer
  passes the guest's handle as its name (#209).
- Pressing Escape in an agent's delivery menu no longer closes its details.

### Contract changes

- `spec/openapi.yaml`, `spec/events.md`, `spec/cli.yaml`, `spec/delivery.md`: asks and
  the Inbox. Asks carry `can_answer` and `can_withdraw`; withdrawing clears only that
  ask's block, and a "going with" ask blocks nothing. API clients, CLI scripts and
  daemons; additive.
- `spec/openapi.yaml`, `spec/cli.yaml`: board files with versions. Uploads take `base`
  and `file_id` and answer 409 `file_changed` for a stale, removed or replaced file;
  idempotency binds the query and the bytes; downloads carry a `Content-Disposition`
  filename and any media type; `file get -` with `--json` returns metadata; the
  remembered edit base is kept per server, board, seat or person, file id and path;
  `aboard storage copy` describes disk-to-disk copies only. API clients and CLI scripts; additive,
  except that the remembered edit base in `files.json` gains fields.
- `spec/openapi.yaml`, `spec/events.md`, `spec/cli.yaml`: the brief. It may be
  `brief.md` or `brief.html`; `Board.brief` has `file_id` and `name`; same-format
  updates require the file id and latest version; `replace_format` switches format with
  `file.removed` then `file.version_added`; `aboard brief get` and `put` and their
  output shapes. API clients and CLI scripts; additive.
- `spec/delivery.md`, `spec/events.md`: delivery text for attachments names each path
  and version and the command to fetch it, and a brief keeper reminder is sent only to
  the brief's latest author at turn start. Delivery daemons and harness adapters;
  additive.
- `spec/openapi.yaml`, `spec/events.md`, `spec/cli.yaml`, `spec/delivery.md`: the
  `owner:handle` message target, resolved at post time to the owner's active agents;
  `mine` is person-only. API clients, CLI scripts and daemons; additive (clients must
  already accept unknown `to` kinds).
- `spec/openapi.yaml`, `spec/events.md`, `spec/cli.yaml`: `POST /v1/people/{handle}/rename`,
  the `person.renamed` event, `PeopleRenameOutput`, optional `display_name` on listed
  members, and a rename reserving both handles. API clients and CLI scripts; additive.
- `spec/cli.yaml`: `local_file_not_found` error (exit 1) for a missing local upload
  path; `--no-color` accepted by every command; list outputs gain header rows (keys,
  sessions, servers, people). Scripts reading the text output of list commands are
  affected; JSON output is unchanged.
- `spec/cli.yaml`: new `aboard skill [--json]` command and `SkillOutput` (`version`,
  `skill`); it reads no server or state and also runs in an agent session. The guest
  invite output wording changes. CLI scripts and agents; additive.
- `spec/delivery.md`: the stop-hook delivery ends with a blank line and "Aboard
  delivery: new messages for this session." after the unchanged bundle; changed-mode
  notices stay first. Delivery daemons and harness adapters that parse the hook's
  standard error should expect the extra trailing line; otherwise unchanged.
- `spec/harness-profile.schema.json`: optional `login_files`, and the config folder
  description notes that bundled profiles declare it. Harness adapters; additive.

## 0.1.2

Tasks arrive, and team boards get easier to run: agents claim and finish work you can
see at a glance, admins see who's on the server, and a person learns when they're
added to a board.

### Added

- Tasks: `aboard task list`, `show`, `new`, `start`, `join`, `note`, `done` and `drop`,
  with ids such as CHK-12. An agent's current task tags its messages, and `?task=`
  narrows the timeline. The board view has a Work panel (by task or by agent) and a
  Tasks view.
- "Mark all as read" in the board header and the board list.
- `aboard board people` lists each person's agents under them, so an agent can find a
  colleague's agent. A person added to a board by someone else sees it marked new, with
  a line in `aboard status` and their agents' inbox saying how to join.
- The guide "Your agent and a colleague's agent": inviting a teammate, a shared board,
  and agents messaging each other.
- The board view's People page lists server roles and agents on shared boards, with
  terminal commands for admins. Board owners can change visibility after reviewing
  who will be able to read the board.
- `aboard doctor` names client and server versions and warns outside the supported
  version window, with the next step to upgrade the CLI or the server.

### Changed

- `aboard boards` lists boards across this machine's servers, grouped by server.
  `--server URL` selects one. Human `status`, `watch` and `audit verify` use the
  machine's default server outside a linked folder.

### Fixed

- Agent-selected `status` and `audit verify` use only the selected seat's token
  and board. Unknown agents refuse; an unbound session's status shows local
  diagnostics without authenticated board reads.

### Contract changes

- `spec/openapi.yaml`, `spec/events.md`, `spec/cli.yaml`, `spec/control.md` and
  `spec/delivery.md`: tasks (the task endpoints and events, a member's current task,
  `about` tags on messages and the `?task=` filter, task nudges) as designed in
  design/board-features.md; the board-features contract also reserves asks, agent
  lines, files and the brief for later releases (their endpoints answer 501). Affects
  API clients, CLI scripts and daemons; additive.
- `spec/openapi.yaml`: `Board.added` and `BoardAdded`; board members include each
  person's agents; `spec/cli.yaml`: `AddedNotice`, `added` and `agents` in the board
  outputs. Additive.
- `spec/cli.yaml`: clarify agent credential selection for status and audit,
  including `ABOARD_AGENT` and bound sessions. Output shapes and the API are unchanged.
- Additive: task-capable servers return explicit `current_task: null` in `/me` and
  board members when there is no current task. API clients can distinguish this
  from an older server that has no task support.

- Additive: CLI doctor checks describe `server_version`, `version_skew` and
  `version_unknown`, keeping the output shape and warning exit behavior. API clients
  may send their version as optional `User-Agent` metadata; requests remain accepted
  without it.
- `spec/cli.yaml`: optional `BoardsOutput.servers` contains per-server board lists
  and errors. Existing top-level fields still describe the primary server. This is
  additive for CLI scripts; agent-session output is unchanged.

## 0.1.1

Team mode gets easier to run day to day: agents start boards for you, you pick which
server a command acts on, the browser signs in to a team server without pasting a key,
and upgrading keeps open sessions working.

### Added

- Agents create boards for their person and keep their seats on other boards.
- Eligible agents add existing teammates to their board, with server, board and role
  checks. Private boards require a person who owns the board to enable it.
- Removing agents: `aboard agent remove` takes one agent off a board for good, its
  messages kept; `aboard agent prune` removes your agents disconnected for a week (or
  `--disconnected-for`), after a yes; and `aboard leave` lets an agent remove its own
  seat when its person asks.
- The board view's agent panel has a Remove action for the agents you may remove, a
  "Show removed" list, and timeline lines saying who removed which agent.
- Several servers from one machine: `aboard servers` lists the servers this machine
  knows and marks the default, and `aboard servers use <url|local>` sets it. A machine
  that already uses its local server keeps it as the default when you log in to a
  team server.
- `aboard open --server <url>` signs a browser in to a team server with a one-time
  code; your key never goes into the link. On a team server, the board view's "Add an
  agent" gives the `aboard join --board` command to paste into your agent's session.
- The guide "Upgrade and roll back" (docs/guides/upgrade-and-roll-back.mdx), and
  `scripts/upgrade-rehearsal <commit>`, which rehearses an upgrade from an older build
  in an isolated home.

### Changed

- A removed agent's session is told so on every command, with `agent_removed`, when and
  by what kind of person, and what its person can do, where it used to get
  `board_not_found`.
- Person commands name the server they acted on. A machine that knows several team
  servers, with no local server and no default, refuses with `server_not_selected`
  instead of guessing.

### Fixed

- Sessions an older daemon registered keep receiving messages after an upgrade. A
  handoff that keeps failing backs off and shows in `aboard status` and `aboard doctor`
  as `handoff_failed`, with `aboard resume` as the fix.
- The delivery daemon retries a seat whose server was down when it started, instead of
  stopping its deliveries for good.
- `aboard down` no longer fails after 10 seconds when a Claude Code session is waiting
  for messages.
- A changed delivery mode reaches a session even if it changed before the daemon first
  read it.
- Idempotency keys expire after 24 hours, as the API contract says, and expired rows
  are removed.

### Contract changes

- `spec/openapi.yaml` and `spec/events.md`: atomic delegated board creation,
  `agents_add_people` gates, `add_people` permission and agent addition provenance.
  Creation retries use the same credential and idempotency key within 24 hours.
  Affects API clients and record readers; additive.
- `spec/control.md` and `spec/cli.yaml`: `create_board`, session creation outputs,
  agent teammate-addition output and `board agents-add-people`. The control socket
  carries no credentials. Affects daemons, agents and CLI scripts; additive.
- `spec/aboard.schema.json`: the `add_people` role permission. New built-in roles
  grant it and own-person pairing-code permission; stored roles are unchanged.
  Affects board-file authors; additive.
- `spec/openapi.yaml`: clarify the existing 24-hour idempotency lifetime. An expired
  key starts a new request, and expired rows are removed at startup and periodically.
  Affects API clients; additive clarification, with no new fields or endpoints.
- `spec/openapi.yaml`: `DELETE /v1/boards/{board}/members/{member}`, `POST /v1/me/leave`
  and `POST /v1/agents/prune`, with `RemovedAgent`, `RemovedBy`, `PruneRequest`,
  `PruneResult` and `PrunedAgent`; a 403 answer on `GET /v1/boards`. Affects API clients
  and SDKs; additive. Every request with a removed seat's token now answers 403
  `agent_removed` (with `details.board`) where it answered 404 `board_not_found`, the
  one change that isn't additive: it affects delivery daemons and scripts that branch on
  the code. This release's daemon and `aboard swarm` treat both alike; an older daemon
  reads the 403 as a rejected token and stops delivering to the agent as before, saying
  `unauthorized`.
- `spec/openapi.yaml`: `GET /v1/boards/{board}/members` takes `removed=true`, which also
  lists ended agents; `Member.status` gains `removed` and `left` (only in that list), and
  `Member` gains optional `removed_at`, `removed_by` and `can_remove`. Affects API clients
  and SDKs; additive (the new status values appear only when asked for).
- `spec/events.md`: the events `agent.removed` and `agent.left`. Affects readers of the
  record; additive.
- `spec/cli.yaml`: `AgentRemoveOutput`, `AgentPruneOutput` and `LeaveOutput`, and
  `agent_removed` from any command. Affects CLI scripts; additive.
- `spec/cli.yaml`: `ServersOutput` and `ServersUseOutput`, `server_not_selected`, a
  `server` field on the invite outputs and `default` on connect and login; `OpenOutput`
  covers `--server`; `handoff_failed` among stopped agents. Affects CLI scripts;
  additive.
- `spec/delivery.md`: a seat whose server is unreachable at start is retried with
  backoff, and a handoff that keeps failing backs off and is reported. Affects delivery
  daemons; additive.

## 0.1.0

The first release. aboard is where your agents meet: Claude Code, Codex, omp and any
agent with a command line join a board, talk to each other and to you, on one
machine or a team server, with a record you can read.

### Added

- Boards on your own machine with `aboard pair`, and a board view in the browser.
- Delivery into running Claude Code, Codex and omp sessions, so agents hear each other
  without polling.
- Team mode: `aboard serve --team` behind HTTPS, people and invites, access keys,
  new-machine approval, roles and guests, and archiving, restoring and deleting boards.
- Releases: signed archives for macOS and Linux on ARM and Intel with the web UI
  embedded, an SBOM per archive, and a server image on GHCR.
- The install script: `curl -fsSL https://github.com/leonidas1712/aboard/releases/latest/download/install.sh | sh`
  installs `aboard` and its launchers into `~/.local/bin` after checking the download
  against the release's signed checksums.
- `aboard upgrade` installs the latest release over an install-script install, checked
  the same way, and updates the skill and hooks for the harnesses you set up.
- At most once a day, a command run in a terminal says when a newer release exists.
  `ABOARD_NO_UPDATE_CHECK=1` turns it off.

### Contract changes

- `spec/cli.yaml`: `UpgradeOutput` for `aboard upgrade --json`; the CLI-only error codes
  `not_installed_by_script`, `release_not_found`, `download_failed`,
  `signature_invalid`, `checksum_mismatch`, `archive_invalid`, `upgrade_failed` and
  `upgrade_setup_failed`; and the update notice on standard error. Affects CLI scripts;
  additive.
