package fetch

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

const v2exAPI = "https://www.v2ex.com/api/"

type v2exEntry struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Created int64  `json:"created"`
	Replies *int   `json:"replies"`
	Member  struct {
		Username string `json:"username"`
	} `json:"member"`
	Node struct {
		Name string `json:"name"`
	} `json:"node"`
}

func (e v2exEntry) item() ChannelItem {
	return ChannelItem{
		ID: e.ID, Title: e.Title, URL: "https://www.v2ex.com/t/" + strconv.Itoa(e.ID),
		Author: e.Member.Username, CreatedAt: time.Unix(e.Created, 0).UTC().Format(time.RFC3339),
		Replies: e.Replies, Node: e.Node.Name,
	}
}

func queryV2EX(ctx context.Context, q ChannelQuery, res *ChannelResult) error {
	path := "topics/" + q.Command + ".json"
	switch q.Command {
	case "search":
		return searchSOV2EX(ctx, q, res)
	case "node":
		path = "topics/show.json?node_name=" + url.QueryEscape(q.Target)
	case "topic":
		path = "topics/show.json?id=" + q.Target
	}
	var topics []v2exEntry
	if err := channelGet(ctx, "v2ex", v2exAPI+path, &topics); err != nil {
		return err
	}
	if q.Command != "topic" {
		for _, topic := range topics {
			res.Items = append(res.Items, topic.item())
		}
		return nil
	}
	if len(topics) == 0 {
		return fmt.Errorf("v2ex: topic %s not found", q.Target)
	}
	post := topics[0].item()
	post.Text = topics[0].Content
	res.Post = &post
	if post.Replies != nil && *post.Replies == 0 {
		return nil
	}
	var replies []v2exEntry
	if err := channelGet(ctx, "v2ex", v2exAPI+"replies/show.json?topic_id="+q.Target, &replies); err != nil {
		return err
	}
	for _, reply := range replies {
		item := reply.item()
		item.Text = reply.Content
		item.URL = post.URL + "#r_" + strconv.Itoa(reply.ID)
		res.Items = append(res.Items, item)
	}
	return nil
}

func searchSOV2EX(ctx context.Context, q ChannelQuery, res *ChannelResult) error {
	params := url.Values{"q": {q.Target}, "size": {strconv.Itoa(q.Limit)}, "sort": {"created"}}
	var data struct {
		Hits []struct {
			Source struct {
				ID      int    `json:"id"`
				Title   string `json:"title"`
				Member  string `json:"member"`
				Created string `json:"created"`
				Replies *int   `json:"replies"`
			} `json:"_source"`
		} `json:"hits"`
	}
	if err := channelGet(ctx, "sov2ex", "https://www.sov2ex.com/api/search?"+params.Encode(), &data); err != nil {
		return err
	}
	for _, hit := range data.Hits {
		s := hit.Source
		res.Items = append(res.Items, ChannelItem{
			ID: s.ID, Title: s.Title, URL: "https://www.v2ex.com/t/" + strconv.Itoa(s.ID),
			Author: s.Member, CreatedAt: s.Created, Replies: s.Replies,
		})
	}
	return nil
}
