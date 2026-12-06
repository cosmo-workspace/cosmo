## cosmoctl workspace update vars

Update workspace vars

```
cosmoctl workspace update vars WORKSPACE_NAME [flags]
```

### Options

```
      --force         not ask confirmation
  -h, --help          help for vars
      --set strings   template vars. the format is VarName=VarValue (example: --set VAR1=VAL1 --set VAR2=VAL2)
  -u, --user string   user name (default: login user)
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

* [cosmoctl workspace update](cosmoctl_workspace_update.md)	 - Update workspace

