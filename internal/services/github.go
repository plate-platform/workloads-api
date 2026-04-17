package services

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/plate-platform/workloads-api/internal/config"
)

// GitHubService handles GitHub repository operations.
// Auth priority:
//  1. GitHub App (app_id + installation_id + private key) — generates short-lived installation tokens
//  2. Personal Access Token (token) — simple bearer auth
type GitHubService struct {
	cfg config.GitHub

	// cached installation token
	mu          sync.Mutex
	cachedToken string
	tokenExpiry time.Time
}

// NewGitHubService creates a new GitHubService from config.
func NewGitHubService(cfg config.GitHub) *GitHubService {
	return &GitHubService{cfg: cfg}
}

// RepositoryInfo contains basic repository information.
type RepositoryInfo struct {
	Name          string   `json:"name"`
	FullName      string   `json:"full_name"`
	Description   string   `json:"description"`
	CloneURL      string   `json:"clone_url"`
	SSHURL        string   `json:"ssh_url"`
	HTMLURL       string   `json:"html_url"`
	DefaultBranch string   `json:"default_branch"`
	Language      string   `json:"language"`
	Topics        []string `json:"topics"`
	Private       bool     `json:"private"`
}

// RepositoryContent represents a file or directory in the repository.
type RepositoryContent struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Type        string `json:"type"`
	Size        int    `json:"size"`
	DownloadURL string `json:"download_url"`
}

// --- Auth helpers ---

// token returns an Authorization header value, preferring GitHub App auth.
func (g *GitHubService) token(ctx context.Context) (string, error) {
	if g.cfg.AppID != 0 && g.cfg.InstallationID != 0 {
		tok, err := g.installationToken(ctx)
		if err != nil {
			return "", err
		}
		return "token " + tok, nil
	}
	if g.cfg.Token != "" {
		return "token " + g.cfg.Token, nil
	}
	return "", nil // unauthenticated — works for public repos
}

// installationToken returns a cached or freshly minted GitHub App installation token.
func (g *GitHubService) installationToken(ctx context.Context) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Return cached token if still valid (with 60s buffer)
	if g.cachedToken != "" && time.Now().Add(60*time.Second).Before(g.tokenExpiry) {
		return g.cachedToken, nil
	}

	key, err := g.loadPrivateKey()
	if err != nil {
		return "", fmt.Errorf("github app: load private key: %w", err)
	}

	appJWT, err := g.signAppJWT(key)
	if err != nil {
		return "", fmt.Errorf("github app: sign JWT: %w", err)
	}

	tok, expiry, err := g.fetchInstallationToken(ctx, appJWT)
	if err != nil {
		return "", err
	}

	g.cachedToken = tok
	g.tokenExpiry = expiry
	return tok, nil
}

// loadPrivateKey reads the RSA private key from PEM content or file path.
func (g *GitHubService) loadPrivateKey() (*rsa.PrivateKey, error) {
	var pemBytes []byte

	switch {
	case g.cfg.PrivateKey != "":
		pemBytes = []byte(g.cfg.PrivateKey)
	case g.cfg.PrivateKeyPath != "":
		abs, err := filepath.Abs(g.cfg.PrivateKeyPath)
		if err != nil {
			return nil, err
		}
		pemBytes, err = os.ReadFile(abs)
		if err != nil {
			return nil, fmt.Errorf("read private key file %s: %w", abs, err)
		}
	default:
		return nil, fmt.Errorf("github app configured but no private_key or private_key_path set")
	}

	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block from private key")
	}

	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse RSA private key: %w", err)
	}
	return key, nil
}

// signAppJWT creates a short-lived JWT signed with the app's private key.
func (g *GitHubService) signAppJWT(key *rsa.PrivateKey) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		IssuedAt:  jwt.NewNumericDate(now.Add(-60 * time.Second)), // 60s clock skew buffer
		ExpiresAt: jwt.NewNumericDate(now.Add(10 * time.Minute)),
		Issuer:    fmt.Sprintf("%d", g.cfg.AppID),
	}
	return jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(key)
}

