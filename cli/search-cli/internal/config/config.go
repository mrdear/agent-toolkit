package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	EnvConfigPath  = "SEARCH_CLI_CONFIG"
	EnvEngine      = "SEARCH_CLI_ENGINE"
	EnvFetchEngine = "SEARCH_CLI_FETCH_ENGINE"

	configDirName  = ".search-cli"
	configFileName = "config.json"
)

type Scope string

const (
	ScopeDefault Scope = ""
	ScopeGlobal  Scope = "global"
	ScopeLocal   Scope = "local"
	ScopeCustom  Scope = "custom"
)

type FileLayer struct {
	Scope  Scope
	Path   string
	Exists bool
	Config Config
}

type EngineSources struct {
	APIKey  string
	BaseURL string
	Enabled string
}

type Resolved struct {
	Config            Config
	Layers            []FileLayer
	EngineSource      string
	FetchEngineSource string
	Engines           map[string]EngineSources
}

// KnownEngines defines the supported search engines in default auto order.
var KnownEngines = []string{"keenable", "jina", "exa", "firecrawl", "markdownnew", "tavily"}

// KnownFetchEngines defines the supported fetch engines in default auto order.
var KnownFetchEngines = []string{"fxtwitter", "keenable", "jina", "firecrawl", "markdownnew", "local"}

type envBinding struct {
	APIKey  string
	BaseURL string
}

var engineEnvBindings = map[string]envBinding{
	"fxtwitter":   {BaseURL: "FXTWITTER_BASE_URL"},
	"firecrawl":   {APIKey: "FIRECRAWL_API_KEY", BaseURL: "FIRECRAWL_BASE_URL"},
	"keenable":    {APIKey: "KEENABLE_API_KEY", BaseURL: "KEENABLE_BASE_URL"},
	"markdownnew": {BaseURL: "MARKDOWNNEW_BASE_URL"},
	"jina":        {APIKey: "JINA_API_KEY", BaseURL: "JINA_BASE_URL"},
	"tavily":      {APIKey: "TAVILY_API_KEY", BaseURL: "TAVILY_BASE_URL"},
	"exa":         {APIKey: "EXA_API_KEY", BaseURL: "EXA_BASE_URL"},
}

type EngineConfig struct {
	APIKey  string `json:"apiKey,omitempty"`
	BaseURL string `json:"baseURL,omitempty"`
	Enabled *bool  `json:"enabled,omitempty"`
}

func (e EngineConfig) IsEnabled() bool {
	return e.Enabled == nil || *e.Enabled
}

type Config struct {
	Engine      string                  `json:"engine,omitempty"`
	FetchEngine string                  `json:"fetchEngine,omitempty"`
	Engines     map[string]EngineConfig `json:"engines,omitempty"`
}

func NormalizeEngineName(name string) string {
	lower := strings.ToLower(strings.TrimSpace(name))
	switch lower {
	case "http", "direct":
		return "local"
	case "markdown.new":
		return "markdownnew"
	default:
		return lower
	}
}

func IsKnownEngine(name string) bool {
	return slices.Contains(KnownEngines, NormalizeEngineName(name))
}

func IsKnownFetchEngine(name string) bool {
	return slices.Contains(KnownFetchEngines, NormalizeEngineName(name))
}

func IsKnownAnyEngine(name string) bool {
	n := NormalizeEngineName(name)
	return slices.Contains(KnownEngines, n) || slices.Contains(KnownFetchEngines, n)
}

func GlobalPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, configDirName, configFileName), nil
}

func LocalPath() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("resolve working directory: %w", err)
	}
	return filepath.Join(wd, configDirName, configFileName), nil
}

func ResolveWritePath(scope Scope) (string, error) {
	switch scope {
	case ScopeLocal:
		return LocalPath()
	case ScopeGlobal:
		return GlobalPath()
	case ScopeDefault:
		if custom := strings.TrimSpace(os.Getenv(EnvConfigPath)); custom != "" {
			return custom, nil
		}
		return GlobalPath()
	default:
		return "", fmt.Errorf("unsupported config scope %q", scope)
	}
}

func samePath(a, b string) bool {
	ca, cb := filepath.Clean(a), filepath.Clean(b)
	if ca == cb {
		return true
	}
	ia, errA := os.Stat(ca)
	ib, errB := os.Stat(cb)
	return errA == nil && errB == nil && os.SameFile(ia, ib)
}

func readConfigFile(path string) (Config, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config{}, false, nil
		}
		return Config{}, false, fmt.Errorf("read config %s: %w", path, err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return Config{}, true, nil
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, true, fmt.Errorf("parse config %s: %w", path, err)
	}
	return cfg, true, nil
}

