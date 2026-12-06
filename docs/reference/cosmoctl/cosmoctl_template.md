## cosmoctl template

Manipulate Template resource

### Synopsis


Manipulate COSMO Workspace Template resource.

"Template" is a set of Kubernetes resources for Workspace.


```
cosmoctl template [flags]
```

### Options

```
  -h, --help   help for template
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
* [cosmoctl template generate](cosmoctl_template_generate.md)	 - Generate Template
* [cosmoctl template get](cosmoctl_template_get.md)	 - Get Templates
* [cosmoctl template validate](cosmoctl_template_validate.md)	 - Validate Template by dry-run

