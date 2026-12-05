# Contributing to COSMO

Thank you for your interest in COSMO.

- Report a bug or propose a feature in [GitHub Issues](https://github.com/cosmo-workspace/cosmo/issues).
- To build, run and test COSMO, see the [development guide](docs/development/README.md).

## Pull requests

- Start from the latest `main`, and keep a pull request to one topic.
- Add or update the tests, and run them before you push (see [Tests](docs/development/README.md#tests)).
  Commit the generated files and snapshots that `make test` updates (also the copies of the CRDs, the webhook
  manifests and the default UserAddon in the chart, and the reference documentation). The chart gets the default
  UserAddon from `config/user-addon/traefik-middleware/cosmo-username-headers-addon.yaml`: after a change of
  `cosmo-username-headers.yaml` next to it, run `make -C config/user-addon/traefik-middleware` first, which builds
  cosmoctl and generates that file from `cosmo-username-headers.yaml`.
- Write in the description what changes for the users of COSMO (behavior, chart values, flags, steps on upgrade),
  or that nothing does.
- Update the documents in [`docs/`](docs/README.md) together with the change.
