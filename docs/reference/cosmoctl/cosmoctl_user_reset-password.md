## cosmoctl user reset-password

Reset password

```
cosmoctl user reset-password USER_NAME [flags]
```

### Options

```
      --force    not ask confirmation
  -h, --help     help for reset-password
      --silent   only output new password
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

* [cosmoctl user](cosmoctl_user.md)	 - Manipulate User resource

