package task

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versality/spore/internal/task/frontmatter"
)

func TestWorkerAccountResolution(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	root := t.TempDir()
	if out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	reg := filepath.Join(state, "spore", "accounts.toml")
	os.MkdirAll(filepath.Dir(reg), 0o700)
	os.WriteFile(reg, []byte("[accounts]\nwork = \"/h/work\"\nside = \"/h/side\"\n"), 0o600)
	overlay, err := WorkersOverlayPath(root)
	if err != nil {
		t.Fatal(err)
	}
	pinned := frontmatter.Meta{Extra: map[string]string{"account": "side"}}

	check := func(label string, m frontmatter.Meta, wantName, wantDir string) {
		t.Helper()
		name, dir, err := WorkerAccount(root, m)
		if err != nil || name != wantName || dir != wantDir {
			t.Errorf("%s: WorkerAccount = %q %q %v, want %q %q", label, name, dir, err, wantName, wantDir)
		}
	}
	check("no overlay", frontmatter.Meta{}, "default", "")
	check("frontmatter only", pinned, "side", "/h/side")

	os.MkdirAll(filepath.Dir(overlay), 0o700)
	os.WriteFile(overlay, []byte("[fleet.workers]\ndefault = \"claude\"\naccount = \"work\"\n"), 0o600)
	check("overlay", frontmatter.Meta{}, "work", "/h/work")
	check("frontmatter beats overlay", pinned, "side", "/h/side")
	check("frontmatter default beats overlay", frontmatter.Meta{Extra: map[string]string{"account": "default"}}, "default", "")

	if _, _, err := WorkerAccount(root, frontmatter.Meta{Extra: map[string]string{"account": "gone"}}); err == nil {
		t.Error("unregistered account accepted")
	}

	args, err := workerSessionArgs(root, "x", "s", root, frontmatter.Meta{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(args, "CLAUDE_CONFIG_DIR=/h/work") {
		t.Errorf("claude worker args lack the account: %v", args)
	}
	args, err = workerSessionArgs(root, "x", "s", root, frontmatter.Meta{Agent: "codex"})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range args {
		if strings.HasPrefix(a, "CLAUDE_CONFIG_DIR=") {
			t.Errorf("codex worker got a Claude account: %v", args)
		}
	}
}
