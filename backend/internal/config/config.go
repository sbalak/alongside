// Package config loads process settings for the API.
// A .env file in the server root may supply values that are not already in the environment.
// Existing environment variables always win, so a shell override is never overwritten.
package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config is the process configuration. Secrets stay in the environment.
// Phase 0 does not open a database connection.
type Config struct {
	AppEnv   string
	HTTPPort string
	LogLevel string

	// SQLServerAuth is "windows" for local development or "sql" for a hosted server.
	// Windows authentication is refused outside development and for any non-local host.
	SQLServerAuth     string
	SQLServerHost     string
	SQLServerPort     string
	SQLServerDatabase string
	SQLServerUser     string
	SQLServerPassword string
	SQLServerEncrypt  bool

	// DevAuthEnabled allows email sign-in without a password.
	// The process refuses to start when this is true outside development.
	DevAuthEnabled bool

	// CORSOrigins are browser origins allowed to call the API with cookies.
	// Outside development this list comes only from CORS_ORIGINS.
	CORSOrigins []string

	// AppPublicURL is the frontend origin used inside magic-link emails when email is enabled.
	AppPublicURL string
	// CookieDomain optionally scopes the session cookie (for example ".example.com").
	CookieDomain string
	// EmailProvider is none (password/social only), console (local magic-link), or resend.
	EmailProvider string
	EmailFrom     string
	ResendAPIKey  string

	// AIProvider is mock, openai, or azure_openai.
	AIProvider string
	AIAPIKey   string
	// AIModel is the model name for openai, or the deployment name for azure_openai.
	AIModel string
	// AIBaseURL is the Azure endpoint base, for example https://<resource>.services.ai.azure.com/openai/v1.
	AIBaseURL string
	// ImageAPIKey, ImageModel, and ImageBaseURL are a separate Foundry resource for ink drawings.
	// ImageBaseURL has no /images/generations suffix. All three stay empty until drawings are configured.
	ImageAPIKey  string
	ImageModel   string
	ImageBaseURL string
	// DrawingStorageAccount is the private blob account for ink drawings.
	// Empty skips drawings, including when the image model settings are present.
	DrawingStorageAccount      string
	DrawingContainer           string
	LessonPromptVersion        string
	LessonMaxAgeMonths         int
	LessonFeedbackRefreshCount int
}

// DatabaseConfigured reports whether the discrete SQL Server settings
// include a host and database name. Phase 0 leaves both empty.
func (c Config) DatabaseConfigured() bool {
	return strings.TrimSpace(c.SQLServerHost) != "" && strings.TrimSpace(c.SQLServerDatabase) != ""
}

