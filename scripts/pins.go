package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
)

const pinsFile = "pins.json"

// pinPlatforms are the os-arch pairs every pin carries a hash for.
var pinPlatforms = []string{"darwin-amd64", "darwin-arm64", "linux-amd64", "linux-arm64"}

// pin is a prebuilt CLI binary installed by the nix dev shell (see lib.nix).
// Field order matters: renovate's regex expects 'version' directly before 'url'.
type pin struct {
	Version string `json:"version"`
	// URL may contain ${version}, ${os} and ${arch}.
	URL string `json:"url"`
	// Bin is the installed binary name, if it differs from the pin's name.
	Bin    string            `json:"bin,omitempty"`
	Hashes map[string]string `json:"hashes"`
}

func (p pin) download(platform string) string {
	os, arch, _ := strings.Cut(platform, "-")
	return strings.NewReplacer("${version}", p.Version, "${os}", os, "${arch}", arch).Replace(p.URL)
}

func loadPins() (map[string]*pin, error) {
	data, err := os.ReadFile(pinsFile)
	if err != nil {
		return nil, err
	}
	pins := map[string]*pin{}
	if err := json.Unmarshal(data, &pins); err != nil {
		return nil, fmt.Errorf("%s: %w", pinsFile, err)
	}
	return pins, nil
}

func savePins(pins map[string]*pin) error {
	data, err := json.MarshalIndent(pins, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(pinsFile, append(data, '\n'), 0o644)
}

// hashURL downloads url and returns its sha256 in SRI format (as expected by nix's fetchurl).
func hashURL(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get %s: %s", url, resp.Status)
	}
	h := sha256.New()
	if _, err := io.Copy(h, resp.Body); err != nil {
		return "", err
	}
	return "sha256-" + base64.StdEncoding.EncodeToString(h.Sum(nil)), nil
}

// pins manages pins.json. 'set' changes a version, 'refresh' recomputes hashes, 'check' fails if any are stale.
func pins(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: pins set <tool> <version> | pins refresh | pins check")
	}
	all, err := loadPins()
	if err != nil {
		return err
	}
	names := make([]string, 0, len(all))
	for name := range all {
		names = append(names, name)
	}
	sort.Strings(names)

	switch args[0] {
	case "set":
		if len(args) != 3 {
			return fmt.Errorf("usage: pins set <tool> <version>")
		}
		p, ok := all[args[1]]
		if !ok {
			return fmt.Errorf("unknown pin %q", args[1])
		}
		p.Version = strings.TrimPrefix(args[2], "v")
		fallthrough
	case "refresh", "check":
		stale := 0
		for _, name := range names {
			p := all[name]
			if p.Hashes == nil {
				p.Hashes = map[string]string{}
			}
			for _, platform := range pinPlatforms {
				hash, err := hashURL(p.download(platform))
				if err != nil {
					return fmt.Errorf("%s %s: %w", name, platform, err)
				}
				if p.Hashes[platform] != hash {
					fmt.Printf("%s %s: %s -> %s\n", name, platform, p.Hashes[platform], hash)
					p.Hashes[platform] = hash
					stale++
				}
			}
		}
		if args[0] == "check" {
			if stale > 0 {
				return fmt.Errorf("%d outdated hashes; run 'just pins refresh'", stale)
			}
			return nil
		}
		return savePins(all)
	}
	return fmt.Errorf("unknown pins command %q", args[0])
}
