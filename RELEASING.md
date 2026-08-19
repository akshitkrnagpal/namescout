# Releasing namescout

Namescout currently keeps its source repository private while distributing
public binaries through `akshitkrnagpal/homebrew-tap`. A release therefore
updates both repositories.

## Prerequisites

- a clean `main` branch;
- authenticated `gh` access to both repositories;
- Go 1.23 or newer; and
- a semantic version such as `0.3.0`.

## Release steps

1. Validate the source:

   ```sh
   make check
   ```

2. Tag the source and create its release:

   ```sh
   version=0.3.0
   git tag -a "v${version}" -m "namescout v${version}"
   git push origin "v${version}"
   gh release create "v${version}" --repo akshitkrnagpal/namescout --generate-notes
   ```

3. Build the four release archives and checksums:

   ```sh
   version=0.3.0
   make release VERSION="$version"
   ```

4. Publish the binaries from the public tap repository:

   ```sh
   version=0.3.0
   gh release create "namescout-v${version}" dist/*.tar.gz \
     --repo akshitkrnagpal/homebrew-tap \
     --title "namescout v${version}" \
     --notes "Prebuilt namescout ${version} binaries for Homebrew distribution."
   ```

5. Update `Formula/namescout.rb` in `homebrew-tap` with the version, URLs, and
   SHA-256 values from `dist/checksums.txt`. Open and merge a pull request.

6. Verify the published formula:

   ```sh
   brew update
   brew upgrade namescout
   brew test akshitkrnagpal/tap/namescout
   namescout --version
   ```

Do not reuse a tag or replace published archives. Create a patch release if a
release artifact or formula is incorrect.
