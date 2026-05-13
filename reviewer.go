package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func getAIReview(prTitle, diff string) (string, error) {
	prompt := "You are a senior software engineer doing a code review.\n\n" +
		"PR Title: " + prTitle + "\n\n" +
		"Diff:\n" + diff + "\n\n" +
		"Write a concise review with these sections:\n" +
		"## Summary\n" +
		"## Issues Found\n" +
		"## Suggestions\n" +
		"## Verdict (one of: Looks good / Needs minor changes / Needs major changes)\n\n" +
		"Be direct and specific. Use markdown."

	reqBody := map[string]interface{}{
		"model":      "llama-3.3-70b-versatile",
		"max_tokens": 1000,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+os.Getenv("GROQ_API_KEY"))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("parse error: %w — body: %s", err, string(respBody))
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("empty response from Groq")
	}

	return "AI Code Review\n\n" + result.Choices[0].Message.Content, nil
}
