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

const jinaSearchDefaultBase = "https://s.jina.ai"

type jinaEngine struct{}

type jinaSearchResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    []struct {
		Title       string `json:"title"`
		URL         string `json:"url"`
		Description string `json:"description"`
		Content     string `json:"content"`
		Date        string `json:"date"`
	} `json:"data"`
}

func (jinaEngine) Name() string { return "jina" }

func (jinaEngine) Available(cfg config.EngineConfig) bool {
	return len(config.SplitAPIKeys(cfg.APIKey)) > 0
}

func (jinaEngine) Search(ctx context.Context, req EngineRequest) (Result, error) {
	if req.APIKey == "" {
		return Result{}, errors.New("jina search requires an API key (set JINA_API_KEY or run: search-cli config set jina.apiKey <key>)")
	}

	endpoint, err := resolveEndpoint(req.BaseURL, jinaSearchDefaultBase, "/")
	if err != nil {
		return Result{}, err
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultLimit
	}

	headers := map[string]string{
		"Content-Type":   "application/json",
		"Accept":         "application/json",
		"Authorization":  "Bearer " + req.APIKey,
		"X-Respond-With": "no-content",
		"User-Agent":     "search-cli/1.0",
	}
	payload := map[string]any{
		"q":   req.Query,
		"num": limit,
	}

	status, body, err := doJSONRequest(ctx, http.MethodPost, endpoint, headers, payload, req.Secrets)
	if err != nil {
		return Result{}, fmt.Errorf("jina: %w", err)
	}
	if status < 200 || status >= 300 {
		return Result{}, classifyJinaError(status, trimErrorBody(body, req.Secrets))
	}

	var parsed jinaSearchResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Result{}, fmt.Errorf("jina: decode response: %w", err)
	}
	if parsed.Code != 0 && (parsed.Code < 200 || parsed.Code >= 300) {
		return Result{}, classifyJinaError(parsed.Code, strings.TrimSpace(parsed.Message))
	}

	items := make([]Item, 0, len(parsed.Data))
	for _, r := range parsed.Data {
		snippet := strings.TrimSpace(r.Description)
		if snippet == "" {
			snippet = strings.TrimSpace(r.Content)
		}
		items = append(items, Item{
			Title:       strings.TrimSpace(r.Title),
			URL:         strings.TrimSpace(r.URL),
			Snippet:     snippet,
			PublishedAt: strings.TrimSpace(r.Date),
		})
		if len(items) >= limit {
			break
		}
	}

	return Result{
		Query:  req.Query,
		Engine: "jina",
		Items:  items,
	}, nil
}

func classifyJinaError(status int, detail string) error {
	msg := fmt.Sprintf("jina returned HTTP %d", status)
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
