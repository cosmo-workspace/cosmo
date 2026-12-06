# API Reference

## Packages
- [cosmo-workspace.github.io/v1alpha1](#cosmo-workspacegithubiov1alpha1)


## cosmo-workspace.github.io/v1alpha1

Package v1alpha1 contains API Schema definitions for the cosmo v1alpha1 API group

### Resource Types
- [ClusterInstance](#clusterinstance)
- [ClusterTemplate](#clustertemplate)
- [Instance](#instance)
- [Template](#template)
- [User](#user)
- [Workspace](#workspace)





#### ClusterInstance



ClusterInstance creates the resources of a ClusterTemplate, which can be cluster-scoped or in any namespace, and
keeps them up to date with the ClusterTemplate.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `cosmo-workspace.github.io/v1alpha1` | | |
| `kind` _string_ | `ClusterInstance` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[InstanceSpec](#instancespec)_ | Spec is the desired state of the ClusterInstance. |  |  |
| `status` _[InstanceStatus](#instancestatus)_ | Status is the observed state of the ClusterInstance. |  |  |


#### ClusterTemplate



ClusterTemplate is a template of resources which can also be cluster-scoped. A ClusterInstance or a cluster-scoped
UserAddon creates the resources from it.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `cosmo-workspace.github.io/v1alpha1` | | |
| `kind` _string_ | `ClusterTemplate` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[TemplateSpec](#templatespec)_ | Spec is the content of the template. |  |  |


#### Config



Config is the resources of the web IDE in a template of a workspace.



_Appears in:_
- [WorkspaceStatus](#workspacestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `deploymentName` _string_ | DeploymentName is the name of the Deployment of the web IDE in the template. |  |  |
| `serviceName` _string_ | ServiceName is the name of the Service of the web IDE in the template. |  |  |
| `mainServicePortName` _string_ | ServiceMainPortName is the name of the port of the Service for the main URL of the web IDE. |  |  |


#### Instance



Instance creates the resources of a Template in its namespace, and keeps them up to date with the Template.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `cosmo-workspace.github.io/v1alpha1` | | |
| `kind` _string_ | `Instance` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[InstanceSpec](#instancespec)_ | Spec is the desired state of the Instance. |  |  |
| `status` _[InstanceStatus](#instancestatus)_ | Status is the observed state of the Instance. |  |  |




#### InstanceSpec



InstanceSpec is the desired state of an Instance or a ClusterInstance.



_Appears in:_
- [ClusterInstance](#clusterinstance)
- [Instance](#instance)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `template` _[TemplateRef](#templateref)_ | Template is the template to create the resources from: a Template for an Instance, a ClusterTemplate for a<br />ClusterInstance. |  | Required: \{\} <br /> |
| `vars` _object (keys:string, values:string)_ | Vars are the values of the variables of the template, from the variable (e.g. \{\{IMAGE_TAG\}\}, or IMAGE_TAG<br />without the braces) to the value. |  |  |
| `override` _[OverrideSpec](#overridespec)_ | Override changes the resources created from the template. |  |  |


#### InstanceStatus



InstanceStatus is the observed state of an Instance or a ClusterInstance.



_Appears in:_
- [ClusterInstance](#clusterinstance)
- [Instance](#instance)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `templateName` _string_ | TemplateName is the name of the template of the last update of the resources. |  |  |
| `templateResourceVersion` _string_ | TemplateResourceVersion is the resourceVersion of the template. It is updated when the template changes,<br />which makes the instance update the resources. |  |  |
| `lastApplied` _[ObjectRef](#objectref) array_ | LastApplied are the resources applied in the last update. When an update has no errors, a resource that is<br />no longer in the template is deleted, unless the resource or the instance has the annotation<br />`cosmo-workspace.github.io/delete-policy: keep`. |  |  |
| `lastAppliedObjectsCount` _integer_ | LastAppliedObjectsCount is the number of the resources in lastApplied. |  |  |
| `templateObjectsCount` _integer_ | TemplateObjectsCount is the number of the resources in the template. |  |  |


#### Json6902



Json6902 is a JSON patch (RFC 6902) to a resource.



_Appears in:_
- [OverrideSpec](#overridespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `target` _[ObjectRef](#objectref)_ | Target is the resource to patch, chosen by its apiVersion, kind and name. The name can be the one in the<br />template, without the name of the instance as the prefix. |  |  |
| `patch` _string_ | Patch is the JSON array of the operations,<br />e.g. [\{"op": "replace", "path": "/spec/type", "value": "LoadBalancer"\}]. |  |  |




#### NetworkRule



NetworkRule opens a port of a workspace with a URL.



_Appears in:_
- [WorkspaceSpec](#workspacespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `protocol` _string_ | Protocol is the protocol of the rule. Only `http` is handled. Defaults to `http`. |  |  |
| `portNumber` _integer_ | PortNumber is the port number of the Service of the workspace. |  |  |
| `customHostPrefix` _string_ | CustomHostPrefix replaces \{\{NETRULE\}\} in the host name of the URL (by default, the prefix of the host name).<br />When it is empty, `port<portNumber>` is used. |  |  |
| `httpPath` _string_ | HTTPPath is the path of the URL. Defaults to `/`. |  |  |
| `targetPortNumber` _integer_ | TargetPortNumber is the port number of the container. When it is not set, portNumber is used. |  |  |
| `public` _boolean_ | Public opens the URL without authentication. |  |  |
| `allowedUsers` _string array_ | AllowedUsers are the users who can open the URL besides the owner of the workspace. |  |  |


#### ObjectRef



ObjectRef is a reference to a resource.



_Appears in:_
- [InstanceStatus](#instancestatus)
- [Json6902](#json6902)
- [UserStatus](#userstatus)
- [WorkspaceStatus](#workspacestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `kind` _string_ | Kind of the referent.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  | Optional: \{\} <br /> |
| `namespace` _string_ | Namespace of the referent.<br />More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/ |  | Optional: \{\} <br /> |
| `name` _string_ | Name of the referent.<br />More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names |  | Optional: \{\} <br /> |
| `uid` _[UID](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#uid-types-pkg)_ | UID of the referent.<br />More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#uids |  | Optional: \{\} <br /> |
| `apiVersion` _string_ | API version of the referent. |  | Optional: \{\} <br /> |
| `resourceVersion` _string_ | Specific resourceVersion to which this reference is made, if any.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency |  | Optional: \{\} <br /> |
| `fieldPath` _string_ | If referring to a piece of an object instead of an entire object, this string<br />should contain a valid JSON/Go field access statement, such as desiredState.manifest.containers[2].<br />For example, if the object reference is to a container within a pod, this would take on a value like:<br />"spec.containers\{name\}" (where "name" refers to the name of the container that triggered<br />the event) or if no container name is specified "spec.containers[2]" (container with<br />index 2 in this pod). This syntax is chosen only to have some well-defined way of<br />referencing a part of an object. |  | Optional: \{\} <br /> |
| `creationTimestamp` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | CreationTimestamp is the time when the resource was created. |  |  |


#### OverrideSpec



OverrideSpec is the changes to the resources created from a template.



_Appears in:_
- [InstanceSpec](#instancespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `patchesJson6902` _[Json6902](#json6902) array_ | PatchesJson6902 are JSON patches (RFC 6902) to apply to the resources. |  |  |


#### RequiredVarSpec



RequiredVarSpec is a variable in a template whose value an Instance gives.



_Appears in:_
- [TemplateSpec](#templatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `var` _string_ | Var is the variable as written in the template, e.g. \{\{IMAGE_TAG\}\} (or IMAGE_TAG without the braces). |  |  |
| `default` _string_ | Default is the value used when the Instance does not give one. Without a default, the Instance must give it. |  |  |


#### Template



Template is a template of namespaced resources. An Instance, a Workspace or a namespaced UserAddon creates
the resources from it.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `cosmo-workspace.github.io/v1alpha1` | | |
| `kind` _string_ | `Template` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[TemplateSpec](#templatespec)_ | Spec is the content of the template. |  |  |




#### TemplateRef



TemplateRef is a reference to a template.



_Appears in:_
- [InstanceSpec](#instancespec)
- [WorkspaceSpec](#workspacespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the template. |  | Required: \{\} <br /> |


#### TemplateSpec



TemplateSpec is the content of a Template or a ClusterTemplate.



_Appears in:_
- [ClusterTemplate](#clustertemplate)
- [Template](#template)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `description` _string_ | Description is the description of the template, shown in the dashboard. |  |  |
| `requiredVars` _[RequiredVarSpec](#requiredvarspec) array_ | RequiredVars are the variables in rawYaml whose values an Instance gives in its spec.vars. |  |  |
| `rawYaml` _string_ | RawYaml is the manifests of the resources, as YAML documents separated by `---`.<br />The variables in it, such as \{\{INSTANCE\}\} and the ones in RequiredVars, are replaced with their values<br />before the resources are created. |  |  |


#### User



User is a user of COSMO. COSMO creates the namespace `cosmo-user-<name>` for the user, and the UserAddons of the user.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `cosmo-workspace.github.io/v1alpha1` | | |
| `kind` _string_ | `User` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[UserSpec](#userspec)_ | Spec is the desired state of the User. |  |  |
| `status` _[UserStatus](#userstatus)_ | Status is the observed state of the User. |  |  |


#### UserAddon



UserAddon is a template whose resources are created for a user.



_Appears in:_
- [UserSpec](#userspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `template` _[UserAddonTemplateRef](#useraddontemplateref)_ | Template is the template of the UserAddon. |  |  |
| `vars` _object (keys:string, values:string)_ | Vars are the values of the variables of the template. \{\{USER\}\} and \{\{USER_NAME\}\} (the name of the user)<br />and \{\{NAMESPACE\}\} (the namespace of the user) are always set. |  |  |


#### UserAddonTemplateRef



UserAddonTemplateRef is the template of a UserAddon.



_Appears in:_
- [UserAddon](#useraddon)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the Template or the ClusterTemplate. |  | Required: \{\} <br /> |
| `clusterScoped` _boolean_ | ClusterScoped is true for a ClusterTemplate. When it is false, it is set to true on the create or the update of<br />the User if there is a ClusterTemplate of the name with the label `cosmo-workspace.github.io/type: useraddon`<br />and no Template of the name with the label. |  |  |


#### UserAuthType

_Underlying type:_ _string_

UserAuthType is how a user logs in.

_Validation:_
- Enum: [password-secret ldap]

_Appears in:_
- [UserSpec](#userspec)

| Field | Description |
| --- | --- |
| `password-secret` |  |
| `ldap` |  |


#### UserRole



UserRole is a role of a user.



_Appears in:_
- [UserSpec](#userspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the role, e.g. `cosmo-admin` or `<group>-<role>`. |  |  |


#### UserSpec



UserSpec is the desired state of a User.



_Appears in:_
- [User](#user)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `displayName` _string_ | DisplayName is the name of the user to show in the dashboard. |  |  |
| `roles` _[UserRole](#userrole) array_ | Roles are the roles of the user. `cosmo-admin` is the administrator of COSMO. A role named `<group>-admin`<br />makes the user an administrator of the group `<group>` in the dashboard. The annotation<br />`cosmo-workspace.github.io/userroles` of a template (role names, or patterns such as `team-*`) limits the<br />template to the users with one of the roles, except for `cosmo-admin`. |  |  |
| `authType` _[UserAuthType](#userauthtype)_ | AuthType is how the user logs in: `password-secret` (the default; the password is kept in a Secret in the<br />namespace of the user) or `ldap`. |  | Enum: [password-secret ldap] <br /> |
| `addons` _[UserAddon](#useraddon) array_ | Addons are the UserAddons of the user. A UserAddon creates the resources of a Template in the namespace of the<br />user, or of a ClusterTemplate. The templates with the label `cosmo-workspace.github.io/type: useraddon` and the<br />annotation `useraddon.cosmo-workspace.github.io/default: "true"` are added to a user when the User is created<br />or updated. |  |  |


#### UserStatus



UserStatus is the observed state of a User.



_Appears in:_
- [User](#user)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `phase` _[NamespacePhase](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#namespacephase-v1-core)_ | Phase is the phase of the namespace of the user (`Active` or `Terminating`), or `AddonFailed` when a UserAddon<br />cannot be created or updated. |  |  |
| `namespace` _[ObjectRef](#objectref)_ | Namespace is the namespace of the user. |  |  |
| `addons` _[ObjectRef](#objectref) array_ | Addons are the Instances and the ClusterInstances of the UserAddons of the user. |  |  |
| `sharedWorkspaces` _[ObjectRef](#objectref) array_ | SharedWorkspaces are the Workspaces of other users whose network rules allow the user. |  |  |


#### Workspace



Workspace is a web IDE environment of a user, in the namespace of the user. It is created from a Template with
the label `cosmo-workspace.github.io/type: workspace`.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `cosmo-workspace.github.io/v1alpha1` | | |
| `kind` _string_ | `Workspace` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[WorkspaceSpec](#workspacespec)_ | Spec is the desired state of the Workspace. |  |  |
| `status` _[WorkspaceStatus](#workspacestatus)_ | Status is the observed state of the Workspace. |  |  |


#### WorkspaceSpec



WorkspaceSpec is the desired state of a Workspace.



_Appears in:_
- [Workspace](#workspace)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `template` _[TemplateRef](#templateref)_ | Template is the Template to create the workspace from. It must have the label<br />`cosmo-workspace.github.io/type: workspace`. |  | Required: \{\} <br /> |
| `replicas` _integer_ | Replicas is the number of the replicas of the Deployment of the workspace. 0 stops the workspace.<br />Defaults to 1. |  |  |
| `vars` _object (keys:string, values:string)_ | Vars are the values of the variables of the template, from the variable (e.g. \{\{IMAGE_TAG\}\}, or IMAGE_TAG<br />without the braces) to the value. |  |  |
| `network` _[NetworkRule](#networkrule) array_ | Network are the rules to open the ports of the workspace. A rule is added for each port of the Service of the<br />template. |  |  |


#### WorkspaceStatus



WorkspaceStatus is the observed state of a Workspace.



_Appears in:_
- [Workspace](#workspace)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `instance` _[ObjectRef](#objectref)_ | Instance is the Instance that creates the resources of the workspace. |  |  |
| `phase` _string_ | Phase is the state of the workspace: `Starting`, `Stopping`, `Stopped`, the status of the Pod<br />(e.g. `Running` or `CrashLoopBackOff`), or `NotRunning` when the Pods cannot be listed. |  |  |
| `urls` _object (keys:string, values:string)_ | URLs are the URLs of the network rules. |  |  |
| `config` _[Config](#config)_ | Config is the resources of the web IDE in the template, from the annotations of the template. |  |  |


