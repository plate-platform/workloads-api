package config

import (
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Port        string      `mapstructure:"port"`
	Database    Database    `mapstructure:"db"`
	Supabase    Supabase    `mapstructure:"supabase"`
	Kubernetes  Kubernetes  `mapstructure:"kubernetes"`
	ArgoCD      ArgoCD      `mapstructure:"argocd"`
	Gitea       Gitea       `mapstructure:"gitea"`
	Helm        Helm        `mapstructure:"helm"`
	GitHub      GitHub      `mapstructure:"github"`
	GitHubApp   GitHubApp   `mapstructure:"github_app"`
	Browserbase Browserbase `mapstructure:"browserbase"`
	AI          AI          `mapstructure:"ai"`
	Auth        Auth        `mapstructure:"auth"`
	Registries  Registries  `mapstructure:"registries"`
}

type Auth struct {
	Enabled    bool   `mapstructure:"enabled"`
	Provider   string `mapstructure:"provider"`
	JWKSURL    string `mapstructure:"jwks_url"`
	Issuer     string `mapstructure:"issuer"`
	Audience   string `mapstructure:"audience"`
	HMACSecret string `mapstructure:"hmac_secret"`
	SkipVerify bool   `mapstructure:"skip_verify"`
}

type Database struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Name     string `mapstructure:"name"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	SSLMode  string `mapstructure:"sslmode"`
}

// Supabase configuration for connecting to Supabase backend
type Supabase struct {
	Enabled    bool   `mapstructure:"enabled"`     // Enable/disable Supabase integration
	URL        string `mapstructure:"url"`         // Supabase project URL (e.g., https://xxx.supabase.co)
	AnonKey    string `mapstructure:"anon_key"`    // Supabase anonymous/public key
	ServiceKey string `mapstructure:"service_key"` // Supabase service role key (for server-side operations)
	// Direct PostgreSQL connection (optional, for direct DB access)
	DBHost     string `mapstructure:"db_host"`
	DBPort     string `mapstructure:"db_port"`
	DBName     string `mapstructure:"db_name"`
	DBUser     string `mapstructure:"db_user"`
	DBPassword string `mapstructure:"db_password"`
}

type Kubernetes struct {
	ConfigPath         string `mapstructure:"config_path"`
	Namespace          string `mapstructure:"namespace"`
	InCluster          bool   `mapstructure:"in_cluster"`
	SystemNamespace    string `mapstructure:"system_namespace"` // Namespace for Plate system resources (secrets, configs)
}

type ArgoCD struct {
	Server   string `mapstructure:"server"`
	Token    string `mapstructure:"token"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

type Gitea struct {
	URL    string `mapstructure:"url"`
	Token  string `mapstructure:"token"`
	OrgName string `mapstructure:"org_name"`
}

type Helm struct {
	RepoURL   string `mapstructure:"repo_url"`
	ChartPath string `mapstructure:"chart_path"`
}

type GitHub struct {
	Token    string `mapstructure:"token"`
	Username string `mapstructure:"username"`
	Email    string `mapstructure:"email"`
}

type GitHubApp struct {
	AppID          string `mapstructure:"app_id"`
	InstallationID string `mapstructure:"installation_id"`
	PrivateKeyPath string `mapstructure:"private_key_path"`
}

type Browserbase struct {
	Enabled   bool   `mapstructure:"enabled"`
	Provider  string `mapstructure:"provider"`
	ProjectID string `mapstructure:"project_id"`
	APIKey    string `mapstructure:"api_key"`
	APIURL    string `mapstructure:"api_url"`
}

type AI struct {
	Provider  string    `mapstructure:"provider"`
	OpenAI    OpenAI    `mapstructure:"openai"`
	Anthropic Anthropic `mapstructure:"anthropic"`
	Gemini    Gemini    `mapstructure:"gemini"`
}

type OpenAI struct {
	APIKey    string `mapstructure:"api_key"`
	Model     string `mapstructure:"model"`
	MaxTokens int    `mapstructure:"max_tokens"`
}

type Anthropic struct {
	APIKey    string `mapstructure:"api_key"`
	Model     string `mapstructure:"model"`
	MaxTokens int    `mapstructure:"max_tokens"`
}