// LoadLayers loads configuration file layers from lowest to highest precedence.
func LoadLayers(scope Scope) ([]FileLayer, error) {
	switch scope {
	case ScopeGlobal:
		path, err := GlobalPath()
		if err != nil {
			return nil, err
		}
		cfg, exists, err := readConfigFile(path)
		if err != nil {
			return nil, err
		}
		return []FileLayer{{Scope: ScopeGlobal, Path: path, Exists: exists, Config: cfg}}, nil
	case ScopeLocal:
		path, err := LocalPath()
		if err != nil {
			return nil, err
		}
		cfg, exists, err := readConfigFile(path)
		if err != nil {
			return nil, err
		}
		return []FileLayer{{Scope: ScopeLocal, Path: path, Exists: exists, Config: cfg}}, nil
	case ScopeDefault:
		if custom := strings.TrimSpace(os.Getenv(EnvConfigPath)); custom != "" {
			cfg, exists, err := readConfigFile(custom)
			if err != nil {
				return nil, err
			}
			return []FileLayer{{Scope: ScopeCustom, Path: custom, Exists: exists, Config: cfg}}, nil
		}
		globalPath, globalErr := GlobalPath()
		localPath, localErr := LocalPath()
		if globalErr != nil && localErr != nil {
			return nil, globalErr
		}
		var layers []FileLayer
		if globalErr == nil {
			cfg, exists, err := readConfigFile(globalPath)
			if err != nil {
				return nil, err
			}
			layers = append(layers, FileLayer{Scope: ScopeGlobal, Path: globalPath, Exists: exists, Config: cfg})
		}
		if localErr == nil && (globalErr != nil || !samePath(localPath, globalPath)) {
			cfg, exists, err := readConfigFile(localPath)
			if err != nil {
				return nil, err
			}
			layers = append(layers, FileLayer{Scope: ScopeLocal, Path: localPath, Exists: exists, Config: cfg})
		}
		return layers, nil
	default:
		return nil, fmt.Errorf("unsupported config scope %q", scope)
	}
}

// Resolve merges configuration layers and tracks value sources.
// When scope is ScopeDefault, environment variables override file layers.
func Resolve(scope Scope) (Resolved, error) {
	layers, err := LoadLayers(scope)
	if err != nil {
		return Resolved{}, err
	}

	out := Resolved{
		Config: Config{
			Engines: make(map[string]EngineConfig, len(KnownEngines)+1),
		},
		Layers:  layers,
		Engines: make(map[string]EngineSources, len(KnownEngines)+1),
	}

	for _, layer := range layers {
		src := string(layer.Scope)
		if v := strings.TrimSpace(layer.Config.Engine); v != "" {
			out.Config.Engine = v
			out.EngineSource = src
		}
		if v := strings.TrimSpace(layer.Config.FetchEngine); v != "" {
			out.Config.FetchEngine = v
			out.FetchEngineSource = src
		}
		for name, ec := range layer.Config.Engines {
			n := NormalizeEngineName(name)
			cur := out.Config.Engines[n]
			es := out.Engines[n]
			if v := strings.TrimSpace(ec.APIKey); v != "" {
				cur.APIKey = v
				es.APIKey = src
			}
			if v := strings.TrimSpace(ec.BaseURL); v != "" {
				cur.BaseURL = v
				es.BaseURL = src
			}
			if ec.Enabled != nil {
				b := *ec.Enabled
				cur.Enabled = &b
				es.Enabled = src
			}
			out.Config.Engines[n] = cur
			out.Engines[n] = es
		}
	}

	if scope == ScopeDefault {
		applyEnvResolved(&out)
	}
	return out, nil
}

// Load returns the effective configuration (global < local < environment variables).
func Load() (Config, error) {
	res, err := Resolve(ScopeDefault)
	if err != nil {
		return Config{}, err
	}
	return res.Config, nil
}

func applyEnvResolved(res *Resolved) {
	if envEngine := strings.TrimSpace(os.Getenv(EnvEngine)); envEngine != "" {
		res.Config.Engine = envEngine
		res.EngineSource = "env:" + EnvEngine
	}
	if envFetch := strings.TrimSpace(os.Getenv(EnvFetchEngine)); envFetch != "" {
		res.Config.FetchEngine = envFetch
		res.FetchEngineSource = "env:" + EnvFetchEngine
	}

	for name, bind := range engineEnvBindings {
		ec := res.Config.Engines[name]
		es := res.Engines[name]
		if bind.APIKey != "" {
			if v := strings.TrimSpace(os.Getenv(bind.APIKey)); v != "" {
				ec.APIKey = v
				es.APIKey = "env:" + bind.APIKey
			}
		}
		if bind.BaseURL != "" {
			if v := strings.TrimSpace(os.Getenv(bind.BaseURL)); v != "" {
				ec.BaseURL = v
				es.BaseURL = "env:" + bind.BaseURL
			}
		}
		res.Config.Engines[name] = ec
		res.Engines[name] = es
	}
}

