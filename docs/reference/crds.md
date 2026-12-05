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



ClusterInstance is the Schema for the instances API





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `cosmo-workspace.github.io/v1alpha1` | | |
| `kind` _string_ | `ClusterInstance` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[InstanceSpec](#instancespec)_ |  |  |  |
| `status` _[InstanceStatus](#instancestatus)_ |  |  |  |


#### ClusterTemplate



ClusterTemplate is the Schema for the Templates API





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `cosmo-workspace.github.io/v1alpha1` | | |
| `kind` _string_ | `ClusterTemplate` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[TemplateSpec](#templatespec)_ |  |  |  |


#### Config



Config defines workspace-dependent configuration



_Appears in:_
- [WorkspaceStatus](#workspacestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `deploymentName` _string_ |  |  |  |
| `serviceName` _string_ |  |  |  |
| `mainServicePortName` _string_ |  |  |  |


#### Instance



Instance is the Schema for the instances API





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `cosmo-workspace.github.io/v1alpha1` | | |
| `kind` _string_ | `Instance` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[InstanceSpec](#instancespec)_ |  |  |  |
| `status` _[InstanceStatus](#instancestatus)_ |  |  |  |




#### InstanceSpec



InstanceSpec defines the desired state of Instance



_Appears in:_
- [ClusterInstance](#clusterinstance)
- [Instance](#instance)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `template` _[TemplateRef](#templateref)_ |  |  | Required: \{\} <br /> |
| `vars` _object (keys:string, values:string)_ |  |  |  |
| `override` _[OverrideSpec](#overridespec)_ |  |  |  |


#### InstanceStatus



InstanceStatus has status of Instance



_Appears in:_
- [ClusterInstance](#clusterinstance)
- [Instance](#instance)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `templateName` _string_ |  |  |  |
| `templateResourceVersion` _string_ |  |  |  |
| `lastApplied` _[ObjectRef](#objectref) array_ |  |  |  |
| `lastAppliedObjectsCount` _integer_ |  |  |  |
| `templateObjectsCount` _integer_ |  |  |  |


#### Json6902



Json6902 defines JSONPatch specs.



_Appears in:_
- [OverrideSpec](#overridespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `target` _[ObjectRef](#objectref)_ |  |  |  |
| `patch` _string_ |  |  |  |




#### NetworkRule



NetworkRule is an abstract network configuration rule for workspace



_Appears in:_
- [WorkspaceSpec](#workspacespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `protocol` _string_ |  |  |  |
| `portNumber` _integer_ |  |  |  |
| `customHostPrefix` _string_ |  |  |  |
| `httpPath` _string_ |  |  |  |
| `targetPortNumber` _integer_ |  |  |  |
| `public` _boolean_ |  |  |  |
| `allowedUsers` _string array_ |  |  |  |


#### ObjectRef



ObjectRef is a reference of resource which is created by the Instance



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
| `creationTimestamp` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ |  |  |  |


#### OverrideSpec



OverrideSpec defines overrides to transform built objects



_Appears in:_
- [InstanceSpec](#instancespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `patchesJson6902` _[Json6902](#json6902) array_ |  |  |  |


#### RequiredVarSpec



RequiredVarSpec defines a required var spec for template



_Appears in:_
- [TemplateSpec](#templatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `var` _string_ |  |  |  |
| `default` _string_ |  |  |  |


#### Template



Template is the Schema for the Templates API





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `cosmo-workspace.github.io/v1alpha1` | | |
| `kind` _string_ | `Template` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[TemplateSpec](#templatespec)_ |  |  |  |




#### TemplateRef



TemplateRef defines template to use in Instance creation



_Appears in:_
- [InstanceSpec](#instancespec)
- [WorkspaceSpec](#workspacespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Required: \{\} <br /> |


#### TemplateSpec



TemplateSpec defines the desired state of Template



_Appears in:_
- [ClusterTemplate](#clustertemplate)
- [Template](#template)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `description` _string_ |  |  |  |
| `requiredVars` _[RequiredVarSpec](#requiredvarspec) array_ |  |  |  |
| `rawYaml` _string_ |  |  |  |


#### User



User is the Schema for the workspaces API





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `cosmo-workspace.github.io/v1alpha1` | | |
| `kind` _string_ | `User` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[UserSpec](#userspec)_ |  |  |  |
| `status` _[UserStatus](#userstatus)_ |  |  |  |


#### UserAddon







_Appears in:_
- [UserSpec](#userspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `template` _[UserAddonTemplateRef](#useraddontemplateref)_ |  |  |  |
| `vars` _object (keys:string, values:string)_ |  |  |  |


#### UserAddonTemplateRef



TemplateRef defines template to use in Instance creation



_Appears in:_
- [UserAddon](#useraddon)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Required: \{\} <br /> |
| `clusterScoped` _boolean_ |  |  |  |


#### UserAuthType

_Underlying type:_ _string_

UserAuthType enums



_Appears in:_
- [UserSpec](#userspec)

| Field | Description |
| --- | --- |
| `password-secret` |  |
| `ldap` |  |


#### UserRole







_Appears in:_
- [UserSpec](#userspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |


#### UserSpec







_Appears in:_
- [User](#user)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `displayName` _string_ |  |  |  |
| `roles` _[UserRole](#userrole) array_ |  |  |  |
| `authType` _[UserAuthType](#userauthtype)_ |  |  |  |
| `addons` _[UserAddon](#useraddon) array_ |  |  |  |


#### UserStatus







_Appears in:_
- [User](#user)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `phase` _[NamespacePhase](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#namespacephase-v1-core)_ |  |  |  |
| `namespace` _[ObjectRef](#objectref)_ |  |  |  |
| `addons` _[ObjectRef](#objectref) array_ |  |  |  |
| `sharedWorkspaces` _[ObjectRef](#objectref) array_ |  |  |  |


#### Workspace



Workspace is the Schema for the workspaces API





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `cosmo-workspace.github.io/v1alpha1` | | |
| `kind` _string_ | `Workspace` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[WorkspaceSpec](#workspacespec)_ |  |  |  |
| `status` _[WorkspaceStatus](#workspacestatus)_ |  |  |  |


#### WorkspaceSpec



WorkspaceSpec defines the desired state of Workspace



_Appears in:_
- [Workspace](#workspace)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `template` _[TemplateRef](#templateref)_ |  |  | Required: \{\} <br /> |
| `replicas` _integer_ |  |  |  |
| `vars` _object (keys:string, values:string)_ |  |  |  |
| `network` _[NetworkRule](#networkrule) array_ |  |  |  |


#### WorkspaceStatus



WorkspaceStatus has status of Workspace



_Appears in:_
- [Workspace](#workspace)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `instance` _[ObjectRef](#objectref)_ |  |  |  |
| `phase` _string_ |  |  |  |
| `urls` _object (keys:string, values:string)_ |  |  |  |
| `config` _[Config](#config)_ |  |  |  |


