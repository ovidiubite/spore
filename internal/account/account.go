// Package account maps Claude account names to Claude Code config
// dirs. Claude Code reads its login from $CLAUDE_CONFIG_DIR (default
// ~/.claude), so an account is a config dir; the registry is a
// host-global file every project on the host shares.
package account

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"

	"github.com/versality/spore/internal/sporetoml"
)

// Default is the built-in account: CLAUDE_CONFIG_DIR left unset.
const Default = "default"

// ConfigDirEnv is the variable Claude Code reads its config dir from.
const ConfigDirEnv = "CLAUDE_CONFIG_DIR"

const section = "accounts"

var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)

// ConfigDir is the Claude config dir this process runs under:
// $CLAUDE_CONFIG_DIR, else ~/.claude.
func ConfigDir() string {
	if d := os.Getenv(ConfigDirEnv); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude")
}

// RegistryPath is <state base>/spore/accounts.toml, beside the
// per-project host-side overrides under <state base>/spore/<project>/.
func RegistryPath() (string, error) {
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		home := os.Getenv("HOME")
		if home == "" {
			return "", fmt.Errorf("account: HOME and XDG_STATE_HOME both unset")
		}
		base = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(base, "spore", "accounts.toml"), nil
}

// Registry is name -> config dir, without the built-in default.
type Registry map[string]string

// Load reads the registry. A missing file is an empty registry.
func Load() (Registry, error) {
	path, err := RegistryPath()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Registry{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("account: read %s: %w", path, err)
	}
	reg, err := parse(string(b))
	if err != nil {
		return nil, fmt.Errorf("account: %s: %w", path, err)
	}
	return reg, nil
}

func parse(content string) (Registry, error) {
	entries, err := sporetoml.ParseSection(content, section)
	if err != nil {
		return nil, err
	}
	reg := Registry{}
	for _, e := range entries {
		if err := ValidName(e.Key); err != nil {
			return nil, fmt.Errorf("line %d: %w", e.Line, err)
		}
		if !filepath.IsAbs(e.Value) {
			return nil, fmt.Errorf("line %d: account %q: config dir %q is not absolute", e.Line, e.Key, e.Value)
		}
		reg[e.Key] = e.Value
	}
	return reg, nil
}

// ValidName rejects names that are not short lowercase slugs, and the
// reserved default.
func ValidName(name string) error {
	if name == Default {
		return fmt.Errorf("account name %q is reserved for ~/.claude", Default)
	}
	if !nameRE.MatchString(name) {
		return fmt.Errorf("account name %q: want [a-z0-9][a-z0-9_-]*, at most 32 chars", name)
	}
	return nil
}

// Dir resolves name to the CLAUDE_CONFIG_DIR value: "" for the
// default account, an error for an unregistered one.
func (r Registry) Dir(name string) (string, error) {
	if name == "" || name == Default {
		return "", nil
	}
	d, ok := r[name]
	if !ok {
		return "", fmt.Errorf("account %q is not registered; run spore account add %s", name, name)
	}
	return d, nil
}

// Names returns default first, then the registered names sorted.
func (r Registry) Names() []string {
	out := make([]string, 0, len(r)+1)
	for n := range r {
		out = append(out, n)
	}
	sort.Strings(out)
	return append([]string{Default}, out...)
}

// NameForDir maps a CLAUDE_CONFIG_DIR value back to its account name:
// "" is the default; an unregistered dir returns ok=false.
func (r Registry) NameForDir(dir string) (string, bool) {
	if dir == "" {
		return Default, true
	}
	clean := filepath.Clean(dir)
	for n, d := range r {
		if filepath.Clean(d) == clean {
			return n, true
		}
	}
	return "", false
}

// Status is what `spore account ls` reports for one account.
type Status struct {
	Name     string
	Dir      string
	SignedIn bool
	Email    string
}

// Inspect reports whether the account's config dir holds a Claude
// login. The OAuth tokens live in <dir>/.credentials.json
// (claudeAiOauth); the account identity (oauthAccount) lives in
// <dir>/.claude.json, or ~/.claude.json for the default account.
func Inspect(name, dir string) Status {
	st := Status{Name: name, Dir: dir}
	home, _ := os.UserHomeDir()
	stateFile := filepath.Join(dir, ".claude.json")
	if dir == "" {
		st.Dir = filepath.Join(home, ".claude")
		stateFile = filepath.Join(home, ".claude.json")
	}
	var creds struct {
		ClaudeAiOauth struct {
			AccessToken string `json:"accessToken"`
		} `json:"claudeAiOauth"`
	}
	if b, err := os.ReadFile(filepath.Join(st.Dir, ".credentials.json")); err == nil && json.Unmarshal(b, &creds) == nil {
		st.SignedIn = creds.ClaudeAiOauth.AccessToken != ""
	}
	var state struct {
		OAuthAccount struct {
			EmailAddress string `json:"emailAddress"`
		} `json:"oauthAccount"`
	}
	if b, err := os.ReadFile(stateFile); err == nil && json.Unmarshal(b, &state) == nil {
		st.Email = state.OAuthAccount.EmailAddress
	}
	return st
}
