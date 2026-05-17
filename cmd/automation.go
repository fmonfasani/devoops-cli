package cmd

import (
	"fmt"

	"github.com/fmonfasani/devoops-cli/internal/api"
	"github.com/spf13/cobra"
)

var automationCmd = &cobra.Command{
	Use:   "automation",
	Short: "Manage automations",
	Long:  `Create, list, and trigger automation hooks.`,
}

var automationRunCmd = &cobra.Command{
	Use:   "run [hook-id]",
	Short: "Run an automation hook",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := api.NewClient(serverURL, apiToken)

		result, err := client.RunAutomation(args[0])
		if err != nil {
			return fmt.Errorf("automation run failed: %w", err)
		}

		fmt.Printf("Automation triggered: %s\n", result.ID)

		return nil
	},
}

var automationListCmd = &cobra.Command{
	Use:   "list",
	Short: "List automation hooks",
	RunE: func(cmd *cobra.Command, args []string) error {
		client := api.NewClient(serverURL, apiToken)

		hooks, err := client.ListAutomationHooks()
		if err != nil {
			return fmt.Errorf("listing automation hooks failed: %w", err)
		}

		for _, h := range hooks {
			fmt.Printf("%s\t%s\t%s\t%s\n", h.ID, h.Event, h.URL, h.Status)
		}

		return nil
	},
}

func init() {
	automationCmd.AddCommand(automationRunCmd)
	automationCmd.AddCommand(automationListCmd)
}