type Gemini struct {
	APIKey    string `mapstructure:"api_key"`
	Model     string `mapstructure:"model"`
	MaxTokens int    `mapstructure:"max_tokens"`
}

func Load() *Config {
	cfg := &Config{
		Port: viper.GetString("port"),
		Auth: Auth{
			Enabled:    getBoolEnvOrConfig("AUTH_ENABLED", "auth.enabled"),
			Provider:   getEnvOrConfig("AUTH_PROVIDER", "auth.provider"),
			JWKSURL:    getEnvOrConfig("AUTH_JWKS_URL", "auth.jwks_url"),
			Issuer:     getEnvOrConfig("AUTH_ISSUER", "auth.issuer"),
			Audience:   getEnvOrConfig("AUTH_AUDIENCE", "auth.audience"),
			HMACSecret: getEnvOrConfig("AUTH_HMAC_SECRET", "auth.hmac_secret"),
			SkipVerify: getBoolEnvOrConfig("AUTH_SKIP_VERIFY", "auth.skip_verify"),
		},
		Database: Database{
			Host:     viper.GetString("db.host"),
			Port:     viper.GetString("db.port"),
			Name:     viper.GetString("db.name"),
			User:     viper.GetString("db.user"),
			Password: viper.GetString("db.password"),
			SSLMode:  viper.GetString("db.sslmode"),
		},
		Supabase: Supabase{
			Enabled:    viper.GetBool("supabase.enabled"),
			URL:        getEnvOrConfig("SUPABASE_URL", "supabase.url"),
			AnonKey:    getEnvOrConfig("SUPABASE_ANON_KEY", "supabase.anon_key"),
			ServiceKey: getEnvOrConfig("SUPABASE_SERVICE_KEY", "supabase.service_key"),
			DBHost:     viper.GetString("supabase.db_host"),
			DBPort:     viper.GetString("supabase.db_port"),
			DBName:     viper.GetString("supabase.db_name"),
			DBUser:     viper.GetString("supabase.db_user"),
			DBPassword: getEnvOrConfig("SUPABASE_DB_PASSWORD", "supabase.db_password"),
		},
		Kubernetes: Kubernetes{
			ConfigPath: viper.GetString("kubernetes.config_path"),
			Namespace:  viper.GetString("kubernetes.namespace"),
			InCluster:  viper.GetBool("kubernetes.in_cluster"),
		},
		ArgoCD: ArgoCD{
			Server:   viper.GetString("argocd.server"),
			Token:    viper.GetString("argocd.token"),
			Username: viper.GetString("argocd.username"),
			Password: viper.GetString("argocd.password"),
		},
		Gitea: Gitea{
			URL:     viper.GetString("gitea.url"),
			Token:   viper.GetString("gitea.token"),
			OrgName: viper.GetString("gitea.org_name"),
		},
		Helm: Helm{
			RepoURL:   viper.GetString("helm.repo_url"),
			ChartPath: viper.GetString("helm.chart_path"),
		},
		GitHub: GitHub{
			Token:    getEnvOrConfig("GITHUB_TOKEN", "github.token"),
			Username: getEnvOrConfig("GITHUB_USERNAME", "github.username"),
			Email:    getEnvOrConfig("GITHUB_EMAIL", "github.email"),
		},
		GitHubApp: GitHubApp{
			AppID:          getEnvOrConfig("GITHUB_APP_ID", "github_app.app_id"),
			InstallationID: getEnvOrConfig("GITHUB_INSTALLATION_ID", "github_app.installation_id"),
			PrivateKeyPath: getEnvOrConfig("GITHUB_APP_PRIVATE_KEY_PATH", "github_app.private_key_path"),
		},
		Browserbase: Browserbase{
			Enabled:   viper.GetBool("browserbase.enabled"),
			Provider:  viper.GetString("browserbase.provider"),
			ProjectID: viper.GetString("browserbase.project_id"),
			APIKey:    getEnvOrConfig("BROWSERBASE_API_KEY", "browserbase.api_key"),
			APIURL:    viper.GetString("browserbase.api_url"),
		},
		AI: AI{
			Provider: viper.GetString("ai.provider"),
			OpenAI: OpenAI{
				APIKey:    getEnvOrConfig("OPENAI_API_KEY", "ai.openai.api_key"),
				Model:     viper.GetString("ai.openai.model"),
				MaxTokens: viper.GetInt("ai.openai.max_tokens"),
			},
			Anthropic: Anthropic{
				APIKey:    getEnvOrConfig("ANTHROPIC_API_KEY", "ai.anthropic.api_key"),
				Model:     viper.GetString("ai.anthropic.model"),
				MaxTokens: viper.GetInt("ai.anthropic.max_tokens"),
			},
			Gemini: Gemini{
				APIKey:    getEnvOrConfig("GEMINI_API_KEY", "ai.gemini.api_key"),
				Model:     viper.GetString("ai.gemini.model"),
				MaxTokens: viper.GetInt("ai.gemini.max_tokens"),
			},
		},
		Registries: Registries{
			SupportedTypes: viper.GetStringSlice("registries.supported_types"),
			DockerHub: DockerHubConfig{
				Enabled:           viper.GetBool("registries.docker_hub.enabled"),
				BaseURL:           viper.GetString("registries.docker_hub.base_url"),
				RequestsPerMinute: viper.GetInt("registries.docker_hub.requests_per_minute"),
			},
		},
	}

	// Set defaults
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.Database.SSLMode == "" {
		cfg.Database.SSLMode = "disable"
	}
	if cfg.Kubernetes.Namespace == "" {
		cfg.Kubernetes.Namespace = "plate-system"
	}
	if cfg.Browserbase.APIURL == "" {
		cfg.Browserbase.APIURL = "https://www.browserbase.com/v1"
	}
	if cfg.AI.Provider == "" {
		cfg.AI.Provider = "openai"
	}
	if cfg.AI.OpenAI.Model == "" {
		cfg.AI.OpenAI.Model = "gpt-4o"
	}
	if cfg.AI.OpenAI.MaxTokens == 0 {
		cfg.AI.OpenAI.MaxTokens = 2000
	}
	if cfg.AI.Anthropic.Model == "" {
		cfg.AI.Anthropic.Model = "claude-3-5-sonnet-20241022"
	}
	if cfg.AI.Anthropic.MaxTokens == 0 {
		cfg.AI.Anthropic.MaxTokens = 2000
	}
	if cfg.AI.Gemini.Model == "" {
		cfg.AI.Gemini.Model = "gemini-1.5-pro"
	}
	if cfg.AI.Gemini.MaxTokens == 0 {
		cfg.AI.Gemini.MaxTokens = 2000
	}

	return cfg
}

