## cosmoctl user update role

Update role

```
cosmoctl user update role USER_NAME [flags]
```

### Options

```
      --force          not ask confirmation
  -h, --help           help for role
      --privileged     add cosmo-admin role (privileged)
      --role strings   user roles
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

* [cosmoctl user update](cosmoctl_user_update.md)	 - Update user

