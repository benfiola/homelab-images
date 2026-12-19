# homelab-images

Container images and Kubernetes controllers built for my personal [homelab](https://benfiola.github.io/homelab/). The code is public in case it's a useful starting point, but it's built for my needs, not as a general-purpose toolkit.

## Components

Each top-level directory with a `Dockerfile` is a component, published as `ghcr.io/benfiola/homelab-images/<component>` (and, where it has a `chart/`, as a Helm chart under `oci://ghcr.io/benfiola/homelab-images/charts`).

| Component                                                  | Description                                                |
| ---------------------------------------------------------- | ---------------------------------------------------------- |
| [cilium](cilium/README.md)                                 | cilium-agent with a temporary upstream patch               |
| [dynamic-dns](dynamic-dns/README.md)                       | Keeps Cloudflare DNS records in sync with a dynamic IP     |
| [home-assistant](home-assistant/README.md)                 | home-assistant with the Frigate integration                |
| [linstor-provision-disk](linstor-provision-disk/README.md) | Init container that resets LINSTOR satellite storage       |
| [lvm2](lvm2/README.md)                                     | lvm2 tooling image                                         |
| [mdns-reflector](mdns-reflector/README.md)                 | Reflects mDNS between networks                             |
| [music-assistant](music-assistant/README.md)               | music-assistant with a stream base URL override            |
| [pvc-restore](pvc-restore/README.md)                       | Controller restoring PVCs from volsync backups             |
| [runner](runner/README.md)                                 | Base image for the Forgejo CI runner                       |
| [toolbox](toolbox/README.md)                               | Debugging toolbox image                                    |
| frigate, wyoming-whisper                                   | Upstream images with local modifications (see Dockerfiles) |

## Layout

- One Go module at the repo root. `shared/pkg/` holds helpers imported by components.
- Each component has a `Dockerfile`, and optionally `cmd/` + `internal/` (Go) and `chart/` (Helm).
- `scripts/` is the release tooling, run through the `justfile` (`just --list`).
- `pins.json` and `lib.nix` define the CLI tools the dev shell installs as prebuilt binaries.

## Development

Everything runs in the Nix dev shell (Go, Helm, just, gh, git). In the devcontainer it's loaded automatically; elsewhere, install [Nix](https://nixos.org/download) with flakes and run `nix develop`. `gofmt` and [Prettier](https://prettier.io/) run on save in the devcontainer.

```sh
just build <component> v0.0.0-dev  # artifacts land in <component>/.build
just check                         # go vet, gofmt, and pins check
```

`build` also regenerates deepcopy code, CRDs and RBAC for controllers (components with `+kubebuilder` markers).

### Pinned tools

CLI tools missing from nixpkgs (currently `controller-gen`) are prebuilt binaries pinned in `pins.json` and installed by `lib.nix`. After changing a version, or after Renovate bumps one, run `just pins refresh` to update the hashes. `just pins set <tool> <version>` does both. `pins check` downloads the binaries to verify hashes.

## Releases

Components are versioned independently with `<component>/v<semver>` git tags. A push to `main` releases whatever changed:

1. `just plan` finds each component's unreleased commits. A component is affected by its own directory, the `shared/` packages it imports (via `go list -deps`), and `go.mod` changes to modules it imports. Markdown and tests are ignored.
2. The next version comes from the [conventional commit](https://www.conventionalcommits.org) types: `!`/`BREAKING CHANGE` is major, `feat` is minor, anything else is patch. Scopes aren't used.
3. CI builds and pushes the image and chart, then creates the tag and GitHub release.

Other branches publish prereleases (`-alpha.<run>+<branch>`, or `-rc.<run>` from `dev`). The workflow can also be run manually for specific components or all of them.

Components build for `linux/amd64` by default. Add `# platforms: linux/amd64,linux/arm64` to a Dockerfile to change both the Go binaries and the image.

## CI

`.github/workflows/publish.yaml` is the live pipeline (ghcr.io and GitHub releases). `.forgejo/workflows/` is the in-progress Forgejo port (images go to `registry.fiola.dev/homelab/<component>`, authenticated by the `FORGEJO_REGISTRY_TOKEN` secret; the release scripts require `IMAGE_REGISTRY` and `IMAGE_PATH` (plus `GITHUB_SERVER_URL` and `GITHUB_REPOSITORY`, which actions set) and fail if they're missing): `publish` only runs checks and the plan until tagging and releasing are enabled, and `renovate` runs hourly.

## Dependency updates

[Renovate](https://docs.renovatebot.com) opens PRs and keeps a Dependency Dashboard issue, configured in `renovate.json`. It tracks Go modules, `flake.lock`, workflow actions, `pins.json`, devcontainers and Dockerfile `FROM` lines automatically. Anything else needs a comment above the version (`//` in Go):

```sh
# renovate: datasource=github-releases depName=helm/helm extractVersion=^v(?<version>.+)$
HELM_VERSION=4.3.1
```

`versioning` and `extractVersion` are optional. For repos without releases, track a commit with `datasource=git-refs depName=<repo url> branch=<branch>` above a 40-character sha.

Hold a version back (shown in the dashboard, never updated) with:

```sh
# renovate-pinned: depName=cuda reason=matches the host GPU driver
CUDA_VERSION="12.4"
```

`renovate.json` rules start their `description` with a type: `GROUPING` (one PR), `VERSIONS` (allowed versions), `OPT-IN` (PR only when ticked in the dashboard), `PINNED` (backs `renovate-pinned`), `PR NOTE` (added to the PR body).
