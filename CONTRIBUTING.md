# Contributing

Thanks for helping improve namescout.

## Development setup

Install Go 1.23 or newer, clone the repository, and run:

```sh
make check
```

The project intentionally uses only the Go standard library. Unit tests use
local HTTP test servers and do not require credentials or external network
access.

## Making a change

1. Create a focused branch from `main`.
2. Add or update tests with the implementation.
3. Run `make check`.
4. Open a pull request that explains the behavior and its user impact.

Keep provider-specific HTTP behavior inside `providers/<name>`. Availability
checks must use three outcomes: `free`, `taken`, and `unknown`. Network errors,
rate limits, and unexpected responses must be `unknown`; never turn a failed
request into a false `free` result.

## Adding a provider

Implement `scout.Checker`, return stable target labels, and preserve the order
requested by the user. Add the CLI selector in `internal/cli/options.go`, wire
the provider in `main.go`, document external requests in the README, and cover
status-code mapping with `httptest`.

## Reporting issues

Use the repository issue templates for reproducible bugs and focused feature
requests. Report security problems privately as described in
[SECURITY.md](./SECURITY.md).
