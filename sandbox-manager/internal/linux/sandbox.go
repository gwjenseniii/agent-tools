package linux

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	sbexec "github.com/averycrespi/agent-tools/sandbox-manager/internal/exec"
)

// ShellOptions controls how the Linux sandbox shell is launched.
type ShellOptions struct {
	Online bool
	Mounts []string
}

// Sandbox launches ephemeral Linux sandboxes via bubblewrap.
type Sandbox struct {
	runner      sbexec.Runner
	logger      *slog.Logger
	getwd       func() (string, error)
	getenv      func(string) string
	stat        func(string) (os.FileInfo, error)
	userHomeDir func() (string, error)
}

// NewSandbox returns a Linux sandbox wrapper backed by bubblewrap.
func NewSandbox(runner sbexec.Runner, logger *slog.Logger) *Sandbox {
	return &Sandbox{
		runner:      runner,
		logger:      logger,
		getwd:       os.Getwd,
		getenv:      os.Getenv,
		stat:        os.Stat,
		userHomeDir: os.UserHomeDir,
	}
}

// Shell opens an interactive shell or runs a command inside a Linux sandbox.
func (s *Sandbox) Shell(opts ShellOptions, args ...string) error {
	if _, err := s.runner.Run("bwrap", "--version"); err != nil {
		return fmt.Errorf("bubblewrap is required on Linux: install \"bwrap\" and try again: %w", err)
	}

	bwrapArgs, err := s.buildArgs(opts, args)
	if err != nil {
		return err
	}

	if opts.Online {
		s.logger.Warn("running Linux sandbox without network isolation")
	} else {
		s.logger.Info("running Linux sandbox with network disabled")
	}

	if err := s.runner.RunInteractive("bwrap", bwrapArgs...); err != nil {
		return fmt.Errorf("failed to launch Linux sandbox: %w", err)
	}
	return nil
}

func (s *Sandbox) buildArgs(opts ShellOptions, command []string) ([]string, error) {
	cwd, err := s.getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get working directory: %w", err)
	}
	cwd = filepath.Clean(cwd)

	shell := s.getenv("SHELL")
	if shell == "" {
		shell = "/bin/bash"
	}

	args := []string{
		"--die-with-parent",
		"--new-session",
		"--proc", "/proc",
		"--ro-bind", "/", "/",
		// Re-bind /dev after the root ro-bind so device nodes stay writable.
		"--dev-bind", "/dev", "/dev",
		"--tmpfs", "/tmp",
		"--setenv", "TMPDIR", "/tmp",
		"--chdir", cwd,
	}
	if !opts.Online {
		args = append(args, "--unshare-net")
	}

	mounts := append([]string{cwd}, opts.Mounts...)
	seen := map[string]bool{}
	for _, mount := range mounts {
		resolved, err := s.expandPath(mount)
		if err != nil {
			return nil, err
		}
		if !filepath.IsAbs(resolved) {
			return nil, fmt.Errorf("mount path must be absolute: %q", mount)
		}
		resolved = filepath.Clean(resolved)
		if seen[resolved] {
			continue
		}
		if _, err := s.stat(resolved); err != nil {
			return nil, fmt.Errorf("mount path %q is not accessible: %w", resolved, err)
		}
		args = append(args, "--bind", resolved, resolved)
		seen[resolved] = true
	}

	if len(command) == 0 {
		command = []string{shell, "-l"}
	}

	args = append(args, "--")
	args = append(args, command...)
	return args, nil
}

func (s *Sandbox) expandPath(path string) (string, error) {
	if path == "~" {
		home, err := s.userHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to expand %q: %w", path, err)
		}
		return home, nil
	}
	if strings.HasPrefix(path, "~/") {
		home, err := s.userHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to expand %q: %w", path, err)
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}
