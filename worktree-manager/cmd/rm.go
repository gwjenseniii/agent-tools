package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rmCmd = &cobra.Command{
	Use:   "rm <branch>",
	Short: "Remove a worktree",
	Long: `Remove the worktree and tmux window for a branch.

Skips any steps which have already been completed.
Does NOT delete the branch itself unless -d or -D is passed.
Must be run from the main repository, not a worktree.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		deleteBranch, _ := cmd.Flags().GetBool("delete")
		forceDelete, _ := cmd.Flags().GetBool("force-delete")
		forceRemove, _ := cmd.Flags().GetBool("force")
		if deleteBranch && forceDelete {
			return fmt.Errorf("cannot use both -d and -D; use -D for force delete")
		}
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("could not get working directory: %w", err)
		}
		return svc.Remove(cwd, args[0], deleteBranch, forceDelete, forceRemove)
	},
}

func init() {
	rmCmd.Flags().BoolP("force", "f", false, "force remove the worktree even if it has modified or untracked files")
	rmCmd.Flags().BoolP("delete", "d", false, "delete the branch (git branch -d)")
	rmCmd.Flags().BoolP("force-delete", "D", false, "force delete the branch (git branch -D)")
	rmCmd.ValidArgsFunction = completeManagedBranches
	rootCmd.AddCommand(rmCmd)
}
