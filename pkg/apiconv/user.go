package apiconv

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
	eventsv1 "k8s.io/api/events/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/utils/ptr"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"github.com/cosmo-workspace/cosmo/pkg/kubeutil"
	dashv1alpha1 "github.com/cosmo-workspace/cosmo/proto/gen/dashboard/v1alpha1"
)

type UserConvertOptions func(c *cosmov1alpha1.User, d *dashv1alpha1.User)

func WithUserRaw() func(c *cosmov1alpha1.User, d *dashv1alpha1.User) {
	return func(c *cosmov1alpha1.User, d *dashv1alpha1.User) {
		d.Raw = ToYAML(c)
	}
}

func WithAddonsRaw(addons []cosmov1alpha1.InstanceObject) func(c *cosmov1alpha1.User, d *dashv1alpha1.User) {
	return func(c *cosmov1alpha1.User, d *dashv1alpha1.User) {
		for _, addon := range addons {
			index := slices.IndexFunc(c.Spec.Addons, func(a cosmov1alpha1.UserAddon) bool {
				return a.Template.Name == addon.GetSpec().Template.Name
			})
			if index > -1 {
				d.Addons[index].Raw = ToYAML(addon)
			}
		}
	}
}

func C2D_Users(users []cosmov1alpha1.User, opts ...UserConvertOptions) []*dashv1alpha1.User {
	ts := make([]*dashv1alpha1.User, len(users))
	for i, v := range users {
		ts[i] = C2D_User(v, opts...)
	}
	return ts
}

func C2D_DeletePolicy(deletePolicy string) *dashv1alpha1.DeletePolicy {
	switch deletePolicy {
	case cosmov1alpha1.ResourceAnnEnumDeletePolicyDelete:
		return ptr.To(dashv1alpha1.DeletePolicy_delete)
	case cosmov1alpha1.ResourceAnnEnumDeletePolicyKeep:
		return ptr.To(dashv1alpha1.DeletePolicy_keep)
	default:
		return nil
	}
}

func D2C_DeletePolicy(deletePolicy *dashv1alpha1.DeletePolicy) string {
	if deletePolicy == nil {
		return ""
	}
	switch *deletePolicy {
	case dashv1alpha1.DeletePolicy_delete:
		return cosmov1alpha1.ResourceAnnEnumDeletePolicyDelete
	case dashv1alpha1.DeletePolicy_keep:
		return cosmov1alpha1.ResourceAnnEnumDeletePolicyKeep
	default:
		return ""
	}
}

func C2D_User(user cosmov1alpha1.User, opts ...UserConvertOptions) *dashv1alpha1.User {
	d := &dashv1alpha1.User{
		Name:         user.Name,
		DisplayName:  user.Spec.DisplayName,
		Roles:        C2S_UserRole(user.Spec.Roles),
		AuthType:     user.Spec.AuthType.String(),
		Addons:       C2D_UserAddons(user.Spec.Addons),
		Status:       string(user.Status.Phase),
		DeletePolicy: C2D_DeletePolicy(kubeutil.GetAnnotation(&user, cosmov1alpha1.ResourceAnnKeyDeletePolicy)),
	}

	for _, opt := range opts {
		opt(&user, d)
	}
	return d
}

func C2S_UserRole(apiRoles []cosmov1alpha1.UserRole) []string {
	roles := make([]string, 0, len(apiRoles))
	for _, v := range apiRoles {
		roles = append(roles, v.Name)
	}
	return roles
}

func S2C_UserRoles(roles []string) []cosmov1alpha1.UserRole {
	apiRoles := make([]cosmov1alpha1.UserRole, 0, len(roles))
	for _, v := range roles {
		apiRoles = append(apiRoles, cosmov1alpha1.UserRole{Name: v})
	}
	return apiRoles
}

func D2C_UserAddons(addons []*dashv1alpha1.UserAddon) []cosmov1alpha1.UserAddon {
	a := make([]cosmov1alpha1.UserAddon, len(addons))
	for i, v := range addons {
		addon := cosmov1alpha1.UserAddon{
			Template: cosmov1alpha1.UserAddonTemplateRef{
				Name:          v.Template,
				ClusterScoped: v.ClusterScoped,
			},
			Vars: v.Vars,
		}
		a[i] = addon
	}
	return a
}

