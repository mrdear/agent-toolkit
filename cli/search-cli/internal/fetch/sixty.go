package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type sixtyItem struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Source      string `json:"source"`
	HotValue    int64  `json:"hotValue"`
}

// The daily digest mixes plain headlines and linked news objects.
func (s *sixtyItem) UnmarshalJSON(data []byte) error {
	if data[0] == '"' {
		return json.Unmarshal(data, &s.Title)
	}
	type item sixtyItem
	return json.Unmarshal(data, (*item)(s))
}

func query60s(ctx context.Context, q ChannelQuery, res *ChannelResult) error {
	path := "60s"
	if q.Command == "hot" {
		switch q.Target {
		case "zhihu", "weibo", "douyin":
			path = q.Target
		case "bilibili":
			path = "bili"
		default:
			return fmt.Errorf("60s: expected zhihu, weibo, douyin or bilibili")
		}
		path += "?limit=" + strconv.Itoa(q.Limit)
	} else if q.Target == "ai" {
		path = "ai-news"
	}
	endpoint, err := resolveEndpoint(os.Getenv("SEARCH_CLI_60S_BASE_URL"), "https://60s.viki.moe", "/v3/"+path)
	if err != nil {
		return err
	}
	name := strings.TrimSpace("60s " + q.Command + " " + q.Target)
	var items []sixtyItem
	if q.Command == "hot" {
		if err := channelGet(ctx, name, endpoint, &items); err != nil {
			return err
		}
	} else {
		var digest struct {
			Date string      `json:"date"`
			URL  string      `json:"url"`
			News []sixtyItem `json:"news"`
		}
		if err := channelGet(ctx, name, endpoint, &digest); err != nil {
			return err
		}
		res.Date, res.URL, items = digest.Date, digest.URL, digest.News
	}
	for _, item := range items {
		res.Items = append(res.Items, ChannelItem{
			Title: item.Title, URL: item.URL, Text: item.Description,
			Source: item.Source, HotValue: item.HotValue,
		})
	}
	return nil
}
