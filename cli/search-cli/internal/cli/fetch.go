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

func runFetch(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("fetch", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		engine    string
		formatRaw string
		timeout   time.Duration
	)
	engineList := "auto, " + strings.Join(fetch.List(), ", ")
	fs.StringVar(&engine, "engine", "", "fetch engine: "+engineList+" (default: config fetchEngine/engine or auto)")
	fs.StringVar(&engine, "e", "", "shorthand for --engine")
	fs.StringVar(&formatRaw, "format", string(output.FormatMarkdown), "output format: markdown or json")
	fs.DurationVar(&timeout, "timeout", 30*time.Second, "request timeout")

	fs.Usage = func() {
		fmt.Fprint(stderr, `Usage:
  search-cli fetch [flags] <url>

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

	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "error: exactly one url is required")
		fs.Usage()
		return 2
	}

	targetURL := strings.TrimSpace(fs.Arg(0))
	if targetURL == "" {
		fmt.Fprintln(stderr, "error: url is required")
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

	res, err := fetch.Run(runCtx, fetch.Request{
		URL:    targetURL,
		Engine: engine,
		Config: cfg,
	})
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	if err := output.WriteFetch(stdout, format, res); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}
