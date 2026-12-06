# Documentation of COSMO

See the [README](../README.md) for what COSMO is.

## Getting started

- [GETTING-STARTED.md](GETTING-STARTED.md): install COSMO with Helm, and create the first user, template and workspace.

## Using COSMO

- [usage/dashboard.md](usage/dashboard.md): sign in, and use your workspaces, their network rules, the events and the
  templates in the dashboard; and manage the users as an admin.

## Administration

- [GETTING-STARTED.md](GETTING-STARTED.md): requirements and installation.
- [The Helm chart](../charts/cosmo/README.md) and its [values](../charts/cosmo/values.yaml).
- [admin/traefik.md](admin/traefik.md): the Traefik of the chart, another Traefik in the cluster, and your own
  Traefik.
- [admin/upgrade.md](admin/upgrade.md): upgrade COSMO, and the steps from 1.0.0-rc8.

## Guides for template authors

- [TEMPLATE-ENGINE.md](guides/TEMPLATE-ENGINE.md): `Template` and `Instance`, and how to write a template.
- [WORKSPACE.md](guides/WORKSPACE.md): `Workspace` and workspace templates.
- [USER.md](guides/USER.md): `User`, roles and UserAddons.
- [Examples](../example) of workspace templates and UserAddons.

## Reference

Generated from the source by `make docs` (and `make proto-generate` for the API).

- [The values of the Helm chart](../charts/cosmo/README.md#values)
- [The custom resources](reference/crds.md) (`Workspace`, `User`, `Template`, ...)
- [cosmoctl](reference/cosmoctl/cosmoctl.md): the commands and their flags
- [The API of the dashboard](../proto/gen/index.md)

## Development

- [Development guide](development/README.md): build, run and test COSMO.
- [ARCHITECTURE.md](development/ARCHITECTURE.md): the components and the resources, and the authentication.
- [CONTRIBUTING.md](../CONTRIBUTING.md)

## Others

- [SECURITY.md](../SECURITY.md): how to report a security problem.
- [THIRD-PARTY-LICENCE.md](THIRD-PARTY-LICENCE.md)
