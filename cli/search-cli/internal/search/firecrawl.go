package search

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

type firecrawlSearchResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Data    struct {
		Web []struct {
			Title       string `json:"title"`
			URL         string `json:"url"`
			Description string `json:"description"`
		} `json:"web"`
	} `json:"data"`
}

func (firecrawlEngine) Name() string { return "firecrawl" }

func (firecrawlEngine) Available(_ config.EngineConfig) bool { return true }

func (firecrawlEngine) Search(ctx context.Context, req EngineRequest) (Result, error) {
	endpoint, err := resolveEndpoint(req.BaseURL, firecrawlDefaultBase, "/v2/search")
	if err != nil {
		return Result{}, err
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultLimit
	}

	headers := map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
	}
	if req.APIKey != "" {
		headers["Authorization"] = "Bearer " + req.APIKey
	}

	payload := map[string]any{
		"query":   req.Query,
		"limit":   limit,
		"sources": []string{"web"},
		"timeout": remainingTimeoutMs(ctx, 30_000, 1_000, 300_000),
	}

	status, body, err := doJSONRequest(ctx, http.MethodPost, endpoint, headers, payload, req.Secrets)
	if err != nil {
		return Result{}, fmt.Errorf("firecrawl: %w", err)
	}
	if status < 200 || status >= 300 {
		return Result{}, classifyFirecrawlError(status, trimErrorBody(body, req.Secrets), req.APIKey != "")
	}

	var parsed firecrawlSearchResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Result{}, fmt.Errorf("firecrawl: decode response: %w", err)
	}
	if !parsed.Success {
		if msg := strings.TrimSpace(parsed.Error); msg != "" {
			return Result{}, fmt.Errorf("firecrawl: %s", config.RedactSecrets(msg, req.Secrets))
		}
		return Result{}, fmt.Errorf("firecrawl: search unsuccessful")
	}

	items := make([]Item, 0, len(parsed.Data.Web))
	for _, r := range parsed.Data.Web {
		items = append(items, Item{
			Title:   strings.TrimSpace(r.Title),
			URL:     strings.TrimSpace(r.URL),
			Snippet: strings.TrimSpace(r.Description),
		})
	}
	return Result{
		Query:  req.Query,
		Engine: "firecrawl",
		Items:  items,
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
