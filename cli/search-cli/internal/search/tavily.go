package search

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
)

const tavilyDefaultBase = "https://api.tavily.com"

type tavilyEngine struct{}

type tavilySearchResponse struct {
	Answer  string `json:"answer"`
	Results []struct {
		Title   string `json:"title"`
		URL     string `json:"url"`
		Content string `json:"content"`
	} `json:"results"`
}

func (tavilyEngine) Name() string { return "tavily" }

func (tavilyEngine) Available(cfg config.EngineConfig) bool {
	return len(config.SplitAPIKeys(cfg.APIKey)) > 0
}

func (tavilyEngine) Search(ctx context.Context, req EngineRequest) (Result, error) {
	if req.APIKey == "" {
		return Result{}, errors.New("tavily requires an API key (set TAVILY_API_KEY or run: search-cli config set tavily.apiKey <key>)")
	}

	endpoint, err := resolveEndpoint(req.BaseURL, tavilyDefaultBase, "/search")
	if err != nil {
		return Result{}, err
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultLimit
	}

	headers := map[string]string{
		"Content-Type":  "application/json",
		"Accept":        "application/json",
		"Authorization": "Bearer " + req.APIKey,
	}
	payload := map[string]any{
		"query":          req.Query,
		"search_depth":   "basic",
		"include_answer": true,
		"max_results":    limit,
	}

	status, body, err := doJSONRequest(ctx, http.MethodPost, endpoint, headers, payload, req.Secrets)
	if err != nil {
		return Result{}, fmt.Errorf("tavily: %w", err)
	}
	if status < 200 || status >= 300 {
		return Result{}, classifyTavilyError(status, trimErrorBody(body, req.Secrets))
	}

	var parsed tavilySearchResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Result{}, fmt.Errorf("tavily: decode response: %w", err)
	}

	items := make([]Item, 0, len(parsed.Results))
	for _, r := range parsed.Results {
		items = append(items, Item{
			Title:   strings.TrimSpace(r.Title),
			URL:     strings.TrimSpace(r.URL),
			Snippet: strings.TrimSpace(r.Content),
		})
	}
	return Result{
		Query:  req.Query,
		Engine: "tavily",
		Answer: strings.TrimSpace(parsed.Answer),
		Items:  items,
	}, nil
}

func classifyTavilyError(status int, detail string) error {
	msg := fmt.Sprintf("tavily returned HTTP %d", status)
	if detail != "" {
		msg += ": " + detail
	}
	err := fmt.Errorf("%s", msg)
	if status >= 500 {
		return err
	}
	if status == 401 || status == 402 || status == 403 || status == 429 || status == 432 || status == 433 || looksLikeQuotaError(detail) {
		return &keyFailureError{err: err}
	}
	return err
}
