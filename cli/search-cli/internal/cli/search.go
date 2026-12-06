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
	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/output"
	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/search"
)

func runSearch(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		engine    string
		formatRaw string
		limit     int
		timeout   time.Duration
	)
	engineList := "auto, " + strings.Join(search.List(), ", ")
	fs.StringVar(&engine, "engine", "", "search engine: "+engineList+" (default: config engine or auto)")
	fs.StringVar(&engine, "e", "", "shorthand for --engine")
	fs.StringVar(&formatRaw, "format", string(output.FormatMarkdown), "output format: markdown or json")
	fs.IntVar(&limit, "limit", 10, "maximum number of results")
	fs.DurationVar(&timeout, "timeout", 30*time.Second, "request timeout")

	fs.Usage = func() {
		fmt.Fprint(stderr, `Usage:
  search-cli search [flags] <query>

Flags:
`)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	query := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if query == "" {
		fmt.Fprintln(stderr, "error: query is required")
		fs.Usage()
		return 2
	}

	format, err := output.ParseFormat(formatRaw)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	runCtx := ctx
	if timeout > 0 {
		var cancel context.CancelFunc
		runCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	res, err := search.Run(runCtx, search.Request{
		Query:  query,
		Limit:  limit,
		Engine: engine,
		Config: cfg,
	})
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	if err := output.WriteSearch(stdout, format, res); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}
