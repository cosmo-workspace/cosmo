package webhooks

import (
	"context"
	"testing"
	"time"

	. "github.com/cosmo-workspace/cosmo/pkg/kubeutil/test/gomega"
	. "github.com/cosmo-workspace/cosmo/pkg/snap"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
)

var _ = Describe("User webhook", func() {
	normalUserAddon := cosmov1alpha1.Template{
		ObjectMeta: metav1.ObjectMeta{
			Name: "normal-user-addon-test",
			Labels: map[string]string{
				cosmov1alpha1.TemplateLabelKeyType: cosmov1alpha1.TemplateLabelEnumTypeUserAddon,
			},
		},
	}

	defaultUserAddon := cosmov1alpha1.Template{
		ObjectMeta: metav1.ObjectMeta{
			Name: "default-user-addon-test",
			Labels: map[string]string{
				cosmov1alpha1.TemplateLabelKeyType: cosmov1alpha1.TemplateLabelEnumTypeUserAddon,
			},
			Annotations: map[string]string{
				cosmov1alpha1.UserAddonTemplateAnnKeyDefaultUserAddon: "true",
			},
		},
	}

	specificRolesUserAddon := cosmov1alpha1.Template{
		ObjectMeta: metav1.ObjectMeta{
			Name: "specific-roles-user-addon-test",
			Labels: map[string]string{
				cosmov1alpha1.TemplateLabelKeyType: cosmov1alpha1.TemplateLabelEnumTypeUserAddon,
			},
			Annotations: map[string]string{
				cosmov1alpha1.TemplateAnnKeyUserRoles: "specific-role",
			},
		},
	}

	requireSpecificRoleUserAddon := cosmov1alpha1.Template{
		ObjectMeta: metav1.ObjectMeta{
			Name: "require-specific-roles-user-addon-test",
			Labels: map[string]string{
				cosmov1alpha1.TemplateLabelKeyType: cosmov1alpha1.TemplateLabelEnumTypeUserAddon,
			},
			Annotations: map[string]string{
				cosmov1alpha1.TemplateAnnKeyRequiredAddons: specificRolesUserAddon.GetName(),
			},
		},
	}

	clusterUserAddon := cosmov1alpha1.ClusterTemplate{
		ObjectMeta: metav1.ObjectMeta{
			Name: "cluster-user-addon-test",
			Labels: map[string]string{
				cosmov1alpha1.TemplateLabelKeyType: cosmov1alpha1.TemplateLabelEnumTypeUserAddon,
			},
		},
	}

	notUserAddon := cosmov1alpha1.Template{
		ObjectMeta: metav1.ObjectMeta{
			Name: "notUserAddonTest",
		},
	}

	Context("when creating user with existing addon", func() {
		It("should pass", func() {
			ctx := context.Background()

			var err error
			err = k8sClient.Create(ctx, &normalUserAddon)
			Expect(err).ShouldNot(HaveOccurred())

			err = k8sClient.Create(ctx, &defaultUserAddon)
			Expect(err).ShouldNot(HaveOccurred())

			err = k8sClient.Create(ctx, &specificRolesUserAddon)
			Expect(err).ShouldNot(HaveOccurred())

			err = k8sClient.Create(ctx, &requireSpecificRoleUserAddon)
			Expect(err).ShouldNot(HaveOccurred())

			err = k8sClient.Create(ctx, &clusterUserAddon)
			Expect(err).ShouldNot(HaveOccurred())

			for _, addon := range []client.Object{&normalUserAddon, &defaultUserAddon, &specificRolesUserAddon, &requireSpecificRoleUserAddon, &clusterUserAddon} {
				waitSyncedToCache(addon)
			}

			user := cosmov1alpha1.User{}
			user.SetName("testuser1")
			user.Spec = cosmov1alpha1.UserSpec{
				AuthType: cosmov1alpha1.UserAuthTypePasswordSecert,
				Addons: []cosmov1alpha1.UserAddon{
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: defaultUserAddon.GetName()}},
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: normalUserAddon.GetName()}},
				},
			}

			err = k8sClient.Create(ctx, &user)
			Expect(err).ShouldNot(HaveOccurred())

			var createdUser cosmov1alpha1.User
			Eventually(func() error {
				err := k8sClient.Get(ctx, client.ObjectKey{Name: user.GetName()}, &createdUser)
				if err != nil {
					return err
				}
				return nil
			}, time.Second*10).Should(Succeed())
		})
	})

	Context("when creating user with no default addon", func() {
		It("should pass with defaulting", func() {
			ctx := context.Background()

			user := cosmov1alpha1.User{
				TypeMeta: metav1.TypeMeta{
					Kind:       "User",
					APIVersion: cosmov1alpha1.GroupVersion.String(),
				},
				ObjectMeta: metav1.ObjectMeta{
					Name: "testuser2",
				},
				Spec: cosmov1alpha1.UserSpec{
					AuthType: cosmov1alpha1.UserAuthTypePasswordSecert,
				},
			}

			expectedUser := user.DeepCopy()
			expectedUser.Spec.Addons = []cosmov1alpha1.UserAddon{
				{Template: cosmov1alpha1.UserAddonTemplateRef{Name: defaultUserAddon.GetName()}},
			}

			err := k8sClient.Create(ctx, &user)
			Expect(err).ShouldNot(HaveOccurred())

			var createdUser cosmov1alpha1.User
			Eventually(func() error {
				err := k8sClient.Get(ctx, client.ObjectKey{Name: user.GetName()}, &createdUser)
				if err != nil {
					return err
				}
				return nil
			}, time.Second*10).Should(Succeed())

			expectedUser.ObjectMeta = createdUser.ObjectMeta
			Expect(&createdUser).Should(BeLooseDeepEqual(expectedUser))

		})
	})

	Context("when creating user with non-existing addon", func() {
		It("should deny", func() {
			ctx := context.Background()

			user := cosmov1alpha1.User{}
			user.SetName("testuser3")
			user.Spec = cosmov1alpha1.UserSpec{
				AuthType: cosmov1alpha1.UserAuthTypePasswordSecert,
				Addons: []cosmov1alpha1.UserAddon{
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: defaultUserAddon.GetName()}},
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: "notfound"}},
				},
			}
			err := k8sClient.Create(ctx, &user)
			Expect(err).Should(HaveOccurred())
		})
	})

	Context("when creating user with addon template which is not labeled as addon", func() {
		It("should deny", func() {
			ctx := context.Background()

			user := cosmov1alpha1.User{}
			user.SetName("testuser4")
			user.Spec = cosmov1alpha1.UserSpec{
				AuthType: cosmov1alpha1.UserAuthTypePasswordSecert,
				Addons: []cosmov1alpha1.UserAddon{
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: defaultUserAddon.GetName()}},
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: notUserAddon.GetName()}},
				},
			}
			err := k8sClient.Create(ctx, &user)
			Expect(err).Should(HaveOccurred())
		})
	})

	Context("when creating user with no auth type", func() {
		It("should pass with defaulting", func() {
			ctx := context.Background()

			user := cosmov1alpha1.User{
				TypeMeta: metav1.TypeMeta{
					Kind:       "User",
					APIVersion: cosmov1alpha1.GroupVersion.String(),
				},
				ObjectMeta: metav1.ObjectMeta{
					Name: "testuser5",
				},
				Spec: cosmov1alpha1.UserSpec{
					Addons: []cosmov1alpha1.UserAddon{
						{Template: cosmov1alpha1.UserAddonTemplateRef{Name: defaultUserAddon.GetName()}},
					},
				},
			}

			expectedUser := user.DeepCopy()
			expectedUser.Spec.AuthType = cosmov1alpha1.UserAuthTypePasswordSecert

			err := k8sClient.Create(ctx, &user)
			Expect(err).ShouldNot(HaveOccurred())

			var createdUser cosmov1alpha1.User
			Eventually(func() error {
				err := k8sClient.Get(ctx, client.ObjectKey{Name: user.GetName()}, &createdUser)
				if err != nil {
					return err
				}
				return nil
			}, time.Second*10).Should(Succeed())

			expectedUser.ObjectMeta = createdUser.ObjectMeta
			Expect(&createdUser).Should(BeLooseDeepEqual(expectedUser))
		})
	})

	Context("when creating user with innvalid auth type", func() {
		It("should deny", func() {
			ctx := context.Background()

			user := cosmov1alpha1.User{}
			user.SetName("testuser6")
			user.Spec = cosmov1alpha1.UserSpec{
				AuthType: "invalid",
				Addons: []cosmov1alpha1.UserAddon{
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: defaultUserAddon.GetName()}},
				},
			}
			err := k8sClient.Create(ctx, &user)
			Expect(err).Should(HaveOccurred())
		})
	})

	Context("when creating user with required role for addon", func() {
		It("should pass", func() {
			ctx := context.Background()

			user := cosmov1alpha1.User{}
			user.SetName("testuser7")
			user.Spec = cosmov1alpha1.UserSpec{
				AuthType: cosmov1alpha1.UserAuthTypePasswordSecert,
				Roles:    []cosmov1alpha1.UserRole{{Name: "specific-role"}},
				Addons: []cosmov1alpha1.UserAddon{
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: specificRolesUserAddon.GetName()}},
				},
			}
			err := k8sClient.Create(ctx, &user)
			Expect(err).ShouldNot(HaveOccurred())
		})
	})

	Context("when creating user without required role for addon", func() {
		It("should deny", func() {
			ctx := context.Background()

			user := cosmov1alpha1.User{}
			user.SetName("testuser7-2")
			user.Spec = cosmov1alpha1.UserSpec{
				AuthType: cosmov1alpha1.UserAuthTypePasswordSecert,
				Addons: []cosmov1alpha1.UserAddon{
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: specificRolesUserAddon.GetName()}},
				},
			}
			err := k8sClient.Create(ctx, &user)
			Expect(err).Should(HaveOccurred())
		})
	})

	Context("when creating user with required addon for addon", func() {
		It("should pass", func() {
			ctx := context.Background()

			user := cosmov1alpha1.User{}
			user.SetName("testuser8")
			user.Spec = cosmov1alpha1.UserSpec{
				AuthType: cosmov1alpha1.UserAuthTypePasswordSecert,
				Roles:    []cosmov1alpha1.UserRole{{Name: "specific-role"}},
				Addons: []cosmov1alpha1.UserAddon{
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: specificRolesUserAddon.GetName()}},
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: requireSpecificRoleUserAddon.GetName()}},
				},
			}
			err := k8sClient.Create(ctx, &user)
			Expect(err).ShouldNot(HaveOccurred())
		})
	})

	Context("when creating user without required addon for addon", func() {
		It("should deny", func() {
			ctx := context.Background()

			user := cosmov1alpha1.User{}
			user.SetName("testuser8-2")
			user.Spec = cosmov1alpha1.UserSpec{
				AuthType: cosmov1alpha1.UserAuthTypePasswordSecert,
				Addons: []cosmov1alpha1.UserAddon{
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: requireSpecificRoleUserAddon.GetName()}},
				},
			}
			err := k8sClient.Create(ctx, &user)
			Expect(err).Should(HaveOccurred())
		})
	})

	Context("when the required addons of an addon of an existing user change", func() {
		It("should pass the updates, but deny adding the addon again", func() {
			ctx := context.Background()

			addon := cosmov1alpha1.Template{
				ObjectMeta: metav1.ObjectMeta{
					Name: "changed-required-addons-user-addon-test",
					Labels: map[string]string{
						cosmov1alpha1.TemplateLabelKeyType: cosmov1alpha1.TemplateLabelEnumTypeUserAddon,
					},
					Annotations: map[string]string{
						cosmov1alpha1.TemplateAnnKeyRequiredAddons: specificRolesUserAddon.GetName(),
					},
				},
			}
			Expect(k8sClient.Create(ctx, &addon)).Should(Succeed())
			waitSyncedToCache(&addon)

			user := cosmov1alpha1.User{}
			user.SetName("testuser8-3")
			user.Spec = cosmov1alpha1.UserSpec{
				AuthType: cosmov1alpha1.UserAuthTypePasswordSecert,
				Roles:    []cosmov1alpha1.UserRole{{Name: "specific-role"}},
				Addons: []cosmov1alpha1.UserAddon{
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: specificRolesUserAddon.GetName()}},
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: addon.GetName()}},
				},
			}
			Expect(k8sClient.Create(ctx, &user)).Should(Succeed())

			// the addon now requires an addon that the user does not have
			addon.Annotations[cosmov1alpha1.TemplateAnnKeyRequiredAddons] = specificRolesUserAddon.GetName() + "," + normalUserAddon.GetName()
			Expect(k8sClient.Update(ctx, &addon)).Should(Succeed())
			// wait until the webhook sees it: a new user with the addon is denied
			Eventually(func() error {
				u := user.DeepCopy()
				u.ObjectMeta = metav1.ObjectMeta{Name: "testuser8-4"}
				return k8sClient.Create(ctx, u, client.DryRunAll)
			}, time.Second*10).Should(MatchError(ContainSubstring("requires addon")))

			// the user can still be updated
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(&user), &user)).Should(Succeed())
			user.Spec.DisplayName = "updated"
			Expect(k8sClient.Update(ctx, &user)).Should(Succeed())

			// removing the addon passes, adding it again is denied
			user.Spec.Addons = user.Spec.Addons[:1]
			Expect(k8sClient.Update(ctx, &user)).Should(Succeed())
			user.Spec.Addons = append(user.Spec.Addons, cosmov1alpha1.UserAddon{Template: cosmov1alpha1.UserAddonTemplateRef{Name: addon.GetName()}})
			Expect(k8sClient.Update(ctx, &user)).Should(MatchError(ContainSubstring("requires addon")))
		})
	})

	Context("when the roles of an addon of an existing user change", func() {
		It("should pass the updates, but deny adding the addon again", func() {
			ctx := context.Background()

			addon := cosmov1alpha1.Template{
				ObjectMeta: metav1.ObjectMeta{
					Name: "changed-roles-user-addon-test",
					Labels: map[string]string{
						cosmov1alpha1.TemplateLabelKeyType: cosmov1alpha1.TemplateLabelEnumTypeUserAddon,
					},
					Annotations: map[string]string{
						cosmov1alpha1.TemplateAnnKeyUserRoles: "specific-role",
					},
				},
			}
			Expect(k8sClient.Create(ctx, &addon)).Should(Succeed())
			waitSyncedToCache(&addon)

			user := cosmov1alpha1.User{}
			user.SetName("testuser8-5")
			user.Spec = cosmov1alpha1.UserSpec{
				AuthType: cosmov1alpha1.UserAuthTypePasswordSecert,
				Roles:    []cosmov1alpha1.UserRole{{Name: "specific-role"}},
				Addons: []cosmov1alpha1.UserAddon{
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: addon.GetName()}},
				},
			}
			Expect(k8sClient.Create(ctx, &user)).Should(Succeed())

			// the addon is now only for a role that the user does not have
			addon.Annotations[cosmov1alpha1.TemplateAnnKeyUserRoles] = "other-role"
			Expect(k8sClient.Update(ctx, &addon)).Should(Succeed())
			// wait until the webhook sees it: a new user with the addon is denied
			Eventually(func() error {
				u := user.DeepCopy()
				u.ObjectMeta = metav1.ObjectMeta{Name: "testuser8-6"}
				return k8sClient.Create(ctx, u, client.DryRunAll)
			}, time.Second*10).Should(MatchError(ContainSubstring("is only for roles")))

			// the user can still be updated, also its roles
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(&user), &user)).Should(Succeed())
			user.Spec.DisplayName = "updated"
			Expect(k8sClient.Update(ctx, &user)).Should(Succeed())
			user.Spec.Roles = []cosmov1alpha1.UserRole{{Name: "another-role"}}
			Expect(k8sClient.Update(ctx, &user)).Should(Succeed())

			// removing the addon passes, adding it again is denied
			user.Spec.Addons = nil
			Expect(k8sClient.Update(ctx, &user)).Should(Succeed())
			user.Spec.Addons = []cosmov1alpha1.UserAddon{{Template: cosmov1alpha1.UserAddonTemplateRef{Name: addon.GetName()}}}
			Expect(k8sClient.Update(ctx, &user)).Should(MatchError(ContainSubstring("is only for roles")))
		})
	})

	Context("when removing an addon that another addon of the user requires", func() {
		It("should deny", func() {
			ctx := context.Background()

			user := cosmov1alpha1.User{}
			Expect(k8sClient.Get(ctx, client.ObjectKey{Name: "testuser8"}, &user)).Should(Succeed())
			Expect(user.Spec.Addons).Should(ContainElement(HaveField("Template.Name", requireSpecificRoleUserAddon.GetName())))

			var addons []cosmov1alpha1.UserAddon
			for _, a := range user.Spec.Addons {
				if a.Template.Name != specificRolesUserAddon.GetName() {
					addons = append(addons, a)
				}
			}
			user.Spec.Addons = addons
			Expect(k8sClient.Update(ctx, &user)).Should(MatchError(ContainSubstring("requires addon")))
		})
	})

	Context("when creating user with cluster addon", func() {
		It("should pass with defaulting clusterScoped: true", func() {
			ctx := context.Background()

			user := cosmov1alpha1.User{}
			user.SetName("testuser9")
			user.Spec = cosmov1alpha1.UserSpec{
				Addons: []cosmov1alpha1.UserAddon{
					{Template: cosmov1alpha1.UserAddonTemplateRef{Name: clusterUserAddon.GetName()}},
				},
			}
			err := k8sClient.Create(ctx, &user)
			Expect(err).ShouldNot(HaveOccurred())

			Ω(UserSnapshot(&user)).Should(MatchSnapShot())
		})
	})
	Context("when creating user with a var set by COSMO in the vars of an addon", func() {
		It("should deny", func() {
			ctx := context.Background()

			for _, name := range []string{"USER", "{{USER_NAME}}", "NAMESPACE"} {
				user := cosmov1alpha1.User{}
				user.SetName("testuser-addon-reserved-var")
				user.Spec = cosmov1alpha1.UserSpec{
					Addons: []cosmov1alpha1.UserAddon{
						{
							Template: cosmov1alpha1.UserAddonTemplateRef{Name: clusterUserAddon.GetName()},
							Vars:     map[string]string{name: "bob"},
						},
					},
				}
				Expect(k8sClient.Create(ctx, &user)).Should(MatchError(ContainSubstring("is set by COSMO")), name)
			}
		})
	})

	Context("when creating user with a var of an addon which changes the structure of the template", func() {
		It("should deny", func() {
			ctx := context.Background()

			varsAddon := cosmov1alpha1.ClusterTemplate{
				ObjectMeta: metav1.ObjectMeta{
					Name: "vars-check-cluster-addon-test",
					Labels: map[string]string{
						cosmov1alpha1.TemplateLabelKeyType: cosmov1alpha1.TemplateLabelEnumTypeUserAddon,
					},
				},
				Spec: cosmov1alpha1.TemplateSpec{
					RawYaml: `apiVersion: v1
kind: ConfigMap
metadata:
  name: '{{USER}}-cm'
  namespace: '{{NAMESPACE}}'
data:
  key: {{VALUE}}
`,
				},
			}
			Expect(k8sClient.Create(ctx, &varsAddon)).Should(Succeed())
			waitSyncedToCache(&varsAddon)

			user := cosmov1alpha1.User{}
			user.SetName("testuser-addon-vars-check")
			user.Spec = cosmov1alpha1.UserSpec{
				Addons: []cosmov1alpha1.UserAddon{
					{
						Template: cosmov1alpha1.UserAddonTemplateRef{Name: varsAddon.GetName()},
						Vars:     map[string]string{"VALUE": "a\nkey2: b"},
					},
				},
			}
			Expect(k8sClient.Create(ctx, &user)).Should(MatchError(ContainSubstring("var {{VALUE}}")))

			user.Spec.Addons[0].Vars["VALUE"] = "a b"
			Expect(k8sClient.Create(ctx, &user)).Should(Succeed())
		})
	})

	Context("when updating user with an addon with a var set by COSMO", func() {
		It("should pass the updates which do not change the addon, but deny changing its vars", func() {
			ctx := context.Background()

			userVarAddon := cosmov1alpha1.Template{
				ObjectMeta: metav1.ObjectMeta{
					Name: "user-var-addon-test",
					Labels: map[string]string{
						cosmov1alpha1.TemplateLabelKeyType: cosmov1alpha1.TemplateLabelEnumTypeUserAddon,
					},
				},
				Spec: cosmov1alpha1.TemplateSpec{
					RequiredVars: []cosmov1alpha1.RequiredVarSpec{{Var: "{{USER}}"}},
				},
			}
			Expect(k8sClient.Create(ctx, &userVarAddon)).Should(Succeed())
			waitSyncedToCache(&userVarAddon)

			// the template requires the var, so the var is accepted (but COSMO sets its value)
			user := cosmov1alpha1.User{}
			user.SetName("testuser-addon-user-var")
			user.Spec = cosmov1alpha1.UserSpec{
				Addons: []cosmov1alpha1.UserAddon{
					{
						Template: cosmov1alpha1.UserAddonTemplateRef{Name: userVarAddon.GetName()},
						Vars:     map[string]string{"USER": "bob"},
					},
				},
			}
			Expect(k8sClient.Create(ctx, &user)).Should(Succeed())

			userVarAddon.Spec.RequiredVars = nil
			Expect(k8sClient.Update(ctx, &userVarAddon)).Should(Succeed())
			// wait until the webhook sees it: a new user with the var is denied
			Eventually(func() error {
				u := user.DeepCopy()
				u.ObjectMeta = metav1.ObjectMeta{Name: "testuser-addon-user-var-2"}
				return k8sClient.Create(ctx, u, client.DryRunAll)
			}, time.Second*10).Should(MatchError(ContainSubstring("var {{USER}} is set by COSMO")))

			// the user can still be updated
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(&user), &user)).Should(Succeed())
			user.Spec.DisplayName = "changed"
			Expect(k8sClient.Update(ctx, &user)).Should(Succeed())

			// changing the vars of the addon is denied
			user.Spec.Addons[0].Vars["FOO"] = "bar"
			Expect(k8sClient.Update(ctx, &user)).Should(MatchError(ContainSubstring("var {{USER}} is set by COSMO")))
		})
	})
})

func Test_validName(t *testing.T) {
	type args struct {
		v string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "only small alphanumeric",
			args: args{
				v: "hello",
			},
			want: true,
		},
		{
			name: "only small alphanumeric and -",
			args: args{
				v: "hello-world",
			},
			want: true,
		},
		{
			name: "endwith -",
			args: args{
				v: "hello-world-",
			},
			want: false,
		},
		{
			name: "startwith -",
			args: args{
				v: "-hello-world",
			},
			want: false,
		},
		{
			name: "contain .",
			args: args{
				v: "hello.world",
			},
			want: false,
		},
		{
			name: "capital",
			args: args{
				v: "helloWorld",
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validName(tt.args.v); got != tt.want {
				t.Errorf("validName() = %v, want %v", got, tt.want)
			}
		})
	}
}
