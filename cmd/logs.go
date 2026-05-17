package cmd

import (
	"fmt"

	"github.com/fmonfasani/devoops-cli/internal/api"
	"github.com/spf13/cobra"
)

var logsCmd = &cobra.Command{
	Use:   "logs [application-uuid]",
	Short: "View application logs",
	Long:  `Stream or view deployment logs for an application.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := api.NewClient(serverURL, apiToken)

		lines, err := client.Logs(args[0])
		if err != nil {
			return fmt.Errorf("fetching logs failed: %w", err)
		}

		for _, line := range lines {
			fmt.Println(line)
		}

		return nil
	},
}
