package v1alpha1

import (
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	// TemplateLabelKeyType is a label key of additional type infomartion on Template
	TemplateLabelKeyType           = "cosmo-workspace.github.io/type"
	TemplateLabelEnumTypeWorkspace = "workspace"
	TemplateLabelEnumTypeUserAddon = "useraddon"

	// TemplateAnnKeyDisableNamePrefix is an annotation key on Template to notify controller not to add name prefix
	TemplateAnnKeyDisableNamePrefix = "cosmo-workspace.github.io/disable-nameprefix"
	// TemplateAnnKeyUserRoles is an annotation key on Template for specific UserRoles
	TemplateAnnKeyUserRoles = "cosmo-workspace.github.io/userroles"
	// TemplateAnnKeyRequiredAddons is a annotation key for Template which requires useraddons
	TemplateAnnKeyRequiredAddons = "cosmo-workspace.github.io/required-useraddons"
)

func init() {
	SchemeBuilder.Register(&Template{}, &TemplateList{})
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope="Cluster",shortName=tmpl
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Type",type=string,JSONPath=`.metadata.labels.cosmo-workspace\.github\.io/type`
// Template is a template of namespaced resources. An Instance, a Workspace or a namespaced UserAddon creates
// the resources from it.
type Template struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Spec is the content of the template.
	Spec TemplateSpec `json:"spec,omitempty"`
}

func (t *Template) GetSpec() *TemplateSpec {
	return &t.Spec
}

// +kubebuilder:object:root=true
// TemplateList contains a list of Template
type TemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Template `json:"items"`
}

// TemplateSpec is the content of a Template or a ClusterTemplate.
type TemplateSpec struct {
	// Description is the description of the template, shown in the dashboard.
	Description string `json:"description,omitempty"`
	// RequiredVars are the variables in rawYaml whose values an Instance gives in its spec.vars.
	RequiredVars []RequiredVarSpec `json:"requiredVars,omitempty"`
	// RawYaml is the manifests of the resources, as YAML documents separated by `---`.
	// The variables in it, such as {{INSTANCE}} and the ones in RequiredVars, are replaced with their values
	// before the resources are created.
	RawYaml string `json:"rawYaml,omitempty"`
}

// RequiredVarSpec is a variable in a template whose value an Instance gives.
type RequiredVarSpec struct {
	// Var is the variable as written in the template, e.g. {{IMAGE_TAG}} (or IMAGE_TAG without the braces).
	Var string `json:"var"`
	// Default is the value used when the Instance does not give one. Without a default, the Instance must give it.
	Default string `json:"default,omitempty"`
}

func (t *Template) GetScope() meta.RESTScope {
	return meta.RESTScopeNamespace
}
