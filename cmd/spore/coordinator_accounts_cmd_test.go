package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/versality/spore/internal/account"
)

func TestWriteCoordinatorAccounts(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	work := filepath.Join(home, "work")
	if err := os.MkdirAll(work, 0o700); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(work, ".credentials.json"), []byte(`{"claudeAiOauth":{"accessToken":"t"}}`), 0o600)
	reg := account.Registry{"work": work, "side": filepath.Join(home, "side")}

	cases := []struct {
		name, envAccount, configDir, want string
	}{
		{"default", "", "", "default\tcurrent\t\nside\tsigned-out\t\nwork\tsigned-in\t\n"},
		{"env names it", "work", "", "default\tsigned-out\t\nside\tsigned-out\t\nwork\tcurrent\t\n"},
		{"config dir names it", "", work + "/", "default\tsigned-out\t\nside\tsigned-out\t\nwork\tcurrent\t\n"},
		{"unregistered dir", "", "/elsewhere", "(unregistered)\tcurrent\t/elsewhere\ndefault\tsigned-out\t\nside\tsigned-out\t\nwork\tsigned-in\t\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var b bytes.Buffer
			writeCoordinatorAccounts(&b, reg, c.envAccount, c.configDir)
			if b.String() != c.want {
				t.Errorf("got\n%q\nwant\n%q", b.String(), c.want)
			}
		})
	}
}
