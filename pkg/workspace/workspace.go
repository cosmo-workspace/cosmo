package workspace

import (
	"encoding/json"
	"errors"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"github.com/cosmo-workspace/cosmo/pkg/instance"
	"github.com/cosmo-workspace/cosmo/pkg/kubeutil"
	"github.com/cosmo-workspace/cosmo/pkg/template"
)

func JSONPatch(op, path string, value any) (string, error) {
	v, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("failed to marshal json patch value")
	}
	return fmt.Sprintf(`[{"op": "%s","path": "%s","value": %s}]`, op, path, string(v)), nil
}

func PatchWorkspaceInstanceAsDesired(inst *cosmov1alpha1.Instance, ws *cosmov1alpha1.Workspace, scheme *runtime.Scheme) error {
	svcTargetRef := cosmov1alpha1.ObjectRef{}
	svcTargetRef.SetName(ws.Status.Config.ServiceName)
	svcTargetRef.SetGroupVersionKind(kubeutil.ServiceGVK)

	svcPorts := svcPorts(ws.Spec.Network)
	svcPortsPatch, err := JSONPatch("replace", "/spec/ports", svcPorts)
	if err != nil {
		return err
	}

	inst.Spec = cosmov1alpha1.InstanceSpec{
		Template: ws.Spec.Template,
		Vars:     varsWithWorkspaceDefault(ws),
		Override: cosmov1alpha1.OverrideSpec{
			PatchesJson6902: []cosmov1alpha1.Json6902{
				{
					Target: svcTargetRef,
					Patch:  svcPortsPatch,
				},
			},
		},
	}

	if ws.Spec.Replicas != nil {
		scaleTargetRef := cosmov1alpha1.ObjectRef{}
		scaleTargetRef.SetName(ws.Status.Config.DeploymentName)
		scaleTargetRef.SetGroupVersionKind(kubeutil.DeploymentGVK)

		scalePatch, err := JSONPatch("replace", "/spec/replicas", ws.Spec.Replicas)
		if err != nil {
			return err
		}

		inst.Spec.Override.PatchesJson6902 = append(inst.Spec.Override.PatchesJson6902, cosmov1alpha1.Json6902{
			Target: scaleTargetRef,
			Patch:  scalePatch,
		})
	}

	if policy := kubeutil.GetAnnotation(ws, cosmov1alpha1.ResourceAnnKeyDeletePolicy); policy != "" {
		kubeutil.SetAnnotation(inst, cosmov1alpha1.ResourceAnnKeyDeletePolicy, policy)
	}

	if err := cosmov1alpha1.SetOwnerReferenceIfNotKeepPolicy(ws, inst, scheme); err != nil {
		return fmt.Errorf("failed to set owner reference: %w", err)
	}

	return nil
}

func svcPorts(netRules []cosmov1alpha1.NetworkRule) []corev1.ServicePort {
	ports := make([]corev1.ServicePort, 0, len(netRules))
	portMap := make(map[int32]corev1.ServicePort, len(netRules))

	for _, netRule := range netRules {
		port := netRule.ServicePort()
		if _, ok := portMap[port.Port]; ok {
			continue
		}
		portMap[port.Port] = port
		ports = append(ports, port)
	}
	return ports
}

// ReservedVars are the vars which COSMO sets in the vars of the Instance of a Workspace. They cannot be set in the vars
// of a Workspace. The vars replaced before the vars of the Instance, e.g. {{INSTANCE}}, are not in the list, because
// the vars of a Workspace cannot override them.
var ReservedVars = []string{
	cosmov1alpha1.URLVarWorkspaceName,
	cosmov1alpha1.URLVarUserName,
	cosmov1alpha1.WorkspaceTemplateVarDeploymentName,
	cosmov1alpha1.WorkspaceTemplateVarServiceName,
}

// ValidateVars returns an error when the vars of the Workspace set a reserved var or set a var twice, or when the value
// of a var changes the structure of the template. It builds the template with the vars in the same way as the
// controller, but returns only the errors of the vars.
func ValidateVars(ws *cosmov1alpha1.Workspace, tmpl *cosmov1alpha1.Template) error {
	if err := template.ValidateVarNames(ws.Spec.Vars, ReservedVars, tmpl.Spec.RequiredVars); err != nil {
		return err
	}
	cfg, err := ConfigFromTemplateAnnotations(tmpl)
	if err != nil {
		// the webhook of Workspace reports it
		return nil
	}
	w := ws.DeepCopy()
	w.Status.Config = cfg

	inst := &cosmov1alpha1.Instance{}
	inst.SetName(ws.GetName())
	inst.SetNamespace(ws.GetNamespace())
	inst.Spec = cosmov1alpha1.InstanceSpec{
		Template: ws.Spec.Template,
		Vars:     varsWithWorkspaceDefault(w),
	}
	instance.Mutate(inst, tmpl)
	if _, err := template.BuildObjects(tmpl.Spec, inst, "example.com"); errors.Is(err, template.ErrVarChangesStructure) {
		return err
	}
	return nil
}

func varsWithWorkspaceDefault(ws *cosmov1alpha1.Workspace) map[string]string {
	user := cosmov1alpha1.UserNameByNamespace(ws.GetNamespace())

	// the vars set by COSMO always win over the vars of the Workspace
	vars := template.WithoutReservedVars(ws.Spec.Vars, ReservedVars)
	// urlvar
	vars[cosmov1alpha1.URLVarWorkspaceName] = ws.GetName()
	vars[cosmov1alpha1.URLVarUserName] = user

	// workspace config
	vars[cosmov1alpha1.WorkspaceTemplateVarDeploymentName] = ws.Status.Config.DeploymentName
	vars[cosmov1alpha1.WorkspaceTemplateVarServiceName] = ws.Status.Config.ServiceName

	return vars
}