func SaveFileTo(path string, cfg Config) (string, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("create config directory: %w", err)
	}
	cleanEmpty(&cfg)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", fmt.Errorf("write config %s: %w", path, err)
	}
	return path, nil
}

func cleanEmpty(cfg *Config) {
	for name, ec := range cfg.Engines {
		if ec.APIKey == "" && ec.BaseURL == "" && ec.Enabled == nil {
			delete(cfg.Engines, name)
		}
	}
	if len(cfg.Engines) == 0 {
		cfg.Engines = nil
	}
}

func (c Config) EngineSettings(name string) EngineConfig {
	if c.Engines == nil {
		return EngineConfig{}
	}
	return c.Engines[NormalizeEngineName(name)]
}

// AllAPIKeySecrets returns all configured API keys for redacting error outputs.
func (c Config) AllAPIKeySecrets() []string {
	var secrets []string
	seen := make(map[string]struct{})
	for _, ec := range c.Engines {
		for _, k := range SplitAPIKeys(ec.APIKey) {
			if _, ok := seen[k]; !ok {
				seen[k] = struct{}{}
				secrets = append(secrets, k)
			}
		}
	}
	return secrets
}

func SplitAPIKeys(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func MaskAPIKeys(raw string) string {
	keys := SplitAPIKeys(raw)
	if len(keys) == 0 {
		return ""
	}
	masked := make([]string, len(keys))
	for i, k := range keys {
		masked[i] = maskSecret(k)
	}
	return strings.Join(masked, ",")
}

func maskSecret(s string) string {
	r := []rune(s)
	switch {
	case len(r) <= 4:
		return "****"
	case len(r) <= 10:
		return string(r[:2]) + "****" + string(r[len(r)-2:])
	default:
		return string(r[:4]) + "****" + string(r[len(r)-4:])
	}
}

func RedactSecrets(text string, secrets []string) string {
	out := text
	for _, s := range secrets {
		if s != "" {
			out = strings.ReplaceAll(out, s, "[REDACTED]")
		}
	}
	return out
}

type parsedKey struct {
	topLevel bool
	engine   string
	field    string
}

func parseConfigKey(raw string) (parsedKey, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return parsedKey{}, errors.New("config key is required")
	}
	if strings.EqualFold(trimmed, "engine") {
		return parsedKey{topLevel: true, field: "engine"}, nil
	}
	if strings.EqualFold(trimmed, "fetchEngine") || strings.EqualFold(trimmed, "fetch_engine") {
		return parsedKey{topLevel: true, field: "fetchEngine"}, nil
	}

	parts := strings.Split(trimmed, ".")
	if len(parts) == 3 && strings.EqualFold(parts[0], "engines") {
		parts = parts[1:]
	}
	if len(parts) != 2 {
		return parsedKey{}, fmt.Errorf("unsupported config key %q (expected engine, fetchEngine, or <engine>.<apiKey|baseURL|enabled>)", raw)
	}

	engine := NormalizeEngineName(parts[0])
	if !IsKnownAnyEngine(engine) {
		return parsedKey{}, fmt.Errorf("unknown engine %q (known engines: %s, fxtwitter, local)", engine, strings.Join(KnownEngines, ", "))
	}

	switch strings.ToLower(strings.TrimSpace(parts[1])) {
	case "apikey", "api_key":
		if engine == "local" {
			return parsedKey{}, errors.New("local engine does not use apiKey")
		}
		return parsedKey{engine: engine, field: "apiKey"}, nil
	case "baseurl", "base_url":
		if engine == "local" {
			return parsedKey{}, errors.New("local engine does not use baseURL")
		}
		return parsedKey{engine: engine, field: "baseURL"}, nil
	case "enabled":
		return parsedKey{engine: engine, field: "enabled"}, nil
	default:
		return parsedKey{}, fmt.Errorf("unsupported engine field %q (expected apiKey, baseURL, or enabled)", parts[1])
	}
}

