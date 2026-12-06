## cosmoctl update user addon

Update addon

```
cosmoctl update user addon USER_NAME [flags]
```

### Options

```
      --addon stringArray   user addons
                            format is '--addon TEMPLATE_NAME1:KEY=VAL,KEY=VAL --addon TEMPLATE_NAME2:KEY=VAL ...' 
      --force               not ask confirmation
  -h, --help                help for addon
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

* [cosmoctl update user](cosmoctl_update_user.md)	 - Update user. Alias of 'cosmoctl user update'

