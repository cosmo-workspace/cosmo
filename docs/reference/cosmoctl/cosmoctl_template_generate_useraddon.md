## cosmoctl template generate useraddon

Generate UserAddon

### Synopsis

Generate UserAddon

For create generated UserAddon Template, just do kubectl apply


```
cosmoctl template generate useraddon [< Input via Stdin or pipe] [flags]
```

### Examples

```

  * Pipe from kustomize build and apply to your cluster in a single line 
	
      kustomize build ./kubernetes/ | cosmoctl template generate useraddon --name TEMPLATE_NAME | kubectl apply -f -

  * Input merged config file (kustomize build ... or helm template ... etc.) and save it to file

      cosmoctl template generate useraddon --name TEMPLATE_NAME -o cosmo-useraddon.yaml < merged.yaml

```

### Options

```
  -c, --cluster-scope                 include cluster-scoped resoure like ClusterRoleBindings, PersistentVolume etc.
      --default                       set default. default user addon is applied to all users
      --desc string                   template description
  -h, --help                          help for useraddon
  -n, --name string                   template name (use directory name if not specified)
      --no-header                     no output headers
  -o, --output string                 write output into file (default: Stdout)
      --required-useraddons strings   useraddons required to use this template; a user needs all of them
      --user-prefix                   add the name of the instance of the UserAddon as a prefix to the names of the resources (with --cluster-scope, the name has the user name)
      --userroles strings             user roles allowed to use this template, not checked with --default; a user needs only one of them, and each can be a glob pattern (e.g. 'teama-*', 'teamb-admin')
      --var strings                   template custom vars. format --var=VAR1 --var=VAR2:default-value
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

* [cosmoctl template generate](cosmoctl_template_generate.md)	 - Generate Template

