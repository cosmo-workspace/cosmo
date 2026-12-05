package v1alpha1

import (
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func init() {
	SchemeBuilder.Register(&User{}, &UserList{})
}

const (
	// UserPasswordSecretName is a secret name for password secret
	UserPasswordSecretName = "password"
	// UserPasswordSecretDataKeyUserPasswordSecret is a secret data key for hashed password value
	UserPasswordSecretDataKeyUserPasswordSecret = "password"
	// UserPasswordSecretDataKeyUserPasswordSalt is a secret data key for hashed password salt
	UserPasswordSecretDataKeyUserPasswordSalt = "salt"
	// UserPasswordSecretAnnKeyUserPasswordIfDefault is a secret annotation key to notify if password is default
	UserPasswordSecretAnnKeyUserPasswordIfDefault = "cosmo-workspace.github.io/default-password"
)

// NamespaceLabelKeyUserName is a label key on namespace created b User
const NamespaceLabelKeyUserName = "cosmo-workspace.github.io/user"

// UserAddonTemplateAnnKeyDefault is an annotation key on UserAddon Template to notify controller to create the UserAddon for all Users
const UserAddonTemplateAnnKeyDefaultUserAddon = "useraddon.cosmo-workspace.github.io/default"

// Var for user addon
const (
	TemplateVarUser     = "{{USER}}"
	TemplateVarUserName = "{{USER_NAME}}"
)

const UserNamespacePrefix = "cosmo-user-"

func UserNamespace(username string) string {
	return UserNamespacePrefix + username
}

func UserNameByNamespace(namespace string) string {
	if !strings.HasPrefix(namespace, UserNamespacePrefix) {
		return ""
	}
	return strings.TrimPrefix(namespace, UserNamespacePrefix)
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope="Cluster"
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Roles",type=string,JSONPath=`.spec.roles[*].name`
// +kubebuilder:printcolumn:name="AuthType",type=string,JSONPath=`.spec.authType`
// +kubebuilder:printcolumn:name="Namespace",type=string,JSONPath=`.status.namespace.name`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Addons",type=string,JSONPath=`.spec.addons[*].template.name`
// User is a user of COSMO. COSMO creates the namespace `cosmo-user-<name>` for the user, and the UserAddons of the user.
type User struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Spec is the desired state of the User.
	Spec UserSpec `json:"spec,omitempty"`
	// Status is the observed state of the User.
	Status UserStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
// UserList contains a list of User
type UserList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []User `json:"items"`
}

// UserSpec is the desired state of a User.
type UserSpec struct {
	// DisplayName is the name of the user to show in the dashboard.
	DisplayName string `json:"displayName,omitempty"`
	// Roles are the roles of the user. `cosmo-admin` is the administrator of COSMO. A role named `<group>-admin`
	// makes the user an administrator of the group `<group>` in the dashboard. The annotation
	// `cosmo-workspace.github.io/userroles` of a template (role names, or patterns such as `team-*`) limits the
	// template to the users with one of the roles, except for `cosmo-admin`.
	Roles []UserRole `json:"roles,omitempty"`
	// AuthType is how the user logs in: `password-secret` (the default; the password is kept in a Secret in the
	// namespace of the user) or `ldap`.
	AuthType UserAuthType `json:"authType,omitempty"`
	// Addons are the UserAddons of the user. A UserAddon creates the resources of a Template in the namespace of the
	// user, or of a ClusterTemplate. The templates with the label `cosmo-workspace.github.io/type: useraddon` and the
	// annotation `useraddon.cosmo-workspace.github.io/default: "true"` are added to a user when the User is created
	// or updated.
	Addons []UserAddon `json:"addons,omitempty"`
}

// UserStatus is the observed state of a User.
type UserStatus struct {
	// Phase is the phase of the namespace of the user (`Active` or `Terminating`), or `AddonFailed` when a UserAddon
	// cannot be created or updated.
	Phase corev1.NamespacePhase `json:"phase,omitempty"`
	// Namespace is the namespace of the user.
	Namespace ObjectRef `json:"namespace,omitempty"`
	// Addons are the Instances and the ClusterInstances of the UserAddons of the user.
	Addons []ObjectRef `json:"addons,omitempty"`
	// SharedWorkspaces are the Workspaces of other users whose network rules allow the user.
	SharedWorkspaces []ObjectRef `json:"sharedWorkspaces,omitempty"`
}

// UserAddon is a template whose resources are created for a user.
type UserAddon struct {
	// Template is the template of the UserAddon.
	Template UserAddonTemplateRef `json:"template,omitempty"`
	// Vars are the values of the variables of the template. {{USER}} and {{USER_NAME}} (the name of the user)
	// and {{NAMESPACE}} (the namespace of the user) are always set.
	Vars map[string]string `json:"vars,omitempty"`
}

// UserAddonTemplateRef is the template of a UserAddon.
type UserAddonTemplateRef struct {
	// Name is the name of the Template or the ClusterTemplate.
	// +kubebuilder:validation:Required
	Name string `json:"name"`
	// ClusterScoped is true for a ClusterTemplate. When it is false, it is set to true on the create or the update of
	// the User if there is a ClusterTemplate of the name with the label `cosmo-workspace.github.io/type: useraddon`
	// and no Template of the name with the label.
	ClusterScoped bool `json:"clusterScoped,omitempty"`
}

// UserRole is a role of a user.
type UserRole struct {
	// Name is the name of the role, e.g. `cosmo-admin` or `<group>-<role>`.
	Name string `json:"name"`
}

// GetGroupAndRole exclude group and role from UserRole.Name
// if UserRole is `cosmo-admin`, it returns group: cosmo, role: admin
// role is one of the [`admin`]
func (r UserRole) GetGroupAndRole() (group string, role string) {
	v := strings.Split(r.Name, "-")
	if len(v) > 0 {
		group := strings.Join(v[:len(v)-1], "-")
		role := v[len(v)-1]

		if group == "" {
			return r.Name, ""
		}

		return group, role
	}
	return r.Name, ""
}

func (u *User) GetGroupRoleMap() map[string]string {
	groupRoleMap := make(map[string]string)
	for _, v := range u.Spec.Roles {
		group, role := v.GetGroupAndRole()
		groupRoleMap[group] = role
	}
	return groupRoleMap
}

const (
	PrivilegedRoleName  string = "cosmo-admin"
	PrivilegedGroupName string = "cosmo"
	AdminRoleName       string = "admin"
)

var (
	PrivilegedRole = UserRole{Name: PrivilegedRoleName}
)

func HasPrivilegedRole(roles []UserRole) bool {
	for _, role := range roles {
		if role == PrivilegedRole {
			return true
		}
	}
	return false
}

// UserAuthType is how a user logs in.
// +kubebuilder:validation:Enum=password-secret;ldap
type UserAuthType string

const (
	UserAuthTypePasswordSecert UserAuthType = "password-secret"
	UserAuthTypeLDAP           UserAuthType = "ldap"
	// UserAuthTypeOIDC    = "oidc"
	// UserAuthTypeWebhook = "webhook"
)

func (t UserAuthType) IsValid() bool {
	switch t {
	case UserAuthTypePasswordSecert:
		return true
	case UserAuthTypeLDAP:
		return true
	default:
		return false
	}
}

func (t UserAuthType) String() string {
	return string(t)
}
