## cosmoctl create user

Create user. Alias of 'cosmoctl user create'

```
cosmoctl create user USER_NAME [flags]
```

### Options

```
      --addon stringArray     user addons
                              format is '--addon TEMPLATE_NAME1:KEY=VAL,KEY=VAL --addon TEMPLATE_NAME2:KEY=VAL ...' 
      --auth-type string      user auth type 'password-secret'(default),'ldap' (default "password-secret")
      --display-name string   user display name (default: same as USER_NAME)
      --force                 not ask confirmation
  -h, --help                  help for user
      --privileged            add cosmo-admin role (privileged)
      --role strings          user roles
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

