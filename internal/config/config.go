package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/warmulti/ibsx-bot/internal/models"
)

// Config holds standalone runtime settings loaded from environment variables / .env file.
type Config struct {
	DatabaseURL     string
	BotToken        string
	AdminChatIDs    []int64
	TGAPIBaseURL    string
	TGProxyURL      string
	IBSAPIURL       string
	IBSAPIUser      string
	IBSAPIPass      string
	SettingsSyncSec int
	HealthAddr      string
}

// Load reads .env (if present in working directory) without overwriting existing env vars,
// then parses configuration values.
func Load() Config {
	loadDotEnv(".env")

	syncSec := 30
	if raw := strings.TrimSpace(os.Getenv("DB_SETTINGS_SYNC_SEC")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v >= 5 {
			syncSec = v
		}
	}

	healthAddr := strings.TrimSpace(os.Getenv("HEALTH_LISTEN_ADDR"))
	if healthAddr == "" {
		healthAddr = ":8090"
	}

	return Config{
		DatabaseURL:     strings.TrimSpace(os.Getenv("DATABASE_URL")),
		BotToken:        strings.TrimSpace(os.Getenv("BOT_TOKEN")),
		AdminChatIDs:    parseInt64List(os.Getenv("ADMIN_CHAT_IDS")),
		TGAPIBaseURL:    strings.TrimSpace(os.Getenv("TG_API_BASE_URL")),
		TGProxyURL:      strings.TrimSpace(os.Getenv("TG_PROXY_URL")),
		IBSAPIURL:       strings.TrimRight(strings.TrimSpace(os.Getenv("IBS_API_URL")), "/"),
		IBSAPIUser:      strings.TrimSpace(os.Getenv("IBS_API_USER")),
		IBSAPIPass:      strings.TrimSpace(os.Getenv("IBS_API_PASS")),
		SettingsSyncSec: syncSec,
		HealthAddr:      healthAddr,
	}
}

// EffectiveBotSettings merges PostgreSQL `bot_settings` with standalone `.env` overrides.
// Explicit `.env` values take precedence for BOT_TOKEN, TG_API_BASE_URL, TG_PROXY_URL,
// while ADMIN_CHAT_IDS from `.env` and PostgreSQL are merged cleanly.
func (c Config) EffectiveBotSettings(dbCfg *models.BotSettings) *models.BotSettings {
	out := &models.BotSettings{
		APIBaseURL:     "https://api.telegram.org",
		WelcomeMessage: "به ربات مدیریت و فروش سرویس IBS-Next خوش آمدید.",
		UsernamePrefix: "vpn",
		UsernameMode:   "random_digits",
		UsernameLength: 6,
		PasswordMode:   "random_digits",
		PasswordLength: 6,
	}
	if dbCfg != nil {
		cp := *dbCfg
		out = &cp
	}
	if c.BotToken != "" {
		out.BotToken = c.BotToken
		out.Enabled = true
	}
	if c.TGAPIBaseURL != "" {
		out.APIBaseURL = c.TGAPIBaseURL
	}
	if strings.TrimSpace(out.APIBaseURL) == "" {
		out.APIBaseURL = "https://api.telegram.org"
	}
	if c.TGProxyURL != "" {
		out.ProxyURL = c.TGProxyURL
	}
	out.AdminChatIDs = mergeUniqueInt64(out.AdminChatIDs, c.AdminChatIDs)
	return out
}

func (c Config) SyncInterval() time.Duration {
	if c.SettingsSyncSec < 5 {
		return 30 * time.Second
	}
	return time.Duration(c.SettingsSyncSec) * time.Second
}

func parseInt64List(raw string) []int64 {
	var out []int64
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if id, err := strconv.ParseInt(part, 10, 64); err == nil && id != 0 {
			out = append(out, id)
		}
	}
	return out
}

func mergeUniqueInt64(a, b []int64) []int64 {
	seen := make(map[int64]bool, len(a)+len(b))
	var out []int64
	for _, v := range a {
		if v != 0 && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	for _, v := range b {
		if v != 0 && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"'`)
		if k != "" && os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}
