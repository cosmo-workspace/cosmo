/*
Copyright © 2023 NAME HERE cosmo-workspace
*/
package dashboard

import (
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	traefikv1alpha1 "github.com/cosmo-workspace/cosmo/third_party/traefik/v1alpha1"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	_ "k8s.io/client-go/plugin/pkg/client/auth/gcp"
	klog "k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics/server"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"github.com/cosmo-workspace/cosmo/pkg/auth"
	"github.com/cosmo-workspace/cosmo/pkg/clog"
	"github.com/cosmo-workspace/cosmo/pkg/kosmo"
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(cosmov1alpha1.AddToScheme(scheme))
	utilruntime.Must(traefikv1alpha1.AddToScheme(scheme))
	// +kubebuilder:scaffold:scheme
}

type options struct {
	KubeConfigPath string
	KubeContext    string

	ZapOpts zap.Options

	Logr *clog.Logger
	// Client *kosmo.Client

	StaticFileDir           string
	CookieDomain            string
	CookieHashKey           string `log:"secret"`
	CookieBlockKey          string `log:"secret"`
	CookieSessionName       string
	CookieInsecure          bool
	SigninURL               string
	ResponseTimeoutSeconds  int64
	GracefulShutdownSeconds int64
	TLSPrivateKeyPath       string
	TLSCertPath             string
	CACertPath              string
	Insecure                bool
	ServerPort              int
	InClusterServerPort     int
	MaxAgeMinutes           int
	LdapURL                 string
	LdapStartTLS            bool
	LdapCaCertPath          string
	LdapInsecureSkipVerify  bool
	LdapBindDN              string
	LdapSearchBindDN        string
	LdapSearchBindPassword  string `log:"secret"`
	LdapSearchBaseDN        string
	LdapSearchFilter        string
}

func NewRootCmd(o *options) *cobra.Command {

	rootCmd := &cobra.Command{
		Use:   "dashboard",
		Short: "cosmo dashboard server",
		Long: `
cosmo dashboard server
Complete documentation is available at http://github.com/cosmo-workspace/cosmo

MIT 2023 cosmo-workspace/cosmo
`,
		Version:           "v1.0.0-rc8 cosmo-workspace 2023",
		PersistentPreRunE: o.PreRunE,
		RunE:              o.RunE,
	}

	goflags := flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	klog.InitFlags(goflags)
	o.ZapOpts.BindFlags(goflags)
	ctrl.RegisterFlags(goflags)
	rootCmd.PersistentFlags().AddGoFlagSet(goflags)

	rootCmd.PersistentFlags().Int64Var(&o.ResponseTimeoutSeconds, "timeout-seconds", 3, "Timeout seconds for response")
	rootCmd.PersistentFlags().Int64Var(&o.GracefulShutdownSeconds, "graceful-shutdown-seconds", 10, "Graceful shutdown seconds")
	rootCmd.PersistentFlags().StringVar(&o.StaticFileDir, "serve-dir", "/app/public", "Static file dir to serve")
	rootCmd.PersistentFlags().StringVar(&o.CookieDomain, "cookie-domain", "", "Cookie domain name")
	rootCmd.PersistentFlags().StringVar(&o.CookieHashKey, "cookie-hashkey", "", "Cookie hashkey")
	rootCmd.PersistentFlags().StringVar(&o.CookieBlockKey, "cookie-blockkey", "", "Cookie blockkey")
	rootCmd.PersistentFlags().StringVar(&o.CookieSessionName, "cookie-session-name", "cosmo-auth", "Cookie session name")
	rootCmd.PersistentFlags().BoolVar(&o.CookieInsecure, "cookie-insecure", false, "Do not set Secure attribute to session cookie. Use it only when dashboard is accessed over http")
	rootCmd.PersistentFlags().StringVar(&o.SigninURL, "signin-url", "", "Dashboard signin url")
	rootCmd.PersistentFlags().StringVar(&o.TLSPrivateKeyPath, "tls-key", "tls.key", "TLS key file path")
	rootCmd.PersistentFlags().StringVar(&o.TLSCertPath, "tls-cert", "tls.crt", "TLS certificate file path")
	rootCmd.PersistentFlags().StringVar(&o.CACertPath, "ca-cert", "ca.crt", "CA certificate file path")
	rootCmd.PersistentFlags().BoolVar(&o.Insecure, "insecure", false, "start http server not https server")
	rootCmd.PersistentFlags().IntVar(&o.ServerPort, "port", 8443, "Port for dashboard server")
	rootCmd.PersistentFlags().IntVar(&o.InClusterServerPort, "incluster-port", 8080, "Port for incluster server, or 0 to disable it")
	rootCmd.PersistentFlags().IntVar(&o.MaxAgeMinutes, "maxage-minutes", 720, "session maxage minutes")
	rootCmd.PersistentFlags().StringVar(&o.LdapURL, "ldap-url", "", "LDAP URL. ldap[s]://hostname.or.ip[:port]")
	rootCmd.PersistentFlags().BoolVar(&o.LdapStartTLS, "ldap-start-tls", false, "Enables StartTLS functionality")
	rootCmd.PersistentFlags().BoolVar(&o.LdapInsecureSkipVerify, "ldap-insecure-skip-verify", false, "Skip server certificate chain and hostname validation")
	rootCmd.PersistentFlags().StringVar(&o.LdapCaCertPath, "ldap-ca-cert", "", "ca cert file path")
	rootCmd.PersistentFlags().StringVar(&o.LdapBindDN, "ldap-binddn", "", "[bind mode] ex: cn=%s,ou=users,dc=example,dc=com  '%s' is replaced by the userid.")
	rootCmd.PersistentFlags().StringVar(&o.LdapSearchBindDN, "ldap-search-binddn", "", "[search mode] ex: cn=admin,dc=example,dc=com '%s' is replaced by the userid.")
	rootCmd.PersistentFlags().StringVar(&o.LdapSearchBindPassword, "ldap-search-password", "", "[search mode] password for search bindDN. The environment variable "+envLdapSearchPassword+" is used when this is not set, which keeps the password out of the command line")
	rootCmd.PersistentFlags().StringVar(&o.LdapSearchBaseDN, "ldap-search-basedn", "", "[search mode] ex: dc=example,dc=com")
	rootCmd.PersistentFlags().StringVar(&o.LdapSearchFilter, "ldap-search-filter", "", "[search mode] ex: (uid=%s)  '%s' is replaced by the userid.")

	return rootCmd
}

