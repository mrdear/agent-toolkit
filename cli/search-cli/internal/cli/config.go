package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/fetch"
	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/search"
)

func runConfig(args []string, stdout, stderr io.Writer) int {
	scope, rest, err := extractScope(args)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	if len(rest) == 0 {
		printConfigUsage(stderr)
		return 2
	}

	switch rest[0] {
	case "-h", "--help", "help":
		printConfigUsage(stdout)
		return 0
	case "set":
		if len(rest) != 3 {
			fmt.Fprintln(stderr, "usage: search-cli config set [--local|--global] <key> <value>")
			return 2
		}
		path, err := config.Set(scope, rest[1], rest[2])
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "Saved %s to %s\n", rest[1], path)
		return 0
	case "unset", "rm", "delete":
		if len(rest) != 2 {
			fmt.Fprintln(stderr, "usage: search-cli config unset [--local|--global] <key>")
			return 2
		}
		path, err := config.Unset(scope, rest[1])
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "Removed %s from %s\n", rest[1], path)
		return 0
	case "get":
		if len(rest) != 2 {
			fmt.Fprintln(stderr, "usage: search-cli config get [--local|--global] <key>")
			return 2
		}
		val, src, err := config.Get(scope, rest[1])
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		if val == "" {
			fmt.Fprintf(stdout, "(unset)\n")
		} else {
			fmt.Fprintf(stdout, "%s (%s)\n", val, src)
		}
		return 0
	case "show":
		if len(rest) != 1 {
			fmt.Fprintln(stderr, "usage: search-cli config show [--local|--global]")
			return 2
		}
		if err := printConfigShow(stdout, scope); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		return 0
	case "path":
		if len(rest) != 1 {
			fmt.Fprintln(stderr, "usage: search-cli config path [--local|--global]")
			return 2
		}
		if err := printConfigPath(stdout, scope); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		return 0
	default:
		fmt.Fprintf(stderr, "unknown config subcommand %q\n\n", rest[0])
		printConfigUsage(stderr)
		return 2
	}
}

func extractScope(args []string) (config.Scope, []string, error) {
	scope := config.ScopeDefault
	out := make([]string, 0, len(args))
	stopFlags := false
	for _, arg := range args {
		if !stopFlags {
			switch arg {
			case "--":
				stopFlags = true
				continue
			case "--local":
				if scope != config.ScopeDefault && scope != config.ScopeLocal {
					return "", nil, errors.New("cannot specify both --local and --global")
				}
				scope = config.ScopeLocal
				continue
			case "--global":
				if scope != config.ScopeDefault && scope != config.ScopeGlobal {
					return "", nil, errors.New("cannot specify both --local and --global")
				}
				scope = config.ScopeGlobal
				continue
			}
		}
		out = append(out, arg)
	}
	return scope, out, nil
}

func printConfigPath(w io.Writer, scope config.Scope) error {
	if scope != config.ScopeDefault {
		path, err := config.ResolveWritePath(scope)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, path)
		return nil
	}
	layers, err := config.LoadLayers(config.ScopeDefault)
	if err != nil {
		return err
	}
	if len(layers) == 1 && layers[0].Scope == config.ScopeCustom {
		fmt.Fprintln(w, layers[0].Path)
		return nil
	}
	for _, l := range layers {
		fmt.Fprintf(w, "%-7s %s\n", string(l.Scope)+":", l.Path)
	}
	return nil
}

func fileExistsLabel(exists bool) string {
	if exists {
		return "exists"
	}
	return "not found"
}