func C2D_UserAddons(addons []cosmov1alpha1.UserAddon) []*dashv1alpha1.UserAddon {
	da := make([]*dashv1alpha1.UserAddon, len(addons))
	for i, v := range addons {
		da[i] = &dashv1alpha1.UserAddon{
			Template:      v.Template.Name,
			ClusterScoped: v.Template.ClusterScoped,
			Vars:          v.Vars,
		}
	}
	return da
}

func S2D_UserAddons(addons []string) ([]*dashv1alpha1.UserAddon, error) {
	// format
	//   TEMPLATE_NAME
	//   TEMPLATE_NAME:KEY1=VAL1,KEY2=VAL2
	// A value can have any characters but ",".
	const format = "the format is TEMPLATE_NAME or TEMPLATE_NAME:KEY=VAL,KEY=VAL"
	rVar := regexp.MustCompile(`^([^=,:\s]+)=([^,]*)$`)

	userAddons := make([]*dashv1alpha1.UserAddon, 0, len(addons))

	for _, addonParm := range addons {
		name, vars, hasVars := strings.Cut(addonParm, ":")
		if len(validation.IsDNS1123Subdomain(name)) > 0 {
			return nil, fmt.Errorf("invalid addon format: %s: %s, where TEMPLATE_NAME is the name of a template", addonParm, format)
		}

		userAddon := &dashv1alpha1.UserAddon{
			Template: name,
		}

		if hasVars {
			addonSplits := strings.Split(vars, ",")
			userAddon.Vars = make(map[string]string, len(addonSplits))

			for _, k_v := range addonSplits {
				kv := rVar.FindStringSubmatch(k_v)
				if len(kv) != 3 {
					return nil, fmt.Errorf("invalid addon vars format: %s: %s", addonParm, format)
				}
				_, ok := userAddon.Vars[kv[1]]
				if ok {
					return nil, fmt.Errorf("duplicate addon vars: %s", kv[1])
				}
				userAddon.Vars[kv[1]] = kv[2]
			}
		}
		userAddons = append(userAddons, userAddon)
	}
	return userAddons, nil
}

func D2S_UserAddons(addons []*dashv1alpha1.UserAddon) []string {
	s := make([]string, len(addons))
	for i, addon := range addons {
		t := addon.Template
		kv := make([]string, 0, len(addon.Vars))
		for k, v := range addon.Vars {
			kv = append(kv, fmt.Sprintf("%s=%s", k, v))
		}
		sort.Strings(kv)
		if len(kv) > 0 {
			t = fmt.Sprintf("%s:%s", t, strings.Join(kv, ","))
		}
		s[i] = t
	}
	return s
}

func K2D_Events(events []eventsv1.Event) []*dashv1alpha1.Event {
	es := make([]*dashv1alpha1.Event, len(events))
	for i, v := range events {
		first, last := EventObservedTime(v)

		userName := kubeutil.GetAnnotation(&v, cosmov1alpha1.EventAnnKeyUserName)
		if userName == "" {
			userName = cosmov1alpha1.UserNameByNamespace(v.Namespace)
		}

		var wsName *string
		if instName := kubeutil.GetAnnotation(&v, cosmov1alpha1.EventAnnKeyInstanceName); instName != "" {
			wsName = &instName
		}

		e := &dashv1alpha1.Event{
			Id:        v.Name,
			User:      userName,
			EventTime: timestamppb.New(first),
			Reason:    v.Reason,
			Note:      v.Note,
			Type:      v.Type,
			Regarding: &dashv1alpha1.ObjectReference{
				ApiVersion: v.Regarding.APIVersion,
				Kind:       v.Regarding.Kind,
				Name:       v.Regarding.Name,
				Namespace:  v.Regarding.Namespace,
			},
			ReportingController: v.ReportingController,
			RegardingWorkspace:  wsName,
			Series: &dashv1alpha1.EventSeries{
				Count:            EventCount(v),
				LastObservedTime: timestamppb.New(last),
			},
		}
		es[i] = e
	}
	return es
}

func EventCount(v eventsv1.Event) int32 {
	if v.Series != nil {
		return v.Series.Count
	} else {
		return v.DeprecatedCount
	}
}

func EventObservedTime(v eventsv1.Event) (first time.Time, last time.Time) {
	if v.EventTime.Year() != 1 {
		first = v.EventTime.Time
	} else {
		first = v.DeprecatedFirstTimestamp.Time
	}
	if v.Series != nil {
		last = v.Series.LastObservedTime.Time
	} else {
		last = v.DeprecatedLastTimestamp.Time
	}
	if last.Before(first) {
		return first, first
	}
	return first, last
}
