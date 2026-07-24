package cmd

import "github.com/spf13/cobra"

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the sandbox",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireLimaPlatform("sb start"); err != nil {
			return err
		}
		return svc.Start()
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}
