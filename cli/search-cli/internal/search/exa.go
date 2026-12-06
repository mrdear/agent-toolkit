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

const exaDefaultBase = "https://api.exa.ai"

type exaEngine struct{}

type exaSearchResponse struct {
	Results []struct {
		Title         string   `json:"title"`
		URL           string   `json:"url"`
		PublishedDate string   `json:"publishedDate"`
		Highlights    []string `json:"highlights"`
	} `json:"results"`
}

func (exaEngine) Name() string { return "exa" }

func (exaEngine) Available(cfg config.EngineConfig) bool {
	return len(config.SplitAPIKeys(cfg.APIKey)) > 0
}

func (exaEngine) Search(ctx context.Context, req EngineRequest) (Result, error) {
	if req.APIKey == "" {
		return Result{}, errors.New("exa requires an API key (set EXA_API_KEY or run: search-cli config set exa.apiKey <key>)")
	}

	endpoint, err := resolveEndpoint(req.BaseURL, exaDefaultBase, "/search")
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
		"x-api-key":    req.APIKey,
	}
	payload := map[string]any{
		"query":      req.Query,
		"numResults": limit,
		"contents":   map[string]any{"highlights": true},
	}

	status, body, err := doJSONRequest(ctx, http.MethodPost, endpoint, headers, payload, req.Secrets)
	if err != nil {
		return Result{}, fmt.Errorf("exa: %w", err)
	}
	if status < 200 || status >= 300 {
		return Result{}, classifyExaError(status, trimErrorBody(body, req.Secrets))
	}

	var parsed exaSearchResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Result{}, fmt.Errorf("exa: decode response: %w", err)
	}

	items := make([]Item, 0, len(parsed.Results))
	for _, r := range parsed.Results {
		snippet := ""
		if len(r.Highlights) > 0 {
			snippet = strings.TrimSpace(r.Highlights[0])
		}
		items = append(items, Item{
			Title:       strings.TrimSpace(r.Title),
			URL:         strings.TrimSpace(r.URL),
			Snippet:     snippet,
			PublishedAt: strings.TrimSpace(r.PublishedDate),
		})
	}
	return Result{
		Query:  req.Query,
		Engine: "exa",
		Items:  items,
	}, nil
}

func classifyExaError(status int, detail string) error {
	msg := fmt.Sprintf("exa returned HTTP %d", status)
	if detail != "" {
		msg += ": " + detail
	}
	err := fmt.Errorf("%s", msg)
	if status >= 500 {
		return err
	}
	if status == 401 || status == 402 || status == 403 || status == 429 || looksLikeQuotaError(detail) {
		return &keyFailureError{err: err}
	}
	return err
}
