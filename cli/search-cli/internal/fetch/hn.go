package fetch

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const hnAPI = "https://hn.algolia.com/api/v1/"

type HNProfile struct {
	Username string `json:"username"`
	Karma    int    `json:"karma"`
	About    string `json:"about,omitempty"`
	URL      string `json:"url"`
}

type hnItem struct {
	ID          int    `json:"id"`
	ObjectID    int    `json:"objectID,string"`
	ParentID    int    `json:"parent_id"`
	StoryID     int    `json:"story_id"`
	Title       string `json:"title"`
	StoryTitle  string `json:"story_title"`
	URL         string `json:"url"`
	StoryURL    string `json:"story_url"`
	Author      string `json:"author"`
	CreatedAt   string `json:"created_at"`
	Points      *int   `json:"points"`
	NumComments *int   `json:"num_comments"`
	Text        string `json:"text"`
	CommentText string `json:"comment_text"`
}

func (h hnItem) item() ChannelItem {
	id := cmp.Or(h.ID, h.ObjectID)
	_, text := extractHTMLText(cmp.Or(h.Text, h.CommentText))
	return ChannelItem{
		ID: id, ParentID: h.ParentID, StoryID: h.StoryID,
		Title: cmp.Or(h.Title, h.StoryTitle), URL: "https://news.ycombinator.com/item?id=" + strconv.Itoa(id),
		SourceURL: cmp.Or(h.URL, h.StoryURL), Text: text, Author: h.Author,
		CreatedAt: h.CreatedAt, Points: h.Points, Replies: h.NumComments,
	}
}

func queryHN(ctx context.Context, q ChannelQuery, res *ChannelResult) error {
	path := "search"
	params := url.Values{"hitsPerPage": {strconv.Itoa(q.Limit)}}
	switch q.Command {
	case "thread":
		return hnThread(ctx, q, res)
	case "top":
		params.Set("tags", "front_page")
	case "search":
		params.Set("tags", "story")
		params.Set("query", q.Target)
	case "comments":
		path = "search_by_date"
		params.Set("tags", "comment")
		params.Set("query", q.Target)
	case "user":
		var user HNProfile
		if err := channelGet(ctx, "hn", hnAPI+"users/"+url.PathEscape(q.Target), &user); err != nil {
			return err
		}
		_, user.About = extractHTMLText(user.About)
		user.URL = "https://news.ycombinator.com/user?id=" + url.QueryEscape(user.Username)
		res.Profile = &user
		path = "search_by_date"
		params.Set("tags", "author_"+user.Username)
	}
	var filters []string
	if q.Since > 0 {
		filters = append(filters, fmt.Sprintf("created_at_i>=%d", time.Now().Add(-q.Since).Unix()))
	}
	if q.MinPoints > 0 {
		filters = append(filters, fmt.Sprintf("points>=%d", q.MinPoints))
	}
	if q.MinComments > 0 {
		filters = append(filters, fmt.Sprintf("num_comments>=%d", q.MinComments))
	}
	if len(filters) != 0 {
		params.Set("numericFilters", strings.Join(filters, ","))
	}
	var data struct {
		Hits []hnItem `json:"hits"`
	}
	if err := channelGet(ctx, "hn", hnAPI+path+"?"+params.Encode(), &data); err != nil {
		return err
	}
	for _, hit := range data.Hits {
		res.Items = append(res.Items, hit.item())
	}
	return nil
}

type hnNode struct {
	hnItem
	Children []hnNode `json:"children"`
}

func hnThread(ctx context.Context, q ChannelQuery, res *ChannelResult) error {
	var root hnNode
	if err := channelGet(ctx, "hn", hnAPI+"items/"+q.Target, &root); err != nil {
		return err
	}
	post := root.item()
	res.Post = &post
	var visit func([]hnNode)
	visit = func(children []hnNode) {
		for _, child := range children {
			if len(res.Items) >= q.Limit {
				return
			}
			res.Items = append(res.Items, child.item())
			visit(child.Children)
		}
	}
	visit(root.Children)
	return nil
}