// getEnvOrConfig returns the environment variable value if set, otherwise falls back to config file
func getEnvOrConfig(envKey, configKey string) string {
	if val := os.Getenv(envKey); val != "" {
		return val
	}
	return viper.GetString(configKey)
}

// Registries configuration for container registry integrations
type Registries struct {
	// Configuration for registry types
	SupportedTypes []string `mapstructure:"supported_types"` // e.g., ["docker-hub", "ecr", "gcr", "harbor", "private"]
	
	// Docker Hub specific configuration
	DockerHub DockerHubConfig `mapstructure:"docker_hub"`
}

type DockerHubConfig struct {
	// Enable Docker Hub integration
	Enabled bool `mapstructure:"enabled"`
	
	// API configuration
	BaseURL string `mapstructure:"base_url"` // Default: "https://hub.docker.com/v2"
	
	// Rate limiting
	RequestsPerMinute int `mapstructure:"requests_per_minute"` // Default: 60
}

// getBoolEnvOrConfig returns the environment variable value as bool if set, otherwise falls back to config file
func getBoolEnvOrConfig(envKey, configKey string) bool {
	if val := os.Getenv(envKey); val != "" {
		return val == "true" || val == "TRUE" || val == "1"
	}
	return viper.GetBool(configKey)
}

// UseGitHubApp returns true if GitHub App credentials are configured
func (c *Config) UseGitHubApp() bool {
	return c.GitHubApp.AppID != "" && c.GitHubApp.InstallationID != "" && c.GitHubApp.PrivateKeyPath != ""
}