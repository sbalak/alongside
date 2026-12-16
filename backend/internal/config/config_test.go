package config

import (
	"strings"
	"testing"
)

func TestDatabaseConfigured(t *testing.T) {
	if (Config{}).DatabaseConfigured() {
		t.Fatal("empty config reported a database")
	}
	cfg := Config{SQLServerHost: "localhost", SQLServerDatabase: "alongside-db"}
	if !cfg.DatabaseConfigured() {
		t.Fatal("host and database should count as configured settings")
	}
	if (Config{SQLServerHost: "localhost"}).DatabaseConfigured() {
		t.Fatal("host alone is not enough")
	}
}

func TestLoadRejectsNonNumericPort(t *testing.T) {
	t.Setenv("HTTP_PORT", "abc")
	_, err := Load()
	if err == nil {
		t.Fatal("expected HTTP_PORT error")
	}
}

func TestLoadUsesDefaults(t *testing.T) {
	t.Setenv("HTTP_PORT", "")
	t.Setenv("APP_ENV", "")
	t.Setenv("AI_PROVIDER", "")
	t.Setenv("SQLSERVER_HOST", "")
	t.Setenv("SQLSERVER_DATABASE", "")
	t.Setenv("DEV_AUTH_ENABLED", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPPort != "8080" {
		t.Fatalf("HTTPPort = %q, want 8080", cfg.HTTPPort)
	}
	if cfg.AppEnv != "development" {
		t.Fatalf("AppEnv = %q", cfg.AppEnv)
	}
	if cfg.AIProvider != "mock" {
		t.Fatalf("AIProvider = %q, want mock", cfg.AIProvider)
	}
	if cfg.DatabaseConfigured() {
		t.Fatal("defaults must not claim a database")
	}
	if cfg.DevAuthEnabled {
		t.Fatal("dev auth must stay off when the flag is unset")
	}
}

func TestLocalDBInstance(t *testing.T) {
	name, ok := LocalDBInstance(`(localdb)\MSSQLLocalDB`)
	if !ok || name != "MSSQLLocalDB" {
		t.Fatalf("got %q %v", name, ok)
	}
	name, ok = LocalDBInstance(`(LocalDb)\MSSQLLocalDB`)
	if !ok || name != "MSSQLLocalDB" {
		t.Fatalf("case variant got %q %v", name, ok)
	}
	if _, ok := LocalDBInstance("localhost"); ok {
		t.Fatal("localhost is not a LocalDB host")
	}
}

func TestWindowsAuthIsLocalDevelopmentOnly(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("SQLSERVER_AUTH", "windows")
	t.Setenv("SQLSERVER_HOST", `(localdb)\MSSQLLocalDB`)
	t.Setenv("SQLSERVER_DATABASE", "alongside-db")
	if _, err := Load(); err == nil {
		t.Fatal("production must refuse windows authentication")
	}

	t.Setenv("APP_ENV", "development")
	t.Setenv("SQLSERVER_HOST", "prod.database.windows.net")
	if _, err := Load(); err == nil {
		t.Fatal("a remote host must refuse windows authentication")
	}
}

func TestDevAuthRefusesToStartOutsideDevelopment(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DEV_AUTH_ENABLED", "true")
	t.Setenv("SQLSERVER_HOST", "")
	t.Setenv("SQLSERVER_DATABASE", "")
	t.Setenv("SQLSERVER_AUTH", "")
	if _, err := Load(); err == nil {
		t.Fatal("development sign-in must refuse to start outside development")
	}
}

func TestValidateForAPIRejectsConsoleEmailOutsideDevelopment(t *testing.T) {
	cfg := Config{
		AppEnv:        "production",
		EmailProvider: "console",
		AppPublicURL:  "https://example.com",
		AIProvider:    "mock",
	}
	if err := cfg.ValidateForAPI(); err == nil {
		t.Fatal("API must refuse console email outside development")
	}
}

func TestValidateForAPIAllowsNoneEmailInProduction(t *testing.T) {
	cfg := Config{
		AppEnv:        "production",
		EmailProvider: "none",
		AIProvider:    "mock",
	}
	if err := cfg.ValidateForAPI(); err != nil {
		t.Fatalf("password-primary API should start without Resend: %v", err)
	}
}

func TestImageSettingsStayOptional(t *testing.T) {
	t.Setenv("IMAGE_API_KEY", "")
	t.Setenv("IMAGE_MODEL", "")
	t.Setenv("IMAGE_BASE_URL", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ValidateForAPI(); err != nil {
		t.Fatal(err)
	}
	if cfg.ImageModel != "" || cfg.ImageBaseURL != "" || cfg.ImageAPIKey != "" {
		t.Fatal("unset image settings must stay empty")
	}
}

func TestImageSettingsRequireAllThree(t *testing.T) {
	t.Setenv("IMAGE_API_KEY", "")
	t.Setenv("IMAGE_MODEL", "gpt-image-1.5")
	t.Setenv("IMAGE_BASE_URL", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ValidateForAPI(); err == nil {
		t.Fatal("a model without a key and base URL must be rejected")
	}
}

func TestImageBaseURLDropsGenerationsPath(t *testing.T) {
	t.Setenv("IMAGE_API_KEY", "test-key-not-real")
	t.Setenv("IMAGE_MODEL", "gpt-image-1.5")
	t.Setenv("IMAGE_BASE_URL", "https://alongside-image-resource.services.ai.azure.com/openai/v1/images/generations")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ValidateForAPI(); err != nil {
		t.Fatal(err)
	}
	const want = "https://alongside-image-resource.services.ai.azure.com/openai/v1"
	if cfg.ImageBaseURL != want {
		t.Fatalf("ImageBaseURL = %q", cfg.ImageBaseURL)
	}
	if cfg.ImageModel != "gpt-image-1.5" {
		t.Fatalf("ImageModel = %q", cfg.ImageModel)
	}
}

func TestValidateForAPIRequiresResendCredentials(t *testing.T) {
	cfg := Config{
		AppEnv:        "production",
		EmailProvider: "resend",
		AppPublicURL:  "https://example.com",
		AIProvider:    "mock",
	}
	if err := cfg.ValidateForAPI(); err == nil {
		t.Fatal("resend without keys must fail")
	}
}

func TestLoadAllowsConsoleEmailForDatabaseTools(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DEV_AUTH_ENABLED", "false")
	t.Setenv("EMAIL_PROVIDER", "console")
	t.Setenv("SQLSERVER_AUTH", "sql")
	t.Setenv("SQLSERVER_HOST", "prod.database.windows.net")
	t.Setenv("SQLSERVER_DATABASE", "alongside-db")
	t.Setenv("SQLSERVER_USER", "app")
	t.Setenv("SQLSERVER_PASSWORD", "secret")
	t.Setenv("SQLSERVER_ENCRYPT", "true")
	if _, err := Load(); err != nil {
		t.Fatalf("migrate/seed Load should accept production SQL settings: %v", err)
	}
}

func TestSQLAuthRequiresCredentialsAndEncryption(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("SQLSERVER_AUTH", "sql")
	t.Setenv("SQLSERVER_HOST", "prod.database.windows.net")
	t.Setenv("SQLSERVER_DATABASE", "alongside-db")
	t.Setenv("SQLSERVER_USER", "")
	t.Setenv("SQLSERVER_PASSWORD", "")
	t.Setenv("SQLSERVER_ENCRYPT", "true")
	if _, err := Load(); err == nil {
		t.Fatal("sql authentication requires a user and password")
	}

	t.Setenv("SQLSERVER_USER", "app")
	t.Setenv("SQLSERVER_PASSWORD", "secret")
	t.Setenv("SQLSERVER_ENCRYPT", "false")
	if _, err := Load(); err == nil {
		t.Fatal("hosted sql authentication requires encryption")
	}
}

func TestWindowsDSNOmitsCredentials(t *testing.T) {
	cfg := Config{
		AppEnv:            "development",
		SQLServerAuth:     "windows",
		SQLServerHost:     `(localdb)\MSSQLLocalDB`,
		SQLServerPort:     "1433",
		SQLServerDatabase: "alongside-db",
	}
	dsn, err := cfg.SQLServerDSN(`\\.\pipe\LOCALDB#abc\tsql\query`, "np", "MSSQLSvc/localhost")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(dsn), "password=") || strings.Contains(strings.ToLower(dsn), "user id=") {
		t.Fatalf("windows dsn included credentials: %s", dsn)
	}
	if strings.Contains(dsn, "port=") {
		t.Fatalf("named pipe dsn included a port: %s", dsn)
	}
	if !strings.Contains(dsn, "protocol=np") || !strings.Contains(dsn, "encrypt=disable") {
		t.Fatalf("dsn = %s", dsn)
	}
}

func TestSQLDSNKeepsPasswordQuoted(t *testing.T) {
	cfg := Config{
		AppEnv:            "production",
		SQLServerAuth:     "sql",
		SQLServerHost:     "prod.database.windows.net",
		SQLServerPort:     "1433",
		SQLServerDatabase: "alongside-db",
		SQLServerUser:     "app",
		SQLServerPassword: `se;cret"pass`,
		SQLServerEncrypt:  true,
	}
	dsn, err := cfg.SQLServerDSN(cfg.SQLServerHost, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(dsn, `password="se;cret""pass"`) {
		t.Fatalf("password was not quoted: %s", dsn)
	}
	if !strings.Contains(dsn, "encrypt=true") || !strings.Contains(dsn, "port=1433") {
		t.Fatalf("dsn = %s", dsn)
	}
}
