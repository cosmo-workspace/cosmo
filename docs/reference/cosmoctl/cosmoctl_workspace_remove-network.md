## cosmoctl workspace remove-network

Remove workspace network

```
cosmoctl workspace remove-network WORKSPACE_NAME --port 8080 [flags]
```

### Options

```
      --custom-host-prefix string   custom host prefix
  -h, --help                        help for remove-network
      --path string                 path for Ingress path when using ingress (default "/")
      --port int32                  service port number (Required)
  -u, --user string                 user name (default: login user)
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

* [cosmoctl workspace](cosmoctl_workspace.md)	 - Manipulate Workspace resource

