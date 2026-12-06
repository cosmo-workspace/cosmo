## cosmoctl update

Update cosmo resources

```
cosmoctl update [flags]
```

### Options

```
  -h, --help   help for update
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
* [cosmoctl update network](cosmoctl_update_network.md)	 - Upsert workspace network. Alias of 'cosmoctl workspace upsert-network'
* [cosmoctl update user](cosmoctl_update_user.md)	 - Update user. Alias of 'cosmoctl user update'
* [cosmoctl update workspace](cosmoctl_update_workspace.md)	 - Update workspace. Alias of 'cosmoctl workspace update'