func printConfigShow(w io.Writer, scope config.Scope) error {
	res, err := config.Resolve(scope)
	if err != nil {
		return err
	}

	if len(res.Layers) == 1 {
		l := res.Layers[0]
		fmt.Fprintf(w, "Config file (%s): %s (%s)\n", l.Scope, l.Path, fileExistsLabel(l.Exists))
	} else {
		fmt.Fprintln(w, "Config files (low -> high):")
		for _, l := range res.Layers {
			fmt.Fprintf(w, "  %-7s %s (%s)\n", string(l.Scope)+":", l.Path, fileExistsLabel(l.Exists))
		}
	}

	engineVal, engineSrc := res.Config.Engine, res.EngineSource
	if engineVal == "" {
		if scope == config.ScopeDefault {
			engineVal, engineSrc = "auto", "default"
		} else {
			engineVal = "(unset)"
		}
	}
	fetchVal, fetchSrc := res.Config.FetchEngine, res.FetchEngineSource
	if fetchVal == "" {
		if scope == config.ScopeDefault {
			fetchVal, fetchSrc = "auto", "default"
		} else {
			fetchVal = "(unset)"
		}
	}

	if engineSrc != "" {
		fmt.Fprintf(w, "Default search engine: %s (%s)\n", engineVal, engineSrc)
	} else {
		fmt.Fprintf(w, "Default search engine: %s\n", engineVal)
	}
	if fetchSrc != "" {
		fmt.Fprintf(w, "Default fetch engine:  %s (%s)\n\n", fetchVal, fetchSrc)
	} else {
		fmt.Fprintf(w, "Default fetch engine:  %s\n\n", fetchVal)
	}
	fmt.Fprintln(w, "Engines:")

	seen := map[string]struct{}{}
	var allNames []string
	for _, name := range search.List() {
		if _, ok := seen[name]; !ok {
			seen[name] = struct{}{}
			allNames = append(allNames, name)
		}
	}
	for _, name := range fetch.List() {
		if _, ok := seen[name]; !ok {
			seen[name] = struct{}{}
			allNames = append(allNames, name)
		}
	}

	for _, name := range allNames {
		sEng, hasSearch := search.Find(name)
		fEng, hasFetch := fetch.Find(name)
		ec := res.Config.EngineSettings(name)
		es := res.Engines[name]

		var roles []string
		if hasSearch {
			roles = append(roles, "search")
		}
		if hasFetch {
			roles = append(roles, "fetch")
		}

		avail := (hasSearch && sEng.Available(ec)) || (hasFetch && fEng.Available(ec))
		status := "ready"
		if !ec.IsEnabled() {
			status = "disabled"
		} else if !avail {
			status = "needs apiKey"
		}

		var details []string
		details = append(details, strings.Join(roles, "+"))
		if ec.APIKey != "" {
			details = append(details, fmt.Sprintf("apiKey=%s (%s)", config.MaskAPIKeys(ec.APIKey), es.APIKey))
		} else if avail {
			if name == "local" {
				details = append(details, "built-in")
			} else {
				details = append(details, "keyless")
			}
		}
		if ec.BaseURL != "" {
			details = append(details, fmt.Sprintf("baseURL=%s (%s)", ec.BaseURL, es.BaseURL))
		}
		if ec.Enabled != nil && !*ec.Enabled {
			details = append(details, fmt.Sprintf("enabled=false (%s)", es.Enabled))
		}

		fmt.Fprintf(w, "  %-12s %-15s %s\n", name, "["+status+"]", strings.Join(details, ", "))
	}
	return nil
}

func printConfigUsage(w io.Writer) {
	fmt.Fprintf(w, `Usage:
  search-cli config <subcommand> [--local|--global] [args]

Subcommands:
  set <key> <value>   Set a config value (default: ~/.search-cli/config.json)
  get <key>           Get an effective config value (API keys are masked)
  unset <key>         Remove a config value from the target config file
  show                Show effective config and engine availability
  path                Print config file paths

Scope flags:
  --global            Target ~/.search-cli/config.json (default for set/unset)
  --local             Target ./.search-cli/config.json in current directory

Lookup order (low -> high):
  ~/.search-cli/config.json -> ./.search-cli/config.json -> environment variables
  (Set SEARCH_CLI_CONFIG to override with a single custom config file)

Supported keys:
  engine                        auto, %s
  fetchEngine                   auto, %s
  <engine>.apiKey               API key (comma-separated for multiple keys)
  <engine>.baseURL              Custom HTTP base URL
  <engine>.enabled              true or false (including local.enabled)
`, strings.Join(search.List(), ", "), strings.Join(fetch.List(), ", "))
}
