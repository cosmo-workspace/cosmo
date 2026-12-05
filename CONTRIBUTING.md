# Contributing to COSMO

Thank you for your interest in COSMO.

- Report a bug or propose a feature in [GitHub Issues](https://github.com/cosmo-workspace/cosmo/issues).
- To build, run and test COSMO, see the [development guide](docs/development/README.md).

## Pull requests

- Start from the latest `main`, and keep a pull request to one topic.
- Add or update the tests, and run them before you push (see [Tests](docs/development/README.md#tests)).
  Commit the generated files and snapshots that `make test` updates. After a change of `api/`, the webhooks or
  `config/user-addon/`, also run `make kustomize && make -C charts`, which copies the generated CRDs, the webhook
  manifests and the default UserAddon into the chart, and commit them. The chart gets the default UserAddon from
  `config/user-addon/traefik-middleware/cosmo-username-headers-addon.yaml`: after a change of
  `cosmo-username-headers.yaml` next to it, make the same change in that file by hand first.
- Write in the description what changes for the users of COSMO (behavior, chart values, flags, steps on upgrade),
  or that nothing does.
- Update the documents in [`docs/`](docs/README.md) together with the change.
