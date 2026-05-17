package cmd

import (
	"fmt"

	"github.com/fmonfasani/devoops-cli/internal/api"
	"github.com/spf13/cobra"
)

var deployCmd = &cobra.Command{
	Use:   "deploy [application-uuid]",
	Short: "Deploy an application",
	Long:  `Trigger a deployment for the specified application.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := api.NewClient(serverURL, apiToken)

		result, err := client.Deploy(args[0])
		if err != nil {
			return fmt.Errorf("deploy failed: %w", err)
		}

		fmt.Printf("Deployment triggered: %s\n", result.ID)
		fmt.Printf("Status: %s\n", result.Status)

		return nil
	},
}
