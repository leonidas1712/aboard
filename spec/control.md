# The control socket

The delivery daemon's control socket is how everything on this machine talks to the
daemon: the hooks a harness runs, the `aboard` commands, and a harness extension that
holds a connection for as long as its session runs. This page is the contract for
everything sent over it. [delivery.md](delivery.md) says what the daemon does with it.

What we want: a hook, a command or an extension written against this page keeps working
with every daemon that speaks the same protocol version, and a mismatch is reported in
plain words rather than as a hang or a wrong delivery.

How Aboard does it: one Unix socket, one JSON object per line, a protocol version on the
first message of every connection, and messages that only grow. The examples on this
page are checked against the daemon's own types by `TestControlSpecExamplesMatchTheProtocol`
in `server/internal/delivery`, so a field named in a `json` example is a field the daemon
reads or writes, spelled the same way. A `json-planned` example defines an additive
operation whose protocol types are not yet implemented and is not part of that check.

## Transport

- **Where.** `<state>/aboard/daemon.sock`, or `$ABOARD_HOME/state/daemon.sock` when
  `ABOARD_HOME` is set. When that path is longer than a socket path may be (macOS allows
  104 bytes), the socket is `/tmp/aboard-<uid>/<hash>.sock` instead, where `<hash>` is
  the first 16 hex digits of the SHA-256 of the state directory. The directory is 0700
  and the socket 0600.
- **Who.** The daemon reads each connection's peer user from the kernel (`SO_PEERCRED`
  on Linux, `LOCAL_PEERCRED` on macOS) and closes a connection from any other user, or
  one whose user it can't read.
- **Framing.** Each message is one JSON object followed by a newline, at most 128 KiB
  including the newline. `<`, `>` and `&` are written as they are, not escaped. A message
  over the limit gets an `invalid_request` error and the connection is closed.
- **Unknown fields are ignored**, by the daemon and by every client, so a newer client
  can send a field an older daemon doesn't know and the reverse. Fields that are empty,
  zero or false are left out.