// fetchInstallationToken exchanges the app JWT for an installation access token.
func (g *GitHubService) fetchInstallationToken(ctx context.Context, appJWT string) (string, time.Time, error) {
	url := fmt.Sprintf("https://api.github.com/app/installations/%d/access_tokens", g.cfg.InstallationID)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return "", time.Time{}, err
	}
	req.Header.Set("Authorization", "Bearer "+appJWT)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("github app: request installation token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return "", time.Time{}, fmt.Errorf("github app: installation token API error %s: %s", resp.Status, body)
	}

	var result struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", time.Time{}, fmt.Errorf("github app: decode installation token response: %w", err)
	}

	return result.Token, result.ExpiresAt, nil
}

// --- GitHub API methods ---

func (g *GitHubService) newRequest(ctx context.Context, method, url string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	authHeader, err := g.token(ctx)
	if err != nil {
		return nil, err
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	return req, nil
}

// GetRepository fetches repository information from GitHub.
func (g *GitHubService) GetRepository(ctx context.Context, owner, repo string) (*RepositoryInfo, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo)

	req, err := g.newRequest(ctx, http.MethodGet, url)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch repository: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API error: %s - %s", resp.Status, string(body))
	}

	var repoInfo RepositoryInfo
	if err := json.NewDecoder(resp.Body).Decode(&repoInfo); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &repoInfo, nil
}

// GetRepositoryContents fetches repository contents at path.
func (g *GitHubService) GetRepositoryContents(ctx context.Context, owner, repo, path string) ([]RepositoryContent, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s", owner, repo, path)

	req, err := g.newRequest(ctx, http.MethodGet, url)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch contents: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API error: %s - %s", resp.Status, string(body))
	}

	var contents []RepositoryContent
	if err := json.NewDecoder(resp.Body).Decode(&contents); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return contents, nil
}

// DetectFramework analyzes repository root contents and returns a template ID.
func (g *GitHubService) DetectFramework(ctx context.Context, owner, repo string) (string, error) {
	contents, err := g.GetRepositoryContents(ctx, owner, repo, "")
	if err != nil {
		return "", err
	}

	fileMap := make(map[string]bool)
	for _, content := range contents {
		fileMap[content.Name] = true
	}

	switch {
	case fileMap["pom.xml"] || fileMap["build.gradle"]:
		return "spring-boot", nil
	case fileMap["requirements.txt"] && fileMap["app.py"]:
		return "flask", nil
	case fileMap["package.json"]:
		return "nodejs", nil
	case fileMap["go.mod"]:
		return "golang", nil
	case fileMap["requirements.txt"] || fileMap["setup.py"] || fileMap["pyproject.toml"]:
		return "python", nil
	default:
		return "generic", nil
	}
}

// CloneRepository clones a Git repository to a local directory.
func (g *GitHubService) CloneRepository(ctx context.Context, repoURL, targetDir string) error {
	// For now, return a placeholder
	// This would use git command or go-git library
	return fmt.Errorf("git clone not yet implemented, would clone %s to %s", repoURL, targetDir)
}

// ParseRepositoryURL parses a GitHub repository URL and extracts owner and repo name.
func ParseRepositoryURL(repoURL string) (owner, repo string, err error) {
	repoURL = strings.TrimSpace(repoURL)

	// SSH format: git@github.com:owner/repo.git
	if strings.HasPrefix(repoURL, "git@github.com:") {
		parts := strings.Split(strings.TrimPrefix(repoURL, "git@github.com:"), "/")
		if len(parts) != 2 {
			return "", "", fmt.Errorf("invalid SSH GitHub URL format")
		}
		return parts[0], strings.TrimSuffix(parts[1], ".git"), nil
	}

	// HTTPS format: https://github.com/owner/repo or https://github.com/owner/repo.git
	if strings.HasPrefix(repoURL, "https://github.com/") {
		parts := strings.Split(strings.TrimPrefix(repoURL, "https://github.com/"), "/")
		if len(parts) < 2 {
			return "", "", fmt.Errorf("invalid HTTPS GitHub URL format")
		}
		return parts[0], strings.TrimSuffix(parts[1], ".git"), nil
	}

	// owner/repo shorthand
	if strings.Contains(repoURL, "/") && strings.Count(repoURL, "/") == 1 {
		parts := strings.Split(repoURL, "/")
		return parts[0], parts[1], nil
	}

	return "", "", fmt.Errorf("invalid repository format")
}
