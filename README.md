# git-smart

AI-powered Git workflow assistant. Uses a local LLM via [Ollama](https://ollama.com) to suggest commit messages, review code, assess deployment risk, summarize changes, and create GitHub PRs — all from your terminal.

## Requirements

- [Go 1.21+](https://go.dev/dl/)
- [Ollama](https://ollama.com/download) running locally
- A GitHub Personal Access Token (for PR commands)

## Setup

**1. Install and start Ollama:**
```bash
brew install ollama
brew services start ollama
ollama pull qwen2.5-coder:3b
```

**2. Clone and build:**
```bash
git clone https://github.com/gvpraveen/git-smart
cd git-smart
go build -o git-smart .
```

**3. Configure:**
```bash
cp .env.example .env
```

Edit `.env`:
```
GITHUB_TOKEN=your_personal_access_token
OLLAMA_URL=http://localhost:11434
OLLAMA_MODEL=qwen2.5-coder:3b
```

## Commands

### `commit`
Suggests 3 commit messages in [Conventional Commits](https://www.conventionalcommits.org/) format for your staged changes.

```bash
git add <files>
./git-smart commit
```

### `review`
Reviews staged changes for bugs, security issues, and bad practices.

```bash
git add <files>
./git-smart review
```

### `risk`
Scores the deployment risk of your staged changes from 1–10 with reasons.

```bash
git add <files>
./git-smart risk
```

### `summarize`
Generates a plain English summary of recent commits or branch changes.

```bash
# Summarize last 5 commits
./git-smart summarize

# Summarize changes vs a base branch
./git-smart summarize --base main

# Summarize last N commits
./git-smart summarize --commits 10
```

### `pr create`
Generates a PR title and description using AI, then creates the PR on GitHub.

```bash
./git-smart pr create
./git-smart pr create --base main
```

### `pr check <url>`
Reviews an existing GitHub PR by fetching its diff and running a code review.

```bash
./git-smart pr check https://github.com/owner/repo/pull/123
```

## Configuration

All settings via environment variables (or `.env` file):

| Variable | Default | Description |
|---|---|---|
| `OLLAMA_URL` | `http://localhost:11434` | Ollama server URL |
| `OLLAMA_MODEL` | `llama3.2` | Model to use |
| `GITHUB_TOKEN` | — | Required for `pr` commands |

## Recommended Models

| Model | Size | Notes |
|---|---|---|
| `qwen2.5-coder:3b` | ~2GB | Best balance for code tasks |
| `qwen2.5-coder:1.5b` | ~1GB | Faster, slightly weaker |
| `llama3.2:3b` | ~2GB | Good general purpose |
| `phi4-mini` | ~2.5GB | Strong reasoning |

## Tech Stack

- [Cobra](https://github.com/spf13/cobra) — CLI framework
- [Ollama](https://ollama.com) — local LLM inference
- [Lipgloss](https://github.com/charmbracelet/lipgloss) — terminal UI styling
- [godotenv](https://github.com/joho/godotenv) — `.env` file support
- GitHub REST API — PR creation and review
