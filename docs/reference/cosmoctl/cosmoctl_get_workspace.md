## cosmoctl get workspace

Get workspaces. Alias of 'cosmoctl workspace get'

```
cosmoctl get workspace [WORKSPACE_NAME...] [flags]
```

### Options

```
  -A, --all-users        get all users workspace
      --filter strings   filter option. available columns are ['NAME', 'TEMPLATE', 'PHASE']. available operators are ['==', '!=']. value format is filepath. e.g. '--filter TEMPLATE==dev-*'
  -h, --help             help for workspace
  -o, --output string    output format. available values are ['table', 'yaml', 'wide'] (default "table")
  -u, --user string      user name (default: login user)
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

* [cosmoctl get](cosmoctl_get.md)	 - Get cosmo resources

