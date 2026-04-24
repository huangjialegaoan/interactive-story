package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Unknwon/goconfig"
)

type Config struct {
	Port             string
	DBDSN            string
	RedisAddr        string
	RedisPassword    string
	RedisMaxOpenConn int
	RedisMaxIdleConn int
	JWTSecret        string
	LLMProvider      string
	LLMBaseURL       string
	LLMAPIKey        string
	LLMModel         string
	ImageBaseURL     string
	ImageAPIKey      string
	ImageModel       string
}

// defaultConfig returns hardcoded defaults
func defaultConfig() *Config {
	return &Config{
		Port:         "8080",
		DBDSN:        "root:root@tcp(127.0.0.1:3306)/interactive_story?charset=utf8mb4&parseTime=True",
		RedisAddr:    "127.0.0.1:6379",
		JWTSecret:    "change-me-in-production",
		LLMProvider:  "gemini",
		LLMBaseURL:   "",
		LLMAPIKey:    "",
		LLMModel:     "gpt-4o",
		ImageBaseURL: "https://api.openai.com/v1",
		ImageAPIKey:  "",
		ImageModel:   "dall-e-3",
	}
}

// getEnv is a simple wrapper for os.Getenv
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// getOpsConfigDir returns the project config directory.
// Search order:
//   1. OPS_CONFIG_DIR env var (explicit override)
//   2. backend/config (relative to executable, walking up)
//   3. ops/config (relative to executable, walking up - ops project convention)
//   4. backend/config (relative to CWD, walking up)
func getOpsConfigDir() string {
	if dir := os.Getenv("OPS_CONFIG_DIR"); dir != "" {
		return dir
	}

	searchFrom := func(start string, maxLevels int) string {
		dir := start
		for i := 0; i < maxLevels && dir != "" && dir != "." && dir != string(filepath.Separator); i++ {
			// Try backend/config first (our project's config)
			cfg := filepath.Join(dir, "backend", "config")
			if _, err := os.Stat(cfg); err == nil {
				return cfg
			}
			// Try ops/config (ops project convention)
			opsCfg := filepath.Join(dir, "ops", "config")
			if _, err := os.Stat(opsCfg); err == nil {
				return opsCfg
			}
			dir = filepath.Dir(dir)
		}
		return ""
	}

	// Try from executable
	exe, _ := os.Executable()
	if exe != "" && exe != "." {
		if dir := searchFrom(filepath.Dir(exe), 8); dir != "" {
			return dir
		}
	}
	// Try from current working directory
	if cwd, err := os.Getwd(); err == nil {
		if dir := searchFrom(cwd, 8); dir != "" {
			return dir
		}
	}
	return ""
}

// localConfResult holds all config values loaded from local.conf
type localConfResult struct {
	// db
	DBDSN string
	// redis
	RedisAddr        string
	RedisPassword    string
	RedisMaxOpenConn int
	RedisMaxIdleConn int
	// llm
	LLMProvider string
	LLMBaseURL  string
	LLMAPIPKey  string
	LLMModel    string
	// jwt
	JWTSecret string
}

