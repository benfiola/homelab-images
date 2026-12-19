package main

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

// Configuration comes from the environment and every variable is required.
// GITHUB_SERVER_URL and GITHUB_REPOSITORY are set by both github and forgejo actions; the forge is detected from the server.
// IMAGE_REGISTRY and IMAGE_PATH set where images and charts are pushed (<registry>/<path>/<component>).
var (
	serverURL  = strings.TrimSuffix(requireEnv("GITHUB_SERVER_URL"), "/")
	repository = requireEnv("GITHUB_REPOSITORY")
	repoURL    = serverURL + "/" + repository
	isGitHub   = serverHost() == "github.com"
	imageBase  = strings.ToLower(requireEnv("IMAGE_REGISTRY") + "/" + strings.Trim(requireEnv("IMAGE_PATH"), "/"))
)

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		fmt.Fprintf(os.Stderr, "error: %s is not set\n", key)
		os.Exit(1)
	}
	return v
}

func serverHost() string {
	u, err := url.Parse(serverURL)
	if err != nil {
		return ""
	}
	return u.Host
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
