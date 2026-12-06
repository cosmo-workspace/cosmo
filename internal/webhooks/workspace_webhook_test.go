package webhooks

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	. "github.com/cosmo-workspace/cosmo/pkg/snap"
	"github.com/google/go-cmp/cmp"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
)

var _ = Describe("Workspace webhook", func() {
	wsConfig := cosmov1alpha1.Config{
		DeploymentName:      "ws-dep",
		ServiceName:         "ws-svc",
		ServiceMainPortName: "mainPort",
	}

	tmpl := cosmov1alpha1.Template{
		ObjectMeta: metav1.ObjectMeta{
			Name: "code-server-test2",
			Labels: map[string]string{
				cosmov1alpha1.TemplateLabelKeyType: cosmov1alpha1.TemplateLabelEnumTypeWorkspace,
			},
			Annotations: map[string]string{
				cosmov1alpha1.WorkspaceTemplateAnnKeyDeploymentName:  wsConfig.DeploymentName,
				cosmov1alpha1.WorkspaceTemplateAnnKeyServiceName:     wsConfig.ServiceName,
				cosmov1alpha1.WorkspaceTemplateAnnKeyServiceMainPort: wsConfig.ServiceMainPortName,
			},
		},
		Spec: cosmov1alpha1.TemplateSpec{
			RawYaml: `apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  labels:
    cosmo-workspace.github.io/instance: '{{INSTANCE}}'
    cosmo-workspace.github.io/template: code-server-test2
  name: ws-ing
  namespace: '{{NAMESPACE}}'
spec:
  rules:
  - host: 'main-{{INSTANCE}}-{{NAMESPACE}}.{{DOMAIN}}'
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: ws-svc
            port: 
              number: 8080
---
apiVersion: v1
kind: Service
metadata:
  labels:
    cosmo-workspace.github.io/instance: '{{INSTANCE}}'
    cosmo-workspace.github.io/template: code-server-test2
  name: ws-svc
  namespace: '{{NAMESPACE}}'
spec:
  ports:
  - name: main
    port: 8080
    protocol: TCP
  selector:
    cosmo-workspace.github.io/instance: '{{INSTANCE}}'
    cosmo-workspace.github.io/template: code-server-test2
  type: ClusterIP
---
apiVersion: apps/v1
kind: Deployment
metadata:
  labels:
    cosmo-workspace.github.io/instance: '{{INSTANCE}}'
    cosmo-workspace.github.io/template: code-server-test2
  name: ws-dep
  namespace: '{{NAMESPACE}}'
spec:
  replicas: 1
  selector:
    matchLabels:
      cosmo-workspace.github.io/instance: '{{INSTANCE}}'
      cosmo-workspace.github.io/template: code-server-test2
  template:
    metadata:
      labels:
        cosmo-workspace.github.io/instance: '{{INSTANCE}}'
        cosmo-workspace.github.io/template: code-server-test2
    spec:
      containers:
      - image: 'code-server:{{IMAGE_TAG}}'
        name: code-server-test2
        ports:
        - containerPort: 8080
          name: main
          protocol: TCP
`,
			RequiredVars: []cosmov1alpha1.RequiredVarSpec{
				{
					Var: "{{DOMAIN}}",
				},
				{
					Var:     "{{IMAGE_TAG}}",
					Default: "latest",
				},
			},
		},
	}

	noWsLabelTmpl := cosmov1alpha1.Template{
		ObjectMeta: metav1.ObjectMeta{
			Name: "code-server-nowslabel",
			Labels: map[string]string{
				cosmov1alpha1.TemplateLabelKeyType: "nowslabel",
			},
			Annotations: map[string]string{
				cosmov1alpha1.WorkspaceTemplateAnnKeyDeploymentName:  wsConfig.DeploymentName,
				cosmov1alpha1.WorkspaceTemplateAnnKeyServiceName:     wsConfig.ServiceName,
				cosmov1alpha1.WorkspaceTemplateAnnKeyServiceMainPort: wsConfig.ServiceMainPortName,
			},
		},
		Spec: cosmov1alpha1.TemplateSpec{
			RawYaml: `apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  labels:
    cosmo-workspace.github.io/instance: '{{INSTANCE}}'
    cosmo-workspace.github.io/template: code-server-nowslabel
  name: ws-ing
  namespace: '{{NAMESPACE}}'
spec:
  rules:
  - host: 'main-{{INSTANCE}}-{{NAMESPACE}}.{{DOMAIN}}'
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: ws-svc
            port: 
              number: 8080
---
apiVersion: v1
kind: Service
metadata:
  labels:
    cosmo-workspace.github.io/instance: '{{INSTANCE}}'
    cosmo-workspace.github.io/template: code-server-nowslabel
  name: ws-svc
  namespace: '{{NAMESPACE}}'
spec:
  ports:
  - name: main
    port: 8080
    protocol: TCP
  selector:
    cosmo-workspace.github.io/instance: '{{INSTANCE}}'
    cosmo-workspace.github.io/template: code-server-nowslabel
  type: ClusterIP
---
apiVersion: apps/v1
kind: Deployment
metadata:
  labels:
    cosmo-workspace.github.io/instance: '{{INSTANCE}}'
    cosmo-workspace.github.io/template: code-server-nowslabel
  name: ws-dep
  namespace: '{{NAMESPACE}}'
spec:
  replicas: 1
  selector:
    matchLabels:
      cosmo-workspace.github.io/instance: '{{INSTANCE}}'
      cosmo-workspace.github.io/template: code-server-nowslabel
  template:
    metadata:
      labels:
        cosmo-workspace.github.io/instance: '{{INSTANCE}}'
        cosmo-workspace.github.io/template: code-server-nowslabel
    spec:
      containers:
      - image: 'code-server:{{IMAGE_TAG}}'
        name: code-server-test2
        ports:
        - containerPort: 8080
          name: main
          protocol: TCP
`,
		},
	}

	specificRoleTmpl := tmpl.DeepCopy()
	specificRoleTmpl.SetName("specific-role-tmpl")
	specificRoleTmpl.Annotations[cosmov1alpha1.TemplateAnnKeyUserRoles] = "specific-role"

	requireAddonTmpl := tmpl.DeepCopy()
	requireAddonTmpl.SetName("require-addon-tmpl")
	requireAddonTmpl.Annotations[cosmov1alpha1.TemplateAnnKeyRequiredAddons] = "required-addon"

	requireAddon := cosmov1alpha1.Template{
		ObjectMeta: metav1.ObjectMeta{
			Name: "required-addon",
			Labels: map[string]string{
				cosmov1alpha1.TemplateLabelKeyType: cosmov1alpha1.TemplateLabelEnumTypeUserAddon,
			},
		},
	}

	Context("when creating workspace", func() {
		It("should pass with defaulting networking", func() {
			ctx := context.Background()

			var err error
			err = k8sClient.Create(ctx, &tmpl)
			Expect(err).ShouldNot(HaveOccurred())
			waitSyncedToCache(&tmpl)

			ns := corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "cosmo-user-testuser-ws"}}
			err = k8sClient.Create(ctx, &ns)
			Expect(err).ShouldNot(HaveOccurred())

			user := cosmov1alpha1.User{ObjectMeta: metav1.ObjectMeta{Name: cosmov1alpha1.UserNameByNamespace(ns.Name)}}
			err = k8sClient.Create(ctx, &user)
			Expect(err).ShouldNot(HaveOccurred())
			waitSyncedToCache(&user)

			rep := ptr.To(int64(1))
			ws := cosmov1alpha1.Workspace{
				TypeMeta: metav1.TypeMeta{
					Kind:       "Workspace",
					APIVersion: cosmov1alpha1.GroupVersion.String(),
				},
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws1",
					Namespace: "cosmo-user-testuser-ws",
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: tmpl.GetName()},
					Vars: map[string]string{
						"DOMAIN":    "example.com",
						"IMAGE_TAG": "latest",
					},
					Replicas: rep,
				},
			}

			err = k8sClient.Create(ctx, &ws)
			Expect(err).ShouldNot(HaveOccurred())

			var createdWs cosmov1alpha1.Workspace
			Eventually(func() error {
				return k8sClient.Get(ctx, client.ObjectKey{Name: ws.GetName(), Namespace: ws.GetNamespace()}, &createdWs)
			}, time.Second*10).Should(Succeed())

			Expect(ObjectSnapshot(&createdWs)).Should(MatchSnapShot())
		})
	})

	Context("when the network rules map the same port to different target ports", func() {
		It("should deny", func() {
			ctx := context.Background()

			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws1-2",
					Namespace: "cosmo-user-testuser-ws",
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: tmpl.GetName()},
					Vars:     map[string]string{"DOMAIN": "example.com"},
					Network: []cosmov1alpha1.NetworkRule{
						{Protocol: "http", PortNumber: 80, HTTPPath: "/"},
						{Protocol: "http", PortNumber: 80, TargetPortNumber: ptr.To(int32(8080)), HTTPPath: "/api"},
					},
				},
			}
			Expect(k8sClient.Create(ctx, ws.DeepCopy())).Should(MatchError(ContainSubstring("network rules with the same port 80 must have the same target port")))

			// the same target port passes
			ws.Spec.Network[1].TargetPortNumber = ptr.To(int32(80))
			Expect(k8sClient.Create(ctx, &ws)).Should(Succeed())

			// adding a rule with another target port is denied
			ws.Spec.Network = append(ws.Spec.Network, cosmov1alpha1.NetworkRule{Protocol: "http", PortNumber: 80, TargetPortNumber: ptr.To(int32(8081)), HTTPPath: "/x"})
			Expect(k8sClient.Update(ctx, &ws)).Should(MatchError(ContainSubstring("must have the same target port")))
		})
	})

	Context("when creating workspace with a rule sorted before the main rule", func() {
		It("should put the main rule first", func() {
			ctx := context.Background()

			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws1-3",
					Namespace: "cosmo-user-testuser-ws",
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: tmpl.GetName()},
					Vars:     map[string]string{"DOMAIN": "example.com"},
					Network: []cosmov1alpha1.NetworkRule{
						{CustomHostPrefix: "aaa", PortNumber: 3000},
						{CustomHostPrefix: wsConfig.ServiceMainPortName, PortNumber: 8080},
					},
				},
			}
			Expect(k8sClient.Create(ctx, &ws)).Should(Succeed())
			Expect(ws.Spec.Network[0].CustomHostPrefix).Should(Equal(wsConfig.ServiceMainPortName))
		})
	})

	Context("when creating workspace without replica", func() {
		It("should pass and defaulting replica", func() {
			ctx := context.Background()

			ws := cosmov1alpha1.Workspace{
				TypeMeta: metav1.TypeMeta{
					Kind:       "Workspace",
					APIVersion: cosmov1alpha1.GroupVersion.String(),
				},
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws3",
					Namespace: "cosmo-user-testuser-ws",
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: tmpl.GetName()},
					Vars: map[string]string{
						"DOMAIN":    "example.com",
						"IMAGE_TAG": "latest",
					},
				},
			}

			err := k8sClient.Create(ctx, &ws)
			Expect(err).ShouldNot(HaveOccurred())

			var createdWs cosmov1alpha1.Workspace
			Eventually(func() error {
				return k8sClient.Get(ctx, client.ObjectKey{Name: ws.GetName(), Namespace: ws.GetNamespace()}, &createdWs)
			}, time.Second*10).Should(Succeed())

			Expect(ObjectSnapshot(&createdWs)).Should(MatchSnapShot())
		})
	})

	Context("when creating workspace without workspace label", func() {
		It("should deny", func() {
			ctx := context.Background()

			var err error
			err = k8sClient.Create(ctx, &noWsLabelTmpl)
			Expect(err).ShouldNot(HaveOccurred())

			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws5",
					Namespace: "cosmo-user-testuser-ws",
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: noWsLabelTmpl.GetName()},
					Vars: map[string]string{
						"DOMAIN":    "example.com",
						"IMAGE_TAG": "latest",
					},
				},
			}

			// retry until the template is synced to the webhook's cache
			Eventually(func() string {
				err = k8sClient.Create(ctx, ws.DeepCopy())
				if err == nil {
					return ""
				}
				return err.Error()
			}, time.Second*10).ShouldNot(ContainSubstring("failed to fetch template"))
			Expect(err).To(MatchSnapShot())
		})
	})

	DescribeTable("when creating workspace",
		func(netRules []cosmov1alpha1.NetworkRule) {
			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws6",
					Namespace: "cosmo-user-testuser-ws",
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: tmpl.GetName()},
					Vars:     map[string]string{"DOMAIN": "example.com", "IMAGE_TAG": "latest"},
					Network:  netRules,
				},
			}
			err := k8sClient.Create(context.Background(), &ws)
			Expect(err).To(MatchSnapShot())
		},
		Entry("❌ fail with invalid port number", []cosmov1alpha1.NetworkRule{
			{
				PortNumber:       0,
				CustomHostPrefix: "a23456789012345",
				HTTPPath:         "",
				Public:           false,
			},
		}),

		Entry("❌ fail with invalid port name", []cosmov1alpha1.NetworkRule{
			{
				CustomHostPrefix: "a234567890123456",
				PortNumber:       1,
				HTTPPath:         "",
				Public:           false,
			},
		}),
		Entry("❌ fail with duplicated network rule name", []cosmov1alpha1.NetworkRule{
			{
				CustomHostPrefix: "nw1",
				PortNumber:       1111,
			},
			{
				CustomHostPrefix: "nw1",
				PortNumber:       2222,
			},
		}),
		Entry("❌ fail with duplicated network rule group and path", []cosmov1alpha1.NetworkRule{
			{
				CustomHostPrefix: "nw1",
				PortNumber:       1111,
				HTTPPath:         "/",
			},
			{
				CustomHostPrefix: "nw2",
				PortNumber:       2222,
				HTTPPath:         "/",
			},
		}),
		Entry("❌ fail with duplicated network rule host and path", []cosmov1alpha1.NetworkRule{
			{
				CustomHostPrefix: "nw1",
				PortNumber:       1111,
				HTTPPath:         "/",
				Public:           false,
			},
			{
				CustomHostPrefix: "nw2",
				PortNumber:       2222,
				HTTPPath:         "/",
			},
		}),
	)

	Context("when creating workspace within non user namespace", func() {
		It("should deny", func() {
			ctx := context.Background()

			var err error

			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws7",
					Namespace: "cosmo-user-xxxxxx",
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: tmpl.GetName()},
					Vars:     map[string]string{"DOMAIN": "example.com", "IMAGE_TAG": "latest"},
					Network: []cosmov1alpha1.NetworkRule{
						{
							CustomHostPrefix: "a23456789012345",
							PortNumber:       0,
							HTTPPath:         "",
							Public:           false,
						},
					},
				},
			}

			err = k8sClient.Create(ctx, &ws)
			Expect(err).To(MatchSnapShot())
		})
	})

	Context("when creating workspace with required role for template", func() {
		It("should pass", func() {
			ctx := context.Background()
			var err error

			err = k8sClient.Create(ctx, specificRoleTmpl)
			Expect(err).ShouldNot(HaveOccurred())
			waitSyncedToCache(specificRoleTmpl)

			user := cosmov1alpha1.User{
				ObjectMeta: metav1.ObjectMeta{Name: "testws-user-specific-role"},
				Spec: cosmov1alpha1.UserSpec{
					Roles: []cosmov1alpha1.UserRole{{Name: "specific-role"}},
				},
			}
			err = k8sClient.Create(ctx, &user)
			Expect(err).ShouldNot(HaveOccurred())
			waitSyncedToCache(&user)

			ns := corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: cosmov1alpha1.UserNamespace(user.Name)}}
			err = k8sClient.Create(ctx, &ns)
			Expect(err).ShouldNot(HaveOccurred())

			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws8",
					Namespace: cosmov1alpha1.UserNamespace(user.Name),
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: specificRoleTmpl.GetName()},
					Vars:     map[string]string{"DOMAIN": "example.com"},
				},
			}
			err = k8sClient.Create(ctx, &ws)
			Expect(err).ShouldNot(HaveOccurred())
		})
	})

	Context("when creating workspace without required role for template", func() {
		It("should deny", func() {
			ctx := context.Background()
			var err error

			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws8-2",
					Namespace: "cosmo-user-testuser-ws",
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: specificRoleTmpl.GetName()},
					Vars:     map[string]string{"DOMAIN": "example.com"},
				},
			}
			err = k8sClient.Create(ctx, &ws)
			Expect(err).Should(HaveOccurred())
		})
	})

	Context("when the user of an existing workspace no longer has the roles of the template", func() {
		It("should pass the updates which do not start it, but deny starting it and changing the template", func() {
			ctx := context.Background()

			roleTmpl := specificRoleTmpl.DeepCopy()
			roleTmpl.SetName("role-removed-tmpl")
			roleTmpl.SetResourceVersion("")
			Expect(k8sClient.Create(ctx, roleTmpl)).Should(Succeed())
			waitSyncedToCache(roleTmpl)

			user := cosmov1alpha1.User{
				ObjectMeta: metav1.ObjectMeta{Name: "testws-user-role-removed"},
				Spec: cosmov1alpha1.UserSpec{
					Roles: []cosmov1alpha1.UserRole{{Name: "specific-role"}},
				},
			}
			Expect(k8sClient.Create(ctx, &user)).Should(Succeed())
			waitSyncedToCache(&user)
			ns := corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: cosmov1alpha1.UserNamespace(user.Name)}}
			Expect(k8sClient.Create(ctx, &ns)).Should(Succeed())

			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws8-3",
					Namespace: cosmov1alpha1.UserNamespace(user.Name),
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: roleTmpl.GetName()},
					Vars:     map[string]string{"DOMAIN": "example.com"},
				},
			}
			Expect(k8sClient.Create(ctx, &ws)).Should(Succeed())

			// the user no longer has the role of the template
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(&user), &user)).Should(Succeed())
			user.Spec.Roles = []cosmov1alpha1.UserRole{{Name: "other-role"}}
			Expect(k8sClient.Update(ctx, &user)).Should(Succeed())
			// wait until the webhook sees it: a new workspace with the template is denied
			Eventually(func() error {
				w := ws.DeepCopy()
				w.ObjectMeta = metav1.ObjectMeta{Name: "testws8-4", Namespace: ws.Namespace}
				return k8sClient.Create(ctx, w, client.DryRunAll)
			}, time.Second*10).Should(MatchError(ContainSubstring("is only for roles")))

			// the workspace can still be stopped, and updated while stopped. ws has the workspace from Create: a Get
			// from the cache of the manager may not have it yet
			ws.Spec.Replicas = ptr.To(int64(0))
			Expect(k8sClient.Update(ctx, &ws)).Should(Succeed())
			ws.Spec.Network = []cosmov1alpha1.NetworkRule{{PortNumber: 8080, CustomHostPrefix: "added"}}
			Expect(k8sClient.Update(ctx, &ws)).Should(Succeed())

			// starting it is denied. A denied update leaves ws as it is, with the resourceVersion of the last update:
			// a Get from the cache of the manager may return an older one, and the next update fails with a conflict
			ws.Spec.Replicas = ptr.To(int64(1))
			Expect(k8sClient.Update(ctx, &ws)).Should(MatchError(ContainSubstring("is only for roles")))
			ws.Spec.Replicas = nil // defaulted to 1
			Expect(k8sClient.Update(ctx, &ws)).Should(MatchError(ContainSubstring("is only for roles")))

			// changing the template to one of the roles is denied
			ws.Spec.Replicas = ptr.To(int64(0))
			otherTmpl := roleTmpl.DeepCopy()
			otherTmpl.SetName("role-removed-tmpl-2")
			otherTmpl.SetResourceVersion("")
			Expect(k8sClient.Create(ctx, otherTmpl)).Should(Succeed())
			waitSyncedToCache(otherTmpl)
			ws.Spec.Template.Name = otherTmpl.GetName()
			Expect(k8sClient.Update(ctx, &ws)).Should(MatchError(ContainSubstring("is only for roles")))
		})
	})

	Context("when creating workspace with required addon for template", func() {
		It("should pass", func() {
			ctx := context.Background()
			var err error

			err = k8sClient.Create(ctx, requireAddonTmpl)
			Expect(err).ShouldNot(HaveOccurred())
			waitSyncedToCache(requireAddonTmpl)

			err = k8sClient.Create(ctx, &requireAddon)
			Expect(err).ShouldNot(HaveOccurred())
			waitSyncedToCache(&requireAddon)

			user := cosmov1alpha1.User{
				ObjectMeta: metav1.ObjectMeta{Name: "testws-user-required-addon"},
				Spec: cosmov1alpha1.UserSpec{
					Roles:  []cosmov1alpha1.UserRole{{Name: "specific-role"}},
					Addons: []cosmov1alpha1.UserAddon{{Template: cosmov1alpha1.UserAddonTemplateRef{Name: requireAddon.Name}}},
				},
			}
			err = k8sClient.Create(ctx, &user)
			Expect(err).ShouldNot(HaveOccurred())
			waitSyncedToCache(&user)

			ns := corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: cosmov1alpha1.UserNamespace(user.Name)}}
			err = k8sClient.Create(ctx, &ns)
			Expect(err).ShouldNot(HaveOccurred())

			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws9",
					Namespace: cosmov1alpha1.UserNamespace(user.Name),
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: requireAddonTmpl.GetName()},
					Vars:     map[string]string{"DOMAIN": "example.com"},
				},
			}
			err = k8sClient.Create(ctx, &ws)
			Expect(err).ShouldNot(HaveOccurred())
		})
	})

	Context("when the required addons of the template of an existing workspace change", func() {
		It("should pass the updates, but deny changing the template to one that needs them", func() {
			ctx := context.Background()

			changingTmpl := requireAddonTmpl.DeepCopy()
			changingTmpl.SetName("changing-required-addons-tmpl")
			changingTmpl.SetResourceVersion("")
			Expect(k8sClient.Create(ctx, changingTmpl)).Should(Succeed())
			waitSyncedToCache(changingTmpl)

			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws9-3",
					Namespace: cosmov1alpha1.UserNamespace("testws-user-required-addon"),
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: changingTmpl.GetName()},
					Vars:     map[string]string{"DOMAIN": "example.com"},
				},
			}
			Expect(k8sClient.Create(ctx, &ws)).Should(Succeed())

			// the template now requires an addon that the user does not have
			changingTmpl.Annotations[cosmov1alpha1.TemplateAnnKeyRequiredAddons] = "required-addon,another-addon"
			Expect(k8sClient.Update(ctx, changingTmpl)).Should(Succeed())
			// wait until the webhook sees it: a new workspace with the template is denied
			Eventually(func() error {
				w := ws.DeepCopy()
				w.ObjectMeta = metav1.ObjectMeta{Name: "testws9-4", Namespace: ws.Namespace}
				return k8sClient.Create(ctx, w, client.DryRunAll)
			}, time.Second*10).Should(MatchError(ContainSubstring("requires useraddon")))

			// the workspace can still be updated, e.g. stopped
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(&ws), &ws)).Should(Succeed())
			ws.Spec.Replicas = ptr.To(int64(0))
			Expect(k8sClient.Update(ctx, &ws)).Should(Succeed())

			// changing the template to one that needs addons that the user does not have is denied
			otherTmpl := changingTmpl.DeepCopy()
			otherTmpl.SetName("changing-required-addons-tmpl-2")
			otherTmpl.SetResourceVersion("")
			Expect(k8sClient.Create(ctx, otherTmpl)).Should(Succeed())
			waitSyncedToCache(otherTmpl)
			ws.Spec.Template.Name = otherTmpl.GetName()
			Expect(k8sClient.Update(ctx, &ws)).Should(MatchError(ContainSubstring("requires useraddon")))
		})
	})

	Context("when creating workspace without required addon for template", func() {
		It("should deny", func() {
			ctx := context.Background()
			var err error

			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws9-2",
					Namespace: cosmov1alpha1.UserNamespace("testws-user-specific-role"),
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: requireAddonTmpl.GetName()},
					Vars:     map[string]string{"DOMAIN": "example.com"},
				},
			}
			err = k8sClient.Create(ctx, &ws)
			Expect(err).Should(HaveOccurred())
		})
	})
	DescribeTable("when creating workspace with invalid vars",
		func(vars map[string]string, wantErr string) {
			ctx := context.Background()
			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws-invalid-vars",
					Namespace: "cosmo-user-testuser-ws",
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: tmpl.GetName()},
					Vars:     vars,
				},
			}
			Expect(k8sClient.Create(ctx, &ws)).Should(MatchError(ContainSubstring(wantErr)))
		},
		Entry("❌ a var set by COSMO", map[string]string{"DOMAIN": "example.com", "USER": "bob"}, "var {{USER}} is set by COSMO"),
		Entry("❌ a var set by COSMO in braces", map[string]string{"DOMAIN": "example.com", "{{WORKSPACE_SERVICE_NAME}}": "svc"}, "var {{WORKSPACE_SERVICE_NAME}} is set by COSMO"),
		Entry("❌ a var which changes the structure of the template", map[string]string{"DOMAIN": "example.com", "IMAGE_TAG": "v1' # "}, "var {{IMAGE_TAG}}"),
		Entry("❌ the same var twice", map[string]string{"DOMAIN": "example.com", "IMAGE_TAG": "latest", "{{IMAGE_TAG}}": "v1"}, "vars IMAGE_TAG and {{IMAGE_TAG}} are the same var"),
	)

	Context("when the default of a var of a template changes", func() {
		// The webhook checks the vars only when they change. (The Instance of the workspace still fails to build, because
		// the value is no longer the default of the template; not checked here.)
		It("should not check the vars of an existing workspace when they do not change, but deny changing them", func() {
			ctx := context.Background()

			// the default of the template is not checked
			structTmpl := tmpl.DeepCopy()
			structTmpl.SetName("struct-default-tmpl")
			structTmpl.SetResourceVersion("")
			structTmpl.Spec.RequiredVars = []cosmov1alpha1.RequiredVarSpec{{Var: "{{DOMAIN}}"}, {Var: "{{IMAGE_TAG}}", Default: "v1' # "}}
			Expect(k8sClient.Create(ctx, structTmpl)).Should(Succeed())
			waitSyncedToCache(structTmpl)

			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws-struct-default",
					Namespace: "cosmo-user-testuser-ws",
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: structTmpl.GetName()},
					Vars:     map[string]string{"DOMAIN": "example.com", "IMAGE_TAG": "v1' # "},
				},
			}
			Expect(k8sClient.Create(ctx, &ws)).Should(Succeed())

			structTmpl.Spec.RequiredVars = tmpl.Spec.RequiredVars
			Expect(k8sClient.Update(ctx, structTmpl)).Should(Succeed())
			// wait until the webhook sees it: a new workspace with the value is denied
			Eventually(func() error {
				w := ws.DeepCopy()
				w.ObjectMeta = metav1.ObjectMeta{Name: "testws-struct-default-2", Namespace: ws.Namespace}
				return k8sClient.Create(ctx, w, client.DryRunAll)
			}, time.Second*10).Should(MatchError(ContainSubstring("var {{IMAGE_TAG}}")))

			// the webhook passes other updates of the workspace
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(&ws), &ws)).Should(Succeed())
			ws.Spec.Replicas = ptr.To(int64(0))
			Expect(k8sClient.Update(ctx, &ws)).Should(Succeed())

			// changing the vars is denied
			ws.Spec.Vars["DOMAIN"] = "example.org"
			Expect(k8sClient.Update(ctx, &ws)).Should(MatchError(ContainSubstring("var {{IMAGE_TAG}}")))
		})
	})

	Context("when a template stops requiring a var set by COSMO", func() {
		It("should pass the updates of an existing workspace with the var, but deny changing its vars", func() {
			ctx := context.Background()

			userVarTmpl := tmpl.DeepCopy()
			userVarTmpl.SetName("user-var-tmpl")
			userVarTmpl.SetResourceVersion("")
			userVarTmpl.Spec.RequiredVars = append(userVarTmpl.Spec.RequiredVars, cosmov1alpha1.RequiredVarSpec{Var: "{{USER}}"})
			Expect(k8sClient.Create(ctx, userVarTmpl)).Should(Succeed())
			waitSyncedToCache(userVarTmpl)

			// the template requires the var, so the var is accepted (but COSMO sets its value)
			ws := cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testws-user-var",
					Namespace: "cosmo-user-testuser-ws",
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Template: cosmov1alpha1.TemplateRef{Name: userVarTmpl.GetName()},
					Vars:     map[string]string{"DOMAIN": "example.com", "USER": "bob"},
				},
			}
			Expect(k8sClient.Create(ctx, &ws)).Should(Succeed())

			userVarTmpl.Spec.RequiredVars = tmpl.Spec.RequiredVars
			Expect(k8sClient.Update(ctx, userVarTmpl)).Should(Succeed())
			// wait until the webhook sees it: a new workspace with the var is denied
			Eventually(func() error {
				w := ws.DeepCopy()
				w.ObjectMeta = metav1.ObjectMeta{Name: "testws-user-var-2", Namespace: ws.Namespace}
				return k8sClient.Create(ctx, w, client.DryRunAll)
			}, time.Second*10).Should(MatchError(ContainSubstring("var {{USER}} is set by COSMO")))

			// the workspace can still be updated, e.g. stopped
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(&ws), &ws)).Should(Succeed())
			ws.Spec.Replicas = ptr.To(int64(0))
			Expect(k8sClient.Update(ctx, &ws)).Should(Succeed())

			// changing the vars is denied
			ws.Spec.Vars["IMAGE_TAG"] = "v1"
			Expect(k8sClient.Update(ctx, &ws)).Should(MatchError(ContainSubstring("var {{USER}} is set by COSMO")))
		})
	})
})

