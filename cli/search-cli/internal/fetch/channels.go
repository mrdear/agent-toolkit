package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ChannelQuery struct {
	Engine, Command, Target string
	Limit                   int
	Since                   time.Duration
	MinPoints, MinComments  int
}

type ChannelResult struct {
	Engine  string        `json:"engine"`
	Command string        `json:"command"`
	Target  string        `json:"target,omitempty"`
	Post    *ChannelItem  `json:"post,omitempty"`
	Profile *HNProfile    `json:"profile,omitempty"`
	Date    string        `json:"date,omitempty"`
	URL     string        `json:"url,omitempty"`
	Items   []ChannelItem `json:"items"`
}

type ChannelItem struct {
	ID        int    `json:"id,omitempty"`
	ParentID  int    `json:"parent_id,omitempty"`
	StoryID   int    `json:"story_id,omitempty"`
	Title     string `json:"title,omitempty"`
	URL       string `json:"url,omitempty"`
	SourceURL string `json:"source_url,omitempty"`
	Text      string `json:"text,omitempty"`
	Author    string `json:"author,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	Points    *int   `json:"points,omitempty"`
	Replies   *int   `json:"replies,omitempty"`
	Node      string `json:"node,omitempty"`
	HotValue  int64  `json:"hot_value,omitempty"`
	Source    string `json:"source,omitempty"`
}

func QueryChannel(ctx context.Context, q ChannelQuery) (ChannelResult, error) {
	res := ChannelResult{Engine: q.Engine, Command: q.Command, Target: q.Target, Items: []ChannelItem{}}
	var err error
	switch q.Engine {
	case "hn":
		err = queryHN(ctx, q, &res)
	case "v2ex":
		err = queryV2EX(ctx, q, &res)
	case "60s":
		err = query60s(ctx, q, &res)
	default:
		err = fmt.Errorf("unknown channel %q", q.Engine)
	}
	if len(res.Items) > q.Limit {
		res.Items = res.Items[:q.Limit]
	}
	return res, err
}

func channelGet(ctx context.Context, name, endpoint string, dst any) error {
	headers := map[string]string{"Accept": "application/json"}
	status, body, err := doJSONRequest(ctx, http.MethodGet, endpoint, headers, nil, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if status != http.StatusOK {
		var detail struct {
			Error struct{ Message string } `json:"error"`
		}
		if json.Unmarshal(body, &detail) == nil && detail.Error.Message != "" {
			return fmt.Errorf("%s returned HTTP %d: %s", name, status, detail.Error.Message)
		}
		return fmt.Errorf("%s returned HTTP %d", name, status)
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return fmt.Errorf("%s: decode response: %w", name, err)
	}
	return nil
}
