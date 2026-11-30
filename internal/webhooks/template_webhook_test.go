package webhooks

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
)

var _ = Describe("Template webhook", func() {
	BeforeEach(func() {
		ctx := context.Background()
		k8sClient.DeleteAllOf(ctx, &cosmov1alpha1.Template{})
		k8sClient.DeleteAllOf(ctx, &cosmov1alpha1.ClusterTemplate{})

		// wait until the deletion is synced to the webhook's cache
		Eventually(func() (int, error) {
			var tmpls cosmov1alpha1.TemplateList
			if err := k8sClient.List(ctx, &tmpls); err != nil {
				return 0, err
			}
			var ctmpls cosmov1alpha1.ClusterTemplateList
			if err := k8sClient.List(ctx, &ctmpls); err != nil {
				return 0, err
			}
			return len(tmpls.Items) + len(ctmpls.Items), nil
		}, time.Second*10).Should(BeZero())
	})
	Context("when creating Template and the same name Template exist", func() {
		It("should deny", func() {
			ctx := context.Background()
			tmpl1 := cosmov1alpha1.Template{
				ObjectMeta: metav1.ObjectMeta{
					Name: "tmpl1",
				},
			}
			err := k8sClient.Create(ctx, &tmpl1)
			Expect(err).ShouldNot(HaveOccurred())
			waitSyncedToCache(&tmpl1)

			tmpl2 := cosmov1alpha1.Template{
				ObjectMeta: metav1.ObjectMeta{
					Name: "tmpl1",
				},
			}
			err = k8sClient.Create(ctx, &tmpl2)
			Expect(err).Should(HaveOccurred())
		})
	})
	Context("when creating ClusterTemplate and the same name Template exist", func() {
		It("should deny", func() {
			ctx := context.Background()
			tmpl1 := cosmov1alpha1.Template{
				ObjectMeta: metav1.ObjectMeta{
					Name: "tmpl1",
				},
			}
			err := k8sClient.Create(ctx, &tmpl1)
			Expect(err).ShouldNot(HaveOccurred())
			waitSyncedToCache(&tmpl1)

			tmpl2 := cosmov1alpha1.ClusterTemplate{
				ObjectMeta: metav1.ObjectMeta{
					Name: "tmpl1",
				},
			}
			err = k8sClient.Create(ctx, &tmpl2)
			Expect(err).Should(HaveOccurred())
		})
	})
	Context("when creating Template and the same name ClusterTemplate exist", func() {
		It("should deny", func() {
			ctx := context.Background()
			tmpl1 := cosmov1alpha1.ClusterTemplate{
				ObjectMeta: metav1.ObjectMeta{
					Name: "tmpl1",
				},
			}
			err := k8sClient.Create(ctx, &tmpl1)
			Expect(err).ShouldNot(HaveOccurred())
			waitSyncedToCache(&tmpl1)

			tmpl2 := cosmov1alpha1.Template{
				ObjectMeta: metav1.ObjectMeta{
					Name: "tmpl1",
				},
			}
			err = k8sClient.Create(ctx, &tmpl2)
			Expect(err).Should(HaveOccurred())
		})
	})
})

// waitSyncedToCache waits until the object is synced to the webhook's cache.
// k8sClient is the manager's client, which reads from the same cache as the webhooks.
func waitSyncedToCache(obj client.Object) {
	Eventually(func() error {
		return k8sClient.Get(context.Background(), client.ObjectKeyFromObject(obj), obj)
	}, time.Second*10).Should(Succeed())
}
