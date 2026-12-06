package workspace

import (
	"context"

	"github.com/go-logr/logr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"github.com/cosmo-workspace/cosmo/pkg/cli"
	"github.com/cosmo-workspace/cosmo/pkg/clog"
	"github.com/cosmo-workspace/cosmo/pkg/kosmo"
)

var _ = Describe("workspace update with the Kubernetes API", func() {
	var (
		c   client.Client
		opt *cli.RootOptions
		key = client.ObjectKey{Name: "ws1", Namespace: cosmov1alpha1.UserNamespace("tom")}
	)

	BeforeEach(func() {
		scheme := runtime.NewScheme()
		Expect(cosmov1alpha1.AddToScheme(scheme)).Should(Succeed())
		c = fake.NewClientBuilder().WithScheme(scheme).WithObjects(
			&cosmov1alpha1.User{ObjectMeta: metav1.ObjectMeta{Name: "tom"}},
			&cosmov1alpha1.Template{ObjectMeta: metav1.ObjectMeta{Name: "tmpl1"}},
			&cosmov1alpha1.Workspace{
				ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
				Spec:       cosmov1alpha1.WorkspaceSpec{Template: cosmov1alpha1.TemplateRef{Name: "tmpl1"}},
			},
		).Build()
		kc := kosmo.NewClient(c)
		opt = &cli.RootOptions{KosmoClient: &kc, Logr: clog.NewLogger(logr.Discard())}
	})

	It("updates the delete policy of the workspace of the user", func() {
		o := &UpdateDeletePolicyOption{RootOptions: opt, WorkspaceName: "ws1", UserName: "tom", DeletePolicy: "keep"}
		_, err := o.UpdateWorkspaceWithKubeClient(context.Background())
		Expect(err).ShouldNot(HaveOccurred())

		ws := cosmov1alpha1.Workspace{}
		Expect(c.Get(context.Background(), key, &ws)).Should(Succeed())
		Expect(cosmov1alpha1.KeepResourceDeletePolicy(&ws)).Should(BeTrue())
	})

	It("gets the workspace of the user to update its vars", func() {
		o := &UpdateVarsOption{RootOptions: opt, WorkspaceName: "ws1", UserName: "tom"}
		got, err := o.GetWorkspaceWithKubeClient(context.Background())
		Expect(err).ShouldNot(HaveOccurred())
		Expect(got.Name).Should(Equal("ws1"))
	})

	It("updates the vars of the workspace of the user", func() {
		o := &UpdateVarsOption{RootOptions: opt, WorkspaceName: "ws1", UserName: "tom", vars: map[string]string{"A": "b"}}
		_, err := o.UpdateWorkspaceWithKubeClient(context.Background())
		Expect(err).ShouldNot(HaveOccurred())

		ws := cosmov1alpha1.Workspace{}
		Expect(c.Get(context.Background(), key, &ws)).Should(Succeed())
		Expect(ws.Spec.Vars).Should(HaveKeyWithValue("A", "b"))
	})
})