func (o *options) PreRunE(cmd *cobra.Command, args []string) error {
	cmd.MarkPersistentFlagRequired("cookie-hashkey")
	cmd.MarkPersistentFlagRequired("cookie-blockkey")

	if !o.Insecure {
		cmd.MarkPersistentFlagRequired("tls-key")
		cmd.MarkPersistentFlagRequired("tls-cert")
	}
	if o.LdapURL != "" {
		cmd.MarkPersistentFlagRequired("ldap-user-attr")
		cmd.MarkPersistentFlagRequired("ldap-basedn")
	}
	return nil
}

func (o *options) Validate(cmd *cobra.Command, args []string) error {

	if len(o.CookieHashKey) < 16 {
		return fmt.Errorf("%s is minimum 16 characters", "cookie-hashkey")
	}
	if len(o.CookieBlockKey) < 16 {
		return fmt.Errorf("%s is minimum 16 characters", "cookie-blockkey")
	}
	if o.LdapURL != "" {
		_, err := url.Parse(o.LdapURL)
		if err != nil {
			return err
		}
	}
	return nil
}

// envLdapSearchPassword is the environment variable of the password of the LDAP search user. It keeps the
// password out of the command line, which other users of the node can see.
const envLdapSearchPassword = "LDAP_SEARCH_PASSWORD"

func (o *options) Complete(cmd *cobra.Command, args []string) error {
	if o.LdapSearchBindPassword == "" {
		o.LdapSearchBindPassword = os.Getenv(envLdapSearchPassword)
	}
	return nil
}

func (o *options) newLdapAuthorizer() (*auth.LdapAuthorizer, error) {
	u, _ := url.Parse(o.LdapURL)
	tlsConfig := &tls.Config{
		InsecureSkipVerify: o.LdapInsecureSkipVerify,
		ServerName:         u.Hostname(), // without the port: the certificate has only the host
	}
	if o.LdapCaCertPath != "" {
		caCert, err := os.ReadFile(o.LdapCaCertPath)
		if err != nil {
			setupLog.Error(err, "failed to read CA cert file")
			return nil, err
		}
		certPool, err := x509.SystemCertPool()
		if err != nil {
			certPool = x509.NewCertPool()
		}
		certPool.AppendCertsFromPEM(caCert)
		tlsConfig.RootCAs = certPool
	}
	authorizer := &auth.LdapAuthorizer{
		URL:                o.LdapURL,
		StartTLS:           o.LdapStartTLS,
		TlsConfig:          tlsConfig,
		BindDN:             o.LdapBindDN,
		SearchBindDN:       o.LdapSearchBindDN,
		SearchBindPassword: o.LdapSearchBindPassword,
		SearchBaseDN:       o.LdapSearchBaseDN,
		SearchFilter:       o.LdapSearchFilter,
	}

	return authorizer, nil
}

