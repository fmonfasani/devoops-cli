package cmd

import (
	"fmt"

	"github.com/fmonfasani/devoops-cli/internal/api"
	"github.com/spf13/cobra"
)

var envCmd = &cobra.Command{
	Use:   "env",
	Short: "Manage environment variables",
	Long:  `Create, list, and delete environment variables for applications.`,
}

var envCreateCmd = &cobra.Command{
	Use:   "create [application-uuid] [key] [value]",
	Short: "Create an environment variable",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := api.NewClient(serverURL, apiToken)

		env, err := client.CreateEnv(args[0], args[1], args[2])
		if err != nil {
			return fmt.Errorf("creating env var failed: %w", err)
		}

		fmt.Printf("Environment variable created: %s\n", env.ID)

		return nil
	},
}

var envListCmd = &cobra.Command{
	Use:   "list [application-uuid]",
	Short: "List environment variables",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := api.NewClient(serverURL, apiToken)

		vars, err := client.ListEnvs(args[0])
		if err != nil {
			return fmt.Errorf("listing env vars failed: %w", err)
		}

		for _, v := range vars {
			fmt.Printf("%s\t%s=%s\n", v.ID, v.Key, v.Value)
		}

		return nil
	},
}

var envDeleteCmd = &cobra.Command{
	Use:   "delete [env-id]",
	Short: "Delete an environment variable",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := api.NewClient(serverURL, apiToken)

		err := client.DeleteEnv(args[0])
		if err != nil {
			return fmt.Errorf("deleting env var failed: %w", err)
		}

		fmt.Println("Environment variable deleted")

		return nil
	},
}

func init() {
	envCmd.AddCommand(envCreateCmd)
	envCmd.AddCommand(envListCmd)
	envCmd.AddCommand(envDeleteCmd)
}