- **No daemon.** A client that can't connect starts the daemon (`aboard daemon start`,
  which returns once it answers) and connects again, except inside a harness's sandbox,
  where a daemon would inherit the sandbox (see delivery.md, "Never started inside a
  harness's sandbox").

## Versions

Every connection's first message carries `v`, the protocol version. This page is
version **1**.

- The daemon answers a first message whose `v` isn't its own with
  `daemon_protocol_mismatch` and closes the connection:

  ```json
  {"v":1,"error":{"code":"daemon_protocol_mismatch","message":"The running delivery daemon (aboard 0.1.0) speaks control protocol 1; this aboard speaks 2.","hint":"Install the same aboard as the running daemon, or run aboard down so this one starts its own."}}
  ```

- Later messages on the same connection (`received`, `claim`, and the extension
  connection's messages after `hello`) also carry `v`, and are read as the version the
  connection opened with.
- Additions don't change the version: new operations, new events, new optional fields
  and new error codes. A client that sends an operation the daemon lacks gets
  `invalid_request` ("The delivery daemon has no operation …"), which is how a client
  tells an older daemon apart. Only a change an older client would misread changes the
  version, following the deprecation path in [README.md](README.md).
- A newer `aboard` replaces a running daemon from an older build before it talks to it
  (delivery.md, "Upgrades"), so on one machine a mismatch lasts only until the next
  `aboard` command runs.

## Messages

Codex session requests may include `codex_home`, the absolute `CODEX_HOME` used by
that session. Hooks and commands send it when registering, joining or resuming;
without an environment override they send the person's `~/.codex`. The daemon
keeps it with the session across restarts and uses it for thread validation and
queued delivery. An older client omitting it keeps a recorded home, or defaults
to `~/.codex` when none is recorded. The daemon never uses its own inherited
`CODEX_HOME` to find a session. This optional field is additive in protocol 1.

Codex session requests may also carry `delivery_checked: true` and an optional
`delivery_warning` (`codex_no_daemon` or `codex_no_daemon_orca`). The client checks
its actual Codex ancestor arguments for `--no-daemon`, or checks for the shared
app-server control socket in this session's home. The second code means an
`ORCA_` variable was present; no variable value or process argument is transmitted.
A checked request without a warning clears the earlier diagnostic; an older client
omitting `delivery_checked` keeps it. Delayed hooks cannot replace a newer boot's
diagnostic. A failed validation may update only a previously known session's warning,
never create a binding or change its boot, process identity, home or agents. Session
warnings survive daemon restarts. `status` gains optional `delivery_warnings`, one
entry per affected known seat, with `session`, `agent` and `reason`. Presence reports
carry the same diagnostic to the server. This bookkeeping never acknowledges messages,
changes a delivery mode or grants authority; thread validation remains required.


```json
{"v":1,"op":"register","harness":"codex","session":"019a0000-0000-7000-8000-000000000001","codex_home":"/home/alex/custom-codex"}
```

A **request** goes from a client to the daemon. Every field but `v` and `op` is
optional; each operation says which it reads.

| Field | Type | Meaning |
| --- | --- | --- |
| `v` | integer | Protocol version |
| `op` | string | The operation |
| `harness` | string | The session's harness, as in its profile: `claude-code`, `codex` |
| `session` | string | The harness's own session id |
| `boot` | string | The session's boot id: changes whenever the session's process does. Empty means the one the daemon has on record |
| `runtime_hook` | boolean | The installed harness hook reports its runtime invocation. Only an accepted hook operation with a nonempty matching current boot, or one with no boot (a harness that can't hand its hooks one, such as agy) whose `process` is the session's current process, can establish `runtime_ready`; ordinary CLI calls omit this marker. This local bookkeeping marker grants no server authority and cannot confirm message delivery |
| `source` | string | What started the session: `startup`, `resume`, `clear` or `compact` |
| `resumed` | boolean | The client reconnects after the daemon went away, so this isn't the session's next event |
| `wake` | boolean | A prompt that is the bundle a waiting hook just woke the session with, not a later event |
| `turn_id` | integer | On `turn_end`: the daemon's logical turn from `waiting`; when supplied it must match the current turn and requires the exact returned `boot` |
| `started` | string | When the hook's or command's process started (RFC 3339); on `turn_end`, rejects completion older than the current turn's activity |
| `agent` | object | An agent: `{"server","board","name","member_id"}` (see "Seats"). On `join`, the board to join: canonical `server` and `board` (name or immutable id), with `name` the name asked for, if any; the joined result names the actual immutable board identity |
| `lifecycle` | string | On `boards`: `active` (default), `archived` or `all`; filters lifecycle without extending the delegation's access |
| `role` | string | On `join` or `create_board`: the role to join as; `member` when left out |
| `server` | string | On `boards` or `create_board`: the server URL; creation requires it |
| `create` | object | On `create_board`: board options from the API's `CreateBoardRequest`: `name`, `title`, `template`, `charter`, `preset`, `visibility`; omitted options use the API defaults |
| `agent_name` | string | On `create_board`: optional name of the new agent seat, distinct from `create.name`, the board name |
| `idempotency_key` | string | On `create_board`: required nonempty key, at most 128 characters, sent unchanged as the API's `Idempotency-Key` header on every retry |
| `mode` | string | A delivery mode to set: `focused`, `all`, `humans` or `off` (`auto`, the earlier name of `all`, is accepted and saved as `all`) |
| `revision` | integer | With `mode`: the mode is the one the agent's server now holds, at this revision (delivery.md, "Where the mode is held") |
| `process` | object | The harness process the request came from: `{"pid","start"}`, `start` in the system's own units, so a reused pid isn't mistaken for it |
| `reply_to` | integer | The message whose replies a hold keeps out of bundles |
| `seqs` | array of integers | Messages a claim records as received |
| `id` | integer | The delivery an extension confirms on the legacy one-seat path; never substitutes for `handoff_id` |
| `handoff_id` | string | On `received`: the exact handoff being confirmed, for negotiated `handoff-v1` or `turn_start_receipted` |
| `capabilities` | array of strings | On `hello`: optional extension capabilities, including `handoff-v1` ("Combined handoffs"); a supported tool hook may declare `tool-boundary` and `midturn-peer` on `boundary`, while an extension also needs its current live negotiation |
| `cwd` | string | The root harness session's working directory, on hook events or extension hello; absent when unavailable |
| `harness_version` | string | The harness's version, as it reports it |
| `extension_version` | string | The extension's own version |
| `subagent` | string | The harness's id for the subagent a hello comes from |
| `launch` | string | A launch ticket, from `ABOARD_LAUNCH` or the session's first prompt, on `register` or `hello` (see "Launch tickets") |
| `plan` | object | On `plan`: the item in progress in the harness's todo or plan list, `{"text","done","total"}` (see "`plan`") |

A **response** goes from the daemon to a client: the answer to a request, or an event
on a connection that stays open.

| Field | Type | Meaning |
| --- | --- | --- |
| `v` | integer | Protocol version |
| `event` | string | On a connection that stays open: `waiting`, `deliver`, `release`, `welcome` |
| `turn_id` | integer | On `waiting`: the logical turn id, retained through Stop continuation and reconnect; a newer hook uses it to report completed turn end |
| `bundle` | string | Messages in the delivery format (delivery.md, "The delivery format") |
| `id` | integer | The delivery a legacy one-seat `deliver` event carries; kept for compatibility |
| `handoff_id` | string | On a negotiated combined `deliver` or `turn_start_receipted`: its immutable handoff id, independent of delivery ids |
| `delivery_class` | string | On a negotiated combined `deliver`: `owner_only` or `mixed`, computed by the daemon from all messages in the payload |
| `capabilities` | array of strings | On `welcome`: the extension capabilities this connection negotiated. On `agents`: capabilities of the session's current live extension; absent means none are established |
| `notice` | string | The waiting notice: names waiting messages without their content |
| `nudge` | string | On `turn_start` and `boundary`: Aboard's own reminder lines for the agent (a late pause, a stale line, a stale brief), which the caller adds before `bundle` and `notice`; never a sender's text (see "Reminders") |
| `boot` | string | The session's boot id |
| `runtime_ready` | boolean | On `agents`: the daemon observed a harness hook of the current boot or, without a boot, of the session's current process, or has the current live extension connection. An omitted or false value is unconfirmed. A standalone CLI registration, synthetic queue boot, old boot, installed files or another session's activity cannot establish it. This confirms runtime setup only, never message delivery |
| `agents` | array of agents | The agents bound to the session |
| `seats` | array of seats | On `bind`, `join` and `agents` once multi-seat binding is on (see "Several seats"): every seat the session holds, each an agent with its `member_id`, `mode` and `unread` |
| `joined` | agent | On `join` or `create_board`: the seat the session has on the board now, with its `member_id` |
| `reused` | boolean | On `join`: the session already had that seat |
| `board` | object | On `join` or `create_board`: the board, as the API's `Board` (openapi.yaml) |
| `member` | object | On `join` or `create_board`: the seat, as the API's `Member` |
| `boards` | array of objects | On `boards`: the boards the session's person can see, each the API's `Board` with `seat`, the session's seat there (an agent), when it has one |
| `server` | string | On `boards`: the server they are on |
| `archived_count` | integer | On `boards`: optional count of archived ordinary API Board representations in this delegation's list scope before lifecycle filtering; never hidden admin metadata |
| `multi_seat` | boolean | In `status`: this daemon binds several seats to a session (see "Several seats") |
| `reopened` | boolean | The session had closed and started again with the same id |
| `lost` | agent | The agent the session filled until another session resumed it |
| `note` | string | On `register` and `welcome`: what to add to the session's context as it starts, for a session that comes back. It says which agent the session is again, with that agent's delivery mode and what it means, or which agent it lost (below) |
| `previous` | agent | The agent a bind moved the session away from |
| `mode` | string | An agent's delivery mode; on `register` and `welcome`, the mode of the agent the session holds |
| `changed` | boolean | The request changed the mode |
| `held` | boolean | A hold, or an inbox read's hold on the agent's deliveries, took effect |
| `claimed` | array of integers | The messages a claim recorded |
| `received` | array of integers | The agent's messages past its read position that a session here has received |
| `status` | object | The daemon's state, for `aboard doctor` (below) |
| `error` | object | `{"code","message","hint"}`, the same shape the CLI prints |

## Operations that answer once

The client sends one request and reads one response; then either side closes the
connection.

### `register`: a session started

Sent by a session-start hook. The daemon checks the session with the harness's delivery
adapter first (Codex: the thread exists and isn't a sub-agent), records it as open, and
binds it again to the agent it filled if it had closed (D157 in DECISIONS.md: a resumed
session reconnects by itself).

```json
{"v":1,"op":"register","harness":"claude-code","session":"5f1c2d3e-0000-4000-8000-000000000001","boot":"9a1f0c2b7d4e6f80","source":"resume","process":{"pid":4182,"start":1759500000}}
{"v":1,"boot":"9a1f0c2b7d4e6f80","agents":[{"server":"http://127.0.0.1:7400","board":"writer-reviewer","name":"reviewer"}],"reopened":true,"mode":"focused","note":"Aboard: this session is reviewer on writer-reviewer again, as it was before it closed; messages that waited for reviewer arrive when this turn ends. Delivery mode: focused. A message to everyone wakes only the agents it mentions in focused mode, you included; the others get it quietly at their next turn. To make an agent act soon, address or mention it (--to @name, --to role:R, or @name in the text) or ask with --expect-reply."}
```

With `launch`, the session was started by `aboard swarm up` (see "Launch tickets"
below): once registered, it is bound to the agent the ticket names, and the answer's
`agents` names that agent.

```json
{"v":1,"op":"register","harness":"claude-code","session":"5f1c2d3e-0000-4000-8000-000000000002","boot":"7c3e1a9b0d2f4e68","source":"startup","launch":"lch_8f2a61c04b9d3e7a5c1f0e2d"}
{"v":1,"boot":"7c3e1a9b0d2f4e68","agents":[{"server":"http://127.0.0.1:7400","board":"docs","name":"claude"}],"mode":"focused"}
```

A new boot id makes every bundle handed to the session's old process and not confirmed
go again; a register with the boot on record confirms them. When another session resumed
the agent while this one was closed, the answer has no `agents` and names it in `lost`.

The answer's `mode` is the delivery mode of the agent the session holds. For a session
that comes back, `note` is the text the session-start hook prints for the harness to add
to the session's context, in the words of
[delivery.md](delivery.md#telling-the-agent-its-mode). A hook that gets no `note` (a daemon from an earlier build) writes the same note itself
from `reopened`, `agents` and `lost`, without the mode.

### `prompt`: a turn started

The session is busy: a waiting hook is released, and only the owner's messages reach it
until the turn ends. Unless `wake` is set, it is the session's next event and confirms
what was handed to it. A session that had ended and runs a turn (`prompt`, `turn_start`
or `boundary`) is open again, with the agent it still holds, and the process the request
names is its process: a harness that resumes a session without running its session-start
hook (Codex 0.160 resuming a thread) reports in this way.

```json
{"v":1,"op":"prompt","harness":"claude-code","session":"5f1c2d3e-0000-4000-8000-000000000001","boot":"9a1f0c2b7d4e6f80","wake":true}
{"v":1}
```

### `turn_start`: a turn started, and what it is given

Durable nonsecret approval and arrival notices use existing nudge or adapter
context. They introduce no new proof type or receipt wire fields. Existing message
confirmation remains unchanged; a notice grants no secret-collection authority.

Sent by a hook of op `prompt` (Claude Code's and Codex's `UserPromptSubmit`) and by a
harness extension as a turn starts, before the model runs (omp: `before_agent_start`,
on a one-shot connection of its own). It does what `prompt` does, `wake` included, and
its answer's `bundle` carries every message still waiting for the agent in `focused`
mode, the quiet ones in their "while you were away" block (delivery.md, "Delivery
modes"), under 9,000 bytes; empty in any other mode or when nothing waits. In every
mode it starts with the line saying the agent's delivery mode changed, when it changed
since the session was last told (delivery.md, "Telling the agent its mode"). The caller
adds it to the turn (as `additionalContext`, or as a message); it is confirmed by the
session's next event. A daemon from before this operation answers `invalid_request`, and
the hook then sends `prompt`.

```json
{"v":1,"op":"turn_start","harness":"claude-code","session":"5f1c2d3e-0000-4000-8000-000000000001","boot":"9a1f0c2b7d4e6f80","started":"2026-10-03T14:02:11.5Z"}
{"v":1,"bundle":"Aboard: while you were away, 1 other message arrived on writer-reviewer. They didn't wake you; read them, and answer only if one needs you:\n<aboard-messages board=\"writer-reviewer\" count=\"1\" quiet=\"true\">…</aboard-messages>"}
```

### `turn_start_receipted`: a bounded prompt handoff

This additive operation has the same turn-start behavior as `turn_start`, but any
message bundle requires an explicit receipt. Its answer includes `handoff_id` and
`boot`. After successfully adding the bundle to the harness context, the caller sends
`received` with that exact handoff id and boot on its session. A later session event
never confirms an unreceived `turn_start` handoff class. The next prompt or waiting
hook requeues it. Receipt validation requires the current session, boot, immutable
seat identities and binding generations. Seats without verified identities receive
no message bundle through this operation; there is no legacy implicit-confirmation
fallback. Old `turn_start` callers retain their existing behavior.

An older daemon rejects this operation before preparing a bundle. A bounded caller
may then send `prompt`, which carries no bundle; it must not fall back to legacy
`turn_start`.

### `turn_end`: a turn ended

For a harness whose stop hook doesn't wait (Codex). Confirms what the turn's tool calls
received, marks the session idle, and lets the owner's messages that no tool call took go
to the harness's queue.

```json
{"v":1,"op":"turn_end","harness":"codex","session":"019a0000-0000-7000-8000-000000000001"}
{"v":1}
```

### `boundary`: what a tool boundary adds to the turn

Sent by a tool hook between tool calls of a busy turn. The answer carries the owner's
messages in `bundle` and the waiting notice in `notice`, either or both empty, together
under 9,000 bytes. `started` lets the daemon tell which bundles the session had before
this hook began. `urgent` is the same operation's name in earlier builds and is answered
the same way.

```json
{"v":1,"op":"boundary","harness":"codex","session":"019a0000-0000-7000-8000-000000000001","started":"2026-10-03T14:02:11.5Z"}
{"v":1,"bundle":"<aboard-messages board=\"writer-reviewer\" count=\"1\">…</aboard-messages>","notice":"<aboard-notice board=\"writer-reviewer\" waiting=\"1\">1 waiting on writer-reviewer: #7 from writer (owner_agent); run aboard inbox when convenient</aboard-notice>"}
```

### `plan`: the harness's todo list moved

Sent by a tool hook when the tool that just ran is the harness's own todo or plan list
(the profile's `plan`: Claude Code's `TodoWrite`, reading the item whose `status` is
`in_progress` and its `activeForm`), with that item's text and how many items are done.
The daemon sets the line of the session's seat to "Working on: <text>" with source
`plan` (`PUT /v1/me/line`, openapi.yaml), only when the text changed and at most once
every 10 seconds per seat; an empty `text` (nothing in progress) leaves the line as it
is. With several seats the line goes to the seat that started a task most recently,
else to the only seat, else nowhere. The hook adds nothing to the turn and the answer
carries nothing. A daemon without this operation answers `invalid_request`, which the
hook ignores. Hooks fired inside a sub-agent send nothing.

```json-planned
{"v":1,"op":"plan","harness":"claude-code","session":"5f1c2d3e-0000-4000-8000-000000000001","plan":{"text":"Rotating the key in the second config","done":2,"total":5}}
{"v":1}
```

### Reminders

`turn_start` and `boundary` answers may carry `nudge`: one or more lines of Aboard's own
text for the agent, each at most 200 bytes, which the hook puts before the bundle and the
notice in the same context. A reminder never wakes a session: it rides on a turn that is
starting or running. At a tool boundary only `pause_late` is given, and it may be the
only thing there; the others wait for a turn's start. The daemon builds them from the
`work` it reads with the agent's inbox (openapi.yaml, `AgentWork`), says each once
(design/board-features.md, "Nudges"), and sends none when the board's policy sets
`nudges: off`. On `register`, the note that tells a session which agent it holds also
names the agent's current task, Where it stands, its line and its open asks, at most 600
bytes in all.

```json-planned
{"v":1,"op":"turn_start","harness":"claude-code","session":"5f1c2d3e-0000-4000-8000-000000000001","boot":"9a1f0c2b7d4e6f80"}
{"v":1,"nudge":"Aboard: you said you were paused on CI run #4812 until 14:20; it's 14:31. Say where you are: aboard working \"…\", or aboard paused \"…\" --until <time>."}
```

### `end`: the session closed

Bundles handed and not confirmed wait for the session to come back or for another
session to resume its agent.

```json
{"v":1,"op":"end","harness":"claude-code","session":"5f1c2d3e-0000-4000-8000-000000000001"}
{"v":1}
```

### `bind`: an agent takes the session

Sent by `aboard pair`, `join` and `resume` run in a session. A session holds one seat
per board; `previous` names a seat replaced on the same board. A harness whose delivery waits for an idle
hook must have registered first; one whose harness confirms on handing (Codex) can be
bound from any command run in the session.

Binding an agent the session already holds changes nothing and answers no `previous`.
Binding another agent on the same board replaces that board's seat; a seat on another
board is added without ending its siblings. Binding an agent another session holds
moves only that agent. D223 seats may span issuers ("Several seats"
below). A client may send
the seat's `member_id` in `agent`; a daemon that keys seats by it finds it itself when
it is left out, and checks one that is sent against the seat's own token ("Seats").

```json
{"v":1,"op":"bind","harness":"codex","session":"019a0000-0000-7000-8000-000000000001","agent":{"server":"http://127.0.0.1:7400","board":"writer-reviewer","name":"reviewer"}}
{"v":1,"previous":{"server":"http://127.0.0.1:7400","board":"writer-reviewer","name":"writer"}}
```

### `agents`: who the session is

Sent by any command run in a session that needs its agent.

```json
{"v":1,"op":"agents","harness":"claude-code","session":"5f1c2d3e-0000-4000-8000-000000000001"}
{"v":1,"agents":[{"server":"http://127.0.0.1:7400","board":"writer-reviewer","name":"writer"}]}
```

### `boards`: the boards this session's person can see

Sent by `aboard boards` run in a session, without `--as` or `ABOARD_AGENT`. The daemon
lists the boards on `server` (when it is left out, the server of the session's seats)
through its delegation for that server ("The machine's delegation"), and marks the
session's seat on each. It answers only for a session it has registered or its harness
adapter confirms, as for `agents`, and never for a subagent.

`lifecycle` has the API list filter: absent means `active`; `archived` returns only
archives, and `all` returns active boards and archives. It never adds hidden admin
metadata or extends the delegation's scope. Each Board carries the API's optional
`lifecycle`, `can_archive`, `can_restore` and `can_delete` fields; clients treat an
absent lifecycle as active and absent capabilities as false. The response forwards
`archived_count` when supplied by the API, for the CLI's archived-list hint.

```json
{"v":1,"op":"boards","harness":"claude-code","session":"5f1c2d3e-0000-4000-8000-000000000001","server":"https://team.example.com"}
{"v":1,"server":"https://team.example.com","boards":[{"name":"payments-design","visibility":"open","on_board":true,"people_count":3,"agent_count":3,"seat":{"server":"https://team.example.com","board":"payments-design","name":"claude","member_id":"mem_01JB8Z3K7Q4M2N5P6R8S9T0V1W"}},{"name":"incident-42","visibility":"private","on_board":true,"people_count":2,"agent_count":1}]}
```

(Each board abbreviated: it is a whole `Board`.)

`aboard boards --archived` sends `lifecycle: "archived"` through this operation,
including when it runs inside an agent session. CLI `--all` retains its separate
admin-visibility meaning and is refused for agents; it never becomes this lifecycle
filter. Missing `archived_count` means no count was supplied, not proof of zero archives.

### `join`: give this session a seat on a board

Sent by `aboard join --board` run in a session. The command chooses the server
(cli.yaml, `JoinBoardOutput`) and sends it as `agent.server`, with `agent.board`, and
`agent.name` and `role` when given. The daemon:

1. Checks the session as for `agents`: registered, or confirmed by its harness adapter,
   on a connection from its own OS user, and not a subagent (`session_unknown`,
   `codex_subagent_target`, `codex_target_absent`). This is what it vouches for: the
   session runs on this machine, under this person's login.
2. Resolves the requested canonical issuer and checks its own machine credential
   (`login_required` otherwise). Sibling seats may belong to other issuers; they
   remain bound. No credential or delegation from another issuer can be used.
3. Always sends `POST /v1/join` with its delegation, `board`, `role`, `name`, the
   session's harness as `harness`, and `session` as `<harness>:<id>`, even when the
   session already holds a seat on that board: only the server decides reuse. Inside
   the join's transaction it checks the delegation, the access key behind it, the
   person's standing, their access to the board and that the seat isn't removed, and
   only then answers the session's earlier seat (`reused`) with a new token, whose
   parent is that access key. It answers a new seat, or a refusal, which the daemon
   passes on as it is. The daemon never answers a join from its own records: when the
   server can't be reached or fails (a 5xx), the join fails with
   `server_unreachable`, whose hint is to check the server or the network and run the
   join again, and the session's bindings and credentials stay as they were.
4. Saves the seat's token in the credentials file with its `member_id` ("Seats"),
   replacing the seat's earlier token, binds the seat to the session exactly as `bind`
   does, and answers `joined`, `board`, `member` and `mode`, with `previous` (one-seat
   binding) or `seats` (multi-seat binding).

The answer never carries a token, the delegation or the person's key.

**Joins at the same time.** A reused seat's earlier token stops working the moment the
server answers, so two joins for one seat must not race. The daemon runs at most one
join at a time for each server, person, session and board; a second waits for the
first and then sends its own request. It writes the token the server answered to the
credentials file atomically (a whole new file renamed into place) before it binds the
seat or answers success, so the token a session holds is always the newest one the
server issued. When the write fails, the join answers `internal` and binds nothing; the
next join gets the seat again with another new token. The same holds when the server
committed but its answer never arrived (the connection dropped): the join answers
`server_unreachable`, binds nothing and never keeps or binds an older token; the next
join for the same person, session and board finds the same seat through the server's
lookup and recovers it with a new token, never a second seat.

```json
{"v":1,"op":"join","harness":"claude-code","session":"5f1c2d3e-0000-4000-8000-000000000001","agent":{"server":"https://team.example.com","board":"payments-design","name":""}}
{"v":1,"joined":{"server":"https://team.example.com","board":"payments-design","name":"claude","member_id":"mem_01JB8Z3K7Q4M2N5P6R8S9T0V1W"},"board":{"name":"payments-design"},"member":{"id":"mem_01JB8Z3K7Q4M2N5P6R8S9T0V1W","name":"claude"},"mode":"focused"}
```

(`board` and `member` abbreviated.)

### `mode`: an agent's delivery mode

Without `mode` it shows the mode the daemon applies to the agent. With `mode` and
`revision`, sent by `aboard delivery` after it set the mode on the agent's server, the
daemon takes it as if it had read it from the server: it applies it at once unless it
already has a higher revision, and answers the mode it applies, `changed` when that
changed.

```json
{"v":1,"op":"mode","agent":{"server":"http://127.0.0.1:7400","board":"writer-reviewer","name":"writer"},"mode":"humans","revision":9}
{"v":1,"mode":"humans","changed":true}
```

With `mode` and no `revision` it keeps the mode on this machine, for a server that
doesn't hold delivery modes; the empty agent names the default for agents without a mode
of their own. A mode the agent's server holds wins over it, so the answer is the mode
that applies, unchanged. An agent with no mode anywhere is `focused`. A mode saved as
`auto` by an earlier build is answered as `all`.

### `create_board`: create a board for this session's person

Sent by `aboard pair` (including `--new`) or `aboard board new` in a real harness
session. The daemon vouches for that session and uses its machine delegation; the caller never receives or
supplies the person's key or the delegation. An explicit agent name or environment
selection without a real session cannot use this operation (`agent_session_required`).

The request requires `harness`, `session`, `server` and `idempotency_key`. `create`
holds the board's API creation options, `role` defaults to `member`, and `agent_name`
optionally names its agent seat. The daemon:

1. Validates the whole session through its harness adapter, as `join` does: it exists,
   is not a subagent, and, when the harness requires registration, has registered.
2. Before any resource write, checks that the machine has a key for the requested issuer
   (`login_required`), and that the session can receive another seat. A live extension
   that would need combined delivery must support `handoff-v1` (`extension_outdated`
   otherwise). These checks cover the whole session, preserving its sibling seats.
3. Sends `POST /v1/delegations/boards` with its delegation and the same idempotency key.
   It sends the creation options, `role`, `agent_name`, the harness and the vouched
   `session` as `<harness>:<id>`. The API creates board, person creator and owner, and
   agent seat atomically; no partial board or membership remains after a refusal.
4. Saves the answered token atomically in the credentials file, with server and member
   id, before binding the seat or answering success. It binds the new seat as `bind`
   does, retaining every sibling seat, and answers `joined`, `board`, `member`, `mode`
   and `agents`. No token, delegation or person key appears on the socket.

Seat additions to one session must serialize their whole-session preflight and binding,
so two simultaneous requests cannot each pass against an earlier set of seats and then
bind different servers or bypass the extension capability check. Creating another board
never moves, revokes or clears an existing seat, its inbox or acknowledgements.

**Retrying creation.** The client generates one key for the requested creation and
makes one `create_board` control call. Inside that invocation, the daemon may retry
server transport failures a bounded number of times with the same captured delegation,
key and body. It never refreshes the credential for that creation. While a replay is
authorized within 24 hours, the server returns the same board, seat and still-working
token, without another event or token rotation. It is not `join`'s rotating-token recovery.

If the daemon's answer is lost or it exits, the client stops: it must not reconnect to
or start another daemon and resend the creation. A replacement daemon has no proof of
the original delegation scope. When server retries cannot recover an answer, the daemon
returns `server_unreachable`, saves no guessed credential and binds nothing. A failed
credential save returns `internal` and binds nothing. The caller discovers the board
and deliberately joins it before considering another creation. The daemon never
creates a fresh board automatically after an uncertain result.

An expired response is a new operation at the API. When the caller cannot recover a
working replay, it must stop: retain the key for a deliberate retry, or discover the
created board and deliberately join it. Replacing the delegation changes the API replay
scope, so creation must not transparently replace a refused delegation and resend as a
new credential. The server's current-access refusals, including `delegation_revoked`,
`board_not_found`, `board_archived`, `agent_removed`, `seat_token_replaced` and
`idempotency_conflict`, are passed on. Existing bindings remain as they were on failure.

```json
{"v":1,"op":"create_board","harness":"codex","session":"019a0000-0000-7000-8000-000000000001","server":"http://127.0.0.1:7400","idempotency_key":"new-board-019a-1","create":{"name":"retry-design","template":"general","title":"Retry design"},"role":"member","agent_name":"codex"}
{"v":1,"joined":{"server":"http://127.0.0.1:7400","board":"retry-design","name":"codex","member_id":"mem_01K00000000000000000000002"},"board":{"name":"retry-design"},"member":{"id":"mem_01K00000000000000000000002","name":"codex"},"mode":"focused","agents":[{"server":"http://127.0.0.1:7400","board":"retry-design","name":"codex","member_id":"mem_01K00000000000000000000002"}]}
```

The example abbreviates the ordinary API `Board` and `Member`; actual answers carry
those full representations.

### `status`: the daemon's state

For `aboard doctor`, `status` and `down`. `build` is the daemon's build, the same fields
as the server's `GET /v1/info`; a daemon whose status has none is from an older aboard.
`stalled` lists deliveries handed to an idle session that started no turn within 10
seconds (reason `no_turn_started`), until a turn starts or the session closes; they are
never handed again because of it. A daemon from before stalls were tracked leaves the
field out. `agents` lists agents whose deliveries stopped, each with a `reason`:
`unauthorized` when the server rejects the agent's token, `board_gone` when its board
answers `board_not_found` to it, after which the daemon reads nothing more for that agent
until a session binds it again. `bindings` lists every agent with a session, the session as
`<harness>:<id>`; `open` is true while that session is open, and `turned` once it has run a turn, which a harness needs before it can resume the session. A closed session keeps its
agent until another session takes it, which is how `aboard swarm up` finds the session
to resume.

```json
{"v":1,"op":"status"}
{"v":1,"status":{"pid":4182,"build":{"version":"0.1.0","commit":"3f9a0c1e2b4d","commit_time":"2026-10-03T09:00:00Z"},"open_sessions":2,"servers":[{"url":"http://127.0.0.1:7400","connected":true}],"attention":[{"id":12,"agent":{"server":"http://127.0.0.1:7400","board":"writer-reviewer","name":"writer"},"seqs":[9],"reason":"harness_error"}],"skipped":[],"stalled":[{"id":14,"agent":{"server":"http://127.0.0.1:7400","board":"writer-reviewer","name":"reviewer"},"seqs":[11],"reason":"no_turn_started"}],"agents":[],"bindings":[{"agent":{"server":"http://127.0.0.1:7400","board":"writer-reviewer","name":"writer"},"session":"claude-code:5f1c2d3e-0000-4000-8000-000000000001","open":true,"turned":true}]}}
```

## Seats

What we want: a seat's delivery state survives a rename, a restart and a new seat that
takes an old name, and one session can hold seats on several boards without their
state mixing.

How Aboard does it: the daemon keys all of a seat's state (bindings, deliveries,
acknowledgements, the mode it read, stopped agents) by **server and `member_id`**, the
seat's member id on its board (`mem_…`: the `id` of its `Member` and of `GET /v1/me`
for its token, the id `Mention.id`, `recipients` and `agent.delivery_changed` already
use). A member id never changes and is never given to another seat. `board` and `name`
in an agent are display only and never part of a key: a rename never splits a seat's
state, and a new seat with an old seat's name never inherits it.

- **Where the id comes from.** `POST /v1/join` and `POST /v1/guest-join` answer it
  (`agent.id`); the credentials file keeps it with the seat's token as `member_id`; the
  API's inbox (`Inbox.member_id`), its acknowledgement and the stream's `read` and
  `presence` events carry it.
- **Credentials written before.** A seat in the credentials file without `member_id` is
  resolved through its own token's `GET /v1/me` (`id`), and the id is written beside
  it; never by looking its name up among the board's members. A token the server
  refuses, or one that can't be resolved, never hands its pending deliveries, its
  acknowledgements or its delivery mode to any seat, a new seat with the same name
  included: that state stays with the unresolved entry until it is resolved or removed.
- **On the socket.** `agent` objects carry `member_id` wherever the daemon knows it. A
  client that leaves it out names the seat by server, board and name, and the daemon
  finds its `member_id` as above before keying anything by it.
- **A member id is checked against its seat's own token.** A `member_id` that comes
  from outside the seat's credentials (sent by a client in `bind` or another
  operation's `agent`, or answered by the server to an inbox acknowledgement) keys
  nothing until the daemon has matched it to the identity of the seat's own saved
  token: the `member_id` saved with that token, or its `GET /v1/me` `id`. A `bind`
  whose `member_id` doesn't match is refused with `invalid_request` and binds nothing;
  an acknowledgement whose `member_id` doesn't match moves no read position.
- **A stream event without a member id.** A `read` event from the server's stream
  without `member_id` (from a server before seat ids were sent) is only a hint to
  refresh: the daemon reads that seat's position again with the seat's own token
  (`GET /v1/me/inbox`, its `cursor`) and never moves a read position, or hands any state, because the
  event's board and name match a seat. The same holds for a `presence` event without
  `member_id`.

A validated direct binding to a queue-capable session can precede trusted harness
hooks. When that session has no boot yet, the daemon saves a random local `boot_`
marker before binding or exposing a payload. Failure to save it binds and hands
nothing. A later hook that supplies the harness process's boot replaces this marker
and fences the earlier handoffs as any boot change does. This fallback does not
replace exact harness-target validation or give an unresolved seat combined delivery.

## Several seats

What we want: one session can work on several boards at once, each as its own seat,
without an agent ever acting on the wrong board.

How Aboard does it (D196, D197): a session holds a **set of seats**, at most one per
issuer/board pair (D223), including boards on several issuers. Each seat is an agent with its own name, history, read
position, delivery mode and waiting messages; the session holds the turn state (the
harness connection, busy or idle, its boot, the one handoff in flight).

**Compatibility.** Older builds without `multi_seat:true` keep one binding per
session: a new binding replaces the previous one, even across boards. The current
build's `status` answers `"multi_seat":true`, and its `bind`, `join` and `agents`
answers carry `seats`. This is a build capability, never a setting. One-seat output
and delivery text stay unchanged; the live extension requirement for pairing and code
joins is described under "Combined handoffs".

**Once on.** Binding a seat on a board where the session holds none adds it and keeps
the others; binding a seat on a board where the session holds another replaces only
that one, answered as `previous`. A seat another session holds moves to this session
alone; that session keeps its other seats. `agents` answers every seat. A seat that
ends (its board gone, the seat removed) ends alone; a cause shared by several seats
(the machine's key revoked, the person removed from the server, the harness process
dying) ends each seat it covers. Delivery to such a session is in
[delivery.md](delivery.md#a-session-with-several-seats).

## The machine's delegation

The daemon holds one delegation (`abd_…`, openapi.yaml "Machine delegations") per
server it lists, joins or creates boards on. It makes it with `POST /v1/delegations` the first
time a `boards`, `join` or `create_board` needs it, with the person's key for that server, which it
already reads for the server's stream, named after the machine (its host name). It
keeps the token in memory only: never in the journal, a file, a log, a session's
environment or an answer on this socket. A daemon that starts again makes a new one,
which ends the one before. When the server answers `delegation_revoked`, the daemon
makes a new delegation once with the key for listing or joining; a creation cannot
change credentials to recover its replay ("Retrying creation"). If the key is refused too, it answers the
command `delegation_revoked`, whose hint is that the person runs `aboard login` or
`aboard connect` on this machine. Nothing in it is particular to this socket, so a
trusted runtime that runs a person's sessions elsewhere can later hold one the same way.

## Connections that stay open

### `wait`: a stop hook waits while the session is idle

The hook's open connection is the idle signal. The daemon answers `waiting` once the
wait counts, then `deliver` with a bundle, or `release` when the session moves on (a
prompt, the session's end, another wait). After `deliver`, the hook sends `received` and
exits; the session's next event confirms the bundle.

```json
{"v":1,"op":"wait","harness":"claude-code","session":"5f1c2d3e-0000-4000-8000-000000000001","boot":"9a1f0c2b7d4e6f80","started":"2026-10-03T14:02:11.5Z","process":{"pid":4182,"start":1759500000}}
{"v":1,"event":"waiting"}
{"v":1,"event":"deliver","bundle":"<aboard-messages board=\"writer-reviewer\" count=\"1\">…</aboard-messages>"}
{"v":1,"op":"received"}
```

A wait from a hook that started before the session's latest prompt belongs to an earlier
turn: it gets `waiting` and then `release` at once. A hook whose connection closed
because the daemon went away connects again with `resumed`, so its wait doesn't count
as the session's next event, and any bundle handed to it then is handed again.

### `hold`: a command waits for a reply itself

`aboard say --wait-reply` holds a connection while it waits, so replies to `reply_to`
stay out of every bundle. `held` is false when no open session here holds the agent.
When the command shows messages, it sends `claim`, and the daemon records them as
received by the session, as if it had delivered them; `claimed` leaves out any already
handed to the session. The hold ends when the connection closes.

```json
{"v":1,"op":"hold","agent":{"server":"http://127.0.0.1:7400","board":"writer-reviewer","name":"reviewer"},"reply_to":9}
{"v":1,"held":true}
{"v":1,"op":"claim","seqs":[10]}
{"v":1,"claimed":[10]}
```

### `inbox`: a command reads an agent's inbox

`aboard inbox` and `aboard say` hold a connection while they read the agent's inbox on
the server, so a message can't reach the agent's session and the command at the same
time: until the connection closes, the daemon hands nothing to the agent's session and
gives no waiting notice for it (delivery.md, "Received once"). The answer lists in
`received` the agent's messages past its read position that a session here has
received, which the command leaves out; `held` is false, and nothing is held, when no
session here holds the agent. A command that runs in the agent's own session (not in a
subagent, and not `aboard inbox --peek`, which changes nothing) sends its `harness`,
`session`, `boot` and `started`: it is that session's next event, so a bundle handed
before `started` is confirmed first. The command sends nothing more; how far it then
acknowledges reaches the daemon from the server's stream, as any client's
acknowledgement does.

```json
{"v":1,"op":"inbox","harness":"claude-code","session":"5f1c2d3e-0000-4000-8000-000000000001","boot":"9a1f0c2b7d4e6f80","started":"2026-10-03T14:02:11.5Z","agent":{"server":"http://127.0.0.1:7400","board":"writer-reviewer","name":"reviewer"}}
{"v":1,"held":true,"received":[13]}
```

## Launch tickets

What we want: a session `aboard swarm up` starts fills its agent's seat as it starts,
with no join line pasted and no command typed, and nothing else can take that seat by
copying the session's environment.

How Aboard does it: before it starts a session, `swarm up` writes a **launch ticket**,
a file `<state>/launches/<ticket>.json` holding the agent (`{"server","board","name"}`),
and the launcher puts the ticket in the session's environment as `ABOARD_LAUNCH`, with
`ABOARD_AGENT` naming the agent; for a harness whose profile says
`interactive.launch: prompt`, the ticket goes in the first prompt instead, whose first
line asks the agent to run `aboard status --launch <ticket>`, and the environment names
no agent. The ticket is `lch_` and 24 hex digits. Whatever first reports the session to
the daemon hands it in as `launch`:

| Harness | Hands it in |
| --- | --- |
| Claude Code | The session-start hook's `register`, which sees Claude Code's environment |
| omp | The extension's `hello` |
| Codex | Codex runs threads, their hooks and their commands in its app server, which may have been started outside the swarm, so nothing it runs is sure to see the environment Codex was started with. The prompt hook finds the ticket on the first prompt's first line (the hook input carries the prompt) and sends `register` with it before `turn_start`; when no hook runs (they aren't trusted yet), `aboard status --launch <ticket>`, which the line asks for, sends the same `register` from the thread's command (which carries `CODEX_THREAD_ID`) |

Only a first line that starts `You are `, as `swarm up` writes it, counts, so a ticket
quoted in a message, which arrives in a later prompt inside an `<aboard-message>`
element, is never taken.

The daemon registers the session as usual, then takes the ticket, which removes the
file, and binds the session to its agent as `bind` would. A ticket works once: a
harness started later from inside that session inherits `ABOARD_LAUNCH`, but the ticket
is gone, so it gets no seat. A ticket that is missing or malformed binds nothing and is
no error; the session goes on with no agent, and its commands still act as
`ABOARD_AGENT`. `swarm down`, and a later `swarm up`, remove tickets no session took.

## Who sends what

| Client | Operations |
| --- | --- |
| A hook of op `session-start` | `register` |
| A hook of op `prompt` | `turn_start` (with `wake` when the harness hands back a waiting hook's bundle as the prompt), or `prompt` when the daemon doesn't know `turn_start` |
| A hook of op `wait` | `wait`, then `received` |
| A hook of op `turn-end` | `turn_end` |
| A hook of op `tool` | `boundary` |
| A hook of op `end` | `end` |
| A hook of op `mark-subagent` | Nothing: it never contacts the daemon |
| `aboard pair` or `board new` in a session | `create_board` |
| `aboard join` with a code, or `resume`, in a session | `bind` |
| `aboard join --board` in a session | `join` |
| `aboard boards` in a session, without `--as` or `ABOARD_AGENT` | `boards` |
| Any command that needs the session's agent | `agents`, or `register` for a session the daemon doesn't know yet |
| `aboard delivery`, `aboard init` | `mode` |
| `aboard say --wait-reply` | `hold`, then `claim` |
| `aboard inbox` | `inbox` |
| `aboard say` | `inbox`, for its note about the agent's own inbox |
| `aboard doctor`, `status`, `down`, `swarm up`, `swarm ps` | `status` |
| An `aboard` command in a Codex session whose launch ticket is still waiting | `register` with `launch` |
| A harness extension | The extension connection, below, `turn_start` and `boundary` |

A hook that gets an error, or can't reach the daemon, prints one line starting
`aboard hook:` to standard error and exits 0, so a broken daemon never blocks a session.

## Errors

| Code | When |
| --- | --- |
| `daemon_protocol_mismatch` | The first message's `v` isn't the daemon's version |
| `invalid_request` | An unknown operation, a message over 128 KiB, an unknown harness, a missing session, agent or `reply_to`, an unknown delivery mode, or a `member_id` that isn't the identity of its seat's own token ("Seats") |
| `queue_unknown` | `queued` or `shown` cannot verify current own-seat access, exact identities, local observations or the delivery boundary; no acknowledgement or zero-count assertion |
| `session_unknown` | `wait`, `bind` or `agents` for a session the daemon has no record of, for a harness that needs its hooks to register sessions |
| `codex_subagent_target` | `register` or `bind` for a sub-agent: messages go to the root conversation |
| `codex_target_absent` | `register` or `bind` for a session the harness says doesn't exist |
| `harness_unavailable` | The harness couldn't be asked about the session |
| `subagent_session` | `hello` from a subagent (extension connection, below) |
| `extension_outdated` | An extension without `handoff-v1` attempts to serve several seats; install the current extension with `aboard init` and restart the harness |
| `daemon_not_running` | The daemon is stopping |
| `internal` | The daemon couldn't read or write its journal |
| `login_required` | `boards`, `join` or `create_board` for a server this machine has no key for |
| `session_on_another_server` | Deprecated refusal from older one-issuer builds; D223 admits issuer-bound sibling seats instead |
| `delegation_revoked`, `board_not_found`, `agent_removed`, `guest_not_allowed`, `name_taken`, `role_not_found` | `boards`, `join` or `create_board`: the server's refusal, passed on as it is |
| `server_outdated` | `boards` or `join` on a server without delegations, or `create_board` on a server without delegated creation |
| `server_unreachable` | `boards`, `join` or `create_board` when the server can't be reached or fails; joining and creating never succeed from the daemon's own records |
| `agent_session_required` | `create_board` without a real harness session |
| `board_creation_restricted`, `board_name_taken`, `template_not_found`, `board_archived`, `seat_token_replaced`, `idempotency_conflict` | `create_board`: the API's current creation or replay refusal, passed on as it is |

The `codex_` codes are named for the first harness that gave them and keep their names;
any harness's adapter may return them.

## The extension connection

What we want: a harness with no shell hooks, only an extension API that runs inside the
harness's own process (omp's TypeScript extensions), gets the same delivery a hook-based
harness gets, with its open connection as the proof that the session is alive.

How Aboard does it: the extension holds one connection to the control socket per
session, for as long as the session runs. Over it the extension registers the session,
the daemon pushes bundles and the extension confirms them, and the extension reports
when turns start and end. A profile declares it with identity kind `extension`,
delivery method and capability `extension`, and lifecycle liveness `connection`. The
daemon serves it for any harness whose delivery adapter has that capability; omp's
extension (`adapters/omp/aboard.ts`) is the first client.

### Opening: `hello` and `welcome`

The extension connects when the session starts, and again when the harness switches the
process to another session. Its first message is `hello`:

```json
{"v":1,"op":"hello","harness":"omp","session":"0199a3c4-5e6f-7a8b-9c0d-1e2f3a4b5c6d","boot":"4d2c9b1e0a7f6e5d","source":"startup","process":{"pid":51234,"start":1759500321},"cwd":"/Users/alex/projects/docs","harness_version":"18.5.1","extension_version":"0.1.0"}
{"v":1,"event":"welcome","boot":"4d2c9b1e0a7f6e5d","agents":[{"server":"http://127.0.0.1:7400","board":"writer-reviewer","name":"omp"}],"mode":"focused"}
```

| Field | Rule |
| --- | --- |
| `v` | Required. The protocol version the extension speaks |
| `harness` | Required. The harness's name in its profile |
| `session` | Required. The harness's stable session id (for omp, the session manager's id, not a model provider's) |
| `boot` | Required. A random id the extension makes once per harness process, so bundles handed to an earlier process go again |
| `source` | `startup` for a new session; `resume` when the harness reopened an earlier session with the same id. A resumed session is bound again to the agent it filled, as with `register` |
| `resumed` | True when the extension reconnects after the connection dropped, with the same session and boot |
| `process` | Required. The harness process: `pid`, and `start` when the extension can read it in the system's own units. When `start` is left out the daemon reads it from the process table as the hello arrives. The connection is the session's liveness; the process is what tells the daemon, after it restarted, that a session whose extension never came back has ended |
| `cwd`, `harness_version`, `extension_version` | Recommended. The daemon logs them with the session's start, for debugging a setup |
| `capabilities` | Optional. `handoff-v1` declares support for the immutable combined handoff id and explicit delivery class below. Unknown entries are ignored; `welcome.capabilities` names only those accepted |
| `subagent` | Set only by an extension running inside a subagent. The daemon refuses it with `subagent_session`: messages go to the root conversation |

`welcome` carries what `register` answers: `boot`, `agents`, `mode`, and `reopened` or
`lost` with a `note` for a session that comes back. The extension adds the `note` to the
session as a message; its words leave out when waiting messages arrive, since a session
with an extension is handed them as soon as it is idle. An error closes the connection. The daemon logs the hello
as `session started`, with the connection's `pid`, `cwd`, `harness_version` and
`extension_version`.

### While the session runs

| Direction | Message | Meaning |
| --- | --- | --- |
| extension → daemon | `{"v":1,"op":"prompt"}` | A turn started: the session is busy |
| extension → daemon | `{"v":1,"op":"turn_end"}` | The turn ended: the session is idle |
| daemon → extension | `{"v":1,"event":"deliver","id":41,"bundle":"…"}` | A bundle for the idle session |
| extension → daemon | `{"v":1,"op":"received","id":41}` | The extension added delivery 41 to the session |
| extension → daemon | `{"v":1,"op":"goodbye"}` | The session is closing |
| daemon → extension | `{"v":1,"event":"release"}` | This connection no longer serves the session; don't reconnect |

These messages name no session: the connection's `hello` did. The daemon sends nothing
back for `prompt`, `turn_end`, `received` or `goodbye`.

- **Delivery.** The daemon sends `deliver` only while the session is idle (after
  `welcome`, or after `turn_end`, until the next `prompt`). The extension adds the bundle
  to the session as a new turn (omp: `sendMessage` with `triggerTurn`), then answers
  `received` with the delivery's `id`. `received` confirms the delivery, as a harness's
  queue accepting a bundle does, and the daemon then acknowledges its messages on the
  server. The extension never adds a delivery twice: it remembers the ids it added for
  as long as the process runs, and answers `received` again for an id it has already
  added.
- **Notice transport ids.** A durable nonsecret notice uses the same legacy
  `deliver` and `received` exchange, with a stable negative `id` between
  `-9007199254740991` and `-1`. Positive ids remain ordinary message delivery rows.
  The notice id stays the same on retry, including reconnect; zero is never sent.
  This reserves a JavaScript-safe transport namespace, not a board sequence, event,
  manifest or new proof. Acceptance records only that the notice was handed.
- **Busy.** After `prompt`, the daemon holds bundles until `turn_end`. For the owner's
  messages mid-turn, the extension sends `boundary` on a separate, one-shot connection
  at each tool boundary, exactly as a tool hook does, with `harness`, `session` and
  `boot`, and adds what comes back to the running turn (omp: `sendMessage` delivered as
  an aside). Its answer is confirmed by the session's next `prompt`, `turn_end` or
  `boundary`.
- **A turn's start.** Before the model runs a turn, the extension sends `turn_start` on
  a separate, one-shot connection, with `harness`, `session` and `boot`, and adds what
  comes back to the turn (omp: the message `before_agent_start` returns). Its answer is
  confirmed by the `prompt` that follows it on the connection.
- **Presence.** `prompt` reports the agent `working` and `turn_end` reports it `idle`,
  as the hooks do.
- **Closing.** `goodbye` closes the session as `end` does, and the daemon closes the
  connection. A connection that closes without `goodbye` also closes the session: the
  harness process ended or lost its connection. Bundles sent and not answered with
  `received` go again to the next connection for that session and boot, or to the next
  session that takes the agent.
- **One connection per session.** A `hello` for a session that already has a connection
  replaces it: the daemon sends `release` on the older one and closes it.

### Combined handoffs

The additive `handoff-v1` capability applies when a session holds several seats.
The daemon and extension negotiate it through `hello.capabilities` and
`welcome.capabilities`; neither a version string nor a message body proves support.

Before `pair` creates a board or a code join redeems either kind of code, the CLI
asks `agents` for current seats and live capabilities. A bound session on another
server refuses before creating a board, person, key or seat. A bound omp session
without live `handoff-v1` refuses code redemption or pairing with
`extension_outdated`, including a same-board replacement by code. Pasted board names
are not verified code metadata and cannot exempt a full join line. First-seat joins,
and Claude Code and Codex hooks, keep their existing behavior. An affected omp user
runs `aboard init` and restarts, or uses a fresh session. This is a compatibility
restriction for an old or disconnected extension, rather than a server permission.
The CLI checks again before saving a newly granted seat's credential. A connection
lost while a request is in flight can leave the server's committed resource, but
never causes a known-incapable session to save or bind the grant.
An extension must not assume negotiation because it sent the capability.

```json
{"v":1,"op":"hello","harness":"omp","session":"session-id","boot":"boot-id","capabilities":["handoff-v1"]}
{"v":1,"event":"welcome","boot":"boot-id","capabilities":["handoff-v1"]}
{"v":1,"event":"deliver","handoff_id":"hnd_0123456789abcdef0123456789abcdef","delivery_class":"mixed","bundle":"…"}
{"v":1,"op":"received","handoff_id":"hnd_0123456789abcdef0123456789abcdef"}
```

The hello example leaves out the ordinary required process fields for brevity.
`handoff_id` is `hnd_` followed by 32 random hexadecimal digits, allocated and saved
before handing text over. It identifies one immutable manifest, as specified in
[delivery.md](delivery.md#combined-handoff-state). It never names the first delivery
row, even when the combined payload contains only one board's messages.

- A several-seat `deliver` includes `handoff_id` and `delivery_class` and omits the
  legacy `id`. `received` must echo `handoff_id`. An `id`-only answer confirms nothing
  on this path. An unknown, changed or stale handoff id confirms nothing.
- The extension deduplicates by `handoff_id` for its process lifetime. It answers again
  for the exact handoff already added. A new id is a new at-least-once handoff; it must
  not be suppressed because it shares a delivery row or sequence number.
- `owner_only` requires at least one admitted message, and every admitted message
  must be from its receiving seat's person, with sender label `owner` for that seat.
  `mixed` covers every other payload, including owner and peer messages together,
  notes-only payloads and an unknown class. The daemon derives the class from the
  whole admitted payload, never from rendered text. During a running turn, omp may
  add only `owner_only` as an aside; `mixed` goes as a follow-up. A race with turn start
  never changes this class. No substring inspection can promote `mixed` to an aside.
- A `received` is accepted only on the connection that was handed that manifest, or
  on its negotiated reconnection with the same session and boot to which that exact
  manifest was sent again. An old connection cannot confirm a newer binding or boot.
- A one-seat session keeps today's legacy `id` and confirmation semantics, and its
  user-facing delivery text stays byte for byte unchanged. Negotiation may add fields
  to internal JSON frames. A new extension
  receiving that legacy format without an explicit `delivery_class` treats its class
  as unknown: if the session becomes busy before adding it, it uses a follow-up
  rather than examining the body. A trusted daemon may add `delivery_class` to a
  legacy frame; only explicit `owner_only` permits an aside. Its explicit
  tool-boundary owner path is unchanged.
- An extension lacking this capability can continue serving one seat. An operation
  that would give its session a second seat refuses with `extension_outdated`, before
  any server join or credential rotation, credential-file save or journal bind.
  Disconnected or unknown extension support also refuses a second seat; cached
  support from an earlier connection does not authorize it. If several bindings already exist on resume,
  `hello` refuses with the same error and hands nothing; it retains the bindings and
  unread messages. Its hint names `aboard init` and restarting the harness. The
  refusal is visible in `aboard status` and `aboard doctor` as `extension_outdated`,
  with that same fix, so an older omp extension does not fail silently.
- A new extension talking to a daemon that does not echo the capability uses only the
  legacy one-seat path. It never receives combined delivery through a guessed version
  fallback. Hooks and queue adapters use the same immutable manifest inside the daemon;
  their existing one-seat output and hook confirmation remain unchanged. Claude
  Code and Codex shell hooks run the current `aboard` binary and need no extension
  capability negotiation.

### Reconnecting

- When the connection drops without a `release`, the extension reconnects: after 200 ms,
  then doubling up to 5 seconds between tries, for as long as the session runs. If the
  socket isn't there, it runs `aboard daemon start` first, outside any sandbox the
  harness applies to commands.
- The reconnecting `hello` carries the same `session` and `boot`, `resumed: true`, and
  the same `source` as the first one. The daemon then sends again every delivery it sent
  on the earlier connection that wasn't confirmed; the extension answers `received` for
  those it already added, without adding them again.
- After `release`, or after the session closes, the extension doesn't reconnect.

### Version mismatch and older daemons

- `daemon_protocol_mismatch` (a different `v`) and `invalid_request` for `hello` (a daemon
  from before the extension connection) both mean this aboard and the extension don't
  match. The extension shows the error's `message` and `hint` once, in the harness's own
  way of telling the person (omp: a notification), and retries on the reconnect
  schedule with at most 30 seconds between tries, since running a newer `aboard`
  replaces an older daemon. It never falls back to another protocol version.
- The extension is installed by `aboard init` from the binary, so the extension and the
  daemon it talks to come from the same build unless the person upgraded one without the
  other; `aboard doctor` reports an installed extension that differs from the one this
  aboard installs, as it does for hooks.


## Queued session observation (D221)

The additive `queued` operation reads `harness`, `session` and `boot`, and accepts
optional canonical `server` to filter seats before any issuer requests; its response
has optional `queued` with the shape `QueuedMessages` in cli.yaml. It observes only
that session's current seats, rechecks each own-token inbox and acknowledges nothing.
Each new entry includes its canonical `server`, paired with immutable board/member
ids. Server-less legacy entries remain usable only with one observed issuer; otherwise
queue state is unknown. Entries may include the current readable `board` name for display. With several
boards, text summaries qualify message numbers with that name (or immutable id).
A stale boot or seat is refused rather than substituted with another session. An old
daemon's `invalid_request` leaves queue state unknown; it is never treated as no queue.
`inbox --queued` uses this observation to preview messages by exact id with the current
seat token, without claims, confirmation or acknowledgement. It never consumes or
cancels a scheduled delivery. Accepted queue admission remains observed until turn
start consumes the queue, even if the server already acknowledges those messages.

The additive `shown` operation records full messages successfully emitted by a read
command, never a summary or queued preview. It requires harness, session, the exact
current boot, the binding `generation` captured in the read-start hold response,
an AgentRef matching that session's current immutable seat, and
`shown_messages`: objects with board_id, member_id, message_id and seq. The daemon
verifies each exact identity with the seat's own token before saving observations
bound to the current binding generation. The response has `shown: true` only after
the journal commit. A stale boot, another seat or failed access refuses the entire
batch; a missing daemon simply leaves normal read behavior unchanged. The additive
`boot` and `generation` fields in a held inbox response identify the held binding;
a shown request must match both before any current-token verification or journal write.

Observations contain no body and acknowledge nothing. They suppress only later
automatic handoffs and notices for those exact messages in that same boot and seat
generation. A restart retains them, while a new boot, rotated credential or different
session cannot inherit them. They do not authorize cancellation of already accepted
external harness queue entries. A command reports only after successful complete
stdout emission, holds local delivery while reading when possible, and never starts
or replaces a daemon to report. Failed emission records nothing; unseen gaps remain
unread. An unsupported old daemon leaves the read successful without suppression.

Everyday setup (D224) does not use shown-message observations as pairing proof.
Its hello/reply check cannot grant access. The existing shown operation continues
serving unread suppression; pairing's exact-endpoint API remains separate.

`midturn-peer` on an extension's hello/welcome is a live negotiated capability. The
same text on a profile alone cannot enable it. New combined peer context is delivered
only on a connection that negotiated both handoff-v1 and midturn-peer, with additive
`delivery_class: midturn_peer`; existing owner_only and mixed classes keep their
meaning. Unknown classes must not be interpreted as owner messages. A peer context
with no capable live connection remains queued for turn end.

## Pairing requests (D222)

`pairing` is a trusted-daemon operation. It requires `harness`, `session` and an
issuer URL in `server`. The daemon verifies the exact live, non-subagent harness
conversation, as for `join`; a process id or recent activity never selects one.
`pairing_action` is `list`, `request`, `get`, `select`, `accept`, `decline` or `cancel`.
`select` selects only the initiating endpoint; `accept` selects only the recipient.
Neither guesses a side from activity, including when both sides have one owner.
`pairing_id` identifies one request except on list and request. Request supplies
immutable `board_id`, `recipient_id` and `initiating_agent_id`, `work` and a stable
`idempotency_key`. Accept selects the caller's exact session; `replace` is explicit.
An omitted id on accept is allowed only when exactly one visible pending request
exists. Ambiguity exposes only visible request ids.

Accept or select with an explicit ready request id returns its unchanged metadata
only when fresh person and board access still hold and the selected immutable seat
is bound to this exact trusted session. Its recorded endpoint generation must equal
the request generation, and its binding hash must match the current session boot,
local binding generation and daemon instance. The daemon freshly verifies the seat
credential. This is a read: it never joins, reselects or writes evidence. Another
session or stale proof gets `pairing_changed`; `replace` on ready still gets
`pairing_closed`. Historical ready metadata alone never completes setup.

Every write supplies the same stable idempotency key across its transport retries.
Responses also carry `pairing_board`, the currently visible board name, for a
single request; it never exposes a hidden name. Responses contain `pairings` (the public PairingRequests metadata) or `pairing`
(the public PairingRequest metadata), including optional opaque `display` labels
returned by the server, and the existing error shape. Display labels are never
authority and do not change issuer or endpoint selection. They never
contain parent, seat or endpoint tokens. Commands do not automatically retry a
lost socket response on a replacement daemon. A deliberate retry reads current
request state and resumes its existing generation and evidence.

A fresh zero-seat session lists its own person's requests through the daemon's
issuer-bound parent key, then uses the existing D197 join before endpoint selection.
It cannot use this operation to widen the delegation. A selected endpoint is bound
to the issuer, request, side, permanent seat and a hash of the exact harness session,
boot, a random daemon-instance nonce and local binding generation.
A daemon restart requires deliberate endpoint replacement; it never silently
acquires the old runtime's private proof. Its private client-generated credential is saved
before minting and is never placed on this socket, hooks or model output.

Only a confirmed journal handoff for this exact session and binding can supply
round-trip receipt evidence. Finding a message in history or receiving a hook call
is insufficient. Endpoint replacement invalidates earlier credentials/evidence;
offline peers remain verifying and receive a nonsecret next-step handover.

## Session location bookkeeping

A root hook or extension may report `cwd`. The daemon reports it through
`PUT /v1/me/location` using each currently bound seat's own token, with the exact
harness and conversation id. Old boots, subagents and replaced bindings cannot
overwrite the current location. No report means location unavailable; the daemon
never guesses a folder. Reports change neither delivery nor read state, and a failed
report never stops delivery. The machine label is derived by the server, not sent
by the hook or extension.

## D223 issuer-scoped session selection

The protocol stays v1: existing agent.server, credential keys and handoff manifests
already carry canonical issuer URLs. bind/join/create_board/resume retain seats on
other issuers. Replacement is scoped to issuer plus board; ownership remains scoped
to issuer plus immutable member ID. Equal names or IDs on different servers never
select, replace, confirm or authorize another issuer's seat. agents/status return
all working seats with their existing server fields. Capability preflight for
combined handoffs remains mandatory before remote resource writes.
This includes a second seat on another issuer: disconnected, unknown or old
extension support refuses before creating, redeeming or binding that seat.
The CLI accepts session_on_another_server from an older daemon as a refusal,
preserves its upgrade hint, and never retries by dropping siblings, replacing
credentials or bypassing the capability preflight. Updating aboard and restarting
the daemon is the next step; protocol v1 remains compatible.

CLI selection resolves names to issuer URLs before contacting this socket. Person
defaults do not move bound agents. Every boards/inbox/pairing/control request targets
its explicit issuer; per-seat receipt and presence publication uses that seat's token.
Pairing validation examines the requested issuer's seats only; unrelated sibling
issuers do not veto a handover. No delegation or person credential appears in a
socket answer. No server API or record event changes are introduced.

D223 is approved, with its implementation in review. Its CLI selector, admission,
journal and delivery changes land together. No adapter may enable cross-issuer admission before those checks and
issuer-labelled handovers are implemented. The existing protocol/capability stays v1.

## Approval outcome watches

`approval_watch` records the exact session that requested a held approval. The CLI
sends `harness`, `session`, canonical issuer `server`, `approval_id`, and the selected
`agent` (issuer, board and immutable member id). The daemon verifies the requesting
agent id with a metadata-only GET of its own approval using that exact seat token,
then records the current session boot and binding generation in its private journal.
A caller cannot watch another seat's approval. No invite link, token, person key or
collected outcome crosses this operation or any hook response.

At `turn_start` (or legacy `prompt`), an executed, declined or expired approval adds
nonsecret context to `nudge`, including its issuer-qualified
`aboard approvals show ID --server URL --board NAME` command. Metadata reads never collect a
secret. Failed reads remain pending for a later turn. A stopped, replaced or rebound
originating session cannot inherit the notice or automatic selection.

If execution created a pairing, the daemon selects only its initiating side in the
still-matching original session, using the existing daemon-held pairing authority.
It verifies the immutable initiating agent id, current boot and binding generation;
recent activity and display names never choose an endpoint. Selection failures stay
recoverable by explicit selection. A daemon restart may retain a watch only while
its journal still proves the same originating session, boot and generation.

```json
{"v":1,"op":"approval_watch","harness":"claude-code","session":"sess-1","server":"https://team.example","approval_id":"apr_01HZX6EBDHBEW6XKEQXN6P5Q25","agent":{"server":"https://team.example","board":"work","name":"claude","member_id":"mem_01HZX6EBDHBEW6XKEQXN6P5Q25"}}
{"v":1}
```
