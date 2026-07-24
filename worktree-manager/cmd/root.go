package cmd

import (
	"log/slog"
	"os"
	"path/filepath"
	"sort"

	"github.com/spf13/cobra"

	"github.com/averycrespi/agent-tools/worktree-manager/internal/config"
	wtexec "github.com/averycrespi/agent-tools/worktree-manager/internal/exec"
	"github.com/averycrespi/agent-tools/worktree-manager/internal/git"
	"github.com/averycrespi/agent-tools/worktree-manager/internal/tmux"
	"github.com/averycrespi/agent-tools/worktree-manager/internal/workspace"
)

var (
	verbose bool
	svc     *workspace.Service
	logger  *slog.Logger
)

var rootCmd = &cobra.Command{
	Use:           "wt",
	Short:         "Manage git worktrees",
	SilenceUsage:  true,
	SilenceErrors: false,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		level := slog.LevelWarn
		if verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		runner := wtexec.NewOSRunner()
		tc := tmux.NewClient(runner)
		tc.TmuxEnv = os.Getenv("TMUX")

		svc = workspace.NewService(
			git.NewClient(runner),
			tc,
			cfg,
			logger,
			runner,
		)
		return nil
	},
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "show verbose output")
}

func Execute() error {
	return rootCmd.Execute()
}

func completeBranches(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	runner := wtexec.NewOSRunner()
	branches, err := git.NewClient(runner).ListBranches(cwd)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return branches, cobra.ShellCompDirectiveNoFileComp
}

func completeManagedBranches(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	repoRoot, _, err := completionRepoContext()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	runner := wtexec.NewOSRunner()
	worktrees, err := git.NewClient(runner).ListWorktrees(repoRoot)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	branches := make([]string, 0, len(worktrees))
	for _, wt := range worktrees {
		if wt.Path == repoRoot || wt.Branch == "" {
			continue
		}
		branches = append(branches, wt.Branch)
	}
	sort.Strings(branches)
	return branches, cobra.ShellCompDirectiveNoFileComp
}

func completeAttachableBranches(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	repoRoot, repoName, err := completionRepoContext()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	runner := wtexec.NewOSRunner()
	gc := git.NewClient(runner)
	worktrees, err := gc.ListWorktrees(repoRoot)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	windows, err := tmux.NewClient(runner).ListWindows(config.TmuxSessionName(repoName))
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	windowSet := make(map[string]struct{}, len(windows))
	for _, window := range windows {
		windowSet[window] = struct{}{}
	}

	branches := make([]string, 0, len(worktrees))
	for _, wt := range worktrees {
		if wt.Path == repoRoot || wt.Branch == "" {
			continue
		}
		if _, ok := windowSet[config.TmuxWindowName(wt.Branch)]; ok {
			branches = append(branches, wt.Branch)
		}
	}
	sort.Strings(branches)
	return branches, cobra.ShellCompDirectiveNoFileComp
}

func completionRepoContext() (repoRoot, repoName string, err error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", "", err
	}

	runner := wtexec.NewOSRunner()
	gc := git.NewClient(runner)
	info, err := gc.RepoInfo(cwd)
	if err != nil {
		return "", "", err
	}

	if !info.IsWorktree {
		return info.Root, info.Name, nil
	}

	commonDir, err := gc.CommonDir(cwd)
	if err != nil {
		return "", "", err
	}
	resolved := filepath.Clean(filepath.Join(cwd, commonDir))
	mainRoot := filepath.Dir(resolved)
	return mainRoot, filepath.Base(mainRoot), nil
}
