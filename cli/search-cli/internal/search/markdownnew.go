package search

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
)

const markdownnewDefaultBase = "https://markdown.new"

type markdownnewEngine struct{}

type markdownnewSearchResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Results []struct {
		Title   string `json:"title"`
		Link    string `json:"link"`
		Snippet string `json:"snippet"`
	} `json:"results"`
	Extracted []struct {
		URL     string `json:"url"`
		Title   string `json:"title"`
		Snippet string `json:"snippet"`
	} `json:"extracted"`
}

func (markdownnewEngine) Name() string { return "markdownnew" }

func (markdownnewEngine) Available(_ config.EngineConfig) bool { return true }

func (markdownnewEngine) Search(ctx context.Context, req EngineRequest) (Result, error) {
	endpoint, err := resolveEndpoint(req.BaseURL, markdownnewDefaultBase, "/search")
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
		"User-Agent":   "search-cli/1.0",
	}

	// n=1 minimizes page extraction overhead while still returning the full SERP results list.
	payload := map[string]any{
		"q":      req.Query,
		"n":      1,
		"format": "json",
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

	var parsed markdownnewSearchResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Result{}, fmt.Errorf("markdownnew: decode response: %w", err)
	}
	if !parsed.Success {
		msg := strings.TrimSpace(parsed.Error)
		if msg == "" {
			msg = "search request failed"
		}
		return Result{}, fmt.Errorf("markdownnew: %s", msg)
	}

	items := make([]Item, 0, len(parsed.Results))
	for _, r := range parsed.Results {
		items = append(items, Item{
			Title:   strings.TrimSpace(r.Title),
			URL:     strings.TrimSpace(r.Link),
			Snippet: strings.TrimSpace(r.Snippet),
		})
		if len(items) >= limit {
			break
		}
	}
	if len(items) == 0 {
		for _, r := range parsed.Extracted {
			items = append(items, Item{
				Title:   strings.TrimSpace(r.Title),
				URL:     strings.TrimSpace(r.URL),
				Snippet: strings.TrimSpace(r.Snippet),
			})
			if len(items) >= limit {
				break
			}
		}
	}

	return Result{
		Query:  req.Query,
		Engine: "markdownnew",
		Items:  items,
	}, nil
}
