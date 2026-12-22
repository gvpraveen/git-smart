package cmd

import (
	"fmt"
	"strings"

	"github.com/joho/godotenv"
	"github.com/praveenvenkatesh/git-smart/internal/git"
	gh "github.com/praveenvenkatesh/git-smart/internal/github"
	"github.com/praveenvenkatesh/git-smart/internal/llm"
	"github.com/praveenvenkatesh/git-smart/internal/ui"
	"github.com/spf13/cobra"
)

var prBase string

var prCmd = &cobra.Command{
	Use:   "pr",
	Short: "GitHub PR operations",
}

var prCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a GitHub PR with an AI-generated description",
	RunE: func(cmd *cobra.Command, args []string) error {
		godotenv.Load()

		branch, err := git.GetCurrentBranch()
		if err != nil {
			return err
		}
		if branch == prBase {
			ui.PrintError("You are already on the base branch.")
			return nil
		}

		diff, err := git.GetBranchDiff(prBase)
		if err != nil {
			return err
		}
		if diff == "" {
			ui.PrintError("No changes compared to " + prBase)
			return nil
		}

		remoteURL, err := git.GetRemoteURL()
		if err != nil {
			return err
		}
		owner, repo, err := gh.ParseOwnerRepo(remoteURL)
		if err != nil {
			return err
		}

		fmt.Println("  Generating PR description...")

		prompt := fmt.Sprintf(`You are a technical writer. Create a GitHub PR title and description for these changes.

Output in EXACTLY this format:
TITLE: <concise title under 70 chars>
BODY:
<2-3 sentence description of what changed>

## Files changed
<bullet list of key files and what changed>

## Notes
<any important notes for reviewers>

Changes:
%s`, diff)

		response, err := llm.Ask(prompt)
		if err != nil {
			return err
		}

		title, body := parsePRContent(response)

		fmt.Printf("  Creating PR: %s → %s\n", branch, prBase)

		pr, err := gh.CreatePR(owner, repo, branch, prBase, title, body)
		if err != nil {
			return err
		}

		ui.PrintSuccess(fmt.Sprintf("PR created: %s", pr.HTMLURL))
		return nil
	},
}

var prCheckCmd = &cobra.Command{
	Use:   "check <pr-url>",
	Short: "Review an existing GitHub PR",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		godotenv.Load()

		prURL := args[0]
		fmt.Println("  Fetching PR diff...")

		prDiff, err := gh.FetchPRDiff(prURL)
		if err != nil {
			return err
		}

		fmt.Println("  Reviewing PR...")

		prompt := fmt.Sprintf(`You are a senior software engineer reviewing a pull request. Analyze the following diff and identify issues.

For each issue output a line in EXACTLY this format:
[SEVERITY] file:line — description

Where SEVERITY is one of: HIGH, MEDIUM, LOW

If there are no issues, output only: NO_ISSUES

Git diff:
%s`, prDiff.Diff)

		response, err := llm.Ask(prompt)
		if err != nil {
			return err
		}

		findings := parseFindings(response)
		ui.PrintReview(findings)
		return nil
	},
}

func init() {
	prCmd.AddCommand(prCreateCmd)
	prCmd.AddCommand(prCheckCmd)
	prCreateCmd.Flags().StringVar(&prBase, "base", "main", "Base branch for the PR")
}

func parsePRContent(response string) (title, body string) {
	lines := strings.Split(response, "\n")
	var bodyLines []string
	inBody := false

	for _, line := range lines {
		if strings.HasPrefix(line, "TITLE:") {
			title = strings.TrimSpace(strings.TrimPrefix(line, "TITLE:"))
		} else if strings.HasPrefix(line, "BODY:") {
			inBody = true
		} else if inBody {
			bodyLines = append(bodyLines, line)
		}
	}

	body = strings.TrimSpace(strings.Join(bodyLines, "\n"))
	if title == "" {
		title = "chore: update code"
	}
	if body == "" {
		body = response
	}
	return
}
