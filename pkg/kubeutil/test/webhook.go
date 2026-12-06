package test

import (
	"context"
	"strings"
	"time"

	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// MaxWebhookTimeoutSeconds is the longest timeout of a webhook which the API server accepts.
const MaxWebhookTimeoutSeconds = 30

// SetWebhookTimeout sets the timeout of all the webhooks in the cluster, e.g. the ones installed by envtest.
// The default of 10 seconds is short when the machine running the tests is busy.
func SetWebhookTimeout(ctx context.Context, c client.Client, seconds int32) error {
	return updateWebhooks(ctx, c, func(_ *admissionregistrationv1.WebhookClientConfig, timeout **int32) error {
		*timeout = ptr.To(seconds)
		return nil
	})
}

// updateWebhooks updates the client config and the timeout of all the webhooks in the cluster with update.
func updateWebhooks(ctx context.Context, c client.Client,
	update func(cc *admissionregistrationv1.WebhookClientConfig, timeout **int32) error) error {
	var mutatings admissionregistrationv1.MutatingWebhookConfigurationList
	if err := c.List(ctx, &mutatings); err != nil {
		return err
	}
	for _, conf := range mutatings.Items {
		for i := range conf.Webhooks {
			if err := update(&conf.Webhooks[i].ClientConfig, &conf.Webhooks[i].TimeoutSeconds); err != nil {
				return err
			}
		}
		if err := c.Update(ctx, &conf); err != nil {
			return err
		}
	}

	var validatings admissionregistrationv1.ValidatingWebhookConfigurationList
	if err := c.List(ctx, &validatings); err != nil {
		return err
	}
	for _, conf := range validatings.Items {
		for i := range conf.Webhooks {
			if err := update(&conf.Webhooks[i].ClientConfig, &conf.Webhooks[i].TimeoutSeconds); err != nil {
				return err
			}
		}
		if err := c.Update(ctx, &conf); err != nil {
			return err
		}
	}
	return nil
}

// WebhookRetryClient is a client for the tests which retries the writes which failed because a webhook
// did not answer in time, e.g. when the machine running the tests is busy, until Timeout.
// It is safe to retry them: the API server stores nothing when it fails to call a webhook.
type WebhookRetryClient struct {
	client.Client
	Timeout time.Duration
}

func (c WebhookRetryClient) Create(ctx context.Context, obj client.Object, opts ...client.CreateOption) error {
	return c.retry(ctx, func() error { return c.Client.Create(ctx, obj, opts...) })
}

func (c WebhookRetryClient) Update(ctx context.Context, obj client.Object, opts ...client.UpdateOption) error {
	return c.retry(ctx, func() error { return c.Client.Update(ctx, obj, opts...) })
}

func (c WebhookRetryClient) Patch(ctx context.Context, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
	return c.retry(ctx, func() error { return c.Client.Patch(ctx, obj, patch, opts...) })
}

func (c WebhookRetryClient) Delete(ctx context.Context, obj client.Object, opts ...client.DeleteOption) error {
	return c.retry(ctx, func() error { return c.Client.Delete(ctx, obj, opts...) })
}

func (c WebhookRetryClient) retry(ctx context.Context, write func() error) error {
	deadline := time.Now().Add(c.Timeout)
	for {
		err := write()
		if !IsWebhookTimeout(err) || !time.Now().Before(deadline) {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(time.Second):
		}
	}
}

// IsWebhookTimeout returns true if the error is that the API server did not get the answer of a webhook in time.
func IsWebhookTimeout(err error) bool {
	if !apierrors.IsInternalError(err) || !strings.Contains(err.Error(), "failed calling webhook") {
		return false
	}
	// the API server shows either, depending on which timeout ended first
	return strings.Contains(err.Error(), "context deadline exceeded") ||
		strings.Contains(err.Error(), "Client.Timeout exceeded")
}
