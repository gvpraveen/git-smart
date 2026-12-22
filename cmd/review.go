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

var reviewCmd = &cobra.Command{
	Use:   "review",
	Short: "Review staged changes for bugs and issues",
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

		fmt.Println("  Reviewing your changes...")

		prompt := fmt.Sprintf(`You are a senior software engineer doing a code review. Analyze the following git diff and identify issues.

For each issue output a line in EXACTLY this format:
[SEVERITY] file:line — description

Where SEVERITY is one of: HIGH, MEDIUM, LOW
- HIGH: bugs, security vulnerabilities, data loss risks
- MEDIUM: missing error handling, performance issues, bad practices
- LOW: style issues, minor improvements

If there are no issues, output only: NO_ISSUES

Output only the findings, nothing else.

Git diff:
%s`, diff)

		response, err := llm.Ask(prompt)
		if err != nil {
			return err
		}

		findings := parseFindings(response)
		ui.PrintReview(findings)
		return nil
	},
}

func parseFindings(response string) []ui.Finding {
	if strings.Contains(response, "NO_ISSUES") {
		return nil
	}

	var findings []ui.Finding
	for _, line := range strings.Split(response, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		f := parseFinding(line)
		if f != nil {
			findings = append(findings, *f)
		}
	}
	return findings
}

func parseFinding(line string) *ui.Finding {
	severities := []string{"HIGH", "MEDIUM", "LOW", "CRITICAL"}
	for _, sev := range severities {
		if strings.HasPrefix(line, "["+sev+"]") {
			rest := strings.TrimPrefix(line, "["+sev+"]")
			rest = strings.TrimSpace(rest)
			parts := strings.SplitN(rest, "—", 2)
			if len(parts) == 2 {
				return &ui.Finding{
					Severity: sev,
					Location: strings.TrimSpace(parts[0]),
					Issue:    strings.TrimSpace(parts[1]),
				}
			}
			return &ui.Finding{Severity: sev, Location: "unknown", Issue: rest}
		}
	}
	return nil
}
