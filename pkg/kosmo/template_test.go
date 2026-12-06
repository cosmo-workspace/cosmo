package kosmo

import (
	"context"
	"reflect"
	"testing"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"github.com/google/go-cmp/cmp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func Test_isAllowedToUseTemplate(t *testing.T) {
	type args struct {
		tmpl cosmov1alpha1.TemplateObject
		user *cosmov1alpha1.User
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "no annotations, all roles are allowed",
			args: args{
				tmpl: &cosmov1alpha1.Template{
					ObjectMeta: metav1.ObjectMeta{
						Name: "hogwarts-common",
					},
				},
				user: &cosmov1alpha1.User{
					Spec: cosmov1alpha1.UserSpec{
						Roles: []cosmov1alpha1.UserRole{
							{Name: "gryffindor-developer"},
						},
					},
				},
			},
			want: true,
		},
		{
			name: "forbidden if role is not matched to allowed role",
			args: args{
				tmpl: &cosmov1alpha1.Template{
					ObjectMeta: metav1.ObjectMeta{
						Name: "sword-of-gryffindor",
						Annotations: map[string]string{
							cosmov1alpha1.TemplateAnnKeyUserRoles: "gryffindor",
						},
					},
				},
				user: &cosmov1alpha1.User{
					Spec: cosmov1alpha1.UserSpec{
						Roles: []cosmov1alpha1.UserRole{
							{Name: "slytherin"},
						},
					},
				},
			},
			want: false,
		},
		{
			name: "allowed if wildcard match for allowed role",
			args: args{
				tmpl: &cosmov1alpha1.Template{
					ObjectMeta: metav1.ObjectMeta{
						Name: "sword-of-gryffindor",
						Annotations: map[string]string{
							cosmov1alpha1.TemplateAnnKeyUserRoles: "gryffindor-*",
						},
					},
				},
				user: &cosmov1alpha1.User{
					Spec: cosmov1alpha1.UserSpec{
						Roles: []cosmov1alpha1.UserRole{
							{Name: "gryffindor-developer"},
						},
					},
				},
			},
			want: true,
		},
		{
			name: "forbidden if wildcard match for forbidden role",
			args: args{
				tmpl: &cosmov1alpha1.Template{
					ObjectMeta: metav1.ObjectMeta{
						Name: "sword-of-gryffindor",
						Annotations: map[string]string{
							cosmov1alpha1.TemplateAnnKeyUserRoles: "sly*",
						},
					},
				},
				user: &cosmov1alpha1.User{
					Spec: cosmov1alpha1.UserSpec{
						Roles: []cosmov1alpha1.UserRole{
							{Name: "slytherin"},
						},
					},
				},
			},
			want: true,
		},
		{
			name: "forbidden if allowed role wildcard not match",
			args: args{
				tmpl: &cosmov1alpha1.Template{
					ObjectMeta: metav1.ObjectMeta{
						Name: "sword-of-gryffindor",
						Annotations: map[string]string{
							cosmov1alpha1.TemplateAnnKeyUserRoles: "gryffindor-*",
						},
					},
				},
				user: &cosmov1alpha1.User{
					Spec: cosmov1alpha1.UserSpec{
						Roles: []cosmov1alpha1.UserRole{
							{Name: "gryffindor"},
						},
					},
				},
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsAllowedToUseTemplate(context.TODO(), tt.args.user, tt.args.tmpl); got != tt.want {
				t.Errorf("isAllowedToUseTemplate() = %v, want %v", got, tt.want)
			}
		})
	}
}

