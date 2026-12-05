package user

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

var _ = Describe("UpdateUserDisplayNameWithKubeClient", func() {
	It("sets the display name", func() {
		scheme := runtime.NewScheme()
		Expect(cosmov1alpha1.AddToScheme(scheme)).Should(Succeed())
		c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(&cosmov1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{Name: "tom"},
			Spec:       cosmov1alpha1.UserSpec{DisplayName: "Tom"},
		}).Build()
		kc := kosmo.NewClient(c)
		o := &UpdateDisplayNameOption{
			RootOptions: &cli.RootOptions{KosmoClient: &kc, Logr: clog.NewLogger(logr.Discard())},
			UserName:    "tom",
			DisplayName: "Tom Riddle",
		}

		got, err := o.UpdateUserDisplayNameWithKubeClient(context.Background())
		Expect(err).ShouldNot(HaveOccurred())
		Expect(got.DisplayName).Should(Equal("Tom Riddle"))

		user := cosmov1alpha1.User{}
		Expect(c.Get(context.Background(), client.ObjectKey{Name: "tom"}, &user)).Should(Succeed())
		Expect(user.Spec.DisplayName).Should(Equal("Tom Riddle"))
	})
})
