package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type anthropicReq struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	Messages  []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicResp struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

func getAIReview(prTitle, diff string) (string, error) {
	prompt := fmt.Sprintf(`You are a senior software engineer doing a 
code review.

PR Title: %s

Diff:
%s

Write a concise, helpful review with these sections:
## Summary
What this PR does (1-2 sentences).

## Issues Found
List any bugs, security risks, or edge cases. If none, say "No critical 
issues found."

## Suggestions
Specific improvements with code examples if helpful.

## Verdict
One of: ✅ Looks good | ⚠️ Needs minor changes | 🔴 Needs major changes

Be direct and specific. Use markdown.`, prTitle, diff)

	reqBody := anthropicReq{
		Model:     "claude-sonnet-4-20250514",
		MaxTokens: 1000,
		Messages:  []message{{Role: "user", Content: prompt}},
	}

	body, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", 
"https://api.anthropic.com/v1/messages", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", os.Getenv("ANTHROPIC_API_KEY"))
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result anthropicResp
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if len(result.Content) == 0 {
		return "", fmt.Errorf("empty response from API")
	}

	return "🤖 **AI Code Review** (powered by Claude)\n\n" + 
result.Content[0].Text, nil
}
