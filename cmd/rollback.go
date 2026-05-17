package cmd

import (
	"fmt"

	"github.com/fmonfasani/devoops-cli/internal/api"
	"github.com/spf13/cobra"
)

var rollbackCmd = &cobra.Command{
	Use:   "rollback [deployment-uuid]",
	Short: "Rollback a deployment",
	Long:  `Rollback to a previous deployment state.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := api.NewClient(serverURL, apiToken)

		result, err := client.Rollback(args[0])
		if err != nil {
			return fmt.Errorf("rollback failed: %w", err)
		}

		fmt.Printf("Rollback triggered: %s\n", result.ID)
		fmt.Printf("Status: %s\n", result.Status)

		return nil
	},
}
