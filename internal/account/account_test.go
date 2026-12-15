package account

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func setHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv(ConfigDirEnv, "")
	return home
}

func TestParseRegistry(t *testing.T) {
	reg, err := parse("[other]\nx = 1\n\n[accounts]\nwork = \"/h/.claude-accounts/work\" # paid\nside = '/h/side'\n")
	if err != nil {
		t.Fatal(err)
	}
	want := Registry{"work": "/h/.claude-accounts/work", "side": "/h/side"}
	if !reflect.DeepEqual(reg, want) {
		t.Fatalf("parse = %v, want %v", reg, want)
	}
	if got := reg.Names(); !slices.Equal(got, []string{"default", "side", "work"}) {
		t.Errorf("Names = %v", got)
	}
	for _, bad := range []string{
		"[accounts]\ndefault = \"/x\"\n",
		"[accounts]\nWork = \"/x\"\n",
		"[accounts]\nwork = \"rel/dir\"\n",
		"[accounts]\nwork\n",
	} {
		if _, err := parse(bad); err == nil {
			t.Errorf("parse(%q) = nil error", bad)
		}
	}
}

func TestRegistryDir(t *testing.T) {
	reg := Registry{"work": "/h/work"}
	for _, name := range []string{"", Default} {
		if d, err := reg.Dir(name); err != nil || d != "" {
			t.Errorf("Dir(%q) = %q, %v; want unset", name, d, err)
		}
	}
	if d, err := reg.Dir("work"); err != nil || d != "/h/work" {
		t.Errorf("Dir(work) = %q, %v", d, err)
	}
	if _, err := reg.Dir("nope"); err == nil || !strings.Contains(err.Error(), "spore account add nope") {
		t.Errorf("Dir(nope) err = %v", err)
	}
	if n, ok := reg.NameForDir("/h/work/"); !ok || n != "work" {
		t.Errorf("NameForDir = %q, %v", n, ok)
	}
	if n, ok := reg.NameForDir(""); !ok || n != Default {
		t.Errorf("NameForDir(\"\") = %q, %v", n, ok)
	}
}

func TestLoadMissingRegistry(t *testing.T) {
	setHome(t)
	reg, err := Load()
	if err != nil || len(reg) != 0 {
		t.Fatalf("Load = %v, %v", reg, err)
	}
}

func TestConfigDir(t *testing.T) {
	home := setHome(t)
	if got := ConfigDir(); got != filepath.Join(home, ".claude") {
		t.Errorf("ConfigDir unset = %q", got)
	}
	t.Setenv(ConfigDirEnv, "/x/work")
	if got := ConfigDir(); got != "/x/work" {
		t.Errorf("ConfigDir set = %q", got)
	}
}

func TestAddLinksSharedEntries(t *testing.T) {
	home := setHome(t)
	src := filepath.Join(home, ".claude")
	for _, d := range []string{"projects", "skills", "plugins"} {
		if err := os.MkdirAll(filepath.Join(src, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	store := filepath.Join(home, "store-settings.json")
	if err := os.WriteFile(store, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(store, filepath.Join(src, "settings.json")); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{".credentials.json", "CLAUDE.md"} {
		if err := os.WriteFile(filepath.Join(src, f), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}

	res, err := Add("work")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(home, ".claude-accounts", "work")
	if res.Dir != dir || !res.Registered {
		t.Fatalf("Add = %+v", res)
	}
	wantLinked := []string{"projects", "settings.json", "CLAUDE.md", "skills", "plugins"}
	if !slices.Equal(res.Linked, wantLinked) {
		t.Errorf("Linked = %v, want %v", res.Linked, wantLinked)
	}
	for _, e := range wantLinked {
		got, err := os.Readlink(filepath.Join(dir, e))
		if err != nil || got != filepath.Join(src, e) {
			t.Errorf("%s -> %q, %v; want link to the ~/.claude path", e, got, err)
		}
	}
	for _, e := range []string{".credentials.json", ".claude.json", "agents", "commands"} {
		if _, err := os.Lstat(filepath.Join(dir, e)); !os.IsNotExist(err) {
			t.Errorf("%s present in the account dir: %v", e, err)
		}
	}
	if fi, err := os.Stat(dir); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("account dir mode: %v %v", fi, err)
	}

	reg, err := Load()
	if err != nil || reg["work"] != dir {
		t.Fatalf("registry = %v, %v", reg, err)
	}

	if err := os.MkdirAll(filepath.Join(src, "agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	res, err = Add("work")
	if err != nil {
		t.Fatal(err)
	}
	if res.Registered || !slices.Equal(res.Linked, []string{"agents"}) || len(res.Skipped) != len(wantLinked) {
		t.Errorf("rerun Add = %+v", res)
	}
}

func TestAddRejectsDefault(t *testing.T) {
	setHome(t)
	if _, err := Add(Default); err == nil {
		t.Fatal("Add(default) = nil error")
	}
}

func TestInspect(t *testing.T) {
	home := setHome(t)
	dir := filepath.Join(home, "acct")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if st := Inspect("work", dir); st.SignedIn || st.Email != "" {
		t.Errorf("empty dir = %+v", st)
	}
	os.WriteFile(filepath.Join(dir, ".credentials.json"), []byte(`{"claudeAiOauth":{"accessToken":"t"}}`), 0o600)
	os.WriteFile(filepath.Join(dir, ".claude.json"), []byte(`{"oauthAccount":{"emailAddress":"a@b"}}`), 0o600)
	if st := Inspect("work", dir); !st.SignedIn || st.Email != "a@b" {
		t.Errorf("signed in dir = %+v", st)
	}
	st := Inspect(Default, "")
	if st.Dir != filepath.Join(home, ".claude") || st.SignedIn {
		t.Errorf("default = %+v", st)
	}
}
