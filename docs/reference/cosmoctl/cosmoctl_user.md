## cosmoctl user

Manipulate User resource

### Synopsis


Manipulate COSMO User resource.

"User" is a cluster-scoped Kubernetes CRD which represents a developer or user who use Workspace.

Once you create User, Kubernetes Namespace is created and bound to the User.


```
cosmoctl user [flags]
```

### Options

```
  -h, --help   help for user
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
* [cosmoctl user change-password](cosmoctl_user_change-password.md)	 - Change password
* [cosmoctl user create](cosmoctl_user_create.md)	 - Create user
* [cosmoctl user delete](cosmoctl_user_delete.md)	 - Delete users
* [cosmoctl user get](cosmoctl_user_get.md)	 - Get users
* [cosmoctl user get-addons](cosmoctl_user_get-addons.md)	 - Get addons
* [cosmoctl user get-events](cosmoctl_user_get-events.md)	 - Get events for user
* [cosmoctl user reset-password](cosmoctl_user_reset-password.md)	 - Reset password
* [cosmoctl user update](cosmoctl_user_update.md)	 - Update user

