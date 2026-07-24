package linux

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRunner struct {
	runName string
	runArgs []string
	runErr  error
	intName string
	intArgs []string
	intErr  error
}

func (r *stubRunner) Run(name string, args ...string) ([]byte, error) {
	r.runName = name
	r.runArgs = args
	return []byte("bubblewrap 1.0"), r.runErr
}

func (r *stubRunner) RunInteractive(name string, args ...string) error {
	r.intName = name
	r.intArgs = args
	return r.intErr
}

func TestBuildArgs_OfflineInteractiveShell(t *testing.T) {
	sb := NewSandbox(&stubRunner{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	sb.getwd = func() (string, error) { return "/worktrees/repo", nil }
	sb.getenv = func(key string) string {
		if key == "SHELL" {
			return "/bin/zsh"
		}
		return ""
	}
	sb.stat = func(path string) (os.FileInfo, error) { return nil, nil }

	args, err := sb.buildArgs(ShellOptions{}, nil)
	require.NoError(t, err)
	assert.Contains(t, args, "--unshare-net")
	assert.Contains(t, args, "--bind")
	assert.Less(t, indexOf(args, "--ro-bind"), indexOf(args, "--dev-bind"))
	assert.Equal(t, []string{"--", "/bin/zsh", "-l"}, args[len(args)-3:])
}

func TestBuildArgs_OnlineCommandWithExpandedMount(t *testing.T) {
	sb := NewSandbox(&stubRunner{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	sb.getwd = func() (string, error) { return "/worktrees/repo", nil }
	sb.getenv = func(string) string { return "/bin/bash" }
	sb.userHomeDir = func() (string, error) { return "/home/test", nil }
	sb.stat = func(path string) (os.FileInfo, error) { return nil, nil }

	args, err := sb.buildArgs(ShellOptions{
		Online: true,
		Mounts: []string{"~/.claude", "/var/tmp/cache"},
	}, []string{"codex", "--help"})
	require.NoError(t, err)
	assert.NotContains(t, args, "--unshare-net")
	assert.Contains(t, args, "/home/test/.claude")
	assert.Equal(t, []string{"--", "codex", "--help"}, args[len(args)-3:])
}

func TestBuildArgs_RejectsMissingMount(t *testing.T) {
	sb := NewSandbox(&stubRunner{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	sb.getwd = func() (string, error) { return "/worktrees/repo", nil }
	sb.getenv = func(string) string { return "/bin/bash" }
	sb.stat = func(path string) (os.FileInfo, error) {
		if path == "/worktrees/repo" {
			return nil, nil
		}
		return nil, errors.New("missing")
	}

	_, err := sb.buildArgs(ShellOptions{Mounts: []string{"/missing"}}, []string{"codex"})
	require.Error(t, err)
	assert.ErrorContains(t, err, "not accessible")
}

func TestShell_RequiresBubblewrap(t *testing.T) {
	runner := &stubRunner{runErr: errors.New("not found")}
	sb := NewSandbox(runner, slog.New(slog.NewTextHandler(io.Discard, nil)))

	err := sb.Shell(ShellOptions{}, "bash")
	require.Error(t, err)
	assert.ErrorContains(t, err, "bubblewrap is required")
}

func TestShell_LaunchesBubblewrap(t *testing.T) {
	runner := &stubRunner{}
	sb := NewSandbox(runner, slog.New(slog.NewTextHandler(io.Discard, nil)))
	sb.getwd = func() (string, error) { return "/worktrees/repo", nil }
	sb.getenv = func(string) string { return "/bin/bash" }
	sb.stat = func(string) (os.FileInfo, error) { return nil, nil }

	err := sb.Shell(ShellOptions{}, "codex")
	require.NoError(t, err)
	assert.Equal(t, "bwrap", runner.runName)
	assert.Equal(t, "bwrap", runner.intName)
	assert.Equal(t, []string{"--", "codex"}, runner.intArgs[len(runner.intArgs)-2:])
}

func indexOf(items []string, want string) int {
	for i, item := range items {
		if item == want {
			return i
		}
	}
	return -1
}
