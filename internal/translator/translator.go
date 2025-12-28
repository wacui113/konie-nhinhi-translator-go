package translator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"translator-go/internal/env"
	"translator-go/internal/fileutils"
	"translator-go/internal/regexutils"
)

type Options struct {
	Model        string
	SystemPrompt string
	Template     string
}

// Request/Response structs for Gemini API
type Part struct {
	Text string `json:"text,omitempty"`
}

type Content struct {
	Role  string `json:"role,omitempty"`
	Parts []Part `json:"parts"`
}

type GenerateContentRequest struct {
	Contents          []Content         `json:"contents"`
	SystemInstruction *Content          `json:"system_instruction,omitempty"`
	GenerationConfig  *GenerationConfig `json:"generationConfig,omitempty"`
	Tools             []Tool            `json:"tools,omitempty"`
}

type GenerationConfig struct {
	Temperature    float64         `json:"temperature,omitempty"`
	ThinkingConfig *ThinkingConfig `json:"thinkingConfig,omitempty"`
}

type ThinkingConfig struct {
	ThinkingLevel   string `json:"thinkingLevel,omitempty"`
	IncludeThoughts bool   `json:"includeThoughts,omitempty"`
}

type Tool struct {
	GoogleSearch *GoogleSearch `json:"googleSearch,omitempty"`
}

type GoogleSearch struct {
	// Empty struct as per sample
}

type GenerateContentResponse struct {
	Candidates []Candidate `json:"candidates"`
	UsageMetadata Usage    `json:"usageMetadata"`
}

type Candidate struct {
	Content      Content `json:"content"`
	FinishReason string  `json:"finishReason"`
}

type Usage struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}

func Translate(text string, opts Options) (string, error) {
	if opts.Model == "" {
		opts.Model = env.Current.DefaultModel
	}
	if opts.SystemPrompt == "" {
		opts.SystemPrompt = env.Current.DefaultSystemPrompt
	}
	if opts.Template == "" {
		opts.Template = env.Current.TranslationTemplate
	}

	apiKey := env.Current.GoogleAPIKey
	if apiKey == "" {
		return "", fmt.Errorf("GOOGLE_API_KEY is not set")
	}

	// Read system instruction
	sysPromptContent, err := fileutils.ReadUnicodeFile(opts.SystemPrompt)
	if err != nil {
		return "", fmt.Errorf("failed to read system prompt: %v", err)
	}

	// Load template and replace placeholders
	templateContent, err := fileutils.ReadUnicodeFile(opts.Template)
	if err != nil {
		return "", fmt.Errorf("failed to read translation template: %v", err)
	}

	prompt := regexutils.ReplaceTemplatePlaceholders(templateContent, map[string]string{
		"text": text,
	})

	// Construct request
	reqBody := GenerateContentRequest{
		Contents: []Content{
			{
				Role: "user",
				Parts: []Part{
					{Text: prompt},
				},
			},
		},
		SystemInstruction: &Content{
			Parts: []Part{
				{Text: sysPromptContent},
			},
		},
	}

	// Add tools and thinking config if using gemini-3-pro-preview or similar thinking models
	// For now, we add them if the model ID contains "gemini-3" or as per user request
	// But the user's sample explicitly has them.
	// We'll add them if the model seems to be the one requested.
	// Actually, let's just add them. If the model doesn't support them, it might error, but the user asked to adapt to the sample.
	
	// Only add ThinkingConfig if it's a model that supports it (like gemini-3-pro-preview or flash-thinking)
	// We can try adding it always if the user is forcing this adaptation.
	
	// reqBody.Tools = []Tool{
	// 	{GoogleSearch: &GoogleSearch{}},
	// }
	
	//reqBody.GenerationConfig = &GenerationConfig{
	//	ThinkingConfig: &ThinkingConfig{
	//		ThinkingLevel: "HIGH",
	//	},
	//}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %v", err)
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", opts.Model, apiKey)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 120 * time.Second, // Increased timeout for thinking models
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var genResp GenerateContentResponse
	if err := json.NewDecoder(resp.Body).Decode(&genResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %v", err)
	}

	if len(genResp.Candidates) == 0 || len(genResp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no content generated")
	}

	// Concatenate all parts (usually just one)
	var result string
	for _, part := range genResp.Candidates[0].Content.Parts {
		result += part.Text
	}
	
	// If thinking model, sometimes the thought process is in separate parts or metadata?
	// The API returns thoughts if includeThoughts is true, usually in a separate field or part.
	// But here we just want the text.

	return result, nil
}
