# AI Code Reviewer

A GitHub webhook service that automatically reviews pull requests using 
Claude AI.

## What it does

When a pull request is opened or updated, this service:
1. Fetches the PR diff
2. Sends it to Claude for analysis
3. Posts a structured review as a PR comment

## Setup

### Prerequisites
- Go 1.21+
- GitHub Personal Access Token (repo scope)
- Anthropic API key

### Environment variables
| Variable | Description |
|---|---|
| `GITHUB_TOKEN` | GitHub PAT with repo access |
| `WEBHOOK_SECRET` | Secret string for webhook verification |
| `ANTHROPIC_API_KEY` | Your Anthropic API key |

### Run locally
```bash
export GITHUB_TOKEN=... WEBHOOK_SECRET=... ANTHROPIC_API_KEY=...
go run .
```

### Deploy to Railway
[![Deploy on 
Railway](https://railway.app/button.svg)](https://railway.app)

1. Fork this repo
2. Connect to Railway
3. Add environment variables
4. Set webhook URL to your Railway domain

## Architecture
