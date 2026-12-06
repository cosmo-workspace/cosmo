package main

import (
	_ "embed"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	_ "k8s.io/client-go/plugin/pkg/client/auth"
	klog "k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics/filters"
	"sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	traefikv1 "github.com/cosmo-workspace/cosmo/third_party/traefik/v1alpha1"

	"github.com/cosmo-workspace/cosmo/internal/controllers"
	"github.com/cosmo-workspace/cosmo/internal/traefikplugins"
	"github.com/cosmo-workspace/cosmo/internal/webhooks"
	"github.com/cosmo-workspace/cosmo/pkg/clog"
	"github.com/cosmo-workspace/cosmo/pkg/workspace"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	// +kubebuilder:scaffold:imports
)

const (
	controllerFieldManager string = "cosmo-instance-controller"
)

const (
	instController        string = "cosmo-instance-controller"
	clusterInstController string = "cosmo-cluster-instance-controller"
	tmplController        string = "cosmo-template-controller"
	clusterTmplController string = "cosmo-cluster-template-controller"
	userController        string = "cosmo-user-controller"
	wsController          string = "cosmo-workspace-controller"
	wsStatController      string = "cosmo-workspace-status-controller"
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
	o        = &option{}

	//go:embed traefik-plugins.tar.gz
	traefikPluginFileContent []byte
)

type option struct {
	ZapOpts zap.Options

	Port                     int
	MetricsAddr              string
	SecureMetrics            bool
	ProbeAddr                string
	EnableLeaderElection     bool
	StatusCheckIntervals     int64
	CertDir                  string
	WorkspaceURLBaseProtocol string
	TraefikIngressRouteCfg   workspace.TraefikIngressRouteConfig
	TraefikDeployment        types.NamespacedName
	DashboardRoleBinding     controllers.DashboardRoleBinding
}

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(cosmov1alpha1.AddToScheme(scheme))
	utilruntime.Must(traefikv1.AddToScheme(scheme))
	// +kubebuilder:scaffold:scheme
}

