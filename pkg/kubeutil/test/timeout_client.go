package test

import (
	"context"
	"time"

	"sigs.k8s.io/controller-runtime/pkg/client"
)

// TimeoutClient is a client which reads with a timeout, for the tests.
// The cache of a manager waits for a new informer to sync without an end when the manager has stopped
// (e.g. on an error), and a test which reads with context.Background() would hang until the timeout of `go test`.
type TimeoutClient struct {
	client.Client
	Timeout time.Duration
}

func (c TimeoutClient) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	tctx, done := context.WithTimeout(ctx, c.Timeout)
	defer done()
	return c.Client.Get(tctx, key, obj, opts...)
}

func (c TimeoutClient) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	tctx, done := context.WithTimeout(ctx, c.Timeout)
	defer done()
	return c.Client.List(tctx, list, opts...)
}
