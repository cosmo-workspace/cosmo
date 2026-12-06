package traefikplugins

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-logr/logr"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/manager"
)

// mux registers the paths on an http.ServeMux, like the webhook server
type mux struct{ *http.ServeMux }

func (m mux) Register(path string, hook http.Handler) { m.Handle(path, hook) }

func TestRegister(t *testing.T) {
	content := []byte("plugins")
	old := []byte("old plugins")
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{name: "any plugins", path: Path, wantStatus: http.StatusOK},
		{name: "the checksum of the plugins", path: ChecksumPath(Checksum(content)), wantStatus: http.StatusOK},
		{name: "the checksum of other plugins", path: ChecksumPath(Checksum(old)), wantStatus: http.StatusNotFound},
		{name: "empty checksum", path: ChecksumPath(""), wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := mux{http.NewServeMux()}
			Register(m, content)
			res := httptest.NewRecorder()
			m.ServeHTTP(res, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if res.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", res.Code, tt.wantStatus)
			}
			if got := res.Body.String() == string(content); got != (tt.wantStatus == http.StatusOK) {
				t.Errorf("body = %q, want the plugins: %v", res.Body.String(), tt.wantStatus == http.StatusOK)
			}
		})
	}
}

// tarball makes a gzipped tarball of the files (name -> content) with the time
func tarball(t *testing.T, files map[string]string, modTime time.Time) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	gz.ModTime = modTime
	w := tar.NewWriter(gz)
	for name, content := range files {
		if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0644, Size: int64(len(content)), ModTime: modTime, Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// symlink makes a gzipped tarball of a symbolic link to the target
func symlink(t *testing.T, target string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	w := tar.NewWriter(gz)
	if err := w.WriteHeader(&tar.Header{Name: "src/link.go", Linkname: target, Typeflag: tar.TypeSymlink}); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestChecksum(t *testing.T) {
	t1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Hour)
	files := map[string]string{"src/a.go": "package a", "src/b.go": "package b"}
	plugins := tarball(t, files, t1)

	if got := Checksum(plugins); len(got) != 64 || got != Checksum(plugins) {
		t.Errorf("checksum = %q, want the same SHA-256 in hex", got)
	}
	rebuilt := tarball(t, files, t2)
	if bytes.Equal(plugins, rebuilt) {
		t.Fatal("the tarballs of the test must differ")
	}
	if Checksum(plugins) != Checksum(rebuilt) {
		t.Error("the same plugins built at another time have another checksum")
	}
	if Checksum(plugins) == Checksum(tarball(t, map[string]string{"src/a.go": "package a", "src/b.go": "package c"}, t1)) {
		t.Error("the checksums of the plugins with another content are the same")
	}
	if Checksum(plugins) == Checksum(tarball(t, map[string]string{"src/a.go": "package a", "src/c.go": "package b"}, t1)) {
		t.Error("the checksums of the plugins with another file name are the same")
	}
	if Checksum(symlink(t, "a.go")) == Checksum(symlink(t, "b.go")) {
		t.Error("the checksums of the plugins with another link target are the same")
	}
	// not a tarball
	if Checksum([]byte("a")) == Checksum([]byte("b")) || len(Checksum([]byte("a"))) != 64 {
		t.Error("the checksum of the content which is not a tarball must be its SHA-256")
	}
}

func traefikDeployment(annotations map[string]string) *appsv1.Deployment {
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "cosmo-traefik", Namespace: "cosmo-system"},
		Spec: appsv1.DeploymentSpec{
			Template: corev1.PodTemplateSpec{ObjectMeta: metav1.ObjectMeta{Annotations: annotations}},
		},
	}
}

func newClient(t *testing.T, objs ...client.Object) client.Client {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	return fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).Build()
}

