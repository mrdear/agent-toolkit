package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/fetch"
)

func WriteChannel(w io.Writer, format Format, res fetch.ChannelResult) error {
	if format == FormatJSON {
		return writeJSON(w, res)
	}
	var b strings.Builder
	name := map[string]string{"hn": "Hacker News", "v2ex": "V2EX", "60s": "60s"}[res.Engine]
	fmt.Fprintf(&b, "# %s %s", name, res.Command)
	if res.Target != "" {
		fmt.Fprintf(&b, " · %s", res.Target)
	}
	if res.Date != "" {
		fmt.Fprintf(&b, " · %s", res.Date)
	}
	if res.URL != "" {
		fmt.Fprintf(&b, " · [Source](%s)", res.URL)
	}
	if p := res.Profile; p != nil {
		fmt.Fprintf(&b, "\n\n## [%s](%s) · %d karma", p.Username, p.URL, p.Karma)
		if p.About != "" {
			fmt.Fprintf(&b, "\n\n%s", p.About)
		}
		b.WriteString("\n\n## Recent activity")
	}
	if res.Post != nil {
		b.WriteString("\n\n## ")
		writeChannelItem(&b, *res.Post)
		b.WriteString("\n\n## Replies")
	}
	if len(res.Items) == 0 {
		b.WriteString("\n\nNo results.")
	}
	for i, item := range res.Items {
		fmt.Fprintf(&b, "\n\n%d. ", i+1)
		writeChannelItem(&b, item)
	}
	return writeMarkdown(w, b.String())
}

func writeChannelItem(b *strings.Builder, item fetch.ChannelItem) {
	title := strings.Join(strings.Fields(item.Title), " ")
	if title == "" {
		title = fmt.Sprintf("#%d", item.ID)
	}
	if item.URL != "" {
		fmt.Fprintf(b, "[%s](%s)", title, item.URL)
	} else {
		b.WriteString(title)
	}
	if item.SourceURL != "" {
		fmt.Fprintf(b, " · [Source](%s)", item.SourceURL)
	}
	if item.ParentID != 0 {
		fmt.Fprintf(b, " · [↩ #%d](https://news.ycombinator.com/item?id=%d)", item.ParentID, item.ParentID)
	}
	for _, field := range []string{item.Node, item.Author, item.Source, item.CreatedAt} {
		if field != "" {
			fmt.Fprintf(b, " · %s", field)
		}
	}
	if item.Points != nil {
		fmt.Fprintf(b, " · %d points", *item.Points)
	}
	if item.Replies != nil {
		fmt.Fprintf(b, " · %d replies", *item.Replies)
	}
	if item.HotValue != 0 {
		fmt.Fprintf(b, " · %d", item.HotValue)
	}
	if item.Text != "" {
		fmt.Fprintf(b, "\n\n%s", item.Text)
	}
}
