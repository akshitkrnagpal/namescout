# namescout

`namescout` checks one potential name across domain TLDs, npm, and GitHub. Its
default output is a compact, borderless table designed to be readable without
repeating the candidate name in every row.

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

## Build and use

Go 1.23 or newer is required.

```sh
go build -o namescout .
./namescout potentialname --tld com,dev,io --npm --github
```

Flags can appear before or after the name. `--tld` is repeatable and accepts a
leading dot. Use `--timeout 20s` to change the overall 10-second timeout.

Use `--npm package`, `--npm org`, or `--npm package,org` to select npm
namespaces. Bare `--npm` checks both for backward compatibility. For example,
`prosewire` and `@prosewire` are different namespaces.

GitHub allows unauthenticated checks, but those have a low API rate limit. Set
`GITHUB_TOKEN` (or `GH_TOKEN`) to use authenticated requests.

## Statuses and exit codes

- `free`: no registration/package/account was found.
- `taken`: the name exists.
- `unknown`: the service failed, rate-limited the request, does not expose RDAP,
  or the name is invalid for that service. A detail column appears only in this
  case.

Exit code `0` means every requested check completed, even if names were taken.
Exit code `1` means at least one result was unknown or output failed. Exit code
`2` is a usage error.

Domain checks use IANA's RDAP bootstrap data and query registry RDAP services,
with WHOIS fallback for TLDs such as `.io` that do not expose RDAP. They do not
infer registration from DNS. A `free` domain means “not found by the registry”;
registry reservations, premium rules, and registrar-specific restrictions can
still prevent purchase.

## Add another provider

Providers implement the small [`scout.Checker`](./scout/scout.go) interface:

```go
type Checker interface {
    Check(ctx context.Context, name string) []Result
}
```

Add the provider under `providers/`, give it a CLI selector in
`internal/cli/options.go`, and register it in `main.go`. The runner handles
provider concurrency and deterministic output ordering.
