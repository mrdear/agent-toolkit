package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
)

var fxTwitterStatusURL = regexp.MustCompile(`(?i)^https?://(?:(?:www|mobile)\.)?(?:x|twitter)\.com/(?:\w+|i/web)/status/([0-9]{2,20})(?:/(?:photo|video)/[0-9]+)?/?(?:[?#]|$)`)

type fxtwitterEngine struct{}

type fxTwitterResponse struct {
	Code   int `json:"code"`
	Status struct {
		Type   string `json:"type"`
		Reason string `json:"reason"`
		URL    string `json:"url"`
		Text   string `json:"text"`
		Author struct {
			Name       string `json:"name"`
			ScreenName string `json:"screen_name"`
		} `json:"author"`
		Media struct {
			Photos []struct {
				URL     string `json:"url"`
				AltText string `json:"altText"`
			} `json:"photos"`
		} `json:"media"`
		Article *fxTwitterArticle `json:"article"`
	} `json:"status"`
}

func (fxtwitterEngine) Name() string { return "fxtwitter" }

func (fxtwitterEngine) Available(_ config.EngineConfig) bool { return true }

func fxTwitterGet(ctx context.Context, baseURL, path string, secrets []string, dst any) (int, error) {
	endpoint, err := resolveEndpoint(baseURL, "https://api.fxtwitter.com", "/2/"+path)
	if err != nil {
		return 0, err
	}
	status, body, err := doJSONRequest(ctx, http.MethodGet, endpoint, nil, nil, secrets)
	if err != nil {
		return 0, fmt.Errorf("fxtwitter: %w", err)
	}
	if status != http.StatusOK {
		return status, fmt.Errorf("fxtwitter returned HTTP %d", status)
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return status, fmt.Errorf("fxtwitter: decode response: %w", err)
	}
	return status, nil
}

func (fxtwitterEngine) Fetch(ctx context.Context, req EngineRequest) (Result, error) {
	match := fxTwitterStatusURL.FindStringSubmatch(req.URL)
	if match == nil {
		return Result{}, fmt.Errorf("fxtwitter: expected an x.com or twitter.com post URL with /status/<id>")
	}
	var parsed fxTwitterResponse
	if _, err := fxTwitterGet(ctx, req.BaseURL, "status/"+match[1], req.Secrets, &parsed); err != nil {
		return Result{}, err
	}
	if parsed.Code != http.StatusOK {
		return Result{}, fmt.Errorf("fxtwitter returned code %d", parsed.Code)
	}
	post := parsed.Status
	if post.Type == "tombstone" {
		return Result{}, fmt.Errorf("fxtwitter: post unavailable (%s)", post.Reason)
	}

	title := post.Author.Name
	if post.Author.ScreenName != "" {
		title = strings.TrimSpace(title + " (@" + post.Author.ScreenName + ")")
	}
	content := post.Text
	if post.Article != nil {
		content = post.Article.markdown()
		if content != "" {
			content = title + "\n\n" + content
		}
		title = post.Article.Title
	} else {
		for _, photo := range post.Media.Photos {
			content += fmt.Sprintf("\n\n![%s](%s)", photo.AltText, photo.URL)
		}
	}
	content, truncated := truncateRunes(strings.TrimSpace(content), req.MaxChars)
	return Result{
		URL:         post.URL,
		Title:       title,
		ContentType: "text/markdown",
		Markdown:    content,
		Truncated:   truncated,
	}, nil
}

type fxTwitterArticle struct {
	Title         string `json:"title"`
	MediaEntities []struct {
		ID   string `json:"media_id"`
		Info struct {
			URL string `json:"original_img_url"`
		} `json:"media_info"`
	} `json:"media_entities"`
	Content struct {
		Blocks []struct {
			Type         string `json:"type"`
			Text         string `json:"text"`
			EntityRanges []struct {
				Key    int `json:"key"`
				Offset int `json:"offset"`
				Length int `json:"length"`
			} `json:"entityRanges"`
		} `json:"blocks"`
		EntityMap []struct {
			Key   int `json:"key,string"`
			Value struct {
				Type string `json:"type"`
				Data struct {
					URL        string `json:"url"`
					Markdown   string `json:"markdown"`
					TweetID    string `json:"tweetId"`
					Caption    string `json:"caption"`
					MediaItems []struct {
						ID string `json:"mediaId"`
					} `json:"mediaItems"`
				} `json:"data"`
			} `json:"value"`
		} `json:"entityMap"`
	} `json:"content"`
}

func (a *fxTwitterArticle) markdown() string {
	images := make(map[string]string)
	for _, media := range a.MediaEntities {
		images[media.ID] = media.Info.URL
	}
	entities := make(map[int]string)
	for _, e := range a.Content.EntityMap {
		data := e.Value.Data
		switch e.Value.Type {
		case "LINK":
			entities[e.Key] = data.URL
		case "MARKDOWN":
			entities[e.Key] = data.Markdown
		case "TWEET":
			entities[e.Key] = "https://x.com/i/status/" + data.TweetID
		case "MEDIA":
			var photos []string
			for _, item := range data.MediaItems {
				if url := images[item.ID]; url != "" {
					photos = append(photos, fmt.Sprintf("![%s](%s)", data.Caption, url))
				}
			}
			entities[e.Key] = strings.Join(photos, "\n\n")
		}
	}

	var parts []string
	for _, block := range a.Content.Blocks {
		var text strings.Builder
		chars := []rune(block.Text)
		pos := 0
		for _, ref := range block.EntityRanges {
			value := entities[ref.Key]
			if value == "" {
				continue
			}
			if block.Type == "atomic" {
				parts = append(parts, value)
				continue
			}
			if ref.Offset < pos || ref.Length <= 0 || ref.Length > len(chars)-ref.Offset {
				continue
			}
			end := ref.Offset + ref.Length
			fmt.Fprintf(&text, "%s[%s](%s)", string(chars[pos:ref.Offset]), string(chars[ref.Offset:end]), value)
			pos = end
		}
		text.WriteString(string(chars[pos:]))
		line := strings.TrimSpace(text.String())
		if line == "" {
			continue
		}
		switch block.Type {
		case "header-one":
			line = "# " + line
		case "header-two":
			line = "## " + line
		case "header-three":
			line = "### " + line
		case "blockquote":
			line = "> " + line
		case "unordered-list-item":
			line = "- " + line
		case "ordered-list-item":
			line = "1. " + line
		}
		parts = append(parts, line)
	}
	return strings.Join(parts, "\n\n")
}
