package v1alpha1

import (
	"fmt"
	"net/url"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func init() {
	SchemeBuilder.Register(&Workspace{}, &WorkspaceList{})
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:shortName=ws
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Template",type=string,JSONPath=`.spec.template.name`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// Workspace is a web IDE environment of a user, in the namespace of the user. It is created from a Template with
// the label `cosmo-workspace.github.io/type: workspace`.
type Workspace struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Spec is the desired state of the Workspace.
	Spec WorkspaceSpec `json:"spec,omitempty"`
	// Status is the observed state of the Workspace.
	Status WorkspaceStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
// WorkspaceList contains a list of Workspace
type WorkspaceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Workspace `json:"items"`
}

// WorkspaceSpec is the desired state of a Workspace.
type WorkspaceSpec struct {
	// Template is the Template to create the workspace from. It must have the label
	// `cosmo-workspace.github.io/type: workspace`.
	// +kubebuilder:validation:Required
	Template TemplateRef `json:"template"`
	// Replicas is the number of the replicas of the Deployment of the workspace. 0 stops the workspace.
	// Defaults to 1.
	Replicas *int64 `json:"replicas,omitempty"`
	// Vars are the values of the variables of the template, from the variable (e.g. {{IMAGE_TAG}}, or IMAGE_TAG
	// without the braces) to the value.
	Vars map[string]string `json:"vars,omitempty"`
	// Network are the rules to open the ports of the workspace. A rule is added for each port of the Service of the
	// template.
	Network []NetworkRule `json:"network,omitempty"`
}

// WorkspaceStatus is the observed state of a Workspace.
type WorkspaceStatus struct {
	// Instance is the Instance that creates the resources of the workspace.
	Instance ObjectRef `json:"instance,omitempty"`
	// Phase is the state of the workspace: `Starting`, `Stopping`, `Stopped`, the status of the Pod
	// (e.g. `Running` or `CrashLoopBackOff`), or `NotRunning` when the Pods cannot be listed.
	Phase string `json:"phase,omitempty"`
	// URLs are the URLs of the network rules.
	URLs map[string]string `json:"urls,omitempty"`
	// Config is the resources of the web IDE in the template, from the annotations of the template.
	Config Config `json:"config,omitempty"`
}

// Config is the resources of the web IDE in a template of a workspace.
type Config struct {
	// DeploymentName is the name of the Deployment of the web IDE in the template.
	DeploymentName string `json:"deploymentName,omitempty"`
	// ServiceName is the name of the Service of the web IDE in the template.
	ServiceName string `json:"serviceName,omitempty"`
	// ServiceMainPortName is the name of the port of the Service for the main URL of the web IDE.
	ServiceMainPortName string `json:"mainServicePortName,omitempty"`
}

const (
	// WorkspaceTemplateAnnKeys are annotation keys for WorkspaceConfig
	WorkspaceTemplateAnnKeyDeploymentName  = "workspace.cosmo-workspace.github.io/deployment"
	WorkspaceTemplateAnnKeyServiceName     = "workspace.cosmo-workspace.github.io/service"
	WorkspaceTemplateAnnKeyServiceMainPort = "workspace.cosmo-workspace.github.io/service-main-port"

	WorkspaceAnnKeyLastStoppedAt = "workspace.cosmo-workspace.github.io/last-stopped-at"
	WorkspaceAnnKeyLastStartedAt = "workspace.cosmo-workspace.github.io/last-started-at"
)

const (
	// TemplateVars are Template variables to set WorkspaceConfig info on resources in the Template
	WorkspaceTemplateVarDeploymentName = "{{WORKSPACE_DEPLOYMENT_NAME}}"
	WorkspaceTemplateVarServiceName    = "{{WORKSPACE_SERVICE_NAME}}"
)

// NetworkRule opens a port of a workspace with a URL.
type NetworkRule struct {
	// Protocol is the protocol of the rule. Only `http` is handled. Defaults to `http`.
	Protocol string `json:"protocol"`
	// PortNumber is the port number of the Service of the workspace.
	PortNumber int32 `json:"portNumber"`
	// CustomHostPrefix replaces {{NETRULE}} in the host name of the URL (by default, the prefix of the host name).
	// When it is empty, `port<portNumber>` is used.
	CustomHostPrefix string `json:"customHostPrefix,omitempty"`
	// HTTPPath is the path of the URL. Defaults to `/`.
	HTTPPath string `json:"httpPath,omitempty"`
	// TargetPortNumber is the port number of the container. When it is not set, portNumber is used.
	TargetPortNumber *int32 `json:"targetPortNumber,omitempty"`
	// Public opens the URL without authentication.
	Public bool `json:"public"`
	// AllowedUsers are the users who can open the URL besides the owner of the workspace.
	AllowedUsers []string `json:"allowedUsers,omitempty"`
}

func HTTPUniqueKey(host, httpPath string) string {
	return fmt.Sprintf("http://%s%s", host, httpPath)
}

func (r *NetworkRule) UniqueKey() string {
	if r.Protocol == "http" {
		return HTTPUniqueKey(r.HostPrefix(), r.HTTPPath)
	}
	return r.HostPrefix()
}

func GetNetworkRuleIndex(rules []NetworkRule, target NetworkRule) int {
	index := -1
	for i, v := range rules {
		if v.UniqueKey() == target.UniqueKey() {
			index = i
		}
	}
	return index
}

func MainRuleKey(cfg Config) string {
	return HTTPUniqueKey(cfg.ServiceMainPortName, "/")
}

func (r *NetworkRule) HostPrefix() string {
	if r.CustomHostPrefix != "" {
		return r.CustomHostPrefix
	}
	return r.portName()
}

func (r *NetworkRule) portName() string {
	return fmt.Sprintf("port%d", r.PortNumber)
}

func (r *NetworkRule) Default() {
	if r.HTTPPath == "" {
		r.HTTPPath = "/"
	}
	if r.Protocol == "" {
		r.Protocol = "http"
	}
}

func (r *NetworkRule) ServicePort() corev1.ServicePort {
	targetPort := r.PortNumber
	if r.TargetPortNumber != nil && *r.TargetPortNumber != 0 {
		targetPort = *r.TargetPortNumber
	}

	return corev1.ServicePort{
		Name:       r.portName(),
		Port:       r.PortNumber,
		Protocol:   corev1.ProtocolTCP,
		TargetPort: intstr.FromInt(int(targetPort)),
	}
}

const (
	DefaultHostBase     = "{{NETRULE}}-{{WORKSPACE}}-{{USER}}"
	URLVarNetRule       = "{{NETRULE}}"
	URLVarWorkspaceName = "{{WORKSPACE}}"
	URLVarUserName      = "{{USER}}"
)

func GenHost(hostbase, domain, hostprefix string, ws Workspace) string {
	host := hostbase
	if host == "" {
		host = DefaultHostBase
	}
	host = strings.ReplaceAll(host, URLVarNetRule, hostprefix)
	host = strings.ReplaceAll(host, URLVarWorkspaceName, ws.GetName())
	userName := UserNameByNamespace(ws.GetNamespace())
	if userName == "" {
		userName = "default"
	}
	host = strings.ReplaceAll(host, URLVarUserName, userName)
	if domain == "" {
		return host
	}
	return fmt.Sprintf("%s.%s", host, domain)
}

func GenURL(protocol, host, path string) string {
	u := url.URL{
		Scheme: protocol,
		Host:   host,
		Path:   path,
	}
	return u.String()
}
