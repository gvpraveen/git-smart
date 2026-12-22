package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "git-smart",
	Short: "AI-powered Git workflow assistant",
	Long:  `git-smart helps you write better commits, review code, assess risk, and create PRs using local AI via Ollama.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(commitCmd)
	rootCmd.AddCommand(reviewCmd)
	rootCmd.AddCommand(riskCmd)
	rootCmd.AddCommand(summarizeCmd)
	rootCmd.AddCommand(prCmd)
}
