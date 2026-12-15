package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/versality/spore/internal/fleet"
)

const coordinatorSwapUsage = `spore coordinator swap - respawn the coordinator under another driver or account

Usage:
  spore coordinator swap [--to claude|codex] [--model M] [--account NAME]
                         [--project NAME] [--session NAME] [--no-wrap]
                         [--force] [--wrap-timeout D]

Steps: ask the live coordinator (through its inbox) to flush state.md
and wait for the write; set SPORE_COORDINATOR_PROVIDER/MODEL in the
tmux session env (plus SPORE_COORDINATOR_ACCOUNT and CLAUDE_CONFIG_DIR);
set [coordinator] driver/model/account in the host-side
override (<state dir>/coordinator/driver.toml, which beats spore.toml;
the project tree is never written); respawn the session's first pane. A failed step undoes the earlier
ones. The agent is SPORE_COORDINATOR_AGENT from the session env, then
the tmux global env, then the driver's own binary; the caller's env
is ignored.

Without --model, a driver change clears the model and a same-driver
swap keeps it. Without --account, a claude target keeps the running
Claude account and a codex target drops it. --account needs a claude
target (codex accounts are not supported); "default" is ~/.claude.
Register accounts with spore account add.

From an operator shell: run in the project tree, or pass --project.
A coordinator found through [coordinator] external_session_pattern
runs under a non-kernel session name: pass it with --session.
From inside the coordinator pane: flush state.md yourself, then run
with --no-wrap; the pane (and this command) is replaced.

Flags:
  --to D            new driver: claude or codex (default: the running one)
  --model M         model for the new driver
  --account NAME    Claude account to run under (spore account ls)
  --project NAME    target spore/NAME/coordinator (default: cwd project)
  --session NAME    target tmux session (overrides --project)
  --no-wrap         skip the state.md flush request
  --force           swap even if state.md did not advance in time
  --wrap-timeout D  how long to wait for state.md (default 5m)
`

func runCoordinatorSwap(args []string) int {
	fs := flag.NewFlagSet("coordinator swap", flag.ContinueOnError)
	to := fs.String("to", "", "")
	model := fs.String("model", "", "")
	acct := fs.String("account", "", "")
	project := fs.String("project", "", "")
	session := fs.String("session", "", "")
	noWrap := fs.Bool("no-wrap", false, "")
	force := fs.Bool("force", false, "")
	wrapTimeout := fs.Duration("wrap-timeout", 5*time.Minute, "")
	help := fs.Bool("h", false, "")
	helpLong := fs.Bool("help", false, "")
	fs.SetOutput(io.Discard)
	if err := fs.Parse(reorderFlagsFirst(fs, args)); err != nil {
		fmt.Fprintln(os.Stderr, "spore coordinator swap:", err)
		return 2
	}
	if *help || *helpLong {
		fmt.Print(coordinatorSwapUsage)
		return 0
	}
	modelSet, acctSet := false, false
	fs.Visit(func(f *flag.Flag) {
		modelSet = modelSet || f.Name == "model"
		acctSet = acctSet || f.Name == "account"
	})
	if fs.NArg() != 0 || (*to == "" && !acctSet) {
		fmt.Fprint(os.Stderr, coordinatorSwapUsage)
		return 2
	}

	target := *session
	switch {
	case target != "":
	case *project != "":
		target = fmt.Sprintf("spore/%s/%s", *project, fleet.CoordinatorSlug)
	default:
		root, err := os.Getwd()
		if err != nil {
			fmt.Fprintln(os.Stderr, "spore coordinator swap:", err)
			return 1
		}
		target = fleet.CoordinatorSessionName(root)
	}

	res, err := fleet.SwapCoordinator(fleet.SwapSpec{
		Session:     target,
		To:          *to,
		Model:       *model,
		ModelSet:    modelSet,
		Account:     *acct,
		AccountSet:  acctSet,
		Wrap:        !*noWrap,
		Force:       *force,
		WrapTimeout: *wrapTimeout,
		WrapSettle:  10 * time.Second,
		Log:         func(s string) { fmt.Fprintln(os.Stderr, s) },
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "spore coordinator swap:", err)
		if errors.Is(err, fleet.ErrWrapTimeout) {
			fmt.Fprintln(os.Stderr, "  the driver override and the pane are untouched; rerun with --force or --no-wrap")
		}
		return 1
	}
	fmt.Printf("coordinator: swapped %s to %s, account %s (pane %s)\n", target, res.Config.Driver, accountName(res.Config.Account), res.Pane)
	return 0
}
