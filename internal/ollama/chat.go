package ollama

import (
	"AI/config"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type ChatRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type ChatResponse struct {
	Response string `json:"response"`
}

func ChatToModelAI(question string, contextText string) (string, error) {
	prompt := "Context: " + contextText + " Question: " + question

	payload := ChatRequest{
		Model:  config.LoadConfig().MODEL_AI,
		Prompt: prompt,
		Stream: config.LoadConfig().APP_STREAM,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal chat request: %w", err)
	}

	resp, err := http.Post(config.LoadConfig().URL_AI, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result ChatResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse ai response: %w", err)
	}

	return result.Response, nil
}

func ChatStreamToModelAI(question string, contextText string, writer io.Writer) error {
	prompt := "Context: " + contextText + " Question: " + question

	payload := ChatRequest{
		Model:  config.LoadConfig().MODEL_AI,
		Prompt: prompt,
		Stream: true,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal chat request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, config.LoadConfig().URL_AI, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("ai integration request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ai integration returned status %d", resp.StatusCode)
	}

	// stream words as SSE events to the client
	scanner := bufio.NewScanner(resp.Body)
	scanner.Split(bufio.ScanWords)

	flusher, _ := writer.(http.Flusher)

	for scanner.Scan() {
		word := scanner.Text()
		fmt.Println("ai token:", word)
		// send as SSE data event per word
		if _, werr := writer.Write([]byte("data: " + word + "\n\n")); werr != nil {
			return werr
		}
		if flusher != nil {
			flusher.Flush()
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}
