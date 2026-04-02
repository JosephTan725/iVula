package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type DeepSeekRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type DeepSeekResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

func CallDeepSeek(prompt string) (string, error) {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	apiUrl := "https://api.deepseek.com/v1/chat/completions" // Example URL, adjust as needed

	reqBody := DeepSeekRequest{
		Model: "deepseek-reasoner",
		Messages: []Message{
			{Role: "system", Content: "You are an expert cybersecurity AI agent."},
			{Role: "user", Content: prompt},
		},
		Temperature: 0.7,
	}

	jsonData, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", apiUrl, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("API error: %s", string(body))
	}

	var dsResp DeepSeekResponse
	json.Unmarshal(body, &dsResp)

	if len(dsResp.Choices) > 0 {
		return dsResp.Choices[0].Message.Content, nil
	}

	return "", fmt.Errorf("no response from AI")
}
