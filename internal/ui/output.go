package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7C3AED")).
			PaddingLeft(1)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7C3AED")).
			Padding(1, 2).
			MarginTop(1)

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#22C55E")).
			Bold(true)

	warnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F59E0B")).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EF4444")).
			Bold(true)

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6B7280"))

	numberStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7C3AED")).
			Bold(true)
)

func PrintCommitOptions(options []string) {
	fmt.Println(titleStyle.Render("Suggested Commit Messages"))
	var sb strings.Builder
	for i, opt := range options {
		sb.WriteString(fmt.Sprintf("%s  %s\n", numberStyle.Render(fmt.Sprintf("%d.", i+1)), opt))
	}
	fmt.Println(boxStyle.Render(strings.TrimRight(sb.String(), "\n")))
	fmt.Println(dimStyle.Render("  Copy the message and run: git commit -m \"...\""))
}

func PrintReview(findings []Finding) {
	fmt.Println(titleStyle.Render("Code Review Findings"))
	if len(findings) == 0 {
		fmt.Println(boxStyle.Render(successStyle.Render("  No issues found. Looks good!")))
		return
	}

	header := fmt.Sprintf("%-10s  %-25s  %s", "Severity", "Location", "Issue")
	divider := strings.Repeat("─", 80)
	var sb strings.Builder
	sb.WriteString(dimStyle.Render(header) + "\n")
	sb.WriteString(dimStyle.Render(divider) + "\n")
	for _, f := range findings {
		sev := severityStyle(f.Severity).Render(fmt.Sprintf("%-10s", f.Severity))
		loc := dimStyle.Render(fmt.Sprintf("%-25s", f.Location))
		sb.WriteString(fmt.Sprintf("%s  %s  %s\n", sev, loc, f.Issue))
	}
	fmt.Println(boxStyle.Render(strings.TrimRight(sb.String(), "\n")))
}

func PrintRisk(score int, reasons []string) {
	fmt.Println(titleStyle.Render("Risk Assessment"))
	bar := riskBar(score)
	label := riskLabel(score)
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("  Risk Score: %s/10  %s  %s\n\n", severityStyle(label).Render(fmt.Sprintf("%d", score)), bar, severityStyle(label).Render(label)))
	sb.WriteString(dimStyle.Render("  Reasons:") + "\n")
	for _, r := range reasons {
		sb.WriteString(fmt.Sprintf("  • %s\n", r))
	}
	fmt.Println(boxStyle.Render(strings.TrimRight(sb.String(), "\n")))
}

func PrintSummary(summary string) {
	fmt.Println(titleStyle.Render("Change Summary"))
	fmt.Println(boxStyle.Render(summary))
	fmt.Println(dimStyle.Render("  Paste this into your GitHub PR description."))
}

func PrintError(msg string) {
	fmt.Println(errorStyle.Render("  Error: " + msg))
}

func PrintSuccess(msg string) {
	fmt.Println(successStyle.Render("  " + msg))
}

type Finding struct {
	Severity string
	Location string
	Issue    string
}

func severityStyle(sev string) lipgloss.Style {
	switch strings.ToUpper(sev) {
	case "HIGH", "CRITICAL":
		return errorStyle
	case "MEDIUM":
		return warnStyle
	default:
		return successStyle
	}
}

func riskBar(score int) string {
	filled := score
	empty := 10 - score
	return successStyle.Render(strings.Repeat("█", filled)) + dimStyle.Render(strings.Repeat("░", empty))
}

func riskLabel(score int) string {
	switch {
	case score >= 7:
		return "HIGH"
	case score >= 4:
		return "MEDIUM"
	default:
		return "LOW"
	}
}
