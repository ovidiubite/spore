package account

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/versality/spore/internal/sporetoml"
)

// Shared are the ~/.claude entries every account links to, so memory,
// transcripts, settings, and skills stay one set across logins. The
// login itself (.credentials.json, .claude.json) is never shared.
var Shared = []string{"projects", "settings.json", "CLAUDE.md", "skills", "plugins", "agents", "commands"}

// AddResult reports what Add did.
type AddResult struct {
	Dir     string
	Linked  []string
	Skipped []string
	// Registered is false when the name was already in the registry.
	Registered bool
}

// Add creates ~/.claude-accounts/<name>, links the Shared entries that
// exist in ~/.claude into it, and registers name. Rerunning it links
// entries that appeared in ~/.claude since; an existing entry in the
// account dir is left alone.
func Add(name string) (AddResult, error) {
	var res AddResult
	if err := ValidName(name); err != nil {
		return res, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return res, err
	}
	reg, err := Load()
	if err != nil {
		return res, err
	}
	res.Dir = filepath.Join(home, ".claude-accounts", name)
	if d, ok := reg[name]; ok {
		res.Dir = d
	}
	if err := os.MkdirAll(res.Dir, 0o700); err != nil {
		return res, fmt.Errorf("account: %w", err)
	}
	src := filepath.Join(home, ".claude")
	for _, entry := range Shared {
		target := filepath.Join(src, entry)
		if _, err := os.Stat(target); err != nil {
			continue
		}
		link := filepath.Join(res.Dir, entry)
		if _, err := os.Lstat(link); err == nil {
			res.Skipped = append(res.Skipped, entry)
			continue
		}
		if err := os.Symlink(target, link); err != nil {
			return res, fmt.Errorf("account: %w", err)
		}
		res.Linked = append(res.Linked, entry)
	}
	if _, ok := reg[name]; ok {
		return res, nil
	}
	path, err := RegistryPath()
	if err != nil {
		return res, err
	}
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return res, fmt.Errorf("account: read %s: %w", path, err)
	}
	if err := writePrivateFile(path, sporetoml.SetKey(string(b), section, name, res.Dir)); err != nil {
		return res, fmt.Errorf("account: write %s: %w", path, err)
	}
	res.Registered = true
	return res, nil
}

// LoginCommand is the interactive command that signs dir in.
func LoginCommand(dir string) string {
	return ConfigDirEnv + "=" + dir + " claude auth login"
}

func writePrivateFile(path, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
