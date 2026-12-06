## cosmoctl completion

Generate the autocompletion script for the specified shell

### Synopsis

Generate the autocompletion script for cosmoctl for the specified shell.
See each sub-command's help for details on how to use the generated script.


```
cosmoctl completion [flags]
```

### Options

```
  -h, --help   help for completion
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
* [cosmoctl completion bash](cosmoctl_completion_bash.md)	 - Generate the autocompletion script for bash
* [cosmoctl completion fish](cosmoctl_completion_fish.md)	 - Generate the autocompletion script for fish
* [cosmoctl completion powershell](cosmoctl_completion_powershell.md)	 - Generate the autocompletion script for powershell
* [cosmoctl completion zsh](cosmoctl_completion_zsh.md)	 - Generate the autocompletion script for zsh

