## cosmoctl get

Get cosmo resources

```
cosmoctl get [flags]
```

### Options

```
  -h, --help   help for get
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
* [cosmoctl get events](cosmoctl_get_events.md)	 - Get events for user
* [cosmoctl get network](cosmoctl_get_network.md)	 - Get workspace networks
* [cosmoctl get template](cosmoctl_get_template.md)	 - Get workspace templates
* [cosmoctl get user](cosmoctl_get_user.md)	 - Get users. Alias of 'cosmoctl user get'
* [cosmoctl get useraddon](cosmoctl_get_useraddon.md)	 - Get user addons. Alias of 'cosmoctl user get-addons'
* [cosmoctl get workspace](cosmoctl_get_workspace.md)	 - Get workspaces. Alias of 'cosmoctl workspace get'

