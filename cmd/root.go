package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var modelFlag string

var rootCmd = &cobra.Command{
	Use:   "git-smart",
	Short: "AI-powered Git workflow assistant",
	Long:  `git-smart helps you write better commits, review code, assess risk, and create PRs using local AI via Ollama.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if modelFlag != "" {
			os.Setenv("OLLAMA_MODEL", modelFlag)
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&modelFlag, "model", "", "Ollama model to use (overrides OLLAMA_MODEL)")
	rootCmd.AddCommand(commitCmd)
	rootCmd.AddCommand(reviewCmd)
	rootCmd.AddCommand(riskCmd)
	rootCmd.AddCommand(summarizeCmd)
	rootCmd.AddCommand(prCmd)
}