func (o *options) RunE(cmd *cobra.Command, args []string) error {
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&o.ZapOpts)))

	if err := o.Validate(cmd, args); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}
	if err := o.Complete(cmd, args); err != nil {
		return fmt.Errorf("invalid options: %w", err)
	}

	cmd.SilenceUsage = true

	printVersion(cmd)
	printOptions(o)

	ctx := ctrl.SetupSignalHandler()

	// Setup controller manager for the client, which reads some kinds from the cache (see ClientOptions)
	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:         scheme,
		Metrics:        server.Options{BindAddress: "0"},
		LeaderElection: false,
		Client:         ClientOptions(),
	})
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		return err
	}

	// Setup server
	klient := kosmo.NewClient(mgr.GetClient())

	auths := make(map[cosmov1alpha1.UserAuthType]auth.Authorizer)
	auths[cosmov1alpha1.UserAuthTypePasswordSecert] = auth.NewPasswordSecretAuthorizer(klient)
	if o.LdapURL != "" {
		auths[cosmov1alpha1.UserAuthTypeLDAP], err = o.newLdapAuthorizer()
		if err != nil {
			return err
		}
	}

	u, err := url.Parse(o.SigninURL)
	if err != nil {
		panic(fmt.Errorf("failed to parse url: %w", err))
	}

	wconfig := &webauthn.Config{
		RPDisplayName: "COSMO Dashboard",
		RPID:          o.CookieDomain,
		RPOrigins:     []string{fmt.Sprintf("https://dashboard.%s", o.CookieDomain), fmt.Sprintf("%s://%s", u.Scheme, u.Host)},
		// the defaults of go-webauthn up to v0.10, which it no longer sets
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			RequireResidentKey: protocol.ResidentKeyNotRequired(),
			UserVerification:   protocol.VerificationPreferred,
		},
		Debug: true,
	}

	wa, err := webauthn.New(wconfig)
	if err != nil {
		return fmt.Errorf("failed to create webauthn instance: %w", err)
	}

	eventWatcher := &watcher{
		Log:    clog.NewLogger(ctrl.Log.WithName("eventwatcher")),
		Klient: kosmo.NewClient(mgr.GetClient()),
	}
	if err := eventWatcher.SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to event watcher")
		os.Exit(1)
	}

	serv := &Server{
		Log:                 clog.NewLogger(ctrl.Log.WithName("dashboard")),
		Klient:              klient,
		GracefulShutdownDur: time.Second * time.Duration(o.GracefulShutdownSeconds),
		ResponseTimeout:     time.Second * time.Duration(o.ResponseTimeoutSeconds),
		StaticFileDir:       o.StaticFileDir,
		Port:                o.ServerPort,
		MaxAgeSeconds:       60 * o.MaxAgeMinutes,
		CookieSessionName:   o.CookieSessionName,
		CookieDomain:        o.CookieDomain,
		CookieHashKey:       o.CookieHashKey,
		CookieBlockKey:      o.CookieBlockKey,
		CookieInsecure:      o.CookieInsecure,
		TLSPrivateKeyPath:   o.TLSPrivateKeyPath,
		TLSCertPath:         o.TLSCertPath,
		Insecure:            o.Insecure,
		Authorizers:         auths,
		http:                &http.Server{Addr: fmt.Sprintf(":%d", o.ServerPort)},
		sessionStore:        nil,
		webauthn:            wa,
		watcher:             eventWatcher,
	}

	if err := mgr.Add(serv); err != nil {
		setupLog.Error(err, "failed to add dashboard server to controller-manager")
		return err
	}

	// setup incluster server, unless it is disabled with the port 0.
	// It serves the CA certificate of the dashboard to cosmoctl in the workspaces, which logs in to the dashboard
	// with HTTPS. Without TLS (--insecure), there is no certificate to serve, nor HTTPS to log in with.
	if o.InClusterServerPort != 0 && o.Insecure {
		setupLog.Info("WARNING: incluster server is not started because the dashboard serves HTTP (--insecure). " +
			"cosmoctl in the workspaces cannot log in to the dashboard with their service accounts")
	} else if o.InClusterServerPort != 0 {
		inServ, err := NewInClusterServer(clog.NewLogger(ctrl.Log.WithName("incluster")),
			o.InClusterServerPort, InClusterServeFiles{CAFile: o.CACertPath})
		if err != nil {
			setupLog.Error(err, "failed to create incluster server")
			return err
		}
		if err := mgr.Add(inServ); err != nil {
			setupLog.Error(err, "failed to add incluster server to controller-manager")
			return err
		}
	} else {
		setupLog.Info("incluster server is disabled")
	}

	// Start server
	setupLog.Info("Start dashboard server")
	if err := mgr.Start(ctx); err != nil {
		setupLog.Error(err, "problem running dashboard server")
		return err
	}

	return nil
}

func Execute() {
	o := &options{}
	rootCmd := NewRootCmd(o)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(rootCmd.OutOrStdout(), err)
		os.Exit(1)
	}
}

// printOptions logs the options. The fields with the tag `log:"secret"` are redacted.
func printOptions(o *options) {
	setupLog.Info("options", clog.OptionsKeysAndValues(o)...)
}

func printVersion(cmd *cobra.Command) {
	fmt.Fprintf(cmd.OutOrStdout(), "cosmo-dashboard version %s\n", cmd.Version)
}

// ClientOptions returns the options of the client of the dashboard.
// The Secrets (e.g. the passwords and the WebAuthn credentials of the users), the Users and the Workspaces are read
// from the API server, not from the cache: the UI reads them again right after changing them, when the cache may
// still have the old ones, e.g. a deleted Workspace in the list of the Workspaces.
// The dashboard also does not keep all the Secrets of the cluster in its memory.
func ClientOptions() client.Options {
	return client.Options{
		Cache: &client.CacheOptions{
			DisableFor: []client.Object{&corev1.Secret{}, &cosmov1alpha1.User{}, &cosmov1alpha1.Workspace{}},
		},
	}
}
