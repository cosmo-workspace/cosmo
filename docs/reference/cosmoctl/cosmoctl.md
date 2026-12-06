## cosmoctl

Command line tool for cosmo API

### Synopsis


Command line tool for cosmo API
Complete documentation is available at http://github.com/cosmo-workspace/cosmo

MIT 2024 cosmo-workspace/cosmo


### Options

```
      --config string          cosmoctl config file path. env:COSMOCTL_CONFIG (default: $HOME/.config/cosmocfg)
      --context string         kube-context (default: current context)
      --dashboard-url string   COSMO Dashboard server endpoint URL. env:COSMOCTL_DASHBOARD_URL
  -h, --help                   help for cosmoctl
  -k, --kube                   use kubernetes API client instead of cosmo dashboard API client
      --kubeconfig string      kubeconfig file path. env:KUBECONFIG (default: $HOME/.kube/config)
  -v, --verbose int            log level. -1:DISABLED, 0:INFO, 1:DEBUG, 2:ALL
```

### SEE ALSO

* [cosmoctl completion](cosmoctl_completion.md)	 - Generate the autocompletion script for the specified shell
* [cosmoctl create](cosmoctl_create.md)	 - Create cosmo resources
* [cosmoctl delete](cosmoctl_delete.md)	 - Delete cosmo resources
* [cosmoctl get](cosmoctl_get.md)	 - Get cosmo resources
* [cosmoctl login](cosmoctl_login.md)	 - Login to COSMO Dashboard Server
* [cosmoctl resume](cosmoctl_resume.md)	 - Start stopped workspaces
* [cosmoctl suspend](cosmoctl_suspend.md)	 - Suspend workspaces
* [cosmoctl template](cosmoctl_template.md)	 - Manipulate Template resource
* [cosmoctl update](cosmoctl_update.md)	 - Update cosmo resources
* [cosmoctl user](cosmoctl_user.md)	 - Manipulate User resource
* [cosmoctl version](cosmoctl_version.md)	 - Print the version number
* [cosmoctl workspace](cosmoctl_workspace.md)	 - Manipulate Workspace resource

