package cmd

import (
	"bytes"
	"context"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	eventsv1 "k8s.io/api/events/v1"
	apierrs "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"github.com/cosmo-workspace/cosmo/pkg/auth/password"
	"github.com/cosmo-workspace/cosmo/pkg/cli"
	"github.com/cosmo-workspace/cosmo/pkg/kosmo"
)

// The tests of the commands with -k (the Kubernetes API) run cosmoctl on a fake API server with:
//   - the workspace template tmpl1, which requires the var VAR1, and the user addon template addon1
//   - the user tom with the password "old", the workspaces ws1 (running, with a network rule at the port 8081) and
//     ws0 (stopped), and an event
//   - the user ws1 and its workspace tom (with a network rule at the port 8082), so that a command which mixes up
//     the names of the user and the workspace fails or changes the wrong resources

const (
	testUser    = "tom"
	oldPassword = "old"
)

var testUserNamespace = cosmov1alpha1.UserNamespace(testUser)

func newFakeCluster() client.Client {
	return newFakeClusterWithNamespaceDelay(0)
}

// newFakeClusterWithNamespaceDelay is newFakeCluster, where the namespace of a new user is created after the delay
func newFakeClusterWithNamespaceDelay(namespaceDelay time.Duration) client.Client {
	scheme := runtime.NewScheme()
	Expect(clientgoscheme.AddToScheme(scheme)).Should(Succeed())
	Expect(cosmov1alpha1.AddToScheme(scheme)).Should(Succeed())

	user := func(name string) *cosmov1alpha1.User {
		return &cosmov1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{Name: name},
			Spec:       cosmov1alpha1.UserSpec{DisplayName: name, AuthType: cosmov1alpha1.UserAuthTypePasswordSecert},
			Status: cosmov1alpha1.UserStatus{Namespace: cosmov1alpha1.ObjectRef{
				ObjectReference: corev1.ObjectReference{Name: cosmov1alpha1.UserNamespace(name)}}},
		}
	}
	workspace := func(user, name string, replicas int64, port int32) *cosmov1alpha1.Workspace {
		return &cosmov1alpha1.Workspace{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: cosmov1alpha1.UserNamespace(user)},
			Spec: cosmov1alpha1.WorkspaceSpec{
				Template: cosmov1alpha1.TemplateRef{Name: "tmpl1"},
				Replicas: ptr.To(replicas),
				Vars:     map[string]string{"VAR1": "a"},
				Network:  []cosmov1alpha1.NetworkRule{{Protocol: "http", PortNumber: port, HTTPPath: "/"}},
			},
		}
	}
	objs := []client.Object{
		&cosmov1alpha1.Template{
			ObjectMeta: metav1.ObjectMeta{Name: "tmpl1", Labels: map[string]string{
				cosmov1alpha1.TemplateLabelKeyType: cosmov1alpha1.TemplateLabelEnumTypeWorkspace}},
			Spec: cosmov1alpha1.TemplateSpec{RequiredVars: []cosmov1alpha1.RequiredVarSpec{{Var: "VAR1"}}},
		},
		&cosmov1alpha1.Template{
			ObjectMeta: metav1.ObjectMeta{Name: "addon1", Labels: map[string]string{
				cosmov1alpha1.TemplateLabelKeyType: cosmov1alpha1.TemplateLabelEnumTypeUserAddon}},
		},
		user(testUser),
		workspace(testUser, "ws1", 1, 8081),
		workspace(testUser, "ws0", 0, 8081),
		&eventsv1.Event{
			ObjectMeta: metav1.ObjectMeta{Name: "ev1", Namespace: testUserNamespace},
			EventTime:  metav1.NewMicroTime(time.Now()),
			Reason:     "Tested", Note: "the event of the test", Type: corev1.EventTypeNormal,
			Regarding: corev1.ObjectReference{Kind: "Workspace", Name: "ws1", Namespace: testUserNamespace},
		},
		user("ws1"),
		workspace("ws1", testUser, 1, 8082),
	}

	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).
		WithInterceptorFuncs(interceptor.Funcs{
			Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
				if err := c.Create(ctx, obj, opts...); err != nil {
					return err
				}
				// as the controller-manager does, create the namespace of a new user, and give a new user of
				// password-secret a default password
				u, ok := obj.(*cosmov1alpha1.User)
				if !ok {
					return nil
				}
				ns := corev1.Namespace{}
				ns.SetName(cosmov1alpha1.UserNamespace(u.Name))
				if namespaceDelay > 0 {
					time.AfterFunc(namespaceDelay, func() {
						defer GinkgoRecover()
						Expect(c.Create(context.Background(), &ns)).Should(Succeed())
					})
				} else if err := c.Create(ctx, &ns); err != nil && !apierrs.IsAlreadyExists(err) {
					return err
				}
				if u.Spec.AuthType == cosmov1alpha1.UserAuthTypePasswordSecert {
					return password.ResetPassword(ctx, c, u.Name)
				}
				return nil
			},
		}).Build()
	Expect(password.RegisterPassword(context.Background(), c, testUser, []byte(oldPassword))).Should(Succeed())
	return c
}

// runKube runs cosmoctl with -k on the cluster c, with the input stdin, and returns the output.
func runKube(c client.Client, stdin string, args ...string) (string, error) {
	kc := kosmo.NewClient(c)
	o := cli.NewRootOptions()
	o.KosmoClient = &kc

	rootCmd := NewRootCmd(o)
	out := bytes.Buffer{}
	rootCmd.SetIn(strings.NewReader(stdin))
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs(append(args, "-k", "-v", "-1"))
	err := rootCmd.Execute()
	return out.String(), err
}

func getUser(c client.Client, name string) *cosmov1alpha1.User {
	u := cosmov1alpha1.User{}
	Expect(c.Get(context.Background(), client.ObjectKey{Name: name}, &u)).Should(Succeed())
	return &u
}

func getWorkspace(c client.Client, user, name string) *cosmov1alpha1.Workspace {
	ws := cosmov1alpha1.Workspace{}
	key := client.ObjectKey{Namespace: cosmov1alpha1.UserNamespace(user), Name: name}
	Expect(c.Get(context.Background(), key, &ws)).Should(Succeed())
	return &ws
}

func exists(c client.Client, key client.ObjectKey, obj client.Object) bool {
	err := c.Get(context.Background(), key, obj)
	if client.IgnoreNotFound(err) != nil {
		Expect(err).ShouldNot(HaveOccurred())
	}
	return err == nil
}
