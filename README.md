# namescout

[![CI](https://github.com/akshitkrnagpal/namescout/actions/workflows/ci.yml/badge.svg)](https://github.com/akshitkrnagpal/namescout/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/akshitkrnagpal/namescout)](https://github.com/akshitkrnagpal/namescout/releases/latest)

Check a product name across domains, npm package and organization namespaces,
and GitHub's shared user/organization namespace from one command.

```console
$ namescout potentialname --tld com,dev,io --npm package,org --github
TARGET   STATUS
.com     taken
.dev     free
.io      free
npm-pkg  taken
npm-org  free
github   free
```

The compact, borderless output avoids repeating the candidate and works well in
terminals, scripts, and AI-assisted workflows.

## Install

### Homebrew

```sh
brew install akshitkrnagpal/tap/namescout
```

Upgrade an existing installation with:

```sh
brew update
brew upgrade namescout
```

### Build from source

Go 1.23 or newer is required.

```sh
git clone https://github.com/akshitkrnagpal/namescout.git
cd namescout
make build
./bin/namescout --version
```

## Usage

```text
namescout <name> [--tld com,dev,io] [--npm package,org] [--github]
```

Examples:

```sh
# Domains only
namescout prosewire --tld com,dev,io

# Both npm namespaces
namescout prosewire --npm package,org

# One npm namespace
namescout prosewire --npm org

# Everything together with a longer deadline
namescout prosewire --tld com,dev,io --npm package,org --github --timeout 20s
```

Flags can appear before or after the name. `--tld` is repeatable and accepts a
leading dot. `--npm package`, `--npm org`, and `--npm package,org` select npm
namespaces; bare `--npm` checks both for backward compatibility.

| Target | What is checked | Method |
|---|---|---|
| `.tld` | Domain registration | Authoritative RDAP, with WHOIS fallback |
| `npm-pkg` | Unscoped npm package | npm registry package metadata |
| `npm-org` | npm organization/scope | npm registry organization endpoint |
| `github` | GitHub username or organization | GitHub users API |

GitHub checks work without authentication. Set `GITHUB_TOKEN` or `GH_TOKEN` to
use authenticated requests and receive a higher API rate limit.

## Results and exit codes

| Status | Meaning |
|---|---|
| `free` | The provider did not find the name. |
| `taken` | The provider found an existing registration or account. |
| `unknown` | The check failed, was rate-limited, was unsupported, or received invalid input. |

The `DETAIL` column appears only when at least one result is `unknown`.

| Exit code | Meaning |
|---|---|
| `0` | Every requested check completed, even if some names are taken. |
| `1` | At least one result is unknown, or output failed. |
| `2` | The command line is invalid. |

## Accuracy and privacy

`free` means “not found by the queried service,” not a guarantee that a name can
be purchased or claimed. Registries and platforms may reserve names, enforce
premium or eligibility rules, or return incomplete data. Confirm a final choice
with the registrar or platform before launching.

Names supplied to the CLI are sent to the selected external services. Domain
checks also retrieve IANA bootstrap data and may connect to a registry WHOIS
server over port 43.

## Development

```sh
make check       # formatting, vet, race-enabled tests, and build
make test        # race-enabled unit tests
make build       # writes bin/namescout
```

Providers implement the small [`scout.Checker`](./scout/scout.go) interface:

```go
type Checker interface {
    Check(ctx context.Context, name string) []Result
}
```

Add a provider under `providers/`, expose its selector in
`internal/cli/options.go`, and register it in `main.go`. The runner handles
provider concurrency and deterministic output ordering.

See [CONTRIBUTING.md](./CONTRIBUTING.md) for contribution guidance,
[SECURITY.md](./SECURITY.md) for vulnerability reporting, and
[RELEASING.md](./RELEASING.md) for the private-source release process.
