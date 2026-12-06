## cosmoctl workspace

Manipulate Workspace resource

### Synopsis


Manipulate COSMO Workspace resource.

"Workspace" is a namespaced Kubernetes CRD which represents a instance of workspace.


```
cosmoctl workspace [flags]
```

### Options

```
  -h, --help   help for workspace
```

### Options inherited from parent commands

```
      --config string          cosmoctl config file path. env:COSMOCTL_CONFIG (default: $HOME/.config/cosmocfg)
      --context string         kube-context (default: current context)
      --dashboard-url string   COSMO Dashboard server endpoint URL. env:COSMOCTL_DASHBOARD_URL
  -k, --kube                   use kubernetes API client instead of cosmo dashboard API client
      --kubeconfig string      kubeconfig file path. env:KUBECONFIG (default: $HOME/.kube/config)
  -v, --verbose int            log level. -1:DISABLED, 0:INFO, 1:DEBUG, 2:ALL
```

### SEE ALSO

* [cosmoctl](cosmoctl.md)	 - Command line tool for cosmo API
* [cosmoctl workspace create](cosmoctl_workspace_create.md)	 - Create workspace
* [cosmoctl workspace delete](cosmoctl_workspace_delete.md)	 - Delete workspaces
* [cosmoctl workspace get](cosmoctl_workspace_get.md)	 - Get workspaces
* [cosmoctl workspace network](cosmoctl_workspace_network.md)	 - Get workspace network
* [cosmoctl workspace remove-network](cosmoctl_workspace_remove-network.md)	 - Remove workspace network
* [cosmoctl workspace resume](cosmoctl_workspace_resume.md)	 - Resume stopped workspace pod
* [cosmoctl workspace suspend](cosmoctl_workspace_suspend.md)	 - Suspend workspace pod
* [cosmoctl workspace templates](cosmoctl_workspace_templates.md)	 - Get workspace templates in cluster
* [cosmoctl workspace update](cosmoctl_workspace_update.md)	 - Update workspace
* [cosmoctl workspace upsert-network](cosmoctl_workspace_upsert-network.md)	 - Upsert workspace network

