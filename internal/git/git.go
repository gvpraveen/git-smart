package git

import (
	"fmt"
	"os/exec"
	"strings"
)

func GetStagedDiff() (string, error) {
	out, err := exec.Command("git", "diff", "--staged").Output()
	if err != nil {
		return "", fmt.Errorf("failed to get staged diff: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func GetBranchDiff(base string) (string, error) {
	out, err := exec.Command("git", "diff", base+"...HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("failed to get branch diff: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func GetRecentLog(n int) (string, error) {
	out, err := exec.Command("git", "log", "--oneline", fmt.Sprintf("-%d", n)).Output()
	if err != nil {
		return "", fmt.Errorf("failed to get git log: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func GetChangedFiles() ([]string, error) {
	out, err := exec.Command("git", "diff", "--staged", "--name-only").Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get changed files: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var files []string
	for _, l := range lines {
		if l != "" {
			files = append(files, l)
		}
	}
	return files, nil
}

func GetCurrentBranch() (string, error) {
	out, err := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func GetRemoteURL() (string, error) {
	out, err := exec.Command("git", "remote", "get-url", "origin").Output()
	if err != nil {
		return "", fmt.Errorf("failed to get remote URL: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}
