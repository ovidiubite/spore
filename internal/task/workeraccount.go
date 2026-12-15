package task

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/versality/spore/internal/account"
	"github.com/versality/spore/internal/sporetoml"
	"github.com/versality/spore/internal/task/frontmatter"
)

// WorkersOverlayPath is the host-side `[fleet.workers]` file
// `spore fleet worker-agent` and `worker-account` write:
// <StateDirForProject>/workers.toml. It lives outside the project tree
// so a consumer without spore.toml never gets one.
func WorkersOverlayPath(projectRoot string) (string, error) {
	dir, err := StateDirForProject(projectRoot)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "workers.toml"), nil
}

// OverlayWorkerAccount reads `[fleet.workers] account` from the host
// overlay; "" when unset. spore.toml is not consulted: accounts are
// host-specific.
func OverlayWorkerAccount(projectRoot string) (string, error) {
	path, err := WorkersOverlayPath(projectRoot)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("workers: read %s: %w", path, err)
	}
	entries, err := sporetoml.ParseSection(string(b), "fleet.workers")
	if err != nil {
		return "", fmt.Errorf("workers: parse %s: %w", path, err)
	}
	for _, e := range entries {
		if e.Key == "account" {
			return e.Value, nil
		}
	}
	return "", nil
}

// WorkerAccount resolves the Claude account a claude worker spawns
// under: the task's `account:` frontmatter, then the host overlay's
// `[fleet.workers] account`, then the default account. dir is the
// CLAUDE_CONFIG_DIR value, "" for the default account.
func WorkerAccount(projectRoot string, m frontmatter.Meta) (name, dir string, err error) {
	name = m.Extra["account"]
	if name == "" {
		if name, err = OverlayWorkerAccount(projectRoot); err != nil {
			return "", "", err
		}
	}
	if name == "" || name == account.Default {
		return account.Default, "", nil
	}
	reg, err := account.Load()
	if err != nil {
		return "", "", err
	}
	if dir, err = reg.Dir(name); err != nil {
		return "", "", fmt.Errorf("worker account: %w", err)
	}
	return name, dir, nil
}

// WorkerAccountEnv is the `tmux new-session -e` pairs that put a
// claude worker on its account: none for the default account.
func WorkerAccountEnv(projectRoot string, m frontmatter.Meta) ([]string, error) {
	_, dir, err := WorkerAccount(projectRoot, m)
	if err != nil || dir == "" {
		return nil, err
	}
	return []string{"-e", account.ConfigDirEnv + "=" + dir}, nil
}
