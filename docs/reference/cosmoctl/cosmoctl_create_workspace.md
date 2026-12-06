## cosmoctl create workspace

Create workspace. Alias of 'cosmoctl workspace create'

```
cosmoctl create workspace WORKSPACE_NAME --template TEMPLATE_NAME [flags]
```

### Options

```
      --force             not ask confirmation
  -h, --help              help for workspace
      --set strings       template vars. the format is VarName=VarValue (example: --set VAR1=VAL1 --set VAR2=VAL2)
  -t, --template string   template name (Required)
  -u, --user string       user name (default: login user)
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

* [cosmoctl create](cosmoctl_create.md)	 - Create cosmo resources

