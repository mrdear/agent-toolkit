package fetch

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
)

type FxTwitterQuery struct {
	Command string
	Target  string
	Limit   int
	Since   time.Duration
	Sort    string
}

type FxTwitterResult struct {
	Engine  string          `json:"engine"`
	Command string          `json:"command"`
	Target  string          `json:"target,omitempty"`
	Thread  []FxTwitterItem `json:"thread,omitempty"`
	Items   []FxTwitterItem `json:"items"`
}

type FxTwitterItem struct {
	ID               string `json:"id,omitempty"`
	URL              string `json:"url,omitempty"`
	Name             string `json:"name,omitempty"`
	ScreenName       string `json:"screen_name,omitempty"`
	Description      string `json:"description,omitempty"`
	Followers        *int   `json:"followers,omitempty"`
	Following        *int   `json:"following,omitempty"`
	Context          string `json:"context,omitempty"`
	Text             string `json:"text,omitempty"`
	CreatedAt        string `json:"created_at,omitempty"`
	CreatedTimestamp int64  `json:"created_timestamp,omitempty"`
	Author           *struct {
		Name       string `json:"name"`
		ScreenName string `json:"screen_name"`
	} `json:"author,omitempty"`
	Article *struct {
		Title   string `json:"title"`
		Preview string `json:"preview_text"`
	} `json:"article,omitempty"`
	Media *struct {
		All []struct {
			Type string `json:"type"`
			URL  string `json:"url"`
		} `json:"all,omitempty"`
	} `json:"media,omitempty"`
}

var fxTwitterHandle = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

func QueryFxTwitter(ctx context.Context, cfg config.Config, q FxTwitterQuery) (FxTwitterResult, error) {
	res := FxTwitterResult{Engine: "fxtwitter", Command: q.Command, Target: q.Target, Items: []FxTwitterItem{}}
	params := url.Values{}
	var path string
	var since int64
	switch q.Command {
	case "conversation":
		match := fxTwitterStatusURL.FindStringSubmatch(q.Target)
		if match == nil {
			return res, fmt.Errorf("fxtwitter: expected an x.com or twitter.com post URL with /status/<id>")
		}
		path = "conversation/" + match[1]
		if q.Sort == "latest" {
			params.Set("ranking_mode", "recency")
		} else {
			params.Set("ranking_mode", "likes")
		}
	case "trends":
		path = "trends"
	default:
		res.Target = strings.TrimPrefix(q.Target, "@")
		if !fxTwitterHandle.MatchString(res.Target) {
			return res, fmt.Errorf("fxtwitter: expected an X account handle")
		}
		path = "profile/" + res.Target
		switch q.Command {
		case "profile":
			params.Set("about_account", "1")
		case "timeline":
			path += "/statuses"
			params.Set("with_replies", "1")
			if q.Since > 0 {
				since = time.Now().Add(-q.Since).Unix()
				params.Set("since", strconv.FormatInt(since, 10))
			}
		default:
			path += "/" + q.Command
		}
	}
	if q.Command != "profile" && q.Command != "conversation" {
		params.Set("count", strconv.Itoa(q.Limit))
	}
	path += "?" + params.Encode()

	var page struct {
		Code    int             `json:"code"`
		Results []FxTwitterItem `json:"results"`
		User    *FxTwitterItem  `json:"user"`
		Trends  []FxTwitterItem `json:"trends"`
		Status  *FxTwitterItem  `json:"status"`
		Thread  []FxTwitterItem `json:"thread"`
		Replies []FxTwitterItem `json:"replies"`
	}
	status, err := fxTwitterGet(ctx, cfg.EngineSettings("fxtwitter").BaseURL, path, cfg.AllAPIKeySecrets(), &page)
	if status == http.StatusNoContent && since != 0 {
		return res, nil
	}
	if err != nil {
		return res, err
	}
	if page.Code != http.StatusOK {
		return res, fmt.Errorf("fxtwitter returned code %d", page.Code)
	}
	items := page.Results
	switch q.Command {
	case "profile":
		if page.User != nil {
			res.Items = append(res.Items, *page.User)
		}
		return res, nil
	case "trends":
		items = page.Trends
	case "conversation":
		res.Thread = page.Thread
		if page.Status != nil {
			res.Target = page.Status.URL
			if !slices.ContainsFunc(res.Thread, func(p FxTwitterItem) bool { return p.ID == page.Status.ID }) {
				res.Thread = append(res.Thread, *page.Status)
			}
		}
		items = page.Replies
	}
	// A successful since request returns a full page, which can also exceed count.
	for _, item := range items {
		if since != 0 && item.CreatedTimestamp <= since {
			continue
		}
		res.Items = append(res.Items, item)
		if len(res.Items) == q.Limit {
			break
		}
	}
	return res, nil
}
