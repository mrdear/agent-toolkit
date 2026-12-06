package search

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
)

const defaultLimit = 10

type Engine interface {
	Name() string
	Available(cfg config.EngineConfig) bool
	Search(ctx context.Context, req EngineRequest) (Result, error)
}

type EngineRequest struct {
	Query   string
	Limit   int
	APIKey  string
	BaseURL string
	Secrets []string
}

type Request struct {
	Query  string
	Limit  int
	Engine string // "", "auto", or a specific engine name
	Config config.Config
}

type Item struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Snippet     string `json:"snippet,omitempty"`
	PublishedAt string `json:"published_at,omitempty"`
}

type AttemptError struct {
	Engine string `json:"engine"`
	Error  string `json:"error"`
}

type Result struct {
	Query     string         `json:"query"`
	Engine    string         `json:"engine,omitempty"`
	Answer    string         `json:"answer,omitempty"`
	Items     []Item         `json:"items"`
	Fallbacks []AttemptError `json:"fallbacks,omitempty"`
	Markdown  string         `json:"markdown,omitempty"`
}

var (
	registry      = map[string]Engine{}
	registryOrder = []string{}
)

func init() {
	Register(keenableEngine{})
	Register(jinaEngine{})
	Register(exaEngine{})
	Register(firecrawlEngine{})
	Register(markdownnewEngine{})
	Register(tavilyEngine{})
}

func Register(eng Engine) {
	name := config.NormalizeEngineName(eng.Name())
	if _, exists := registry[name]; !exists {
		registryOrder = append(registryOrder, name)
	}
	registry[name] = eng
}

func Find(name string) (Engine, bool) {
	eng, ok := registry[config.NormalizeEngineName(name)]
	return eng, ok
}

func List() []string {
	out := make([]string, len(registryOrder))
	copy(out, registryOrder)
	return out
}

func Run(ctx context.Context, req Request) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	query := strings.TrimSpace(req.Query)
	if query == "" {
		return Result{}, errors.New("query is required")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultLimit
	}

	chain, err := planEngines(req.Engine, req.Config)
	if err != nil {
		return Result{}, err
	}

	secrets := req.Config.AllAPIKeySecrets()
	var attempts []AttemptError

	for _, eng := range chain {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		ec := req.Config.EngineSettings(eng.Name())
		res, err := executeEngine(ctx, eng, query, limit, ec, secrets)
		if err == nil && isEmptyResult(res) {
			err = fmt.Errorf("%s returned empty results", eng.Name())
		}
		if err == nil {
			res.Query = query
			res.Engine = eng.Name()
			if len(attempts) > 0 {
				res.Fallbacks = attempts
			}
			return res, nil
		}

		attempts = append(attempts, AttemptError{
			Engine: eng.Name(),
			Error:  config.RedactSecrets(err.Error(), secrets),
		})
	}

	if len(attempts) == 1 {
		return Result{}, errors.New(attempts[0].Error)
	}
	parts := make([]string, len(attempts))
	for i, a := range attempts {
		parts[i] = fmt.Sprintf("%s: %s", a.Engine, a.Error)
	}
	return Result{}, fmt.Errorf("all search engines failed (%s)", strings.Join(parts, "; "))
}

func planEngines(requested string, cfg config.Config) ([]Engine, error) {
	explicit := config.NormalizeEngineName(requested)
	if explicit != "" && explicit != "auto" {
		eng, ok := Find(explicit)
		if !ok {
			return nil, fmt.Errorf("unknown engine %q (known engines: auto, %s)", requested, strings.Join(List(), ", "))
		}
		return []Engine{eng}, nil
	}

	var chain []Engine
	seen := map[string]struct{}{}
	add := func(eng Engine) {
		name := eng.Name()
		if _, ok := seen[name]; ok {
			return
		}
		seen[name] = struct{}{}
		chain = append(chain, eng)
	}

	// If no explicit CLI flag was passed, put configured preferred engine first.
	if explicit == "" {
		pref := config.NormalizeEngineName(cfg.Engine)
		if pref != "" && pref != "auto" {
			if eng, ok := Find(pref); ok {
				ec := cfg.EngineSettings(pref)
				if ec.IsEnabled() && eng.Available(ec) {
					add(eng)
				}
			}
		}
	}

	for _, name := range registryOrder {
		eng := registry[name]
		ec := cfg.EngineSettings(name)
		if ec.IsEnabled() && eng.Available(ec) {
			add(eng)
		}
	}

	if len(chain) == 0 {
		return nil, errors.New("no available search engines (check config with: search-cli config show)")
	}
	return chain, nil
}

func executeEngine(
	ctx context.Context,
	eng Engine,
	query string,
	limit int,
	ec config.EngineConfig,
	secrets []string,
) (Result, error) {
	keys := config.SplitAPIKeys(ec.APIKey)
	if len(keys) == 0 {
		return eng.Search(ctx, EngineRequest{
			Query:   query,
			Limit:   limit,
			BaseURL: ec.BaseURL,
			Secrets: secrets,
		})
	}

	var lastErr error
	for i, key := range keys {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		res, err := eng.Search(ctx, EngineRequest{
			Query:   query,
			Limit:   limit,
			APIKey:  key,
			BaseURL: ec.BaseURL,
			Secrets: secrets,
		})
		if err == nil {
			return res, nil
		}
		lastErr = err
		if !isKeyFailure(err) || i == len(keys)-1 {
			return Result{}, err
		}
	}
	return Result{}, lastErr
}

func isEmptyResult(res Result) bool {
	return len(res.Items) == 0 && strings.TrimSpace(res.Answer) == "" && strings.TrimSpace(res.Markdown) == ""
}
