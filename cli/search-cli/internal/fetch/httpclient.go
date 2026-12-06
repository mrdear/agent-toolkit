package fetch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
)

const maxAPIResponseBytes = 8 << 20 // 8 MiB

var sharedHTTPClient = &http.Client{}

// keyFailureError marks an auth/rate-limit/quota failure that should trigger key rotation.
type keyFailureError struct {
	err error
}

func (e *keyFailureError) Error() string { return e.err.Error() }
func (e *keyFailureError) Unwrap() error { return e.err }

func isKeyFailure(err error) bool {
	var target *keyFailureError
	return errors.As(err, &target)
}

func resolveEndpoint(baseURL, defaultBase, pathname string) (string, error) {
	base := strings.TrimSpace(baseURL)
	if base == "" {
		base = defaultBase
	}
	if err := config.ValidateBaseURL(base); err != nil {
		return "", err
	}
	return strings.TrimRight(base, "/") + pathname, nil
}

func doJSONRequest(
	ctx context.Context,
	method string,
	endpoint string,
	headers map[string]string,
	payload any,
	secrets []string,
) (int, []byte, error) {
	var bodyReader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return 0, nil, fmt.Errorf("encode request: %w", err)
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
	if err != nil {
		return 0, nil, fmt.Errorf("build request: %s", config.RedactSecrets(err.Error(), secrets))
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := sharedHTTPClient.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("request failed: %s", config.RedactSecrets(err.Error(), secrets))
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAPIResponseBytes))
	if err != nil {
		return resp.StatusCode, nil, fmt.Errorf("read response: %s", config.RedactSecrets(err.Error(), secrets))
	}
	return resp.StatusCode, data, nil
}

func remainingTimeoutMs(ctx context.Context, fallbackMs, minMs, maxMs int) int {
	ms := fallbackMs
	if deadline, ok := ctx.Deadline(); ok {
		ms = int(time.Until(deadline).Milliseconds())
	}
	if ms < minMs {
		ms = minMs
	}
	if ms > maxMs {
		ms = maxMs
	}
	return ms
}

func trimErrorBody(body []byte, secrets []string) string {
	s := strings.TrimSpace(config.RedactSecrets(string(body), secrets))
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 300 {
		s = s[:300] + "..."
	}
	return s
}

func looksLikeQuotaError(detail string) bool {
	lower := strings.ToLower(detail)
	for _, kw := range []string{"quota", "credit", "credits", "rate limit", "too many requests", "insufficient", "payment required", "usage limit"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func truncateRunes(s string, maxChars int) (string, bool) {
	if maxChars <= 0 {
		return s, false
	}
	runes := []rune(s)
	if len(runes) <= maxChars {
		return s, false
	}
	return string(runes[:maxChars]), true
}
