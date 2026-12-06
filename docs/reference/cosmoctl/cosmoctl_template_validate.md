## cosmoctl template validate

Validate Template by dry-run

```
cosmoctl template validate --file FILE [flags]
```

### Examples

```

  * Dry-run on server-side
	
      cosmoctl template validate -f cosmo-template.yaml

  * Dry-run on client-side using kubectl
	
      cosmoctl template validate -f cosmo-template.yaml --client

  * Input from stdin not file.

      cat cosmo-template.yaml | cosmoctl template validate -f -

```

### Options

```
      --client        dry-run on client-side. kubectl is required to be executable in PATH
  -f, --file string   input COSMO Template file yaml path. when specified '-', input from Stdin
  -h, --help          help for validate
      --vars string   template vars. the format is VarName:VarValue. also it can be set multiple vars by conma separated list. (example: VAR1:VAL1,VAR2:VAL2)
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

* [cosmoctl template](cosmoctl_template.md)	 - Manipulate Template resource

