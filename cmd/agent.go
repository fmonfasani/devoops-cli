package cmd

import (
	"fmt"

	"github.com/fmonfasani/devoops-cli/internal/api"
	"github.com/spf13/cobra"
)

var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "Manage agents",
	Long:  `Execute commands on agents and check agent status.`,
}

var agentExecuteCmd = &cobra.Command{
	Use:   "execute [agent-name] [command]",
	Short: "Execute a command on an agent",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := api.NewClient(serverURL, apiToken)

		result, err := client.AgentExecute(args[0], args[1])
		if err != nil {
			return fmt.Errorf("agent execution failed: %w", err)
		}

		fmt.Println(result.Output)

		return nil
	},
}

var agentStatusCmd = &cobra.Command{
	Use:   "status [agent-name]",
	Short: "Check agent status",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := api.NewClient(serverURL, apiToken)

		status, err := client.AgentStatus(args[0])
		if err != nil {
			return fmt.Errorf("checking agent status failed: %w", err)
		}

		fmt.Printf("Agent: %s\tStatus: %s\tUptime: %s\n", status.Name, status.State, status.Uptime)

		return nil
	},
}

var agentListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all agents",
	RunE: func(cmd *cobra.Command, args []string) error {
		client := api.NewClient(serverURL, apiToken)

		agents, err := client.ListAgents()
		if err != nil {
			return fmt.Errorf("listing agents failed: %w", err)
		}

		for _, a := range agents {
			fmt.Printf("%s\t%s\t%s\n", a.Name, a.Type, a.State)
		}

		return nil
	},
}

func init() {
	agentCmd.AddCommand(agentExecuteCmd)
	agentCmd.AddCommand(agentStatusCmd)
	agentCmd.AddCommand(agentListCmd)
}
