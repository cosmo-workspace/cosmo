package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	// LabelKeyInstanceName is a instance name label on the each child resources associated with the instance
	LabelKeyInstanceName = "cosmo-workspace.github.io/instance"
	// LabelKeyTemplateName is a template name label on the resources created by instance
	LabelKeyTemplateName = "cosmo-workspace.github.io/template"

	// ResourceAnnKeyDeletePolicy is a annotation key on the resources created by instance controller to specify delete policy
	ResourceAnnKeyDeletePolicy = "cosmo-workspace.github.io/delete-policy"
	// ResourceAnnEnumDeletePolicyDelete is delete policy, which controller do garbage collenction and attach owner references (default)
	ResourceAnnEnumDeletePolicyDelete = "delete"
	// ResourceAnnEnumDeletePolicyKeep is keep policy, which controller do not do garbage collenction and do not attach owner references
	ResourceAnnEnumDeletePolicyKeep = "keep"
)

func init() {
	SchemeBuilder.Register(&Instance{}, &InstanceList{})
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:shortName=inst
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Template",type=string,JSONPath=`.spec.template.name`
// +kubebuilder:printcolumn:name="AppliedResources",type=string,JSONPath=`.status.lastAppliedObjectsCount`
// Instance creates the resources of a Template in its namespace, and keeps them up to date with the Template.
type Instance struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Spec is the desired state of the Instance.
	Spec InstanceSpec `json:"spec,omitempty"`
	// Status is the observed state of the Instance.
	Status InstanceStatus `json:"status,omitempty"`
}

func (i *Instance) GetSpec() *InstanceSpec {
	return &i.Spec
}

func (i *Instance) GetStatus() *InstanceStatus {
	return &i.Status
}

func (i *Instance) GetScope() meta.RESTScope {
	return meta.RESTScopeNamespace
}

// +kubebuilder:object:root=true
// InstanceList contains a list of Instance
type InstanceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Instance `json:"items"`
}

func (l *InstanceList) InstanceObjects() []InstanceObject {
	i := make([]InstanceObject, 0, len(l.Items))
	for _, v := range l.Items {
		i = append(i, v.DeepCopy())
	}
	return i
}

// InstanceSpec is the desired state of an Instance or a ClusterInstance.
type InstanceSpec struct {
	// Template is the template to create the resources from: a Template for an Instance, a ClusterTemplate for a
	// ClusterInstance.
	// +kubebuilder:validation:Required
	Template TemplateRef `json:"template"`
	// Vars are the values of the variables of the template, from the variable (e.g. {{IMAGE_TAG}}, or IMAGE_TAG
	// without the braces) to the value.
	Vars map[string]string `json:"vars,omitempty"`
	// Override changes the resources created from the template.
	Override OverrideSpec `json:"override,omitempty"`
}

// TemplateRef is a reference to a template.
type TemplateRef struct {
	// Name is the name of the template.
	// +kubebuilder:validation:Required
	Name string `json:"name"`
}

// OverrideSpec is the changes to the resources created from a template.
type OverrideSpec struct {
	// PatchesJson6902 are JSON patches (RFC 6902) to apply to the resources.
	PatchesJson6902 []Json6902 `json:"patchesJson6902,omitempty"`
}

// Json6902 is a JSON patch (RFC 6902) to a resource.
type Json6902 struct {
	// Target is the resource to patch, chosen by its apiVersion, kind and name. The name can be the one in the
	// template, without the name of the instance as the prefix.
	Target ObjectRef `json:"target"`
	// Patch is the JSON array of the operations,
	// e.g. [{"op": "replace", "path": "/spec/type", "value": "LoadBalancer"}].
	Patch string `json:"patch,omitempty"`
}

// InstanceStatus is the observed state of an Instance or a ClusterInstance.
type InstanceStatus struct {
	// TemplateName is the name of the template of the last update of the resources.
	TemplateName string `json:"templateName,omitempty"`
	// TemplateResourceVersion is the resourceVersion of the template. It is updated when the template changes,
	// which makes the instance update the resources.
	TemplateResourceVersion string `json:"templateResourceVersion,omitempty"`
	// LastApplied are the resources applied in the last update. When an update has no errors, a resource that is
	// no longer in the template is deleted, unless the resource or the instance has the annotation
	// `cosmo-workspace.github.io/delete-policy: keep`.
	LastApplied []ObjectRef `json:"lastApplied,omitempty"`
	// LastAppliedObjectsCount is the number of the resources in lastApplied.
	LastAppliedObjectsCount int `json:"lastAppliedObjectsCount,omitempty"`
	// TemplateObjectsCount is the number of the resources in the template.
	TemplateObjectsCount int `json:"templateObjectsCount,omitempty"`
}

// ObjectRef is a reference to a resource.
type ObjectRef struct {
	corev1.ObjectReference `json:",inline"`
	// CreationTimestamp is the time when the resource was created.
	CreationTimestamp *metav1.Time `json:"creationTimestamp,omitempty"`
}

func (r *ObjectRef) SetName(name string) {
	r.Name = name
}

func (r *ObjectRef) SetGroupVersionKind(gvk schema.GroupVersionKind) {
	r.APIVersion = gvk.GroupVersion().String()
	r.Kind = gvk.Kind
}

func (r ObjectRef) GroupVersionKind() schema.GroupVersionKind {
	gv, err := schema.ParseGroupVersion(r.APIVersion)
	if err != nil {
		return schema.GroupVersionKind{}
	}
	gvk := gv.WithKind(r.Kind)
	return gvk
}

func (r ObjectRef) GetName() string {
	return r.Name
}