func Set(scope Scope, key, value string) (string, error) {
	pk, err := parseConfigKey(key)
	if err != nil {
		return "", err
	}
	path, err := ResolveWritePath(scope)
	if err != nil {
		return "", err
	}
	cfg, _, err := readConfigFile(path)
	if err != nil {
		return "", err
	}

	val := strings.TrimSpace(value)
	if pk.topLevel {
		if pk.field == "fetchEngine" {
			lower := NormalizeEngineName(val)
			if lower != "auto" && !IsKnownFetchEngine(lower) {
				return "", fmt.Errorf("invalid fetchEngine %q (expected auto or one of: %s)", value, strings.Join(KnownFetchEngines, ", "))
			}
			cfg.FetchEngine = lower
			return SaveFileTo(path, cfg)
		}
		lower := NormalizeEngineName(val)
		if lower != "auto" && !IsKnownEngine(lower) {
			return "", fmt.Errorf("invalid engine %q (expected auto or one of: %s)", value, strings.Join(KnownEngines, ", "))
		}
		cfg.Engine = lower
		return SaveFileTo(path, cfg)
	}

	if cfg.Engines == nil {
		cfg.Engines = make(map[string]EngineConfig)
	}
	ec := cfg.Engines[pk.engine]

	switch pk.field {
	case "apiKey":
		if len(SplitAPIKeys(val)) == 0 {
			return "", errors.New("apiKey value cannot be empty (use config unset to remove)")
		}
		ec.APIKey = val
	case "baseURL":
		if err := ValidateBaseURL(val); err != nil {
			return "", err
		}
		ec.BaseURL = strings.TrimRight(val, "/")
	case "enabled":
		b, err := strconv.ParseBool(strings.ToLower(val))
		if err != nil {
			return "", fmt.Errorf("invalid enabled value %q (expected true or false)", value)
		}
		ec.Enabled = &b
	}

	cfg.Engines[pk.engine] = ec
	return SaveFileTo(path, cfg)
}

func Unset(scope Scope, key string) (string, error) {
	pk, err := parseConfigKey(key)
	if err != nil {
		return "", err
	}
	path, err := ResolveWritePath(scope)
	if err != nil {
		return "", err
	}
	cfg, exists, err := readConfigFile(path)
	if err != nil {
		return "", err
	}
	if !exists {
		return path, nil
	}

	if pk.topLevel {
		if pk.field == "fetchEngine" {
			cfg.FetchEngine = ""
		} else {
			cfg.Engine = ""
		}
		return SaveFileTo(path, cfg)
	}

	if cfg.Engines != nil {
		ec := cfg.Engines[pk.engine]
		switch pk.field {
		case "apiKey":
			ec.APIKey = ""
		case "baseURL":
			ec.BaseURL = ""
		case "enabled":
			ec.Enabled = nil
		}
		cfg.Engines[pk.engine] = ec
	}
	return SaveFileTo(path, cfg)
}

// Get returns the value (with apiKey masked) and its source for the given scope.
func Get(scope Scope, key string) (value string, source string, err error) {
	pk, err := parseConfigKey(key)
	if err != nil {
		return "", "", err
	}
	res, err := Resolve(scope)
	if err != nil {
		return "", "", err
	}

	if pk.topLevel {
		if pk.field == "fetchEngine" {
			if res.Config.FetchEngine != "" {
				return res.Config.FetchEngine, res.FetchEngineSource, nil
			}
			if scope != ScopeDefault {
				return "", "unset", nil
			}
			return "auto", "default", nil
		}
		if res.Config.Engine != "" {
			return res.Config.Engine, res.EngineSource, nil
		}
		if scope != ScopeDefault {
			return "", "unset", nil
		}
		return "auto", "default", nil
	}

	ec := res.Config.EngineSettings(pk.engine)
	es := res.Engines[pk.engine]

	switch pk.field {
	case "apiKey":
		if ec.APIKey != "" {
			return MaskAPIKeys(ec.APIKey), es.APIKey, nil
		}
		return "", "unset", nil
	case "baseURL":
		if ec.BaseURL != "" {
			return ec.BaseURL, es.BaseURL, nil
		}
		if scope != ScopeDefault {
			return "", "unset", nil
		}
		return "", "default", nil
	case "enabled":
		if ec.Enabled != nil {
			return strconv.FormatBool(*ec.Enabled), es.Enabled, nil
		}
		if scope != ScopeDefault {
			return "", "unset", nil
		}
		return "true", "default", nil
	}
	return "", "", nil
}

func ValidateBaseURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("invalid baseURL %q (expected full http:// or https:// URL)", raw)
	}
	return nil
}

func EnvBindingFor(engine string) (apiKeyEnv string, baseURLEnv string) {
	b := engineEnvBindings[strings.ToLower(strings.TrimSpace(engine))]
	return b.APIKey, b.BaseURL
}
