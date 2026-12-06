package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
)

const keenableDefaultBase = "https://api.keenable.ai"

type keenableEngine struct{}

type keenableFetchResponse struct {
	URL       string `json:"url"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Truncated bool   `json:"truncated"`
}

func (keenableEngine) Name() string { return "keenable" }

func (keenableEngine) Available(_ config.EngineConfig) bool { return true }

func (keenableEngine) Fetch(ctx context.Context, req EngineRequest) (Result, error) {
	pathname := "/v1/fetch/public"
	headers := map[string]string{
		"Accept": "application/json",
	}
	if req.APIKey != "" {
		pathname = "/v1/fetch"
		headers["x-api-key"] = req.APIKey
	} else {
		headers["x-keenable-title"] = "search-cli"
	}

	endpoint, err := resolveEndpoint(req.BaseURL, keenableDefaultBase, pathname)
	if err != nil {
		return Result{}, err
	}

	maxChars := req.MaxChars
	if maxChars <= 0 {
		maxChars = defaultMaxChars
	}

	params := url.Values{}
	params.Set("url", req.URL)
	params.Set("max_chars", strconv.Itoa(maxChars))
	params.Set("live", "true")
	fullEndpoint := endpoint + "?" + params.Encode()

	status, body, err := doJSONRequest(ctx, http.MethodGet, fullEndpoint, headers, nil, req.Secrets)
	if err != nil {
		return Result{}, fmt.Errorf("keenable: %w", err)
	}
	if status < 200 || status >= 300 {
		return Result{}, classifyKeenableError(status, trimErrorBody(body, req.Secrets), req.APIKey != "")
	}

	var parsed keenableFetchResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Result{}, fmt.Errorf("keenable: decode response: %w", err)
	}

	content, localTrunc := truncateRunes(strings.TrimSpace(parsed.Content), maxChars)
	finalURL := strings.TrimSpace(parsed.URL)
	if finalURL == "" {
		finalURL = req.URL
	}

	return Result{
		URL:         finalURL,
		Title:       strings.TrimSpace(parsed.Title),
		Engine:      "keenable",
		ContentType: "text/markdown",
		Markdown:    content,
		Truncated:   parsed.Truncated || localTrunc,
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
