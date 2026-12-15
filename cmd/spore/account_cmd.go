package main

import (
	"fmt"
	"io"
	"os"

	"github.com/versality/spore/internal/account"
)

const accountUsage = `spore account - manage the Claude accounts coordinators and workers run under

Usage:
  spore account add <name>
  spore account ls

A Claude account is a Claude Code config dir (CLAUDE_CONFIG_DIR). The
registry is host-global: <state dir>/spore/accounts.toml. The built-in
"default" account leaves CLAUDE_CONFIG_DIR unset (~/.claude).

Subcommands:
  add <name>  Create ~/.claude-accounts/<name>, link the shared entries
              of ~/.claude into it (projects, settings.json, CLAUDE.md,
              skills, plugins, agents, commands; never the login), and
              register it. Prints the command that signs it in.
              Rerun to link entries that appeared in ~/.claude since.
  ls          One line per account: name, signed-in or signed-out,
              email (when known), config dir.

Switch accounts with spore coordinator swap --account <name> and
spore fleet worker-account <name>. See docs/accounts.md.
`

func runAccount(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, accountUsage)
		return 2
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Print(accountUsage)
		return 0
	case "add":
		if len(args) != 2 {
			fmt.Fprint(os.Stderr, accountUsage)
			return 2
		}
		res, err := account.Add(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "spore account add:", err)
			return 1
		}
		writeAccountAdd(os.Stdout, args[1], res)
		return 0
	case "ls":
		if len(args) != 1 {
			fmt.Fprint(os.Stderr, accountUsage)
			return 2
		}
		reg, err := account.Load()
		if err != nil {
			fmt.Fprintln(os.Stderr, "spore account ls:", err)
			return 1
		}
		writeAccountList(os.Stdout, reg)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "spore account: unknown subcommand %q\n\n%s", args[0], accountUsage)
		return 2
	}
}

func writeAccountAdd(w io.Writer, name string, res account.AddResult) {
	verb := "registered"
	if !res.Registered {
		verb = "already registered"
	}
	fmt.Fprintf(w, "account %s %s: %s\n", name, verb, res.Dir)
	for _, e := range res.Linked {
		fmt.Fprintf(w, "  linked %s -> ~/.claude/%s\n", e, e)
	}
	if st := account.Inspect(name, res.Dir); st.SignedIn {
		fmt.Fprintf(w, "signed in%s\n", emailSuffix(st.Email))
		return
	}
	fmt.Fprintf(w, "sign in (interactive, once):\n  %s\n", account.LoginCommand(res.Dir))
}

func writeAccountList(w io.Writer, reg account.Registry) {
	for _, name := range reg.Names() {
		dir, _ := reg.Dir(name)
		st := account.Inspect(name, dir)
		login := "signed-out"
		if st.SignedIn {
			login = "signed-in"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", name, login, st.Email, st.Dir)
	}
}

func emailSuffix(email string) string {
	if email == "" {
		return ""
	}
	return " as " + email
}
