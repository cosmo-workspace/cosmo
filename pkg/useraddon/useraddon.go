package useraddon

import (
	"errors"
	"fmt"
	"slices"

	"k8s.io/apimachinery/pkg/api/equality"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"github.com/cosmo-workspace/cosmo/pkg/instance"
	"github.com/cosmo-workspace/cosmo/pkg/kubeutil"
	"github.com/cosmo-workspace/cosmo/pkg/template"
)

func EmptyTemplateObject(addon cosmov1alpha1.UserAddon) cosmov1alpha1.TemplateObject {
	if addon.Template.Name == "" {
		return nil
	}
	if addon.Template.ClusterScoped {
		return &cosmov1alpha1.ClusterTemplate{ObjectMeta: v1.ObjectMeta{Name: addon.Template.Name}}
	}
	return &cosmov1alpha1.Template{ObjectMeta: v1.ObjectMeta{Name: addon.Template.Name}}
}

func EmptyInstanceObject(addon cosmov1alpha1.UserAddon, username string) cosmov1alpha1.InstanceObject {
	if addon.Template.Name == "" {
		return nil
	}

	if addon.Template.ClusterScoped {
		return &cosmov1alpha1.ClusterInstance{
			ObjectMeta: v1.ObjectMeta{
				Name: InstanceName(addon.Template.Name, username),
			},
		}
	}
	return &cosmov1alpha1.Instance{
		ObjectMeta: v1.ObjectMeta{
			Name:      InstanceName(addon.Template.Name, ""),
			Namespace: cosmov1alpha1.UserNamespace(username),
		},
	}
}

func InstanceName(addonTmplName, userName string) (name string) {
	if userName != "" {
		name = fmt.Sprintf("useraddon-%s-%s", userName, addonTmplName)
	} else {
		name = fmt.Sprintf("useraddon-%s", addonTmplName)
	}

	// truncate name
	if len(name) > validation.DNS1123LabelMaxLength {
		return name[:validation.DNS1123LabelMaxLength]
	}
	return name
}

// ReservedVars are the vars which COSMO sets in the vars of the Instance of a UserAddon. They cannot be set in the vars
// of a UserAddon. {{NAMESPACE}} is set in the vars for a ClusterInstance, which has no namespace.
var ReservedVars = []string{
	template.DefaultVarsNamespace,
	cosmov1alpha1.TemplateVarUser,
	cosmov1alpha1.TemplateVarUserName,
}

// ValidateVars returns an error when the vars of the UserAddon set a reserved var or set a var twice, or when the value
// of a var changes the structure of the template. It builds the template with the vars in the same way as the
// controller, but returns only the errors of the vars.
func ValidateVars(addon cosmov1alpha1.UserAddon, username string, tmpl cosmov1alpha1.TemplateObject) error {
	if err := template.ValidateVarNames(addon.Vars, ReservedVars, tmpl.GetSpec().RequiredVars); err != nil {
		return err
	}
	inst := EmptyInstanceObject(addon, username)
	if inst == nil {
		return nil
	}
	inst.GetSpec().Template = cosmov1alpha1.TemplateRef{Name: tmpl.GetName()}
	inst.GetSpec().Vars = instanceVars(addon, username)
	instance.Mutate(inst, tmpl)
	if _, err := template.BuildObjects(*tmpl.GetSpec(), inst, "example.com"); errors.Is(err, template.ErrVarChangesStructure) {
		return err
	}
	return nil
}

// instanceVars returns the vars of the Instance of the UserAddon. The vars set by COSMO always win over the vars of
// the UserAddon.
func instanceVars(addon cosmov1alpha1.UserAddon, username string) map[string]string {
	vars := template.WithoutReservedVars(addon.Vars, ReservedVars)
	vars[template.DefaultVarsNamespace] = cosmov1alpha1.UserNamespace(username)
	vars[cosmov1alpha1.TemplateVarUser] = username
	vars[cosmov1alpha1.TemplateVarUserName] = username
	return vars
}

// VarsChanged returns true when oldAddons has no UserAddon of the same template (and scope) with the same vars as addon.
func VarsChanged(addon cosmov1alpha1.UserAddon, oldAddons []cosmov1alpha1.UserAddon) bool {
	return !slices.ContainsFunc(oldAddons, func(o cosmov1alpha1.UserAddon) bool {
		return o.Template == addon.Template && equality.Semantic.DeepEqual(o.Vars, addon.Vars)
	})
}

func PatchUserAddonInstanceAsDesired(inst cosmov1alpha1.InstanceObject, addon cosmov1alpha1.UserAddon, user cosmov1alpha1.User, scheme *runtime.Scheme) error {

	// set label
	label := inst.GetLabels()
	if label == nil {
		label = make(map[string]string)
	}
	label[cosmov1alpha1.TemplateLabelKeyType] = cosmov1alpha1.TemplateLabelEnumTypeUserAddon
	inst.SetLabels(label)

	// set template name
	inst.GetSpec().Template = cosmov1alpha1.TemplateRef{Name: EmptyTemplateObject(addon).GetName()}

	inst.GetSpec().Vars = instanceVars(addon, user.Name)

	if err := cosmov1alpha1.SetOwnerReferenceIfNotKeepPolicy(&user, inst, scheme); err != nil {
		return fmt.Errorf("failed to set owner reference: %w", err)
	}

	if policy := kubeutil.GetAnnotation(&user, cosmov1alpha1.ResourceAnnKeyDeletePolicy); policy != "" {
		kubeutil.SetAnnotation(inst, cosmov1alpha1.ResourceAnnKeyDeletePolicy, policy)
	}

	return nil
}
