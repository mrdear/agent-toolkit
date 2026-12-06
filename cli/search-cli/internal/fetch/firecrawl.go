package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
)

const firecrawlDefaultBase = "https://api.firecrawl.dev"

type firecrawlEngine struct{}

type firecrawlScrapeResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Data    struct {
		Markdown string `json:"markdown"`
		Metadata struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			StatusCode  *int   `json:"statusCode"`
			SourceURL   string `json:"sourceURL"`
		} `json:"metadata"`
	} `json:"data"`
}

func (firecrawlEngine) Name() string { return "firecrawl" }

func (firecrawlEngine) Available(_ config.EngineConfig) bool { return true }

func (firecrawlEngine) Fetch(ctx context.Context, req EngineRequest) (Result, error) {
	endpoint, err := resolveEndpoint(req.BaseURL, firecrawlDefaultBase, "/v2/scrape")
	if err != nil {
		return Result{}, err
	}

	headers := map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
	}
	if req.APIKey != "" {
		headers["Authorization"] = "Bearer " + req.APIKey
	}

	payload := map[string]any{
		"url":                 req.URL,
		"formats":             []string{"markdown"},
		"onlyMainContent":     true,
		"maxAge":              0,
		"storeInCache":        false,
		"skipTlsVerification": false,
		"timeout":             remainingTimeoutMs(ctx, 30_000, 1_000, 300_000),
	}

	status, body, err := doJSONRequest(ctx, http.MethodPost, endpoint, headers, payload, req.Secrets)
	if err != nil {
		return Result{}, fmt.Errorf("firecrawl: %w", err)
	}
	if status < 200 || status >= 300 {
		return Result{}, classifyFirecrawlError(status, trimErrorBody(body, req.Secrets), req.APIKey != "")
	}

	var parsed firecrawlScrapeResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Result{}, fmt.Errorf("firecrawl: decode response: %w", err)
	}

	if parsed.Data.Metadata.StatusCode != nil {
		code := *parsed.Data.Metadata.StatusCode
		if code < 200 || code >= 300 {
			return Result{}, fmt.Errorf("firecrawl: target page returned HTTP %d", code)
		}
	}
	if !parsed.Success {
		if msg := strings.TrimSpace(parsed.Error); msg != "" {
			return Result{}, fmt.Errorf("firecrawl: %s", config.RedactSecrets(msg, req.Secrets))
		}
		return Result{}, fmt.Errorf("firecrawl: scrape unsuccessful")
	}

	markdown, truncated := truncateRunes(strings.TrimSpace(parsed.Data.Markdown), req.MaxChars)
	finalURL := strings.TrimSpace(parsed.Data.Metadata.SourceURL)
	if finalURL == "" {
		finalURL = req.URL
	}

	return Result{
		URL:         finalURL,
		Title:       strings.TrimSpace(parsed.Data.Metadata.Title),
		Engine:      "firecrawl",
		ContentType: "text/markdown",
		Markdown:    markdown,
		Truncated:   truncated,
	}, nil
}

func classifyFirecrawlError(status int, detail string, hasKey bool) error {
	msg := fmt.Sprintf("firecrawl returned HTTP %d", status)
	if detail != "" {
		msg += ": " + detail
	}
	err := fmt.Errorf("%s", msg)
	if status >= 500 {
		return err
	}
	if hasKey && (status == 401 || status == 402 || status == 403 || status == 429 || looksLikeQuotaError(detail)) {
		return &keyFailureError{err: err}
	}
	return err
}
