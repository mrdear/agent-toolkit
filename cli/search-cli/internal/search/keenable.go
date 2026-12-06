package search

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
)

const (
	keenableDefaultBase = "https://api.keenable.ai"
	keenableMaxLimit    = 50
)

type keenableEngine struct{}

type keenableSearchResponse struct {
	Results []struct {
		Title       string `json:"title"`
		URL         string `json:"url"`
		Snippet     string `json:"snippet"`
		Description string `json:"description"`
		PublishedAt string `json:"published_at"`
	} `json:"results"`
}

func (keenableEngine) Name() string { return "keenable" }

func (keenableEngine) Available(_ config.EngineConfig) bool { return true }

func (keenableEngine) Search(ctx context.Context, req EngineRequest) (Result, error) {
	pathname := "/v1/search/public"
	headers := map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
	}
	if req.APIKey != "" {
		pathname = "/v1/search"
		headers["x-api-key"] = req.APIKey
	} else {
		headers["x-keenable-title"] = "search-cli"
	}

	endpoint, err := resolveEndpoint(req.BaseURL, keenableDefaultBase, pathname)
	if err != nil {
		return Result{}, err
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > keenableMaxLimit {
		limit = keenableMaxLimit
	}

	payload := map[string]any{
		"query":       req.Query,
		"max_results": limit,
	}

	status, body, err := doJSONRequest(ctx, http.MethodPost, endpoint, headers, payload, req.Secrets)
	if err != nil {
		return Result{}, fmt.Errorf("keenable: %w", err)
	}
	if status < 200 || status >= 300 {
		return Result{}, classifyKeenableError(status, trimErrorBody(body, req.Secrets), req.APIKey != "")
	}

	var parsed keenableSearchResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Result{}, fmt.Errorf("keenable: decode response: %w", err)
	}

	items := make([]Item, 0, len(parsed.Results))
	for _, r := range parsed.Results {
		snippet := strings.TrimSpace(r.Snippet)
		if snippet == "" {
			snippet = strings.TrimSpace(r.Description)
		}
		items = append(items, Item{
			Title:       strings.TrimSpace(r.Title),
			URL:         strings.TrimSpace(r.URL),
			Snippet:     snippet,
			PublishedAt: strings.TrimSpace(r.PublishedAt),
		})
	}
	return Result{
		Query:  req.Query,
		Engine: "keenable",
		Items:  items,
	}, nil
}

func classifyKeenableError(status int, detail string, hasKey bool) error {
	msg := fmt.Sprintf("keenable returned HTTP %d", status)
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
