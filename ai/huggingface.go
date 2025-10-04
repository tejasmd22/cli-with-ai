package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/tejasmd22/cli-with-ai/utils"
)

type HFIntentParser struct {
	token string
}

func NewHFIntentParser() *HFIntentParser {
	token := os.Getenv("HUGGINGFACE_API_TOKEN")
	if token == "" {
		return nil // Will trigger fallback
	}
	
	return &HFIntentParser{
		token: token,
	}
}

func (hf *HFIntentParser) ParseIntent(prompt string) (utils.GreetingOptions, error) {
	systemPrompt := fmt.Sprintf(`Extract information from this message and respond ONLY in this exact format:

NAME: [extract the person's name]
DAY: [true if they want day/date info, false otherwise]
TIME: [true if they want time info, false otherwise]

Message: "%s"

Response (use exact format above):`, prompt)

	// Use Hugging Face Router API with chat completions format
	reqBody := map[string]interface{}{
		"model": "openai/gpt-oss-20b:fireworks-ai",
		"messages": []map[string]interface{}{
			{
				"role":    "user",
				"content": systemPrompt,
			},
		},
		"max_tokens":  150, // Increased token limit further
		"temperature": 0.1,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return utils.GreetingOptions{}, fmt.Errorf("failed to marshal request: %v", err)
	}

	url := "https://router.huggingface.co/v1/chat/completions"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return utils.GreetingOptions{}, fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+hf.token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return utils.GreetingOptions{}, fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return utils.GreetingOptions{}, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return utils.GreetingOptions{}, fmt.Errorf("failed to read response: %v", err)
	}

	// Parse chat completions response format
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return utils.GreetingOptions{}, fmt.Errorf("failed to parse response: %v", err)
	}

	choices, ok := response["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return utils.GreetingOptions{}, fmt.Errorf("no choices in response")
	}

	firstChoice, ok := choices[0].(map[string]interface{})
	if !ok {
		return utils.GreetingOptions{}, fmt.Errorf("invalid choice format")
	}

	message, ok := firstChoice["message"].(map[string]interface{})
	if !ok {
		return utils.GreetingOptions{}, fmt.Errorf("invalid message format")
	}

	// Try both content and reasoning_content fields
	var generatedText string
	if content, ok := message["content"].(string); ok {
		generatedText = content
	} else if reasoningContent, ok := message["reasoning_content"].(string); ok {
		generatedText = reasoningContent
	} else {
		return utils.GreetingOptions{}, fmt.Errorf("no content or reasoning_content found in message")
	}

	return hf.parseResponse(generatedText)
}

func (hf *HFIntentParser) parseResponse(response string) (utils.GreetingOptions, error) {
	var opts utils.GreetingOptions
	
	// Clean up response
	response = strings.TrimSpace(response)
	
	// Extract name
	nameRegex := regexp.MustCompile(`NAME:\s*(.+?)(?:\n|$)`)
	if match := nameRegex.FindStringSubmatch(response); len(match) > 1 {
		opts.Name = strings.TrimSpace(match[1])
	}
	
	// Extract day preference
	dayRegex := regexp.MustCompile(`DAY:\s*(true|false)`)
	if match := dayRegex.FindStringSubmatch(response); len(match) > 1 {
		opts.ShowDate = match[1] == "true"
	}
	
	// Extract time preference
	timeRegex := regexp.MustCompile(`TIME:\s*(true|false)`)
	if match := timeRegex.FindStringSubmatch(response); len(match) > 1 {
		opts.ShowTime = match[1] == "true"
	}
	
	if opts.Name == "" {
		return opts, fmt.Errorf("could not extract name from prompt")
	}
	
	return opts, nil
}

// ParseWithFallback parses intent using regex patterns as fallback
func ParseWithFallback(prompt string) (utils.GreetingOptions, error) {
	opts := utils.GreetingOptions{}
	
	// Extract name using regex patterns
	namePatterns := []string{
		`(?i)my name is (\w+)`,
		`(?i)i'm (\w+)`,
		`(?i)i am (\w+)`,
		`(?i)call me (\w+)`,
		`(?i)greet (\w+)`,
		`(?i)hello (\w+)`,
	}
	
	for _, pattern := range namePatterns {
		re := regexp.MustCompile(pattern)
		if matches := re.FindStringSubmatch(prompt); len(matches) > 1 {
			opts.Name = utils.ToTitle(matches[1])
			break
		}
	}

	// Check for date/time requests
	opts.ShowDate = regexp.MustCompile(`(?i)(date|day|today|what day)`).MatchString(prompt)
	opts.ShowTime = regexp.MustCompile(`(?i)(time|clock|what time)`).MatchString(prompt)

	return opts, nil
}

// QueryHuggingFace is a simple query function for backward compatibility
func QueryHuggingFace(prompt string) (string, error) {
	parser := NewHFIntentParser()
	if parser == nil {
		return "", fmt.Errorf("HUGGINGFACE_API_TOKEN environment variable not set")
	}
	
	systemPrompt := fmt.Sprintf("Respond to this greeting: %s", prompt)
	
	// Use Hugging Face Router API with chat completions format
	reqBody := map[string]interface{}{
		"model": "openai/gpt-oss-20b:fireworks-ai",
		"messages": []map[string]interface{}{
			{
				"role":    "user",
				"content": systemPrompt,
			},
		},
		"max_tokens":  50,
		"temperature": 0.7,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %v", err)
	}

	url := "https://router.huggingface.co/v1/chat/completions"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+parser.token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %v", err)
	}

	// Parse chat completions response format
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("failed to parse response: %v", err)
	}

	choices, ok := response["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	firstChoice, ok := choices[0].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid choice format")
	}

	message, ok := firstChoice["message"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid message format")
	}

	// Try both content and reasoning_content fields
	var generatedText string
	if content, ok := message["content"].(string); ok {
		generatedText = content
	} else if reasoningContent, ok := message["reasoning_content"].(string); ok {
		generatedText = reasoningContent
	} else {
		return "", fmt.Errorf("no content or reasoning_content found in message")
	}

	return generatedText, nil
}
