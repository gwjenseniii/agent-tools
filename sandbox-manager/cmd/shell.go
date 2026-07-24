package cmd

import (
	"runtime"

	"github.com/averycrespi/agent-tools/sandbox-manager/internal/linux"
	"github.com/spf13/cobra"
)

var shellCmd = &cobra.Command{
	Use:                "shell [--online] [-- command]",
	Short:              "Open a shell in the sandbox",
	DisableFlagParsing: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		online, command, err := parseShellArgs(args)
		if err != nil {
			return err
		}

		if runtime.GOOS == "linux" {
			linuxSandbox := linux.NewSandbox(runner, logger)
			return linuxSandbox.Shell(linux.ShellOptions{
				Online: online,
				Mounts: cfg.Mounts,
			}, command...)
		}

		if len(command) == 0 {
			return svc.Shell()
		}
		return svc.Shell(command...)
	},
}

func init() {
	rootCmd.AddCommand(shellCmd)
}

func parseShellArgs(args []string) (bool, []string, error) {
	online := false
	for len(args) > 0 {
		switch args[0] {
		case "--":
			return online, args[1:], nil
		case "--online":
			online = true
			args = args[1:]
		case "--offline":
			online = false
			args = args[1:]
		default:
			return online, args, nil
		}
	}
	return online, nil, nil
}