func TestAnnotator(t *testing.T) {
	key := types.NamespacedName{Name: "cosmo-traefik", Namespace: "cosmo-system"}
	tests := []struct {
		name            string
		annotations     map[string]string
		wantAnnotations map[string]string
		wantPatched     bool
	}{
		{
			name:            "no annotations",
			annotations:     nil,
			wantAnnotations: map[string]string{ChecksumAnnotation: "new"},
			wantPatched:     true,
		},
		{
			name:            "the checksum of other plugins, with other annotations",
			annotations:     map[string]string{ChecksumAnnotation: "old", "other": "keep"},
			wantAnnotations: map[string]string{ChecksumAnnotation: "new", "other": "keep"},
			wantPatched:     true,
		},
		{
			name:            "the checksum of the plugins",
			annotations:     map[string]string{ChecksumAnnotation: "new"},
			wantAnnotations: map[string]string{ChecksumAnnotation: "new"},
			wantPatched:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newClient(t, traefikDeployment(tt.annotations))
			var before appsv1.Deployment
			if err := c.Get(context.Background(), key, &before); err != nil {
				t.Fatal(err)
			}

			a := &Annotator{Client: c, Reader: c, Log: logr.Discard(), Deployment: key, Checksum: "new"}
			if err := a.Start(context.Background()); err != nil {
				t.Fatal(err)
			}

			var got appsv1.Deployment
			if err := c.Get(context.Background(), key, &got); err != nil {
				t.Fatal(err)
			}
			if len(got.Spec.Template.Annotations) != len(tt.wantAnnotations) {
				t.Errorf("annotations = %v, want %v", got.Spec.Template.Annotations, tt.wantAnnotations)
			}
			for k, v := range tt.wantAnnotations {
				if got.Spec.Template.Annotations[k] != v {
					t.Errorf("annotations = %v, want %v", got.Spec.Template.Annotations, tt.wantAnnotations)
				}
			}
			if patched := got.ResourceVersion != before.ResourceVersion; patched != tt.wantPatched {
				t.Errorf("patched = %v, want %v", patched, tt.wantPatched)
			}
		})
	}
}

// failingReader fails to get the object the first n times
type failingReader struct {
	client.Reader
	n     int
	calls int
}

func (r *failingReader) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	r.calls++
	if r.calls <= r.n {
		return errors.New("temporary error")
	}
	return r.Reader.Get(ctx, key, obj, opts...)
}

func TestAnnotator_Retry(t *testing.T) {
	key := types.NamespacedName{Name: "cosmo-traefik", Namespace: "cosmo-system"}
	c := newClient(t, traefikDeployment(nil))
	r := &failingReader{Reader: c, n: 2}
	a := &Annotator{Client: c, Reader: r, Log: logr.Discard(), Deployment: key, Checksum: "new", MaxRetries: 5}
	if err := a.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	var got appsv1.Deployment
	if err := c.Get(context.Background(), key, &got); err != nil {
		t.Fatal(err)
	}
	if got.Spec.Template.Annotations[ChecksumAnnotation] != "new" || r.calls != 3 {
		t.Errorf("annotations = %v after %d tries, want the checksum after 3 tries", got.Spec.Template.Annotations, r.calls)
	}
}

func TestAnnotator_NotFound(t *testing.T) {
	c := newClient(t)
	r := &failingReader{Reader: c}
	a := &Annotator{
		Client: c, Reader: r, Log: logr.Discard(),
		Deployment: types.NamespacedName{Name: "none", Namespace: "cosmo-system"},
		Checksum:   "new", MaxRetries: 5, RetryInterval: time.Hour,
	}
	// gives up at once, without an error which would stop the controller-manager
	if err := a.Start(context.Background()); err != nil || r.calls != 1 {
		t.Errorf("Start() = %v after %d tries, want nil after 1 try", err, r.calls)
	}
}

func TestAnnotator_Cancel(t *testing.T) {
	c := newClient(t, traefikDeployment(nil))
	ctx, cancel := context.WithCancel(context.Background())
	a := &Annotator{
		Client: c, Reader: &failingReader{Reader: c, n: 100}, Log: logr.Discard(),
		Deployment: types.NamespacedName{Name: "cosmo-traefik", Namespace: "cosmo-system"},
		Checksum:   "new", MaxRetries: 100, RetryInterval: time.Hour,
	}
	done := make(chan error)
	go func() { done <- a.Start(ctx) }()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Start() = %v, want nil", err)
		}
	case <-time.After(10 * time.Second):
		t.Error("Start() does not return when the manager stops")
	}
}

func TestAnnotator_NeedLeaderElection(t *testing.T) {
	var r manager.LeaderElectionRunnable = &Annotator{}
	if !r.NeedLeaderElection() {
		t.Error("the Annotator must run only in the leader, so that an old controller-manager does not set its checksum again")
	}
}
