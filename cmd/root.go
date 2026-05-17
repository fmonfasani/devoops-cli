package cmd

import (
	"fmt"
	"os"

	"github.com/fmonfasani/devoops-cli/internal/config"
	"github.com/spf13/cobra"
)

var cfgFile string
var serverURL string
var apiToken string
var verbose bool

var rootCmd = &cobra.Command{
	Use:   "devoops",
	Short: "DEVOOPS CLI — API-first, CLI-native platform",
	Long: `DEVOOPS CLI is the official command-line interface for the DEVOOPS platform.
All platform operations can be performed via the CLI.

Documentation: https://github.com/fmonfasani/devoops-docs`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Name() == "help" || cmd.Name() == "completion" {
			return nil
		}

		if apiToken == "" {
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return fmt.Errorf("no config found at %s: %w\n\nRun 'devoops --help' or create a config file at ~/.devoops/config.yaml with your API token", cfgFile, err)
			}
			apiToken = cfg.Token
			if serverURL == "" {
				serverURL = cfg.Server
			}
		}

		if apiToken == "" {
			return fmt.Errorf("API token is required. Set DEVOOPS_TOKEN env var or add token to config file")
		}

		return nil
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: ~/.devoops/config.yaml)")
	rootCmd.PersistentFlags().StringVar(&serverURL, "server", "http://localhost:8000", "DEVOOPS API server URL")
	rootCmd.PersistentFlags().StringVar(&apiToken, "token", "", "API token (or set DEVOOPS_TOKEN env var)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")

	rootCmd.AddCommand(deployCmd)
	rootCmd.AddCommand(rollbackCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(automationCmd)
	rootCmd.AddCommand(envCmd)
	rootCmd.AddCommand(agentCmd)
	rootCmd.AddCommand(versionCmd)
}
