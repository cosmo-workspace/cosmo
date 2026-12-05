// Package traefikplugins serves the Traefik plugins (cosmo-auth) embedded in the controller-manager,
// and restarts Traefik when the plugins change.
//
// Traefik loads the plugins only when it starts: the init container of Traefik downloads them from the
// controller-manager. So Traefik keeps the old plugins after the controller-manager is upgraded,
// until it restarts, and a Traefik which restarts during a rollout of the controller-manager may download
// the old plugins from the old pod.
//
// The controller-manager sets the checksum of its plugins in an annotation of the pod template of the
// Traefik Deployment, which restarts Traefik when the plugins change. The init container downloads the plugins
// from the path with the checksum in the annotation (with the Downward API), which only a controller-manager
// with the same plugins serves: the others, including the versions before this path, answer 404.
package traefikplugins

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"

	"github.com/go-logr/logr"
	appsv1 "k8s.io/api/apps/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// ChecksumAnnotation is the annotation of the pod template of the Traefik Deployment,
	// which has the checksum of the plugins served by the controller-manager.
	ChecksumAnnotation = "cosmo-workspace.github.io/traefik-plugins-checksum"
	// Path is the path of the plugins, for any version of the plugins.
	Path = "/traefik-plugins.tar.gz"
)

// ChecksumPath returns the path of the plugins with the checksum, which only a controller-manager with the plugins
// of the checksum serves.
func ChecksumPath(checksum string) string {
	return "/traefik-plugins/" + checksum + ".tar.gz"
}

// Checksum returns the checksum (SHA-256 in hex) of the plugins, a gzipped tarball.
// It is computed from the names, the types, the link targets and the contents of the files in the tarball, not from the
// tarball itself, which has the times of the files when it was built: the same plugins built again have
// the same checksum, and Traefik is not restarted for a new image of the controller-manager with the same plugins.
// If the content is not a gzipped tarball, the checksum of the content is returned.
func Checksum(content []byte) string {
	sum, err := filesChecksum(content)
	if err != nil {
		sum := sha256.Sum256(content)
		return hex.EncodeToString(sum[:])
	}
	return sum
}

func filesChecksum(content []byte) (string, error) {
	gz, err := gzip.NewReader(bytes.NewReader(content))
	if err != nil {
		return "", err
	}
	type file struct {
		name string
		sum  [sha256.Size]byte
		typ  byte
		link string
	}
	files := make([]file, 0)
	r := tar.NewReader(gz)
	for {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		data, err := io.ReadAll(r)
		if err != nil {
			return "", err
		}
		files = append(files, file{name: h.Name, sum: sha256.Sum256(data), typ: h.Typeflag, link: h.Linkname})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })

	h := sha256.New()
	for _, f := range files {
		fmt.Fprintf(h, "%q %c %q %x\n", f.name, f.typ, f.link, f.sum)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Server is the server of the plugins, e.g. the webhook server of the controller-manager.
type Server interface {
	Register(path string, hook http.Handler)
}

// Register serves the plugins at Path and at the ChecksumPath of their checksum. A request for the plugins of
// another checksum gets 404 from the server, so that Traefik does not download the plugins of another version
// of the controller-manager during a rollout, even from a version which does not know the checksums.
func Register(s Server, content []byte) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(content)
	})
	s.Register(Path, h)
	s.Register(ChecksumPath(Checksum(content)), h)
}

// Annotator sets the checksum of the plugins in the annotation of the pod template of the Traefik Deployment,
// when it differs, which restarts Traefik.
// It runs once when the controller-manager becomes the leader, so that a controller-manager of an old version
// does not set its checksum again during a rollout.
type Annotator struct {
	// Client patches the Deployment.
	Client client.Client
	// Reader gets the Deployment, without a cache of all the Deployments.
	Reader client.Reader
	Log    logr.Logger
	// Deployment is the Deployment of Traefik.
	Deployment types.NamespacedName
	// Checksum is the checksum of the plugins.
	Checksum string
	// RetryInterval and MaxRetries are for the errors to get or patch the Deployment.
	RetryInterval time.Duration
	MaxRetries    int
}

// NeedLeaderElection makes the Annotator run only in the leader.
func (a *Annotator) NeedLeaderElection() bool {
	return true
}

// Start sets the annotation, and retries on errors. It returns nil after giving up,
// so that the errors do not stop the controller-manager.
func (a *Annotator) Start(ctx context.Context) error {
	for i := 0; ; i++ {
		err := a.annotate(ctx)
		if err == nil {
			return nil
		}
		// e.g. Traefik is not a Deployment, or the name is wrong: retrying does not help
		if i >= a.MaxRetries || apierrors.IsNotFound(err) {
			a.Log.Error(err, "failed to set the checksum of the plugins in the Traefik Deployment. Restart Traefik to load the plugins of this version",
				"deployment", a.Deployment)
			return nil
		}
		a.Log.Info("failed to set the checksum of the plugins in the Traefik Deployment, retrying",
			"deployment", a.Deployment, "error", err.Error())
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(a.RetryInterval):
		}
	}
}

func (a *Annotator) annotate(ctx context.Context) error {
	var deploy appsv1.Deployment
	if err := a.Reader.Get(ctx, a.Deployment, &deploy); err != nil {
		return err
	}
	if deploy.Spec.Template.Annotations[ChecksumAnnotation] == a.Checksum {
		a.Log.Info("Traefik has the checksum of the plugins of this version", "deployment", a.Deployment)
		return nil
	}

	before := deploy.DeepCopy()
	if deploy.Spec.Template.Annotations == nil {
		deploy.Spec.Template.Annotations = make(map[string]string)
	}
	deploy.Spec.Template.Annotations[ChecksumAnnotation] = a.Checksum
	// the merge patch has only the annotation, and does not fail on the changes by others
	if err := a.Client.Patch(ctx, &deploy, client.MergeFrom(before)); err != nil {
		return err
	}
	a.Log.Info("set the checksum of the plugins in the Traefik Deployment, which restarts Traefik", "deployment", a.Deployment)
	return nil
}
