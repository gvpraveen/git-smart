package cmd

import (
	"fmt"
	"strings"

	"github.com/joho/godotenv"
	"github.com/praveenvenkatesh/git-smart/internal/git"
	"github.com/praveenvenkatesh/git-smart/internal/llm"
	"github.com/praveenvenkatesh/git-smart/internal/ui"
	"github.com/spf13/cobra"
)

var commitCmd = &cobra.Command{
	Use:   "commit",
	Short: "Suggest commit messages for staged changes",
	RunE: func(cmd *cobra.Command, args []string) error {
		godotenv.Load()

		diff, err := git.GetStagedDiff()
		if err != nil {
			return err
		}
		if diff == "" {
			ui.PrintError("No staged changes found. Run: git add <files>")
			return nil
		}

		fmt.Println("  Analyzing your changes...")

		prompt := fmt.Sprintf(`You are a Git commit message expert. Given the following git diff, suggest exactly 3 commit messages following the Conventional Commits format (feat/fix/refactor/docs/chore/test).

Rules:
- Each message must be on its own line
- Format: type(scope): description
- Keep each message under 72 characters
- Be specific about what changed
- Output only the 3 messages, nothing else

Git diff:
%s`, diff)

		response, err := llm.Ask(prompt)
		if err != nil {
			return err
		}

		options := parseLines(response, 3)
		ui.PrintCommitOptions(options)
		return nil
	},
}

func parseLines(response string, max int) []string {
	var lines []string
	for _, line := range strings.Split(response, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		line = strings.TrimLeft(line, "0123456789.-) ")
		if line != "" {
			lines = append(lines, line)
		}
		if len(lines) == max {
			break
		}
	}
	return lines
}
