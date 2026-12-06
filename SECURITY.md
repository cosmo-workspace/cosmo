# Security policy

## Reporting a vulnerability

Please do not report security problems in public issues, pull requests or discussions.

Report them privately with "Report a vulnerability" in the
[Security tab](https://github.com/cosmo-workspace/cosmo/security) of this repository. See
[Privately reporting a security vulnerability](https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/report-privately)
in the documentation of GitHub.

Please include what you can of:

- the version of COSMO,
- the component: the dashboard, the controller-manager, `cosmoctl`, the Traefik plugins or the Helm chart,
- what the problem allows, and how to reproduce it.

## Supported versions

Fixes for security problems go into the next release, not into the older releases. Upgrade to the latest release
to get them (see [the upgrade guide](docs/admin/upgrade.md)).
