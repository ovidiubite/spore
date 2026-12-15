---
name: select-account
description: Swap the Claude account the coordinator runs under, from inside the coordinator session. Invoke when the operator runs `/select-account` (Claude Code) or mentions the select-account skill, optionally with an account name (`/select-account work`). With no argument, prompts with the registered accounts. Flushes state.md, then replaces this pane with the same agent signed in as the chosen account.
---

# select-account

Swap the running coordinator to another Claude account (another
subscription) without leaving the session. `spore coordinator swap
--account` does the work; this skill picks the account, flushes
`state.md`, and runs the swap with `--no-wrap` (the pane cannot answer
its own inbox wrap request). Driver and model stay as they are.

## 1. Guard

Run `printenv SPORE_TASK_SLUG`. Unless it prints exactly
`coordinator`, stop and tell the operator: only the coordinator
swaps; workers do not. Do nothing else.

Run `printenv SPORE_COORDINATOR_PROVIDER`. If it prints `codex`, stop
and tell the operator: accounts are Claude-only; swap to claude first
(`/select-agent claude`).

This skill never changes the account new workers run under. When the
operator asks for that, run `spore fleet worker-account <name>`
instead (host-side, never written into the project).

## 2. Pick the account

Run `spore coordinator accounts`. Each line is tab-separated:

```
default	current	<email, when known>
work	signed-in	<email>
side	signed-out
```

Status is `current` (this pane's account), `signed-in`, or
`signed-out`. Never swap to a `signed-out` account: tell the operator
to sign it in first with the command `spore account ls` names
(`CLAUDE_CONFIG_DIR=<dir> claude auth login`, interactive). When only
`default` is listed, say no other account is registered
(`spore account add <name>`) and stop.

- **Argument given** (`work`): skip the prompt. If it is not listed,
  or is `signed-out`, say so and stop.
- **No argument**: ask the operator. Offer every `signed-in` account
  plus the current one marked "(current)", with its email.
  - If your harness has a structured question tool (Claude Code:
    `AskUserQuestion`), use it: one question, the accounts as options.
  - Otherwise print a numbered list in chat and end the turn. Resume
    on the reply.

Picking the current account is a no-op: say so and stop.

## 3. Flush state.md

The coordinator's state file is `$SPORE_PROJECT_ROOT/state.md`.
Rewrite it per the wrap-up protocol, section by section (overwrite
each section; do not append a transcript):

- Header timestamp: now, ISO 8601 UTC.
- Active objective: what the incoming session should do first. Open
  it with one line noting the swap, e.g. `Swapped from account
  default to work at <ISO> via select-account; resume below.`
- Active tasks, open operator questions, recent events: current as of
  this turn. Name in-flight work, pending decisions, and next steps
  explicitly; the incoming session has no transcript.

Re-read the file once to confirm the write landed. Remember the
swap line you wrote: step 4 reverts it if the swap fails.

## 4. Swap

Single-quote the account name. The leading guard aborts when
`TMUX_PANE` is unset; keep it outside the `$(...)`.

```
: "${TMUX_PANE:?not in a tmux pane}" &&
  spore coordinator swap --account '<name>' --no-wrap \
    --session "$(tmux display-message -p -t "$TMUX_PANE" '#S')"
```

On success the pane is respawned and this session ends mid-command;
nothing after it runs, so say what you are about to do before running
it. If the command returns, it failed:

1. Revert the swap note in `state.md`: remove the `Swapped from ...`
   line. Leave the rest of the flush in place.
2. Relay the command's stderr to the operator verbatim.
3. Stop. Do not retry with `--force`.
