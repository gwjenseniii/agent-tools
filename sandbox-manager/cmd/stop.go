package cmd

import "github.com/spf13/cobra"

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the sandbox",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireLimaPlatform("sb stop"); err != nil {
			return err
		}
		return svc.Stop()
	},
}

func init() {
	rootCmd.AddCommand(stopCmd)
}
