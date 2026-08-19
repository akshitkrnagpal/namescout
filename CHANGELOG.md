# Changelog

All notable changes to namescout are documented here.

## Unreleased

## 0.2.0 - 2026-08-19

- Added separate npm package and organization/scope checks.
- Added `--npm package`, `--npm org`, and `--npm package,org` selectors.
- Preserved bare `--npm` as an alias for checking both npm namespaces.

## 0.1.0 - 2026-08-19

- Added concurrent domain, npm package, and GitHub availability checks.
- Added authoritative RDAP lookup with WHOIS fallback for TLDs without RDAP.
- Added compact table output with explicit unknown/error details.
- Added Homebrew binaries for macOS and Linux on ARM64 and AMD64.