// Load reads optional .env values, then applies defaults.
func Load() (Config, error) {
	if err := loadDotEnv(".env"); err != nil {
		return Config{}, err
	}

	cfg := Config{
		AppEnv:                     getenv("APP_ENV", "development"),
		HTTPPort:                   getenv("HTTP_PORT", "8080"),
		LogLevel:                   getenv("LOG_LEVEL", "info"),
		SQLServerAuth:              strings.ToLower(getenv("SQLSERVER_AUTH", "")),
		SQLServerHost:              strings.TrimSpace(os.Getenv("SQLSERVER_HOST")),
		SQLServerPort:              getenv("SQLSERVER_PORT", "1433"),
		SQLServerDatabase:          strings.TrimSpace(os.Getenv("SQLSERVER_DATABASE")),
		SQLServerUser:              os.Getenv("SQLSERVER_USER"),
		SQLServerPassword:          os.Getenv("SQLSERVER_PASSWORD"),
		SQLServerEncrypt:           getenvBool("SQLSERVER_ENCRYPT", false),
		DevAuthEnabled:             getenvBool("DEV_AUTH_ENABLED", false),
		CORSOrigins:                corsOrigins(getenv("APP_ENV", "development"), os.Getenv("CORS_ORIGINS")),
		AppPublicURL:               strings.TrimRight(strings.TrimSpace(getenv("APP_PUBLIC_URL", "http://localhost:8082")), "/"),
		CookieDomain:               strings.TrimSpace(os.Getenv("COOKIE_DOMAIN")),
		EmailProvider:              strings.ToLower(getenv("EMAIL_PROVIDER", "none")),
		EmailFrom:                  strings.TrimSpace(os.Getenv("EMAIL_FROM")),
		ResendAPIKey:               os.Getenv("RESEND_API_KEY"),
		AIProvider:                 getenv("AI_PROVIDER", "mock"),
		AIAPIKey:                   os.Getenv("AI_API_KEY"),
		AIModel:                    strings.TrimSpace(os.Getenv("AI_MODEL")),
		AIBaseURL:                  strings.TrimSpace(os.Getenv("AI_BASE_URL")),
		ImageAPIKey:                os.Getenv("IMAGE_API_KEY"),
		ImageModel:                 strings.TrimSpace(os.Getenv("IMAGE_MODEL")),
		ImageBaseURL:               imageBaseURL(os.Getenv("IMAGE_BASE_URL")),
		DrawingStorageAccount:      strings.TrimSpace(os.Getenv("DRAWING_STORAGE_ACCOUNT")),
		DrawingContainer:           drawingContainer(os.Getenv("DRAWING_CONTAINER")),
		LessonPromptVersion:        getenv("LESSON_PROMPT_VERSION", "v1"),
		LessonMaxAgeMonths:         getenvInt("LESSON_MAX_AGE_MONTHS", 12),
		LessonFeedbackRefreshCount: getenvInt("LESSON_FEEDBACK_REFRESH_COUNT", 5),
	}

	if strings.TrimSpace(cfg.HTTPPort) == "" {
		return Config{}, fmt.Errorf("HTTP_PORT is empty")
	}
	if _, err := strconv.Atoi(cfg.HTTPPort); err != nil {
		return Config{}, fmt.Errorf("HTTP_PORT must be a number")
	}
	if cfg.DevAuthEnabled && cfg.AppEnv != "development" {
		return Config{}, fmt.Errorf("DEV_AUTH_ENABLED must be false when APP_ENV is not development")
	}
	if err := cfg.validateDatabase(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// ValidateForAPI checks email and AI settings needed to run the HTTP server.
// migrate and seedtopics only need database settings, so they call Load alone.
func (c Config) ValidateForAPI() error {
	if err := c.validateAuth(); err != nil {
		return err
	}
	if err := c.validateAI(); err != nil {
		return err
	}
	return c.validateImage()
}

func (c Config) validateAuth() error {
	switch c.EmailProvider {
	case "", "none":
		// Password (and later social) sign-in does not need outbound email. Quack is the same.
		return nil
	case "console":
		if c.AppEnv != "development" {
			return fmt.Errorf("EMAIL_PROVIDER=console is only allowed when APP_ENV=development")
		}
	case "resend":
		if strings.TrimSpace(c.EmailFrom) == "" || strings.TrimSpace(c.ResendAPIKey) == "" {
			return fmt.Errorf("EMAIL_FROM and RESEND_API_KEY are required when EMAIL_PROVIDER=resend")
		}
	default:
		return fmt.Errorf("EMAIL_PROVIDER must be none, console, or resend")
	}
	if strings.TrimSpace(c.AppPublicURL) == "" {
		return fmt.Errorf("APP_PUBLIC_URL is required when EMAIL_PROVIDER is console or resend")
	}
	return nil
}

// validateAI makes a misconfigured real provider fail at startup instead of
// silently falling back to the mock generator.
func (c Config) validateAI() error {
	switch c.AIProvider {
	case "mock":
		return nil
	case "openai":
		if c.AIAPIKey == "" {
			return fmt.Errorf("AI_API_KEY is required when AI_PROVIDER=openai")
		}
		return nil
	case "azure_openai":
		if c.AIAPIKey == "" || c.AIBaseURL == "" || c.AIModel == "" {
			return fmt.Errorf("AI_API_KEY, AI_BASE_URL and AI_MODEL are required when AI_PROVIDER=azure_openai")
		}
		return nil
	default:
		return fmt.Errorf("AI_PROVIDER must be mock, openai, or azure_openai")
	}
}

// validateImage allows drawings to stay unconfigured. A partial set fails startup
// so a missing key is not discovered on the first picture request.
func (c Config) validateImage() error {
	imageSet := c.ImageAPIKey != "" || c.ImageModel != "" || c.ImageBaseURL != ""
	if c.DrawingStorageAccount != "" && (c.ImageAPIKey == "" || c.ImageModel == "" || c.ImageBaseURL == "") {
		return fmt.Errorf("IMAGE_API_KEY, IMAGE_BASE_URL and IMAGE_MODEL are required when DRAWING_STORAGE_ACCOUNT is set")
	}
	if !imageSet {
		return nil
	}
	if c.ImageAPIKey == "" || c.ImageModel == "" || c.ImageBaseURL == "" {
		return fmt.Errorf("IMAGE_API_KEY, IMAGE_BASE_URL and IMAGE_MODEL are required when image generation is configured")
	}
	return nil
}

func drawingContainer(raw string) string {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "topic-drawings"
	}
	return name
}

// imageBaseURL stores the Foundry base. A pasted /images/generations URL is trimmed to that base.
func imageBaseURL(raw string) string {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	base = strings.TrimSuffix(base, "/images/generations")
	return strings.TrimRight(base, "/")
}

// validateDatabase checks the authentication mode once a database is configured.
// An empty host leaves the API able to start without SQL Server.
func (c Config) validateDatabase() error {
	if !c.DatabaseConfigured() {
		return nil
	}
	switch c.SQLServerAuth {
	case "windows":
		if c.AppEnv != "development" {
			return fmt.Errorf("SQLSERVER_AUTH=windows is only allowed when APP_ENV=development")
		}
		if !AllowsWindowsAuth(c.SQLServerHost) {
			return fmt.Errorf("SQLSERVER_AUTH=windows is only allowed for a local SQL Server host")
		}
	case "sql":
		if strings.TrimSpace(c.SQLServerUser) == "" || c.SQLServerPassword == "" {
			return fmt.Errorf("SQLSERVER_USER and SQLSERVER_PASSWORD are required when SQLSERVER_AUTH=sql")
		}
		if c.AppEnv != "development" && !c.SQLServerEncrypt {
			return fmt.Errorf("SQLSERVER_ENCRYPT must be true when APP_ENV is not development")
		}
	default:
		return fmt.Errorf("SQLSERVER_AUTH must be windows or sql")
	}
	return nil
}

// AllowsWindowsAuth reports whether the host is this machine or LocalDB.
func AllowsWindowsAuth(host string) bool {
	if _, ok := LocalDBInstance(host); ok {
		return true
	}
	base := host
	if i := strings.IndexAny(host, `\/`); i >= 0 {
		base = host[:i]
	}
	switch strings.ToLower(strings.TrimSpace(base)) {
	case "", ".", "(local)", "localhost", "127.0.0.1", "::1":
		return true
	default:
		return false
	}
}

// LocalDBInstance returns the instance name for a host such as (localdb)\MSSQLLocalDB.
func LocalDBInstance(host string) (string, bool) {
	trimmed := strings.TrimSpace(host)
	lower := strings.ToLower(trimmed)
	const marker = "(localdb)"
	if !strings.HasPrefix(lower, marker) {
		return "", false
	}
	rest := strings.TrimSpace(trimmed[len(marker):])
	rest = strings.TrimPrefix(rest, `\`)
	rest = strings.TrimPrefix(rest, `/`)
	if rest == "" || strings.ContainsAny(rest, `\/`) {
		return "", false
	}
	for _, r := range rest {
		if (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' && r != '-' {
			return "", false
		}
	}
	return rest, true
}

// SQLServerDSN builds a driver connection string.
// For LocalDB, server is the named pipe and protocol is "np". The port is omitted in that case.
// The result can contain a password, so callers must not log it.
func (c Config) SQLServerDSN(server, protocol, serverSPN string) (string, error) {
	if err := c.validateDatabase(); err != nil {
		return "", err
	}
	if !c.DatabaseConfigured() {
		return "", fmt.Errorf("sql server is not configured")
	}

	parts := []string{"server=" + quoteADO(server)}
	if protocol != "" {
		parts = append(parts, "protocol="+protocol)
	}
	if protocol != "np" && strings.TrimSpace(c.SQLServerPort) != "" {
		parts = append(parts, "port="+c.SQLServerPort)
	}
	parts = append(parts, "database="+quoteADO(c.SQLServerDatabase))
	if c.SQLServerAuth == "sql" {
		parts = append(parts,
			"user id="+quoteADO(c.SQLServerUser),
			"password="+quoteADO(c.SQLServerPassword),
		)
	}
	if c.SQLServerEncrypt {
		parts = append(parts, "encrypt=true")
	} else {
		parts = append(parts, "encrypt=disable")
	}
	if serverSPN != "" {
		parts = append(parts, "serverspn="+quoteADO(serverSPN))
	}
	parts = append(parts, "app name=the-world-with-me")
	return strings.Join(parts, ";"), nil
}

func quoteADO(value string) string {
	if strings.ContainsAny(value, "\";") || strings.TrimSpace(value) != value {
		return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
	}
	return value
}

func corsOrigins(appEnv, raw string) []string {
	if strings.TrimSpace(raw) == "" {
		if appEnv != "development" {
			return nil
		}
		return []string{
			"http://localhost:8081",
			"http://localhost:8082",
			"http://localhost:8083",
			"http://localhost:19006",
		}
	}
	var origins []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			origins = append(origins, part)
		}
	}
	return origins
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getenvInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return fallback
	}
	return parsed
}

func getenvBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

// loadDotEnv sets variables from path when they are not already present.
// A missing file is not an error.
func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("%s:%d: expected KEY=VALUE", path, lineNo)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return fmt.Errorf("%s:%d: missing key", path, lineNo)
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, unquote(strings.TrimSpace(value))); err != nil {
			return fmt.Errorf("%s:%d: %w", path, lineNo, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	return nil
}

func unquote(value string) string {
	if len(value) < 2 {
		return value
	}
	if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
		return value[1 : len(value)-1]
	}
	return value
}
