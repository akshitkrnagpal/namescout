# Security policy

## Supported versions

Security fixes are applied to the latest released version of namescout.

## Reporting a vulnerability

Do not open a public issue for a suspected vulnerability. Use GitHub's
[private vulnerability reporting](https://github.com/akshitkrnagpal/namescout/security/advisories/new)
and include:

- the affected version;
- reproduction steps or a proof of concept;
- the expected impact; and
- any suggested remediation.

Reports are reviewed privately. Please allow time to investigate and prepare a
release before public disclosure.

## Credential handling

Namescout does not persist credentials. `GITHUB_TOKEN` and `GH_TOKEN` are read
from the environment and sent only to `api.github.com` in the `Authorization`
header. Do not include tokens in bug reports, logs, or command examples.
