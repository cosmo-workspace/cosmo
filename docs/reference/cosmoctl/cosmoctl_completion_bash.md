## cosmoctl completion bash

Generate the autocompletion script for bash

### Synopsis

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(cosmoctl completion bash)

To load completions for every new session, execute once:

#### Linux:

	cosmoctl completion bash > /etc/bash_completion.d/cosmoctl

#### macOS:

	cosmoctl completion bash > $(brew --prefix)/etc/bash_completion.d/cosmoctl

You will need to start a new shell for this setup to take effect.


```
cosmoctl completion bash
```

### Options

```
  -h, --help              help for bash
      --no-descriptions   disable completion descriptions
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

* [cosmoctl completion](cosmoctl_completion.md)	 - Generate the autocompletion script for the specified shell

