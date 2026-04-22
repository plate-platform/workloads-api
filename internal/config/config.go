package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Port        string      `mapstructure:"port"`
	Database    Database    `mapstructure:"db"`
	Kubernetes  Kubernetes  `mapstructure:"kubernetes"`
	ArgoCD      ArgoCD      `mapstructure:"argocd"`
	Gitea       Gitea       `mapstructure:"gitea"`
	GitHub      GitHub      `mapstructure:"github"`
	Helm        Helm        `mapstructure:"helm"`
	ChartRepo   ChartRepo   `mapstructure:"chartrepo"`
	Browserbase Browserbase `mapstructure:"browserbase"`
	AI          AI          `mapstructure:"ai"`
	Auth        Auth        `mapstructure:"auth"`
	Registries  Registries  `mapstructure:"registries"`
}

// GitHub holds credentials for GitHub API access.
// Supports two auth modes:
//  1. GitHub App (preferred): set app_id, installation_id, and one of private_key / private_key_path
//  2. Personal Access Token (fallback): set token
//
// On Kubernetes, mount the private key PEM as a Secret volume and point
// private_key_path at the mount path (e.g. /etc/github-app/private-key.pem).
type GitHub struct {
	// GitHub App auth
	AppID          int64  `mapstructure:"app_id"`           // GitHub App ID (numeric)
	InstallationID int64  `mapstructure:"installation_id"`  // Installation ID for the target org/repo
	PrivateKey     string `mapstructure:"private_key"`      // PEM content directly (or via GITHUB_PRIVATE_KEY env)
	PrivateKeyPath string `mapstructure:"private_key_path"` // Path to PEM file (K8s secret mount)

	// PAT fallback
	Token string `mapstructure:"token"` // Personal access token (or via GITHUB_TOKEN env)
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
	URL     string `mapstructure:"url"`
	Token   string `mapstructure:"token"`
	OrgName string `mapstructure:"org_name"`
}

type Helm struct {
	RepoURL   string `mapstructure:"repo_url"`
	ChartPath string `mapstructure:"chart_path"`
}

type ChartRepo struct {
	Enabled  bool   `mapstructure:"enabled"`   // Use chart repository for deployments
	URL      string `mapstructure:"url"`       // e.g., http://chartmuseum.chartmuseum.svc.cluster.local:8080
	RepoName string `mapstructure:"repo_name"` // e.g., plate-charts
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
			URL:     getEnvOrConfig("GITEA_URL", "gitea.url"),
			Token:   getEnvOrConfig("GITEA_TOKEN", "gitea.token"),
			OrgName: getEnvOrConfig("GITEA_ORG_NAME", "gitea.org_name"),
		},
		GitHub: GitHub{
			AppID:          getInt64EnvOrConfig("GITHUB_APP_ID", "github.app_id"),
			InstallationID: getInt64EnvOrConfig("GITHUB_INSTALLATION_ID", "github.installation_id"),
			PrivateKey:     getEnvOrConfig("GITHUB_PRIVATE_KEY", "github.private_key"),
			PrivateKeyPath: getEnvOrConfig("GITHUB_PRIVATE_KEY_PATH", "github.private_key_path"),
			Token:          getEnvOrConfig("GITHUB_TOKEN", "github.token"),
		},
		Helm: Helm{
			RepoURL:   viper.GetString("helm.repo_url"),
			ChartPath: viper.GetString("helm.chart_path"),
		},
		ChartRepo: ChartRepo{
			Enabled:  viper.GetBool("chartrepo.enabled"),
			URL:      getEnvOrConfig("CHARTREPO_URL", "chartrepo.url"),
			RepoName: viper.GetString("chartrepo.repo_name"),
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

// getInt64EnvOrConfig returns the environment variable value as int64 if set, otherwise falls back to config file
func getInt64EnvOrConfig(envKey, configKey string) int64 {
	if val := os.Getenv(envKey); val != "" {
		var n int64
		fmt.Sscanf(val, "%d", &n)
		return n
	}
	return viper.GetInt64(configKey)
}

// UseGitHubApp reports whether GitHub App authentication is configured.
// Requires app_id, installation_id, and either private_key or private_key_path.
func (c *Config) UseGitHubApp() bool {
	return c.GitHub.AppID != 0 &&
		c.GitHub.InstallationID != 0 &&
		(c.GitHub.PrivateKey != "" || c.GitHub.PrivateKeyPath != "")
}