func main() {
	rootCmd := &cobra.Command{
		Use:   "controller-manager",
		Short: "cosmo controller manager",
		Long: `
cosmo controller manager
Complete documentation is available at http://github.com/cosmo-workspace/cosmo

MIT 2023 cosmo-workspace/cosmo
`,
		Version: "v1.0.0-rc8 cosmo-workspace 2023",
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			ctrl.SetLogger(zap.New(zap.UseFlagOptions(&o.ZapOpts)))

			// an empty name makes the private routes of Workspaces refer to no middleware
			if o.TraefikIngressRouteCfg.StripHeadersMiddleware.Name == "" {
				return fmt.Errorf("--traefik-strip-headers-middleware must not be empty")
			}
			// the middleware to remove the username headers is in the same namespace as the authen middleware
			o.TraefikIngressRouteCfg.StripHeadersMiddleware.Namespace = o.TraefikIngressRouteCfg.AuthenMiddleware.Namespace

			printVersion(cmd)
			printOptions()

			mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
				Scheme:                 scheme,
				Metrics:                metricsServerOptions(o.MetricsAddr, o.SecureMetrics),
				HealthProbeBindAddress: o.ProbeAddr,
				LeaderElection:         o.EnableLeaderElection,
				LeaderElectionID:       "04c57811.cosmo-workspace",
				// release the lease when the manager stops, after all its runnables (the controllers, the webhooks
				// and the servers) have stopped, so that the new pod of a rollout becomes the leader at once instead
				// of after the lease expires. This needs the program to exit right after the manager stops, as it
				// does below.
				LeaderElectionReleaseOnCancel: true,
				WebhookServer: webhook.NewServer(webhook.Options{
					Port:    o.Port,
					CertDir: o.CertDir,
				}),
			})
			if err != nil {
				setupLog.Error(err, "unable to start manager")
				os.Exit(1)
			}

			if err = (&controllers.InstanceReconciler{
				Client:   mgr.GetClient(),
				Recorder: mgr.GetEventRecorderFor(instController),
				Scheme:   mgr.GetScheme(),
				Domain:   o.TraefikIngressRouteCfg.Domain,
			}).SetupWithManager(mgr, controllerFieldManager); err != nil {
				setupLog.Error(err, "unable to create controller", "controller", instController)
				os.Exit(1)
			}
			if err = (&controllers.TemplateReconciler{
				Client:       mgr.GetClient(),
				Recorder:     mgr.GetEventRecorderFor(tmplController),
				Scheme:       mgr.GetScheme(),
				FieldManager: controllerFieldManager,
			}).SetupWithManager(mgr); err != nil {
				setupLog.Error(err, "unable to create controller", "controller", tmplController)
				os.Exit(1)
			}
			if err = (&controllers.ClusterInstanceReconciler{
				Client:   mgr.GetClient(),
				Recorder: mgr.GetEventRecorderFor(clusterInstController),
				Scheme:   mgr.GetScheme(),
				Domain:   o.TraefikIngressRouteCfg.Domain,
			}).SetupWithManager(mgr, controllerFieldManager); err != nil {
				setupLog.Error(err, "unable to create controller", "controller", clusterInstController)
				os.Exit(1)
			}
			if err = (&controllers.ClusterTemplateReconciler{
				Client:       mgr.GetClient(),
				Recorder:     mgr.GetEventRecorderFor(clusterTmplController),
				Scheme:       mgr.GetScheme(),
				FieldManager: controllerFieldManager,
			}).SetupWithManager(mgr); err != nil {
				setupLog.Error(err, "unable to create controller", "controller", clusterTmplController)
				os.Exit(1)
			}
			if err = (&controllers.WorkspaceReconciler{
				Client:   mgr.GetClient(),
				Recorder: mgr.GetEventRecorderFor(wsController),
				Scheme:   mgr.GetScheme(),

				TraefikIngressRouteCfg: &o.TraefikIngressRouteCfg,
				URLBaseProtocol:        o.WorkspaceURLBaseProtocol,
			}).SetupWithManager(mgr); err != nil {
				setupLog.Error(err, "unable to create controller", "controller", wsController)
				os.Exit(1)
			}
			if err = (&controllers.WorkspaceStatusReconciler{
				Client:   mgr.GetClient(),
				Recorder: mgr.GetEventRecorderFor(wsStatController),
				Scheme:   mgr.GetScheme(),
			}).SetupWithManager(mgr); err != nil {
				setupLog.Error(err, "unable to create controller", "controller", wsStatController)
				os.Exit(1)
			}
			if err = (&controllers.UserReconciler{
				Client:   mgr.GetClient(),
				Recorder: mgr.GetEventRecorderFor(userController),
				Scheme:   mgr.GetScheme(),

				DashboardRoleBinding: o.DashboardRoleBinding,
			}).SetupWithManager(mgr); err != nil {
				setupLog.Error(err, "unable to create controller", "controller", userController)
				os.Exit(1)
			}
			// +kubebuilder:scaffold:builder

			// Webhook
			(&webhooks.InstanceMutationWebhookHandler{
				Client:  mgr.GetClient(),
				Log:     clog.NewLogger(ctrl.Log.WithName("InstanceMutationWebhook")),
				Decoder: admission.NewDecoder(mgr.GetScheme()),
			}).SetupWebhookWithManager(mgr)
			(&webhooks.InstanceValidationWebhookHandler{
				Client:       mgr.GetClient(),
				Log:          clog.NewLogger(ctrl.Log.WithName("InstanceValidationWebhook")),
				Decoder:      admission.NewDecoder(mgr.GetScheme()),
				FieldManager: controllerFieldManager,
			}).SetupWebhookWithManager(mgr)

			(&webhooks.WorkspaceMutationWebhookHandler{
				Client:  mgr.GetClient(),
				Log:     clog.NewLogger(ctrl.Log.WithName("WorkspaceMutationWebhook")),
				Decoder: admission.NewDecoder(mgr.GetScheme()),
			}).SetupWebhookWithManager(mgr)
			(&webhooks.WorkspaceValidationWebhookHandler{
				Client:  mgr.GetClient(),
				Log:     clog.NewLogger(ctrl.Log.WithName("WorkspaceValidationWebhook")),
				Decoder: admission.NewDecoder(mgr.GetScheme()),
			}).SetupWebhookWithManager(mgr)

			(&webhooks.UserMutationWebhookHandler{
				Client:  mgr.GetClient(),
				Log:     clog.NewLogger(ctrl.Log.WithName("UserMutationWebhook")),
				Decoder: admission.NewDecoder(mgr.GetScheme()),
			}).SetupWebhookWithManager(mgr)
			(&webhooks.UserValidationWebhookHandler{
				Client:  mgr.GetClient(),
				Log:     clog.NewLogger(ctrl.Log.WithName("UserValidationWebhook")),
				Decoder: admission.NewDecoder(mgr.GetScheme()),
			}).SetupWebhookWithManager(mgr)

			(&webhooks.TemplateValidationWebhookHandler{
				Client:  mgr.GetClient(),
				Log:     clog.NewLogger(ctrl.Log.WithName("TemplateValidationWebhook")),
				Decoder: admission.NewDecoder(mgr.GetScheme()),
			}).SetupWebhookWithManager(mgr)

			// Serving traefik plugin
			traefikplugins.Register(mgr.GetWebhookServer(), traefikPluginFileContent)

			// restart Traefik when the plugins change
			if o.TraefikDeployment.Name != "" {
				if err := mgr.Add(&traefikplugins.Annotator{
					Client:        mgr.GetClient(),
					Reader:        mgr.GetAPIReader(),
					Log:           ctrl.Log.WithName("traefik-plugins"),
					Deployment:    o.TraefikDeployment,
					Checksum:      traefikplugins.Checksum(traefikPluginFileContent),
					RetryInterval: 10 * time.Second,
					MaxRetries:    30,
				}); err != nil {
					setupLog.Error(err, "unable to set up restarting Traefik")
					os.Exit(1)
				}
			}

			ctx := ctrl.SetupSignalHandler()

			if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
				setupLog.Error(err, "unable to set up health check")
				os.Exit(1)
			}
			if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
				setupLog.Error(err, "unable to set up ready check")
				os.Exit(1)
			}

			// Start controller manager
			setupLog.Info("starting manager")
			if err := mgr.Start(ctx); err != nil {
				setupLog.Error(err, "problem running manager")
				os.Exit(1)
			}
			return nil
		},
	}

	goflags := flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	klog.InitFlags(goflags)
	o.ZapOpts.BindFlags(goflags)
	ctrl.RegisterFlags(goflags)
	rootCmd.PersistentFlags().AddGoFlagSet(goflags)

	rootCmd.PersistentFlags().IntVar(&o.Port, "port", 9443, "Port for webhook server")
	rootCmd.PersistentFlags().Int64Var(&o.StatusCheckIntervals, "statuscheck-interval-seconds", 5, "Status check interval seconds")
	rootCmd.PersistentFlags().StringVar(&o.MetricsAddr, "metrics-bind-address", ":8080", "The address the metric endpoint binds to. Set 0 to disable the metrics endpoint.")
	rootCmd.PersistentFlags().BoolVar(&o.SecureMetrics, "metrics-secure", true, "Serve the metrics endpoint with HTTPS and allow only requests with a token permitted to get the path (e.g. by the ClusterRole cosmo-metrics-reader). Use --metrics-secure=false to serve it with HTTP and no authentication.")
	rootCmd.PersistentFlags().StringVar(&o.ProbeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	rootCmd.PersistentFlags().StringVar(&o.CertDir, "cert-dir", "/tmp/k8s-webhook-server/serving-certs", "Certificate dir. The server key and certificate must be named tls.key and tls.crt")
	rootCmd.PersistentFlags().StringVar(&o.WorkspaceURLBaseProtocol, "workspace-urlbase-protocol", "https", "http or https")
	rootCmd.PersistentFlags().StringVar(&o.TraefikIngressRouteCfg.HostBase, "workspace-urlbase-host", "{{NETRULE}}-{{WORKSPACE}}-{{USER}}", "host template. {{NETRULE}}, {{WORKSPACE}} and {{USER}} are replaced for each URL. you can customize like `{{NETRULE}}-{{WORKSPACE}}-{{USER}}-k3d`")
	rootCmd.PersistentFlags().StringVar(&o.TraefikIngressRouteCfg.Domain, "workspace-urlbase-domain", "example.com", "domain for workspace url")
	rootCmd.PersistentFlags().BoolVar(&o.EnableLeaderElection, "leader-elect", false,
		"Enable leader election for controller manager. "+
			"Enabling this will ensure there is only one active controller manager.")

	rootCmd.PersistentFlags().StringSliceVar(&o.TraefikIngressRouteCfg.Entrypoints, "traefik-entrypoints", []string{"web"}, "Traefik ingress entrypoint")
	rootCmd.PersistentFlags().StringVar(&o.TraefikIngressRouteCfg.AuthenMiddleware.Name, "traefik-authen-middleware", "cosmo-auth", "Traefik authen middleware")
	rootCmd.PersistentFlags().StringVar(&o.TraefikIngressRouteCfg.AuthenMiddleware.Namespace, "traefik-authen-middleware-namespace", "cosmo-system", "Traefik authen middleware namespace")
	rootCmd.PersistentFlags().StringVar(&o.TraefikIngressRouteCfg.IngressClass, "traefik-ingress-class", "", "The class of the IngressRoutes of the workspaces (spec.ingressClassName and the annotation kubernetes.io/ingress.class), to be served only by the Traefik with the same providers.kubernetesCRD.ingressClass. Empty not to set it")
	rootCmd.PersistentFlags().StringVar(&o.TraefikIngressRouteCfg.UserNameHeaderMiddleware.Name, "traefik-username-header-middleware", "cosmo-username-headers", "Traefik username header middleware")
	rootCmd.PersistentFlags().StringVar(&o.TraefikDeployment.Name, "traefik-deployment", "", "Deployment of Traefik, which is restarted when the Traefik plugins served by the controller-manager change. Empty not to restart Traefik")
	rootCmd.PersistentFlags().StringVar(&o.TraefikDeployment.Namespace, "traefik-deployment-namespace", "cosmo-system", "Namespace of the Deployment of Traefik")
	rootCmd.PersistentFlags().StringVar(&o.DashboardRoleBinding.ClusterRole, "dashboard-user-clusterrole", "", "ClusterRole which is bound to the service account of the dashboard in the namespace of each user, so that the dashboard can read and write the Secrets of the users only there. Empty not to bind it")
	rootCmd.PersistentFlags().StringVar(&o.DashboardRoleBinding.ServiceAccount.Name, "dashboard-serviceaccount", "cosmo-dashboard", "Service account of the dashboard")
	rootCmd.PersistentFlags().StringVar(&o.DashboardRoleBinding.ServiceAccount.Namespace, "dashboard-serviceaccount-namespace", "cosmo-system", "Namespace of the service account of the dashboard")
	rootCmd.PersistentFlags().StringVar(&o.TraefikIngressRouteCfg.StripHeadersMiddleware.Name, "traefik-strip-headers-middleware", "cosmo-auth-strip-headers", "Traefik middleware to remove the username headers sent by clients. It is in the namespace of the authen middleware")

	if err := rootCmd.Execute(); err != nil {
		setupLog.Error(err, "problem executing command")
		os.Exit(1)
	}
}

// metricsServerOptions returns the options of the metrics server.
// When secure is true, the server uses a self-signed certificate and checks the bearer token of each request
// with TokenReview and SubjectAccessReview, as kube-rbac-proxy did.
func metricsServerOptions(addr string, secure bool) server.Options {
	opts := server.Options{
		BindAddress:   addr,
		SecureServing: secure,
	}
	if secure {
		opts.FilterProvider = filters.WithAuthenticationAndAuthorization
	}
	return opts
}

// printOptions logs the options. The fields with the tag `log:"secret"` are redacted.
func printOptions() {
	setupLog.Info("options", clog.OptionsKeysAndValues(o)...)
}

func printVersion(cmd *cobra.Command) {
	fmt.Fprintf(cmd.OutOrStdout(), "cosmo-controller-manager - cosmo %s\n", cmd.Version)
}
