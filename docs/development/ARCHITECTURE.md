# Architecture

How the components and the resources of COSMO work together.
For what each resource means to the users, see the [guides](../README.md#guides-for-template-authors).

![architecture](../assets/architecture.drawio.svg)

## Components

| Component | Source | What it does |
|---|---|---|
| controller-manager | [`cmd/controller-manager`](../../cmd/controller-manager), [`internal/controllers`](../../internal/controllers), [`internal/webhooks`](../../internal/webhooks) | Reconciles the custom resources, and validates and defaults them with admission webhooks. It also serves the Traefik plugin to Traefik. |
| dashboard | [`cmd/dashboard`](../../cmd/dashboard), [`internal/dashboard`](../../internal/dashboard), [`web/dashboard-ui`](../../web/dashboard-ui) | The web UI and its API ([Connect](https://connectrpc.com/), defined in [`proto/`](../../proto)). It signs users in and issues the session cookie. |
| cosmoctl | [`cmd/cosmoctl`](../../cmd/cosmoctl), [`internal/cmd`](../../internal/cmd) | The command line tool for the administrators. |
| cosmoauth | [`traefik-plugins/src/github.com/cosmo-workspace/cosmoauth`](../../traefik-plugins/src/github.com/cosmo-workspace/cosmoauth) | A Traefik middleware plugin. It checks the session cookie of the dashboard before a request reaches a workspace. |

All the states are kept in Kubernetes. COSMO has no database.

## Resources

The custom resources are defined in [`api/v1alpha1`](../../api/v1alpha1) (group `cosmo-workspace.github.io`).

- `Template` and `ClusterTemplate` hold a set of Kubernetes manifests with placeholders.
  `Instance` and `ClusterInstance` apply a template with values, and keep the applied resources in sync
  with the template (see [TEMPLATE-ENGINE.md](../guides/TEMPLATE-ENGINE.md)).
- `User` is a user of COSMO. The controller-manager creates a namespace for each user, and an instance
  of each UserAddon template of the user (see [USER.md](../guides/USER.md)).
- `Workspace` is a WebIDE of a user. The controller-manager creates an `Instance` of its workspace template,
  and a Traefik `IngressRoute` for the network rules of the workspace, protected by cosmoauth except
  the public rules (see [WORKSPACE.md](../guides/WORKSPACE.md)).

## Authentication of the workspaces

A user signs in on the dashboard, which sets a session cookie. cosmoauth in Traefik checks the cookie on each
request to a workspace, and redirects to the sign in page of the dashboard when the user is not signed in.

For the rules that are not public, the IngressRoute of a workspace (see
[`pkg/workspace/traefik_ingressroute.go`](../../pkg/workspace/traefik_ingressroute.go)) chains the middlewares
in this order:

1. one that removes the `X-Cosmo-UserName*` headers sent by the client,
2. the middlewares `cosmo-username-headers` of the shared users and of the owner, which add the headers with
   their names (each user has one in their namespace, from the default UserAddon `cosmo-username-headers` of
   the chart),
3. cosmoauth, which compares the user of the session with the headers.

So the default UserAddon and this order are a part of the authorization.

### Open a workspace on the first sign in

```mermaid
sequenceDiagram
    actor User
    participant Browser
    box darkblue traefik proxy pod
        participant traefik
        participant cosmo-auth middle
    end
    participant dashboard-server
    participant target-site

Note over User,target-site: first sign-in

    User ->> + Browser : request
        Browser ->> + traefik : get target-site
            traefik ->> + cosmo-auth middle : 
            Note over cosmo-auth middle: not authorized
            cosmo-auth middle -->> -  traefik : 
        traefik -->> -  Browser : 
        Browser -->> + traefik :  redirect to<br/>sign in page
            traefik -->> + dashboard-server : 
            dashboard-server ->> - traefik : sign in page
        traefik ->> - Browser : 
    Browser -->> - User : 

    User ->> + Browser : input id pass
        Browser ->> + traefik : 
            traefik ->> + dashboard-server : 
            dashboard-server -->> -  traefik : response cookie
        traefik -->> -  Browser : 

        Browser ->> + traefik : redirect to<br/>target-site<br/>with cookie
            traefik ->> + cosmo-auth middle : 
                Note over cosmo-auth middle: authorized
                cosmo-auth middle ->> + target-site : 
                target-site -->> - cosmo-auth middle :  
            cosmo-auth middle -> - traefik : 
        traefik -->> - Browser : 
    Browser -->> - User : 


Note over User,target-site: after sign-in
    User ->> + Browser : request
        Browser ->> + traefik : get target-site
            traefik ->> + cosmo-auth middle : 
                Note over cosmo-auth middle: authorized
                cosmo-auth middle ->> + target-site : 
                target-site -->> - cosmo-auth middle :  
            cosmo-auth middle -> - traefik : 
        traefik -->> - Browser : 
    Browser -->> - User : response
```


