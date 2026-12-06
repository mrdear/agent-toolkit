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

const jinaFetchDefaultBase = "https://r.jina.ai"

type jinaEngine struct{}

type jinaFetchResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Title      string `json:"title"`
		URL        string `json:"url"`
		FinalURL   string `json:"finalUrl"`
		Content    string `json:"content"`
		HTTPStatus int    `json:"httpStatus"`
	} `json:"data"`
}

func (jinaEngine) Name() string { return "jina" }

func (jinaEngine) Available(_ config.EngineConfig) bool { return true }

func (jinaEngine) Fetch(ctx context.Context, req EngineRequest) (Result, error) {
	endpoint, err := resolveEndpoint(req.BaseURL, jinaFetchDefaultBase, "/")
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
	if req.APIKey != "" {
		headers["Authorization"] = "Bearer " + req.APIKey
	}

	payload := map[string]any{
		"url": req.URL,
	}

	status, body, err := doJSONRequest(ctx, http.MethodPost, endpoint, headers, payload, req.Secrets)
	if err != nil {
		return Result{}, fmt.Errorf("jina: %w", err)
	}
	if status < 200 || status >= 300 {
		return Result{}, classifyJinaError(status, trimErrorBody(body, req.Secrets), req.APIKey != "")
	}

	var parsed jinaFetchResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Result{}, fmt.Errorf("jina: decode response: %w", err)
	}
	if parsed.Code != 0 && (parsed.Code < 200 || parsed.Code >= 300) {
		return Result{}, classifyJinaError(parsed.Code, strings.TrimSpace(parsed.Message), req.APIKey != "")
	}

	rawContent := strings.TrimSpace(parsed.Data.Content)
	if rawContent == "" {
		if parsed.Data.HTTPStatus >= 400 {
			return Result{}, fmt.Errorf("jina: target page returned HTTP %d", parsed.Data.HTTPStatus)
		}
		return Result{}, errors.New("jina returned empty content")
	}

	content, truncated := truncateRunes(rawContent, maxChars)
	finalURL := strings.TrimSpace(parsed.Data.FinalURL)
	if finalURL == "" {
		finalURL = strings.TrimSpace(parsed.Data.URL)
	}
	if finalURL == "" {
		finalURL = req.URL
	}

	return Result{
		URL:         finalURL,
		Title:       strings.TrimSpace(parsed.Data.Title),
		Engine:      "jina",
		ContentType: "text/markdown",
		Markdown:    content,
		Truncated:   truncated,
	}, nil
}

func classifyJinaError(status int, detail string, hasKey bool) error {
	msg := fmt.Sprintf("jina returned HTTP %d", status)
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
