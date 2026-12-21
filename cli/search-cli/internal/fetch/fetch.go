package fetch

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/mrdear/agent-toolkit/cli/search-cli/internal/config"
)

const defaultMaxChars = 50_000

type Engine interface {
	Name() string
	Available(cfg config.EngineConfig) bool
	Fetch(ctx context.Context, req EngineRequest) (Result, error)
}

type EngineRequest struct {
	URL      string
	MaxChars int
	APIKey   string
	BaseURL  string
	Secrets  []string
}

type Request struct {
	URL    string
	Engine string // "", "auto", or a specific fetch engine name
	Config config.Config
}

type AttemptError struct {
	Engine string `json:"engine"`
	Error  string `json:"error"`
}

type Result struct {
	URL         string         `json:"url"`
	Title       string         `json:"title,omitempty"`
	Engine      string         `json:"engine,omitempty"`
	ContentType string         `json:"content_type,omitempty"`
	Markdown    string         `json:"markdown,omitempty"`
	Raw         string         `json:"raw,omitempty"`
	Truncated   bool           `json:"truncated,omitempty"`
	Fallbacks   []AttemptError `json:"fallbacks,omitempty"`
}

var (
	registry      = map[string]Engine{}
	registryOrder = []string{}
)

func init() {
	Register(fxtwitterEngine{})
	Register(keenableEngine{})
	Register(jinaEngine{})
	Register(firecrawlEngine{})
	Register(markdownnewEngine{})
	Register(localEngine{})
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
	targetURL, err := normalizeFetchURL(req.URL)
	if err != nil {
		return Result{}, err
	}

	chain, err := planEngines(req.Engine, targetURL, req.Config)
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
		res, err := executeEngine(ctx, eng, targetURL, ec, secrets)
		if err == nil && isEmptyResult(res) {
			err = fmt.Errorf("%s returned empty content", eng.Name())
		}
		if err == nil {
			if strings.TrimSpace(res.URL) == "" {
				res.URL = targetURL
			}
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
	return Result{}, fmt.Errorf("all fetch engines failed (%s)", strings.Join(parts, "; "))
}

func normalizeFetchURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("url is required")
	}
	u, err := url.Parse(trimmed)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("invalid url %q (expected full http:// or https:// URL)", raw)
	}
	return u.String(), nil
}

func planEngines(requested, targetURL string, cfg config.Config) ([]Engine, error) {
	explicit := config.NormalizeEngineName(requested)
	if explicit != "" && explicit != "auto" {
		eng, ok := Find(explicit)
		if !ok {
			return nil, fmt.Errorf("unknown fetch engine %q (known fetch engines: auto, %s)", requested, strings.Join(List(), ", "))
		}
		return []Engine{eng}, nil
	}

	var chain []Engine
	seen := map[string]struct{}{}
	add := func(eng Engine) {
		name := eng.Name()
		if name == "fxtwitter" && !fxTwitterStatusURL.MatchString(targetURL) {
			return
		}
		if _, ok := seen[name]; ok {
			return
		}
		seen[name] = struct{}{}
		chain = append(chain, eng)
	}

	// Soft preference from config: fetchEngine takes precedence; otherwise inherit engine if it supports fetch.
	if explicit == "" {
		pref := config.NormalizeEngineName(cfg.FetchEngine)
		if pref == "" {
			pref = config.NormalizeEngineName(cfg.Engine)
		}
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
		return nil, errors.New("no available fetch engines (check config with: search-cli config show)")
	}
	return chain, nil
}

func executeEngine(
	ctx context.Context,
	eng Engine,
	targetURL string,
	ec config.EngineConfig,
	secrets []string,
) (Result, error) {
	keys := config.SplitAPIKeys(ec.APIKey)
	if len(keys) == 0 {
		return eng.Fetch(ctx, EngineRequest{
			URL:      targetURL,
			MaxChars: defaultMaxChars,
			BaseURL:  ec.BaseURL,
			Secrets:  secrets,
		})
	}

	var lastErr error
	for i, key := range keys {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		res, err := eng.Fetch(ctx, EngineRequest{
			URL:      targetURL,
			MaxChars: defaultMaxChars,
			APIKey:   key,
			BaseURL:  ec.BaseURL,
			Secrets:  secrets,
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
	return strings.TrimSpace(res.Markdown) == "" && strings.TrimSpace(res.Raw) == ""
}
