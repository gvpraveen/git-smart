package github

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
)

type PRPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Head  string `json:"head"`
	Base  string `json:"base"`
}

type PRResponse struct {
	HTMLURL string `json:"html_url"`
	Number  int    `json:"number"`
	Message string `json:"message,omitempty"`
}

type PRDiff struct {
	Title  string
	Body   string
	Diff   string
	Number int
}

func token() (string, error) {
	t := os.Getenv("GITHUB_TOKEN")
	if t == "" {
		return "", fmt.Errorf("GITHUB_TOKEN not set in .env")
	}
	return t, nil
}

func CreatePR(owner, repo, head, base, title, body string) (*PRResponse, error) {
	tok, err := token()
	if err != nil {
		return nil, err
	}

	payload := PRPayload{Title: title, Body: body, Head: head, Base: base}
	data, _ := json.Marshal(payload)

	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/pulls", owner, repo)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(data))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GitHub API request failed: %w", err)
	}
	defer resp.Body.Close()

	body2, _ := io.ReadAll(resp.Body)
	var pr PRResponse
	json.Unmarshal(body2, &pr)

	if pr.Message != "" {
		return nil, fmt.Errorf("GitHub error: %s", pr.Message)
	}
	return &pr, nil
}

func FetchPRDiff(prURL string) (*PRDiff, error) {
	tok, err := token()
	if err != nil {
		return nil, err
	}

	owner, repo, number, err := parsePRURL(prURL)
	if err != nil {
		return nil, err
	}

	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/pulls/%s", owner, repo, number)
	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Accept", "application/vnd.github.diff")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch PR: %w", err)
	}
	defer resp.Body.Close()

	diffBytes, _ := io.ReadAll(resp.Body)
	return &PRDiff{Diff: string(diffBytes)}, nil
}

func ParseOwnerRepo(remoteURL string) (string, string, error) {
	remoteURL = strings.TrimSpace(remoteURL)
	re := regexp.MustCompile(`github\.com[:/](.+)/(.+?)(?:\.git)?$`)
	m := re.FindStringSubmatch(remoteURL)
	if len(m) < 3 {
		return "", "", fmt.Errorf("could not parse GitHub owner/repo from: %s", remoteURL)
	}
	return m[1], m[2], nil
}

func parsePRURL(prURL string) (owner, repo, number string, err error) {
	re := regexp.MustCompile(`github\.com/([^/]+)/([^/]+)/pull/(\d+)`)
	m := re.FindStringSubmatch(prURL)
	if len(m) < 4 {
		return "", "", "", fmt.Errorf("invalid GitHub PR URL: %s", prURL)
	}
	return m[1], m[2], m[3], nil
}
