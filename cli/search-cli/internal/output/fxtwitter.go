package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/fetch"
)

func WriteFxTwitter(w io.Writer, format Format, res fetch.FxTwitterResult) error {
	if format == FormatJSON {
		return writeJSON(w, res)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# FxTwitter %s", res.Command)
	if res.Command == "conversation" {
		b.WriteString("\n\n## Thread")
		for _, post := range res.Thread {
			writeFxTwitterPost(&b, post)
		}
		b.WriteString("\n\n## Replies")
	} else if res.Target != "" {
		fmt.Fprintf(&b, " · @%s", res.Target)
	}
	if len(res.Items) == 0 {
		b.WriteString("\n\nNo results.")
	}
	for i, item := range res.Items {
		switch res.Command {
		case "trends":
			if i == 0 {
				b.WriteByte('\n')
			}
			fmt.Fprintf(&b, "\n%d. %s", i+1, item.Name)
			if item.Context != "" {
				fmt.Fprintf(&b, " · %s", item.Context)
			}
		case "profile", "followers", "following":
			fmt.Fprintf(&b, "\n\n## [%s (@%s)](%s)", item.Name, item.ScreenName, item.URL)
			if item.Followers != nil && item.Following != nil {
				fmt.Fprintf(&b, "\n\n%d followers · %d following", *item.Followers, *item.Following)
			}
			if item.Description != "" {
				fmt.Fprintf(&b, "\n\n%s", item.Description)
			}
		default:
			writeFxTwitterPost(&b, item)
		}
	}
	return writeMarkdown(w, b.String())
}

func writeFxTwitterPost(b *strings.Builder, post fetch.FxTwitterItem) {
	title, text := post.ID, post.Text
	if post.Author != nil {
		title = "@" + post.Author.ScreenName
	}
	if post.Article != nil {
		title += " · " + post.Article.Title
		text = post.Article.Preview
	}
	fmt.Fprintf(b, "\n\n### [%s](%s) · %s", title, post.URL, post.CreatedAt)
	if text != "" {
		fmt.Fprintf(b, "\n\n%s", text)
	}
	if post.Media != nil {
		for _, media := range post.Media.All {
			if media.Type == "photo" {
				fmt.Fprintf(b, "\n\n![](%s)", media.URL)
			} else {
				fmt.Fprintf(b, "\n\n[%s](%s)", media.Type, media.URL)
			}
		}
	}
}