// spaces around the roles and empty roles in the annotation are ignored
func Test_isAllowedToUseTemplateWithSpaces(t *testing.T) {
	tmpl := func(userroles string) cosmov1alpha1.TemplateObject {
		return &cosmov1alpha1.Template{ObjectMeta: metav1.ObjectMeta{
			Name:        "t",
			Annotations: map[string]string{cosmov1alpha1.TemplateAnnKeyUserRoles: userroles},
		}}
	}
	user := func(role string) *cosmov1alpha1.User {
		return &cosmov1alpha1.User{Spec: cosmov1alpha1.UserSpec{Roles: []cosmov1alpha1.UserRole{{Name: role}}}}
	}
	tests := []struct {
		name      string
		userroles string
		role      string
		want      bool
	}{
		{"a space after a comma", "team-a, team-b", "team-b", true},
		{"spaces around a pattern", " team-* ", "team-b", true},
		{"an empty role", "team-a,,", "team-a", true},
		{"an empty role does not match", "team-a,", "team-b", false},
		{"only empty roles", " , ", "team-b", false},
		{"only empty roles, cosmo-admin", " , ", "cosmo-admin", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsAllowedToUseTemplate(context.TODO(), user(tt.role), tmpl(tt.userroles)); got != tt.want {
				t.Errorf("IsAllowedToUseTemplate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_filterTemplates(t *testing.T) {
	type args struct {
		tmpls []cosmov1alpha1.TemplateObject
		user  *cosmov1alpha1.User
	}
	tests := []struct {
		name string
		args args
		want []cosmov1alpha1.TemplateObject
	}{
		{
			name: "filter",
			args: args{
				tmpls: []cosmov1alpha1.TemplateObject{
					&cosmov1alpha1.Template{
						ObjectMeta: metav1.ObjectMeta{
							Name:        "hogwarts-common",
							Annotations: map[string]string{},
						},
					},
					&cosmov1alpha1.Template{
						ObjectMeta: metav1.ObjectMeta{
							Name: "sword-of-gryffindor",
							Annotations: map[string]string{
								cosmov1alpha1.TemplateAnnKeyUserRoles: "gryffindor-*",
							},
						},
					},
					&cosmov1alpha1.Template{
						ObjectMeta: metav1.ObjectMeta{
							Name: "serpent-of-slytherin",
							Annotations: map[string]string{
								cosmov1alpha1.TemplateAnnKeyUserRoles: "slytherin",
							},
						},
					},
				},
				user: &cosmov1alpha1.User{
					Spec: cosmov1alpha1.UserSpec{
						Roles: []cosmov1alpha1.UserRole{
							{Name: "gryffindor-developer"},
						},
					},
				},
			},
			want: []cosmov1alpha1.TemplateObject{
				&cosmov1alpha1.Template{
					ObjectMeta: metav1.ObjectMeta{
						Name:        "hogwarts-common",
						Annotations: map[string]string{},
					},
				},
				&cosmov1alpha1.Template{
					ObjectMeta: metav1.ObjectMeta{
						Name: "sword-of-gryffindor",
						Annotations: map[string]string{
							cosmov1alpha1.TemplateAnnKeyUserRoles: "gryffindor-*",
						},
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FilterTemplates(context.TODO(), tt.args.tmpls, tt.args.user); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("filterTemplates() = %v, want %v", got, tt.want)
				t.Error(cmp.Diff(got, tt.want))
			}
		})
	}
}

func Test_findAddonTemplate(t *testing.T) {
	tmpl := &cosmov1alpha1.Template{ObjectMeta: metav1.ObjectMeta{Name: "addon"}}
	ctmpl := &cosmov1alpha1.ClusterTemplate{ObjectMeta: metav1.ObjectMeta{Name: "addon"}}
	other := &cosmov1alpha1.ClusterTemplate{ObjectMeta: metav1.ObjectMeta{Name: "other"}}
	tests := []struct {
		name  string
		tmpls []cosmov1alpha1.TemplateObject
		ref   cosmov1alpha1.UserAddonTemplateRef
		want  cosmov1alpha1.TemplateObject
	}{
		{name: "a Template before a ClusterTemplate", tmpls: []cosmov1alpha1.TemplateObject{tmpl, ctmpl}, ref: cosmov1alpha1.UserAddonTemplateRef{Name: "addon"}, want: tmpl},
		{name: "clusterScoped", tmpls: []cosmov1alpha1.TemplateObject{tmpl, ctmpl}, ref: cosmov1alpha1.UserAddonTemplateRef{Name: "addon", ClusterScoped: true}, want: ctmpl},
		{name: "only a ClusterTemplate", tmpls: []cosmov1alpha1.TemplateObject{other, ctmpl}, ref: cosmov1alpha1.UserAddonTemplateRef{Name: "addon"}, want: ctmpl},
		{name: "clusterScoped but only a Template", tmpls: []cosmov1alpha1.TemplateObject{tmpl}, ref: cosmov1alpha1.UserAddonTemplateRef{Name: "addon", ClusterScoped: true}, want: nil},
		{name: "not found", tmpls: []cosmov1alpha1.TemplateObject{other}, ref: cosmov1alpha1.UserAddonTemplateRef{Name: "addon"}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findAddonTemplate(tt.tmpls, cosmov1alpha1.UserAddon{Template: tt.ref})
			if got != tt.want {
				t.Errorf("findAddonTemplate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_changedAddons(t *testing.T) {
	tmpl := &cosmov1alpha1.Template{ObjectMeta: metav1.ObjectMeta{Name: "addon"}}
	ctmpl := &cosmov1alpha1.ClusterTemplate{ObjectMeta: metav1.ObjectMeta{Name: "caddon"}}
	// a ClusterTemplate of the same name as the Template
	ctmplSameName := &cosmov1alpha1.ClusterTemplate{ObjectMeta: metav1.ObjectMeta{Name: "addon"}}
	tmpls := []cosmov1alpha1.TemplateObject{tmpl, ctmpl, ctmplSameName}
	ref := func(name string, clusterScoped bool) cosmov1alpha1.UserAddonTemplateRef {
		return cosmov1alpha1.UserAddonTemplateRef{Name: name, ClusterScoped: clusterScoped}
	}
	vars := map[string]string{"X": "1"}
	// the addons of the stored user, with the scope set by the webhook
	stored := []cosmov1alpha1.UserAddon{{Template: ref("addon", false), Vars: vars}, {Template: ref("caddon", true), Vars: vars}}

	tests := []struct {
		name   string
		addons []cosmov1alpha1.UserAddon
		want   []addonWithTemplate
	}{
		{
			name:   "unchanged addons of a request without the scope (e.g. from cosmoctl)",
			addons: []cosmov1alpha1.UserAddon{{Template: ref("addon", false), Vars: vars}, {Template: ref("caddon", false), Vars: vars}},
			want:   nil,
		},
		{
			name:   "changed vars of a ClusterTemplate addon without the scope",
			addons: []cosmov1alpha1.UserAddon{{Template: ref("caddon", false), Vars: map[string]string{"X": "2"}}},
			want:   []addonWithTemplate{{addon: cosmov1alpha1.UserAddon{Template: ref("caddon", true), Vars: map[string]string{"X": "2"}}, tmpl: ctmpl}},
		},
		{
			name:   "changed vars of an addon without the scope, with a Template and a ClusterTemplate of the name",
			addons: []cosmov1alpha1.UserAddon{{Template: ref("addon", false), Vars: map[string]string{"X": "2"}}},
			want:   []addonWithTemplate{{addon: cosmov1alpha1.UserAddon{Template: ref("addon", false), Vars: map[string]string{"X": "2"}}, tmpl: tmpl}},
		},
		{
			name:   "the scope changes with the same vars",
			addons: []cosmov1alpha1.UserAddon{{Template: ref("addon", true), Vars: vars}},
			want:   []addonWithTemplate{{addon: cosmov1alpha1.UserAddon{Template: ref("addon", true), Vars: vars}, tmpl: ctmplSameName}},
		},
		{
			name:   "an addon without its template",
			addons: []cosmov1alpha1.UserAddon{{Template: ref("none", false), Vars: vars}},
			want:   nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := changedAddons(tmpls, tt.addons, stored); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("changedAddons() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_hasRequiredAddons(t *testing.T) {
	tmpl := func(requiredAddons string) cosmov1alpha1.TemplateObject {
		tm := &cosmov1alpha1.Template{ObjectMeta: metav1.ObjectMeta{Name: "t"}}
		if requiredAddons != "" {
			tm.Annotations = map[string]string{cosmov1alpha1.TemplateAnnKeyRequiredAddons: requiredAddons}
		}
		return tm
	}
	user := func(addons ...string) *cosmov1alpha1.User {
		u := &cosmov1alpha1.User{}
		for _, a := range addons {
			u.Spec.Addons = append(u.Spec.Addons, cosmov1alpha1.UserAddon{Template: cosmov1alpha1.UserAddonTemplateRef{Name: a}})
		}
		return u
	}
	tests := []struct {
		name string
		tmpl cosmov1alpha1.TemplateObject
		user *cosmov1alpha1.User
		want bool
	}{
		{"no annotation", tmpl(""), user(), true},
		{"the required addon", tmpl("a"), user("a"), true},
		{"without the required addon", tmpl("a"), user("b"), false},
		{"all of the required addons", tmpl("a,b"), user("b", "c", "a"), true},
		{"only one of the required addons", tmpl("a,b"), user("a"), false},
		{"only the other of the required addons", tmpl("a,b"), user("b"), false},
		{"no addons", tmpl("a,b"), user(), false},
		{"spaces around the names", tmpl("a, b "), user("a", "b"), true},
		{"spaces around the names, only one of them", tmpl("a, b"), user("a"), false},
		{"an empty name", tmpl("a,"), user("a"), true},
		{"only empty names", tmpl(" , "), user(), false},
		{"only empty names, with addons", tmpl(" , "), user("a"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasRequiredAddons(context.Background(), tt.user, tt.tmpl); got != tt.want {
				t.Errorf("HasRequiredAddons() = %v, want %v", got, tt.want)
			}
		})
	}
}
