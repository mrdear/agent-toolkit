package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/fetch"
	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/output"
)

const fxTwitterUsage = `Usage: search-cli fxtwitter <command> [target] [flags]

Commands:
  timeline <handle>    Recent posts and replies, optionally --since 24h
  articles <handle>    Articles with previews and post URLs
  media <handle>       Posts with photos or videos
  conversation <url>   Post thread and replies, --sort likes or latest
  trends               Trending topics
  profile <handle>     Public account information
  followers <handle>   Accounts following this user
  following <handle>   Accounts this user follows

Use --format markdown|json, --timeout 30s and --limit 20 (lists only).
All commands use FxTwitter exclusively.
`

func runFxTwitter(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, fxTwitterUsage)
		return 2
	}
	q := fetch.FxTwitterQuery{Command: args[0]}
	fs := flag.NewFlagSet("fxtwitter "+q.Command, flag.ContinueOnError)
	fs.SetOutput(stderr)
	target := " <handle>"
	maxLimit := 100
	limitLabel := "items"
	switch q.Command {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, fxTwitterUsage)
		return 0
	case "timeline":
		fs.Func("since", "look back by a duration, e.g. 24h", func(value string) error {
			since, err := time.ParseDuration(value)
			if err != nil || since <= 0 {
				return errors.New("expected a positive duration such as 24h")
			}
			q.Since = since
			return nil
		})
	case "conversation":
		target = " <url>"
		limitLabel = "replies"
		fs.StringVar(&q.Sort, "sort", "likes", "reply order: likes or latest")
	case "trends":
		target = ""
		maxLimit = 50
	case "articles", "media", "profile", "followers", "following":
	default:
		fmt.Fprintf(stderr, "unknown fxtwitter command %q\n\n%s", q.Command, fxTwitterUsage)
		return 2
	}
	if q.Command != "profile" {
		fs.IntVar(&q.Limit, "limit", 20, fmt.Sprintf("maximum %s (1-%d)", limitLabel, maxLimit))
	}
	formatRaw := fs.String("format", "markdown", "output format: markdown or json")
	timeout := fs.Duration("timeout", 30*time.Second, "request timeout")
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage: search-cli fxtwitter %s%s [flags]\n", q.Command, target)
		fs.PrintDefaults()
	}

	// Go's flag parser stops at the first positional argument.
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
	q.Target = fs.Arg(0)
	if (target == "" && fs.NArg() != 0) || (target != "" && (fs.NArg() != 1 || q.Target == "")) {
		fs.Usage()
		return 2
	}
	if q.Command != "profile" && (q.Limit < 1 || q.Limit > maxLimit) {
		fmt.Fprintf(stderr, "error: --limit must be between 1 and %d\n", maxLimit)
		return 2
	}
	if q.Command == "conversation" && q.Sort != "likes" && q.Sort != "latest" {
		fmt.Fprintln(stderr, "error: --sort must be likes or latest")
		return 2
	}
	format, err := output.ParseFormat(*formatRaw)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if *timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *timeout)
		defer cancel()
	}
	res, err := fetch.QueryFxTwitter(ctx, cfg, q)
	if err == nil {
		err = output.WriteFxTwitter(stdout, format, res)
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}
