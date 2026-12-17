package main

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

// The forge (github or forgejo) is detected from the actions environment, which both set.
// With nothing set, everything defaults to this repo on github.
var (
	serverURL  = strings.TrimSuffix(envOr("GITHUB_SERVER_URL", "https://github.com"), "/")
	repository = envOr("GITHUB_REPOSITORY", "benfiola/homelab-images")
	repoURL    = serverURL + "/" + repository
	isGitHub   = serverHost() == "github.com"
	// imageBase is the registry path images and charts are pushed to. Override with IMAGE_BASE.
	imageBase = envOr("IMAGE_BASE", defaultImageBase())
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func serverHost() string {
	u, err := url.Parse(serverURL)
	if err != nil {
		return ""
	}
	return u.Host
}

// defaultImageBase is ghcr.io/<repo> on github, <host>/<repo> (forgejo's package registry) elsewhere.
func defaultImageBase() string {
	host := "ghcr.io"
	if !isGitHub {
		host = serverHost()
	}
	return strings.ToLower(host + "/" + repository)
}

// createRelease creates a release for an existing tag via 'gh' (github) or 'tea' (forgejo, using FORGEJO_TOKEN).
func createRelease(tag, sha, title, notes string, prerelease bool) error {
	if isGitHub {
		args := []string{"release", "create", tag, "--target", sha, "--title", title, "--notes", notes}
		if prerelease {
			args = append(args, "--prerelease")
		}
		return stream(nil, "gh", args...)
	}

	token := os.Getenv("FORGEJO_TOKEN")
	if token == "" {
		return fmt.Errorf("FORGEJO_TOKEN is not set")
	}
	// keep tea's login out of the user's real config
	config, err := os.MkdirTemp("", "tea")
	if err != nil {
		return err
	}
	defer os.RemoveAll(config)
	env := []string{"XDG_CONFIG_HOME=" + config, "GITEA_SERVER_URL=" + serverURL, "GITEA_SERVER_TOKEN=" + token}
	if err := stream(env, "tea", "login", "add", "--name", "forge", "--no-version-check"); err != nil {
		return err
	}
	args := []string{"releases", "create", "--login", "forge", "--repo", repository, "--tag", tag, "--target", sha, "--title", title, "--note", notes}
	if prerelease {
		args = append(args, "--prerelease")
	}
	return stream(env, "tea", args...)
}