func TestNetworkRulesByService(t *testing.T) {
	type args struct {
		svcPorts []corev1.ServicePort
	}
	tests := []struct {
		name string
		args args
		want []cosmov1alpha1.NetworkRule
	}{
		{
			name: "✅ OK",
			args: args{
				svcPorts: []corev1.ServicePort{
					{
						Name:     "main",
						Port:     int32(7777),
						Protocol: corev1.ProtocolTCP,
					},
					{
						Name:       "main2",
						Port:       int32(7778),
						Protocol:   corev1.ProtocolTCP,
						TargetPort: intstr.FromInt(32001),
					},
				},
			},
			want: []cosmov1alpha1.NetworkRule{
				{
					CustomHostPrefix: "main",
					PortNumber:       7777,
				},
				{
					CustomHostPrefix: "main2",
					PortNumber:       7778,
					TargetPortNumber: ptr.To(int32(32001)),
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := networkRulesByServicePorts(tt.args.svcPorts)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NetworkRulesByService() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_appendNetworkRuleIfNotExist(t *testing.T) {
	type args struct {
		ws      *cosmov1alpha1.Workspace
		netRule cosmov1alpha1.NetworkRule
	}
	tests := []struct {
		name string
		args args
		want *cosmov1alpha1.Workspace
	}{
		{
			name: "✅ OK",
			args: args{
				ws: &cosmov1alpha1.Workspace{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "ws1",
						Namespace: "cosmo-user-xxx",
					},
					Spec: cosmov1alpha1.WorkspaceSpec{
						Network: []cosmov1alpha1.NetworkRule{
							{
								CustomHostPrefix: "main",
								Protocol:         "http",
								PortNumber:       8080,
								HTTPPath:         "/",
							},
						},
					},
				},
				netRule: cosmov1alpha1.NetworkRule{
					Protocol:   "http",
					PortNumber: 8081,
					HTTPPath:   "/",
				},
			},
			want: &cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "ws1",
					Namespace: "cosmo-user-xxx",
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Network: []cosmov1alpha1.NetworkRule{
						{
							CustomHostPrefix: "main",
							Protocol:         "http",
							PortNumber:       8080,
							HTTPPath:         "/",
						},
						{
							Protocol:   "http",
							PortNumber: 8081,
							HTTPPath:   "/",
						},
					},
				},
			},
		},
		{
			name: "✅ not append",
			args: args{
				ws: &cosmov1alpha1.Workspace{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "ws1",
						Namespace: "cosmo-user-xxx",
					},
					Spec: cosmov1alpha1.WorkspaceSpec{
						Network: []cosmov1alpha1.NetworkRule{
							{
								CustomHostPrefix: "main",
								Protocol:         "http",
								PortNumber:       8080,
								HTTPPath:         "/",
							},
						},
					},
				},
				netRule: cosmov1alpha1.NetworkRule{
					CustomHostPrefix: "main",
					Protocol:         "http",
					PortNumber:       8080,
					HTTPPath:         "/",
					Public:           true,
				},
			},
			want: &cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "ws1",
					Namespace: "cosmo-user-xxx",
				},
				Spec: cosmov1alpha1.WorkspaceSpec{
					Network: []cosmov1alpha1.NetworkRule{
						{
							CustomHostPrefix: "main",
							Protocol:         "http",
							PortNumber:       8080,
							HTTPPath:         "/",
						},
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appendNetworkRuleIfNotExist(tt.args.ws, tt.args.netRule)
			got, _ := json.Marshal(tt.args.ws)
			want, _ := json.Marshal(tt.want)
			if string(got) != string(want) {
				t.Errorf("appendNetworkRuleIfNotExist() = %v, want %v", string(got), string(want))
			}
		})
	}
}

func Test_sortNetworkRule(t *testing.T) {
	type args struct {
		netRules []cosmov1alpha1.NetworkRule
		cfg      cosmov1alpha1.Config
	}
	tests := []struct {
		name string
		args args
		want []cosmov1alpha1.NetworkRule
	}{
		{
			name: "✅ OK",
			args: args{
				netRules: []cosmov1alpha1.NetworkRule{
					{
						Protocol:   "http",
						PortNumber: 8080,
						HTTPPath:   "/",
					},
					{
						CustomHostPrefix: "main",
						Protocol:         "http",
						PortNumber:       8080,
						HTTPPath:         "/",
					},
					{
						Protocol:   "http",
						PortNumber: 8081,
						HTTPPath:   "/dev",
					},
					{
						CustomHostPrefix: "bbb",
						Protocol:         "http",
						PortNumber:       8080,
						HTTPPath:         "/",
					},
					{
						CustomHostPrefix: "aaa",
						Protocol:         "http",
						PortNumber:       8080,
						HTTPPath:         "/",
					},
				},
				cfg: cosmov1alpha1.Config{
					ServiceMainPortName: "main",
				},
			},
			want: []cosmov1alpha1.NetworkRule{
				// main
				{
					CustomHostPrefix: "main",
					Protocol:         "http",
					PortNumber:       8080,
					HTTPPath:         "/",
				},
				// no name and longer path
				{
					Protocol:   "http",
					PortNumber: 8081,
					HTTPPath:   "/dev",
				},
				// no name and shorter path
				{
					Protocol:   "http",
					PortNumber: 8080,
					HTTPPath:   "/",
				},
				// order of name
				{
					CustomHostPrefix: "aaa",
					Protocol:         "http",
					PortNumber:       8080,
					HTTPPath:         "/",
				},
				{
					CustomHostPrefix: "bbb",
					Protocol:         "http",
					PortNumber:       8080,
					HTTPPath:         "/",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sorted := sortNetworkRule(tt.args.netRules, tt.args.cfg)
			got, _ := json.MarshalIndent(sorted, " ", "  ")
			want, _ := json.MarshalIndent(tt.want, " ", "  ")
			if string(got) != string(want) {
				t.Errorf("sortNetworkRule() got = %v", string(got))
				t.Errorf("diff: %v", cmp.Diff(string(got), string(want)))
			}
		})
	}
}

func Test_checkServicePortConflicts(t *testing.T) {
	rule := func(port int32, target *int32, path string) cosmov1alpha1.NetworkRule {
		return cosmov1alpha1.NetworkRule{Protocol: "http", PortNumber: port, TargetPortNumber: target, HTTPPath: path}
	}
	root := rule(80, nil, "/")
	sameTarget := rule(80, ptr.To(int32(80)), "/same")
	zeroTarget := rule(80, ptr.To(int32(0)), "/zero")
	api := rule(80, ptr.To(int32(8080)), "/api")
	other := rule(3000, nil, "/")
	tests := []struct {
		name    string
		rules   []cosmov1alpha1.NetworkRule
		old     []cosmov1alpha1.NetworkRule
		wantErr bool
	}{
		{name: "different ports", rules: []cosmov1alpha1.NetworkRule{root, other}},
		{name: "the same target port", rules: []cosmov1alpha1.NetworkRule{root, sameTarget, zeroTarget}},
		{name: "another target port", rules: []cosmov1alpha1.NetworkRule{root, api}, wantErr: true},
		{name: "another target port added to an existing rule", rules: []cosmov1alpha1.NetworkRule{root, api}, old: []cosmov1alpha1.NetworkRule{root}, wantErr: true},
		{name: "existing rules with another target port", rules: []cosmov1alpha1.NetworkRule{root, api}, old: []cosmov1alpha1.NetworkRule{root, api}},
		{name: "a rule added to existing rules with another target port", rules: []cosmov1alpha1.NetworkRule{root, api, other}, old: []cosmov1alpha1.NetworkRule{root, api}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := checkServicePortConflicts(tt.rules, tt.old); (err != nil) != tt.wantErr {
				t.Errorf("checkServicePortConflicts() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
