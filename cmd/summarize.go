package cmd

import (
	"fmt"

	"github.com/joho/godotenv"
	"github.com/praveenvenkatesh/git-smart/internal/git"
	"github.com/praveenvenkatesh/git-smart/internal/llm"
	"github.com/praveenvenkatesh/git-smart/internal/ui"
	"github.com/spf13/cobra"
)

var summarizeBase string
var summarizeN int

var summarizeCmd = &cobra.Command{
	Use:   "summarize",
	Short: "Generate a plain English summary of your changes",
	RunE: func(cmd *cobra.Command, args []string) error {
		godotenv.Load()

		var content string
		var err error

		if summarizeBase != "" {
			content, err = git.GetBranchDiff(summarizeBase)
		} else {
			content, err = git.GetRecentLog(summarizeN)
		}
		if err != nil {
			return err
		}
		if content == "" {
			ui.PrintError("Nothing to summarize.")
			return nil
		}

		fmt.Println("  Generating summary...")

		prompt := fmt.Sprintf(`You are a technical writer. Write a clear, concise PR description summarizing the following changes.

Format:
- 2-3 sentences explaining what changed and why
- A "Files changed" section listing key areas
- Keep it professional and direct

Output only the description, no extra commentary.

Changes:
%s`, content)

		response, err := llm.Ask(prompt)
		if err != nil {
			return err
		}

		ui.PrintSummary(response)
		return nil
	},
}

func init() {
	summarizeCmd.Flags().StringVar(&summarizeBase, "base", "", "Base branch to diff against (e.g. main)")
	summarizeCmd.Flags().IntVar(&summarizeN, "commits", 5, "Number of recent commits to summarize")
}
