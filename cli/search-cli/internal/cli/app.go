package cli

import (
	"context"
	"fmt"
	"io"
)

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printRootUsage(stderr)
		return 2
	}

	switch args[0] {
	case "-h", "--help", "help":
		printRootUsage(stdout)
		return 0
	case "search":
		return runSearch(ctx, args[1:], stdout, stderr)
	case "fetch":
		return runFetch(ctx, args[1:], stdout, stderr)
	case "fxtwitter":
		return runFxTwitter(ctx, args[1:], stdout, stderr)
	case "hn", "v2ex", "60s":
		return runChannel(ctx, args[0], args[1:], stdout, stderr)
	case "config":
		return runConfig(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", args[0])
		printRootUsage(stderr)
		return 2
	}
}

func printRootUsage(w io.Writer) {
	fmt.Fprint(w, `search-cli - web search and fetch CLI (Markdown-first output)

Usage:
  search-cli <command> [flags] [args]

Commands:
  search    Search the web with multi-engine auto fallback (default: markdown)
  fetch     Fetch a URL with multi-engine auto fallback (default: markdown)
  fxtwitter Read X timelines, articles, media, conversations, trends and accounts
  hn        Search Hacker News stories and comments, read threads and user activity
  v2ex      Search V2EX and read hot, latest or node topics and replies
  60s       Read trending lists, daily news and AI news
  config    Manage API keys and engine settings (~/.search-cli & ./.search-cli)
  help      Show this help message

Run "search-cli <command> --help" for command-specific flags.
`)
}
