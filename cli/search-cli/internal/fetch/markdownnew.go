package fetch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
)

const markdownnewDefaultBase = "https://markdown.new"

type markdownnewEngine struct{}

type markdownnewFetchResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	URL     string `json:"url"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (markdownnewEngine) Name() string { return "markdownnew" }

func (markdownnewEngine) Available(_ config.EngineConfig) bool { return true }

func (markdownnewEngine) Fetch(ctx context.Context, req EngineRequest) (Result, error) {
	endpoint, err := resolveEndpoint(req.BaseURL, markdownnewDefaultBase, "/")
	if err != nil {
		return Result{}, err
	}

	maxChars := req.MaxChars
	if maxChars <= 0 {
		maxChars = defaultMaxChars
	}

	headers := map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
		"User-Agent":   "search-cli/1.0",
	}

	payload := map[string]any{
		"url":           req.URL,
		"method":        "auto",
		"retain_images": false,
	}

	status, body, err := doJSONRequest(ctx, http.MethodPost, endpoint, headers, payload, req.Secrets)
	if err != nil {
		return Result{}, fmt.Errorf("markdownnew: %w", err)
	}
	if status < 200 || status >= 300 {
		detail := trimErrorBody(body, req.Secrets)
		if detail != "" {
			return Result{}, fmt.Errorf("markdownnew returned HTTP %d: %s", status, detail)
		}
		return Result{}, fmt.Errorf("markdownnew returned HTTP %d", status)
	}

	var parsed markdownnewFetchResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Result{}, fmt.Errorf("markdownnew: decode response: %w", err)
	}
	if !parsed.Success {
		msg := strings.TrimSpace(parsed.Error)
		if msg == "" {
			msg = "fetch request failed"
		}
		return Result{}, fmt.Errorf("markdownnew: %s", msg)
	}

	rawContent := strings.TrimSpace(parsed.Content)
	if rawContent == "" {
		return Result{}, errors.New("markdownnew returned empty content")
	}

	content, truncated := truncateRunes(rawContent, maxChars)
	finalURL := strings.TrimSpace(parsed.URL)
	if finalURL == "" {
		finalURL = req.URL
	}

	return Result{
		URL:         finalURL,
		Title:       strings.TrimSpace(parsed.Title),
		Engine:      "markdownnew",
		ContentType: "text/markdown",
		Markdown:    content,
		Truncated:   truncated,
	}, nil
}
