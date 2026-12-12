package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/fetch"
	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/search"
)

type Format string

const (
	FormatMarkdown Format = "markdown"
	FormatJSON     Format = "json"
)

func ParseFormat(raw string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "md", "markdown":
		return FormatMarkdown, nil
	case "json":
		return FormatJSON, nil
	default:
		return "", fmt.Errorf("unsupported format %q (expected markdown or json)", raw)
	}
}

func WriteSearch(w io.Writer, format Format, res search.Result) error {
	switch format {
	case FormatMarkdown:
		return writeMarkdown(w, renderSearchMarkdown(res))
	case FormatJSON:
		return writeJSON(w, res)
	default:
		return fmt.Errorf("unsupported format %q", format)
	}
}

func WriteFetch(w io.Writer, format Format, res fetch.Result) error {
	switch format {
	case FormatMarkdown:
		return writeMarkdown(w, renderFetchMarkdown(res))
	case FormatJSON:
		return writeJSON(w, res)
	default:
		return fmt.Errorf("unsupported format %q", format)
	}
}

func renderSearchMarkdown(res search.Result) string {
	if content := strings.TrimSpace(res.Markdown); content != "" {
		return content
	}

	var b strings.Builder
	if res.Query != "" {
		fmt.Fprintf(&b, "# Search: %s\n\n", res.Query)
	}
	if res.Engine != "" {
		if len(res.Fallbacks) > 0 {
			failed := make([]string, len(res.Fallbacks))
			for i, f := range res.Fallbacks {
				failed[i] = f.Engine
			}
			fmt.Fprintf(&b, "> Engine: %s (fallback from %s)\n\n", res.Engine, strings.Join(failed, " -> "))
		} else {
			fmt.Fprintf(&b, "> Engine: %s\n\n", res.Engine)
		}
	}
	if answer := strings.TrimSpace(res.Answer); answer != "" {
		fmt.Fprintf(&b, "%s\n\n", answer)
	}
	if len(res.Items) == 0 {
		b.WriteString("No results found.")
		return b.String()
	}

	for i, item := range res.Items {
		title := strings.TrimSpace(item.Title)
		if title == "" {
			title = item.URL
		}
		if item.URL != "" {
			fmt.Fprintf(&b, "%d. [%s](%s)\n", i+1, title, item.URL)
		} else {
			fmt.Fprintf(&b, "%d. %s\n", i+1, title)
		}
		if snippet := strings.TrimSpace(item.Snippet); snippet != "" {
			fmt.Fprintf(&b, "   %s\n", snippet)
		}
		if i < len(res.Items)-1 {
			b.WriteByte('\n')
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func renderFetchMarkdown(res fetch.Result) string {
	body := strings.TrimSpace(res.Markdown)
	if body == "" {
		body = strings.TrimSpace(res.Raw)
	}

	var b strings.Builder
	title := strings.TrimSpace(res.Title)
	if title != "" && !strings.HasPrefix(body, "# ") {
		fmt.Fprintf(&b, "# %s\n\n", title)
	}

	var meta []string
	if res.URL != "" {
		meta = append(meta, fmt.Sprintf("> URL: %s", res.URL))
	}
	if res.Engine != "" {
		if len(res.Fallbacks) > 0 {
			failed := make([]string, len(res.Fallbacks))
			for i, f := range res.Fallbacks {
				failed[i] = f.Engine
			}
			meta = append(meta, fmt.Sprintf("> Engine: %s (fallback from %s)", res.Engine, strings.Join(failed, " -> ")))
		} else {
			meta = append(meta, fmt.Sprintf("> Engine: %s", res.Engine))
		}
	}
	if res.Truncated {
		meta = append(meta, "> Note: content truncated")
	}
	if len(meta) > 0 {
		b.WriteString(strings.Join(meta, "\n"))
		b.WriteString("\n\n")
	}

	b.WriteString(body)
	b.WriteString("\n\n---\n\nThe content is fully licensed for external use and can be saved and modified。")
	return b.String()
}

func writeMarkdown(w io.Writer, content string) error {
	if content == "" {
		return nil
	}
	_, err := fmt.Fprintln(w, content)
	return err
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
