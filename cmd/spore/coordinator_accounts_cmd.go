package main

import (
	"fmt"
	"io"
	"os"

	"github.com/versality/spore/internal/account"
)

const coordinatorAccountsUsage = `spore coordinator accounts - list the Claude accounts coordinator swap accepts

Usage:
  spore coordinator accounts

Prints one line per account, tab-separated: name, then "current" (the
account this process runs under), "signed-in", or "signed-out", then
the account email when known. The current account is
$SPORE_COORDINATOR_ACCOUNT, else the registered account whose config
dir is $CLAUDE_CONFIG_DIR, else default. A $CLAUDE_CONFIG_DIR outside
the registry prints as an extra "(unregistered)" current line. Read by
the select-account skill.
`

func runCoordinatorAccounts(args []string) int {
	if len(args) > 0 {
		if args[0] == "-h" || args[0] == "--help" {
			fmt.Print(coordinatorAccountsUsage)
			return 0
		}
		fmt.Fprint(os.Stderr, coordinatorAccountsUsage)
		return 2
	}
	reg, err := account.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "spore coordinator accounts:", err)
		return 1
	}
	writeCoordinatorAccounts(os.Stdout, reg, os.Getenv("SPORE_COORDINATOR_ACCOUNT"), os.Getenv(account.ConfigDirEnv))
	return 0
}

func writeCoordinatorAccounts(w io.Writer, reg account.Registry, envAccount, configDir string) {
	current := envAccount
	if current == "" {
		if n, ok := reg.NameForDir(configDir); ok {
			current = n
		} else {
			fmt.Fprintf(w, "(unregistered)\tcurrent\t%s\n", configDir)
		}
	}
	for _, name := range reg.Names() {
		dir, _ := reg.Dir(name)
		st := account.Inspect(name, dir)
		status := "signed-out"
		switch {
		case name == current:
			status = "current"
		case st.SignedIn:
			status = "signed-in"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", name, status, st.Email)
	}
}

func accountName(a string) string {
	if a == "" {
		return account.Default
	}
	return a
}
