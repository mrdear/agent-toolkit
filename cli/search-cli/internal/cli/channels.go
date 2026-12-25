package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/fetch"
	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/output"
)

var channelUsage = map[string]string{
	"hn": `  search <query>   Search stories by relevance, with --since, --min-points and --min-comments
  comments <query> Search comments, newest first, optionally --since 24h
  top              Read the Hacker News front page
  thread <id>      Read a post and its comments
  user <name>      Read a profile and recent activity, optionally --since 24h`,
	"v2ex": `  search <query>   Search topics via SOV2EX, newest first
  hot              Read hot topics
  latest           Read recent topics
  node <name>      Read topics in a node, e.g. programmer
  topic <id>       Read a topic and its replies`,
	"60s": `  hot <platform>   Read zhihu, weibo, douyin or bilibili trends (up to 50)
  news [ai]        Read the daily digest or AI news

Set SEARCH_CLI_60S_BASE_URL to use your own instance. The public instance is for development only.`,
}

func runChannel(ctx context.Context, channel string, args []string, stdout, stderr io.Writer) int {
	usage := func(w io.Writer) {
		fmt.Fprintf(w, "Usage: search-cli %s <command> [target] [flags]\n\nCommands:\n%s\n\nUse --format markdown|json, --timeout 30s and --limit 20.\n", channel, channelUsage[channel])
	}
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	switch args[0] {
	case "help", "-h", "--help":
		usage(stdout)
		return 0
	}

	q := fetch.ChannelQuery{Engine: channel, Command: args[0]}
	command := channel + " " + q.Command
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(stderr)
	target := ""
	switch command {
	case "hn search", "hn comments", "v2ex search":
		target = " <query>"
	case "hn top", "v2ex hot", "v2ex latest":
	case "hn thread", "v2ex topic":
		target = " <id>"
	case "hn user", "v2ex node":
		target = " <name>"
	case "60s hot":
		target = " <zhihu|weibo|douyin|bilibili>"
	case "60s news":
		target = " [ai]"
	default:
		fmt.Fprintf(stderr, "unknown %s command %q\n\n", channel, q.Command)
		usage(stderr)
		return 2
	}
	if command == "hn search" || command == "hn comments" || command == "hn user" {
		fs.Func("since", "look back by a duration, e.g. 24h", func(value string) error {
			d, err := time.ParseDuration(value)
			if err != nil || d <= 0 {
				return errors.New("expected a positive duration such as 24h")
			}
			q.Since = d
			return nil
		})
	}
	if command == "hn search" {
		fs.IntVar(&q.MinPoints, "min-points", 0, "minimum story points")
		fs.IntVar(&q.MinComments, "min-comments", 0, "minimum comment count")
	}
	maxLimit := 100
	if command == "60s hot" {
		maxLimit = 50
	}
	fs.IntVar(&q.Limit, "limit", 20, fmt.Sprintf("maximum results or replies (1-%d)", maxLimit))
	formatRaw := fs.String("format", "markdown", "output format: markdown or json")
	timeout := fs.Duration("timeout", 30*time.Second, "request timeout")
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage: search-cli %s%s [flags]\n", command, target)
		fs.PrintDefaults()
	}
	flags := args[1:]
	if len(flags) > 0 && !strings.HasPrefix(flags[0], "-") {
		flags = append(flags[1:], flags[0])
	}
	if err := fs.Parse(flags); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	q.Target = strings.TrimSpace(fs.Arg(0))
	if command == "60s news" {
		if fs.NArg() > 1 || (fs.NArg() == 1 && q.Target != "ai") {
			fs.Usage()
			return 2
		}
	} else if (target == "" && fs.NArg() != 0) || (target != "" && (fs.NArg() != 1 || q.Target == "")) {
		fs.Usage()
		return 2
	}
	if command == "hn thread" || command == "v2ex topic" {
		if id, err := strconv.ParseUint(q.Target, 10, 64); err != nil || id == 0 {
			fmt.Fprintln(stderr, "error: expected a positive numeric ID")
			return 2
		}
	}
	if q.Limit < 1 || q.Limit > maxLimit {
		fmt.Fprintf(stderr, "error: --limit must be between 1 and %d\n", maxLimit)
		return 2
	}
	if q.MinPoints < 0 || q.MinComments < 0 {
		fmt.Fprintln(stderr, "error: --min-points and --min-comments must be non-negative")
		return 2
	}
	format, err := output.ParseFormat(*formatRaw)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	if *timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *timeout)
		defer cancel()
	}
	res, err := fetch.QueryChannel(ctx, q)
	if err == nil {
		err = output.WriteChannel(stdout, format, res)
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}
