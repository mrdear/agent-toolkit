package fetch

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
)

const (
	maxLocalBodyBytes = 2 << 20 // 2 MiB
	maxLocalRedirects = 5
	localUserAgent    = "search-cli/1.0"
)

var (
	reTitleTag    = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reBrTag       = regexp.MustCompile(`(?i)<br\s*/?>`)
	reBlockClose  = regexp.MustCompile(`(?i)</(address|article|aside|blockquote|div|dl|dt|dd|fieldset|figcaption|figure|footer|form|h[1-6]|header|hr|li|main|nav|ol|p|pre|section|table|tr|td|th|ul)>`)
	reAnyTag      = regexp.MustCompile(`<[^>]+>`)
	reHorizSpaces = regexp.MustCompile(`[ \t\f\v]+`)
	reSpaceLine   = regexp.MustCompile(` *\n *`)
	reMultiNL     = regexp.MustCompile(`\n{3,}`)
)

type localEngine struct{}

func (localEngine) Name() string { return "local" }

func (localEngine) Available(_ config.EngineConfig) bool { return true }

func (localEngine) Fetch(ctx context.Context, req EngineRequest) (Result, error) {
	client := &http.Client{
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) > maxLocalRedirects {
				return fmt.Errorf("too many redirects (max %d)", maxLocalRedirects)
			}
			return nil
		},
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, req.URL, nil)
	if err != nil {
		return Result{}, fmt.Errorf("local: build request: %w", err)
	}
	httpReq.Header.Set("User-Agent", localUserAgent)
	httpReq.Header.Set("Accept", "text/markdown,text/html,application/xhtml+xml,application/json,text/plain,application/xml;q=0.9,*/*;q=0.5")

	resp, err := client.Do(httpReq)
	if err != nil {
		return Result{}, fmt.Errorf("local: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Result{}, fmt.Errorf("local: returned HTTP %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	contentType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if !isTextLikeContentType(contentType) {
		return Result{}, fmt.Errorf("local: unsupported non-text content-type %q", contentType)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxLocalBodyBytes+1))
	if err != nil {
		return Result{}, fmt.Errorf("local: read body: %w", err)
	}
	if len(body) > maxLocalBodyBytes {
		return Result{}, fmt.Errorf("local: response body exceeds max size %d bytes", maxLocalBodyBytes)
	}

	raw := string(body)
	finalURL := req.URL
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}

	var title, text string
	if isHTMLContent(contentType, raw) {
		title, text = extractHTMLText(raw)
	} else {
		text = strings.TrimSpace(raw)
	}

	content, truncated := truncateRunes(text, req.MaxChars)
	return Result{
		URL:         finalURL,
		Title:       title,
		Engine:      "local",
		ContentType: contentType,
		Markdown:    content,
		Truncated:   truncated,
	}, nil
}

func isTextLikeContentType(ct string) bool {
	lower := strings.ToLower(strings.TrimSpace(ct))
	if lower == "" || strings.HasPrefix(lower, "text/") {
		return true
	}
	for _, kw := range []string{"json", "xml", "html", "javascript", "x-www-form-urlencoded"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func isHTMLContent(ct, raw string) bool {
	lower := strings.ToLower(ct)
	if strings.Contains(lower, "html") {
		return true
	}
	if lower != "" {
		return false
	}
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	return strings.HasPrefix(trimmed, "<!doctype html") || strings.HasPrefix(trimmed, "<html")
}

func extractHTMLText(src string) (title string, text string) {
	if m := reTitleTag.FindStringSubmatch(src); len(m) == 2 {
		title = normalizeWhitespace(html.UnescapeString(m[1]))
	}

	cleaned := src
	for _, tag := range []string{"head", "script", "style", "noscript", "template"} {
		cleaned = stripElement(cleaned, tag)
	}
	cleaned = stripHTMLComments(cleaned)
	cleaned = reBrTag.ReplaceAllString(cleaned, "\n")
	cleaned = reBlockClose.ReplaceAllString(cleaned, "\n")
	cleaned = reAnyTag.ReplaceAllString(cleaned, " ")
	cleaned = html.UnescapeString(cleaned)
	return title, normalizeWhitespace(cleaned)
}

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

func findTagStart(haystack, tag string, from int) int {
	open := "<" + tag
	inTag := false
	var quote byte
	for i := from; i < len(haystack); i++ {
		c := haystack[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if inTag {
			if c == '"' || c == '\'' {
				quote = c
			} else if c == '>' {
				inTag = false
			}
			continue
		}
		if c == '<' {
			if strings.HasPrefix(haystack[i:], open) {
				nextIdx := i + len(open)
				if nextIdx == len(haystack) {
					return i
				}
				b := haystack[nextIdx]
				if b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '/' || b == '>' {
					return i
				}
			}
			inTag = true
		}
	}
	return -1
}

func stripElement(src, tag string) string {
	closeTag := "</" + tag + ">"
	haystack := asciiLower(src)
	var out strings.Builder
	cursor := 0
	for {
		start := findTagStart(haystack, tag, cursor)
		if start == -1 {
			out.WriteString(src[cursor:])
			return out.String()
		}
		out.WriteString(src[cursor:start])
		out.WriteByte(' ')
		endRel := strings.Index(haystack[start:], closeTag)
		if endRel == -1 {
			return out.String()
		}
		cursor = start + endRel + len(closeTag)
	}
}

func stripHTMLComments(src string) string {
	var out strings.Builder
	cursor := 0
	for {
		rel := strings.Index(src[cursor:], "<!--")
		if rel == -1 {
			out.WriteString(src[cursor:])
			return out.String()
		}
		start := cursor + rel
		out.WriteString(src[cursor:start])
		out.WriteByte(' ')
		endRel := strings.Index(src[start+4:], "-->")
		if endRel == -1 {
			return out.String()
		}
		cursor = start + 4 + endRel + 3
	}
}

func normalizeWhitespace(s string) string {
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = reHorizSpaces.ReplaceAllString(s, " ")
	s = reSpaceLine.ReplaceAllString(s, "\n")
	s = reMultiNL.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}
