package webhooks

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"

	//+kubebuilder:scaffold:imports

	"github.com/cosmo-workspace/cosmo/pkg/clog"
	kubeutiltest "github.com/cosmo-workspace/cosmo/pkg/kubeutil/test"
)

const (
	instControllerFieldManager string = "cosmo-instance-controller"
)

// These tests use Ginkgo (BDD-style Go testing framework). Refer to
// http://onsi.github.io/ginkgo/ to learn more about Ginkgo.

var (
	cfg       *rest.Config
	k8sClient client.Client
	testEnv   *envtest.Environment
	ctx       context.Context
	cancel    context.CancelFunc
)

// waitSyncedToCache waits until the object is synced to the webhook's cache.
// k8sClient is the manager's client, which reads from the same cache as the webhooks.
// Call it after creating an object that the webhooks read in the next request (Templates, ClusterTemplates and Users),
// or the webhooks may not find it yet.
func waitSyncedToCache(obj client.Object) {
	Eventually(func() error {
		return k8sClient.Get(context.Background(), client.ObjectKeyFromObject(obj), obj)
	}, time.Second*10).Should(Succeed())
}

const DefaultURLBase = "https://{{NETRULE_GROUP}}-{{INSTANCE}}-{{USER_NAME}}.domain"

func init() {
	utilruntime.Must(cosmov1alpha1.AddToScheme(scheme.Scheme))
	//+kubebuilder:scaffold:scheme
}

func TestWebhooks(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Webhooks Suite")
}

var _ = BeforeSuite(func() {
	logf.SetLogger(zap.New(zap.WriteTo(GinkgoWriter), zap.UseDevMode(true)))
	// logf.SetLogger(zap.New(zap.WriteTo(GinkgoWriter),
	// 	zap.UseFlagOptions(&zap.Options{
	// 		Development: true,
	// 		Level:       zapcore.Level(-clog.LEVEL_DEBUG_ALL)})))

	ctx, cancel = context.WithCancel(ctrl.SetupSignalHandler())

	By("bootstrapping test environment")

	testEnv = &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "config", "crd", "bases")},
		ErrorIfCRDPathMissing: true,
		WebhookInstallOptions: envtest.WebhookInstallOptions{
			Paths: []string{filepath.Join("..", "..", "config", "webhook")},
		},
	}

	var err error
	cfg, err = testEnv.Start()
	Expect(err).NotTo(HaveOccurred())
	Expect(cfg).NotTo(BeNil())

	// the webhooks may not answer in the default timeout when the machine is busy
	c, err := client.New(cfg, client.Options{Scheme: scheme.Scheme})
	Expect(err).NotTo(HaveOccurred())
	err = kubeutiltest.SetWebhookTimeout(ctx, c, kubeutiltest.MaxWebhookTimeoutSeconds)
	Expect(err).NotTo(HaveOccurred())

	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:  scheme.Scheme,
		Metrics: server.Options{BindAddress: "0"},
		WebhookServer: webhook.NewServer(webhook.Options{
			CertDir: testEnv.WebhookInstallOptions.LocalServingCertDir,
			Port:    testEnv.WebhookInstallOptions.LocalServingPort,
		}),
	})
	Expect(err).NotTo(HaveOccurred())

	// the manager's client, with a timeout of the reads from the cache, which does not end when the manager stopped
	// and retries the writes which failed because a webhook did not answer in time
	k8sClient = kubeutiltest.WebhookRetryClient{
		Client:  kubeutiltest.TimeoutClient{Client: mgr.GetClient(), Timeout: time.Second * 30},
		Timeout: time.Minute * 2,
	}
	Expect(k8sClient).NotTo(BeNil())

	(&InstanceMutationWebhookHandler{
		Client:  k8sClient,
		Log:     clog.NewLogger(ctrl.Log.WithName("InstanceMutationWebhookHandler")),
		Decoder: admission.NewDecoder(mgr.GetScheme()),
	}).SetupWebhookWithManager(mgr)

	(&InstanceValidationWebhookHandler{
		Client:       k8sClient,
		Log:          clog.NewLogger(ctrl.Log.WithName("InstanceValidationWebhookHandler")),
		Decoder:      admission.NewDecoder(mgr.GetScheme()),
		FieldManager: instControllerFieldManager,
	}).SetupWebhookWithManager(mgr)

	(&WorkspaceMutationWebhookHandler{
		Client:  k8sClient,
		Log:     clog.NewLogger(ctrl.Log.WithName("WorkspaceMutationWebhookHandler")),
		Decoder: admission.NewDecoder(mgr.GetScheme()),
	}).SetupWebhookWithManager(mgr)

	(&WorkspaceValidationWebhookHandler{
		Client:  k8sClient,
		Log:     clog.NewLogger(ctrl.Log.WithName("WorkspaceValidationWebhookHandler")),
		Decoder: admission.NewDecoder(mgr.GetScheme()),
	}).SetupWebhookWithManager(mgr)

	(&UserMutationWebhookHandler{
		Client:  k8sClient,
		Log:     clog.NewLogger(ctrl.Log.WithName("UserMutationWebhookHandler")),
		Decoder: admission.NewDecoder(mgr.GetScheme()),
	}).SetupWebhookWithManager(mgr)

	(&UserValidationWebhookHandler{
		Client:  k8sClient,
		Log:     clog.NewLogger(ctrl.Log.WithName("UserValidationWebhookHandler")),
		Decoder: admission.NewDecoder(mgr.GetScheme()),
	}).SetupWebhookWithManager(mgr)

	(&TemplateValidationWebhookHandler{
		Client:  k8sClient,
		Log:     clog.NewLogger(ctrl.Log.WithName("TemplateValidationWebhook")),
		Decoder: admission.NewDecoder(mgr.GetScheme()),
	}).SetupWebhookWithManager(mgr)

	go func() {
		defer GinkgoRecover()
		err := mgr.Start(ctx)
		// The manager stops only by cancel() in AfterSuite. If it stops before, the webhooks and the cache of
		// k8sClient no longer work: stop the tests with the error, which would be shown only when the running test ends.
		if ctx.Err() == nil {
			AbortSuite(fmt.Sprintf("the manager stopped: %v", err))
		}
	}()

	// wait until the webhook server is started, or the tests fail on the first requests
	Eventually(func() error {
		return mgr.GetWebhookServer().StartedChecker()(nil)
	}, time.Second*30).Should(Succeed())

	Expect(err).NotTo(HaveOccurred())
	Expect(k8sClient).NotTo(BeNil())

})

var _ = AfterSuite(func() {
	cancel()
	By("tearing down the test environment")
	err := testEnv.Stop()
	Expect(err).NotTo(HaveOccurred())
})
