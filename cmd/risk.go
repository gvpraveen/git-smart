package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"github.com/praveenvenkatesh/git-smart/internal/git"
	"github.com/praveenvenkatesh/git-smart/internal/llm"
	"github.com/praveenvenkatesh/git-smart/internal/ui"
	"github.com/spf13/cobra"
)

var riskCmd = &cobra.Command{
	Use:   "risk",
	Short: "Score how risky the staged changes are before pushing",
	RunE: func(cmd *cobra.Command, args []string) error {
		godotenv.Load()

		diff, err := git.GetStagedDiff()
		if err != nil {
			return err
		}
		files, _ := git.GetChangedFiles()

		if diff == "" {
			ui.PrintError("No staged changes found. Run: git add <files>")
			return nil
		}

		fmt.Println("  Calculating risk score...")

		fileList := strings.Join(files, ", ")

		prompt := fmt.Sprintf(`You are a software deployment risk analyst. Analyze this git diff and score its deployment risk.

Changed files: %s

Output in EXACTLY this format (nothing else):
SCORE: <number 1-10>
REASONS:
- <reason 1>
- <reason 2>
- <reason 3>

Scoring guide:
1-3: LOW — simple changes, low risk
4-6: MEDIUM — logic changes, some risk
7-10: HIGH — auth, DB, config, security, migrations involved

Git diff:
%s`, fileList, diff)

		response, err := llm.Ask(prompt)
		if err != nil {
			return err
		}

		score, reasons := parseRisk(response)
		ui.PrintRisk(score, reasons)
		return nil
	},
}

func parseRisk(response string) (int, []string) {
	score := 5
	var reasons []string

	for _, line := range strings.Split(response, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "SCORE:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "SCORE:"))
			if n, err := strconv.Atoi(val); err == nil {
				score = n
			}
		}
		if strings.HasPrefix(line, "- ") {
			reasons = append(reasons, strings.TrimPrefix(line, "- "))
		}
	}
	return score, reasons
}