// loadOpsLocalConf loads db, redis, llm sections from local.conf if it exists.
func loadOpsLocalConf() (*localConfResult, bool) {
	opsDir := getOpsConfigDir()
	if opsDir == "" {
		return nil, false
	}
	localConf := filepath.Join(opsDir, "local.conf")
	if _, err := os.Stat(localConf); os.IsNotExist(err) {
		return nil, false
	}

	cfg, err := goconfig.LoadConfigFile(localConf)
	if err != nil {
		fmt.Printf("Warning: failed to load config from %s: %v\n", localConf, err)
		return nil, false
	}

	trim := func(s string) string { return strings.TrimSpace(s) }

	res := &localConfResult{}

	// db section
	if v, _ := cfg.GetValue("db", "addr"); v != "" {
		res.DBDSN = trim(v)
	}

	// redis section
	if v, _ := cfg.GetValue("redis", "addr"); v != "" {
		res.RedisAddr = trim(v)
	}
	if v, _ := cfg.GetValue("redis", "password"); v != "" {
		res.RedisPassword = trim(v)
	}
	if v, _ := cfg.GetValue("redis", "max_open_conn"); v != "" {
		fmt.Sscanf(trim(v), "%d", &res.RedisMaxOpenConn)
	}
	if v, _ := cfg.GetValue("redis", "max_idle_conn"); v != "" {
		fmt.Sscanf(trim(v), "%d", &res.RedisMaxIdleConn)
	}

	// llm section
	if v, _ := cfg.GetValue("llm", "provider"); v != "" {
		res.LLMProvider = trim(v)
	}
	if v, _ := cfg.GetValue("llm", "base_url"); v != "" {
		res.LLMBaseURL = trim(v)
	}
	if v, _ := cfg.GetValue("llm", "api_key"); v != "" {
		res.LLMAPIPKey = trim(v)
	}
	if v, _ := cfg.GetValue("llm", "model"); v != "" {
		res.LLMModel = trim(v)
	}

	// jwt section
	if v, _ := cfg.GetValue("jwt", "secret"); v != "" {
		res.JWTSecret = trim(v)
	}

	// Return true if at least one section has values
	hasDB := res.DBDSN != ""
	hasRedis := res.RedisAddr != ""
	hasLLM := res.LLMProvider != "" || res.LLMBaseURL != "" || res.LLMAPIPKey != "" || res.LLMModel != ""
	if !hasDB && !hasRedis && !hasLLM {
		return nil, false
	}

	return res, true
}

func LoadConfig() *Config {
	cfg := defaultConfig()

	// Layer 1: local.conf (if exists)
	if lc, ok := loadOpsLocalConf(); ok {
		if lc.DBDSN != "" {
			cfg.DBDSN = lc.DBDSN
		}
		if lc.RedisAddr != "" {
			cfg.RedisAddr = lc.RedisAddr
		}
		if lc.RedisPassword != "" {
			cfg.RedisPassword = lc.RedisPassword
		}
		if lc.RedisMaxOpenConn > 0 {
			cfg.RedisMaxOpenConn = lc.RedisMaxOpenConn
		}
		if lc.RedisMaxIdleConn > 0 {
			cfg.RedisMaxIdleConn = lc.RedisMaxIdleConn
		}
		if lc.LLMProvider != "" {
			cfg.LLMProvider = lc.LLMProvider
		}
		if lc.LLMBaseURL != "" {
			cfg.LLMBaseURL = lc.LLMBaseURL
		}
		if lc.LLMAPIPKey != "" {
			cfg.LLMAPIKey = lc.LLMAPIPKey
		}
		if lc.LLMModel != "" {
			cfg.LLMModel = lc.LLMModel
		}
		if lc.JWTSecret != "" {
			cfg.JWTSecret = lc.JWTSecret
		}
		fmt.Printf("Loaded config from local.conf: db=%s, redis=%s, llm=%s/%s\n",
			cfg.DBDSN, cfg.RedisAddr, cfg.LLMProvider, cfg.LLMModel)
	}

	// Layer 2: environment variables (highest priority)
	cfg.Port = getEnv("PORT", cfg.Port)
	cfg.DBDSN = getEnv("DB_DSN", cfg.DBDSN)
	cfg.RedisAddr = getEnv("REDIS_ADDR", cfg.RedisAddr)
	cfg.RedisPassword = getEnv("REDIS_PASSWORD", cfg.RedisPassword)
	cfg.JWTSecret = getEnv("JWT_SECRET", cfg.JWTSecret)
	cfg.LLMProvider = getEnv("LLM_PROVIDER", cfg.LLMProvider)
	cfg.LLMBaseURL = getEnv("LLM_BASE_URL", cfg.LLMBaseURL)
	cfg.LLMAPIKey = getEnv("LLM_API_KEY", cfg.LLMAPIKey)
	cfg.LLMModel = getEnv("LLM_MODEL", cfg.LLMModel)
	cfg.ImageBaseURL = getEnv("IMAGE_BASE_URL", cfg.ImageBaseURL)
	cfg.ImageAPIKey = getEnv("IMAGE_API_KEY", cfg.ImageAPIKey)
	cfg.ImageModel = getEnv("IMAGE_MODEL", cfg.ImageModel)

	return cfg
}
