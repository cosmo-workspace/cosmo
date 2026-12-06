## cosmoctl create

Create cosmo resources

```
cosmoctl create [flags]
```

### Options

```
  -h, --help   help for create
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
* [cosmoctl create network](cosmoctl_create_network.md)	 - Upsert workspace network. Alias of 'cosmoctl workspace upsert-network'
* [cosmoctl create user](cosmoctl_create_user.md)	 - Create user. Alias of 'cosmoctl user create'
* [cosmoctl create workspace](cosmoctl_create_workspace.md)	 - Create workspace. Alias of 'cosmoctl workspace create'

