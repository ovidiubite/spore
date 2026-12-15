# Claude accounts

Run a coordinator, or new workers, under a different Claude
subscription. A Claude account is a Claude Code config dir: Claude
Code reads its login from `$CLAUDE_CONFIG_DIR` (default `~/.claude`).
Spore keeps a host-global registry of name -> config dir and sets
`CLAUDE_CONFIG_DIR` on the panes it spawns.

## Setup

```
spore account add work
CLAUDE_CONFIG_DIR=~/.claude-accounts/work claude auth login   # interactive, once
spore account ls
```

`account add` prints the exact sign-in command. `account ls` prints
one line per account: name, `signed-in` or `signed-out`, the account
email when known, the config dir. The built-in `default` account is
`~/.claude` with `CLAUDE_CONFIG_DIR` unset; it needs no registration.

Rerun `spore account add <name>` after adding an entry to `~/.claude`
(for example a first `agents/` dir): it links what is new and leaves
the rest alone.

## Switching

| What | Command |
| --- | --- |
| Coordinator, from an operator shell | `spore coordinator swap --account work` |
| Coordinator, from inside its pane | `/select-account [work]` |
| Current coordinator account | `spore coordinator accounts` |
| New workers of this project | `spore fleet worker-account work` |
| One task | `account: work` in its frontmatter |

`coordinator swap --account` follows the driver swap: flush
`state.md`, set the session env (`SPORE_COORDINATOR_ACCOUNT`,
`CLAUDE_CONFIG_DIR`), write `account` into the host-side override
(`<state dir>/<project>/coordinator/driver.toml`), respawn the pane.
It combines with `--to claude` and `--model`; on its own it keeps the
running driver and model. `--account default` goes back to
`~/.claude`. A later `--to`/`--model` swap without `--account` keeps
the account; `--to codex` drops it.

Worker resolution order, for claude workers and roles: the task's
`account:` frontmatter, then `[fleet.workers] account` in the host
overlay (`<state dir>/<project>/workers.toml`), then `default`.
spore.toml never carries an account: accounts are host-specific.

## Files

- Registry: `$XDG_STATE_HOME/spore/accounts.toml` (else
  `~/.local/state/spore/accounts.toml`), `[accounts]` table of
  `name = "/abs/config/dir"`. Shared by every project on the host.
- Account dirs: `~/.claude-accounts/<name>`, mode 0700. Unrelated to
  `~/.local/state/claude-accounts`, the budget monitor's credential
  snapshot store.

## Shared vs per-account

Each account dir links these `~/.claude` entries, when they exist, to
the `~/.claude/<entry>` path (not its target, so a home-manager
symlink into `/nix/store` keeps following rebuilds):

- `projects/` (auto-memory and transcripts)
- `settings.json`, `CLAUDE.md`
- `skills/`, `plugins/`, `agents/`, `commands/`

Everything else is per-account. The login lives in two files, checked
against Claude Code 2.1.296 on Linux:

- `.credentials.json` holds the OAuth tokens (`claudeAiOauth`, plus
  `mcpOAuth` for MCP servers). With only this file linked into an
  empty config dir, `claude auth status` reports `loggedIn: true`.
- `.claude.json` holds the account identity (`oauthAccount`: email,
  org) and onboarding and per-project trust state. Under
  `CLAUDE_CONFIG_DIR` it lives at `<dir>/.claude.json`; for the
  default account it is `~/.claude.json`.

Neither is ever linked. So each account signs in to claude.ai MCP
connectors on its own, and its first run repeats onboarding. History,
sessions, and file history are per-account too.

Spore paths that read the config dir follow `CLAUDE_CONFIG_DIR`: the
budget monitor's credentials and transcript root, the fallback
transcript lookup, worker session verification, and the Codex
memory-dir hook.

## Limits

- Manual only. Nothing switches accounts on its own; spore has no
  quota awareness across accounts.
- The budget monitor keeps one state file per host, so a swapped
  coordinator's `/usage` readings overwrite the other account's.
- Running workers keep their account until they respawn.
  `worker-account` affects spawns after it.
- Claude only. `--account` with a codex target is refused; codex
  accounts are out of scope.
- An unregistered account name fails the spawn or swap loudly rather
  than falling back to `default`.
