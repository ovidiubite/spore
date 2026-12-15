package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versality/spore/internal/account"
)

func TestAccountAddAndList(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	if err := os.MkdirAll(filepath.Join(home, ".claude", "projects"), 0o755); err != nil {
		t.Fatal(err)
	}
	res, err := account.Add("work")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	writeAccountAdd(&out, "work", res)
	dir := filepath.Join(home, ".claude-accounts", "work")
	for _, want := range []string{"account work registered: " + dir, "linked projects", "CLAUDE_CONFIG_DIR=" + dir + " claude auth login"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("add output missing %q:\n%s", want, out.String())
		}
	}

	reg, err := account.Load()
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	writeAccountList(&out, reg)
	want := "default\tsigned-out\t\t" + filepath.Join(home, ".claude") + "\n" +
		"work\tsigned-out\t\t" + dir + "\n"
	if out.String() != want {
		t.Errorf("ls =\n%q\nwant\n%q", out.String(), want)
	}
}
