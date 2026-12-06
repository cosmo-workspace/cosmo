package kosmo

import (
	"context"
	"errors"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	eventsv1 "k8s.io/api/events/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
)

func TestClient_ListEvents_annotations(t *testing.T) {
	// a pod of the workspace ws1, and an event of Kubernetes about it, without the annotations of COSMO
	pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "ws1-workspace-abc", Namespace: "cosmo-user-tom",
		Labels: map[string]string{cosmov1alpha1.LabelKeyInstanceName: "ws1"}}}
	event := &eventsv1.Event{
		ObjectMeta:          metav1.ObjectMeta{Name: "ev1", Namespace: "cosmo-user-tom"},
		EventTime:           metav1.NewMicroTime(time.Now()),
		ReportingController: "kubelet", ReportingInstance: "node1", Action: "Pulling", Reason: "Pulling",
		Type:      corev1.EventTypeNormal,
		Regarding: corev1.ObjectReference{APIVersion: "v1", Kind: "Pod", Name: pod.Name, Namespace: pod.Namespace},
	}
	wantAnnotations := map[string]string{
		cosmov1alpha1.EventAnnKeyInstanceName: "ws1",
		cosmov1alpha1.EventAnnKeyUserName:     "tom",
	}

	tests := []struct {
		name string
		// the update of the event fails
		updateErr error
	}{
		{name: "the event is annotated"},
		{name: "the update of the event fails", updateErr: errors.New("update failed")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewClient(fake.NewClientBuilder().WithObjects(pod.DeepCopy(), event.DeepCopy()).
				WithInterceptorFuncs(interceptor.Funcs{
					Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
						if tt.updateErr != nil {
							return tt.updateErr
						}
						return c.Update(ctx, obj, opts...)
					},
				}).Build())
			ctx := context.Background()

			// the first list has the annotations
			events, err := c.ListEvents(ctx, "cosmo-user-tom")
			if err != nil {
				t.Fatalf("ListEvents() error = %v", err)
			}
			if len(events) != 1 {
				t.Fatalf("ListEvents() returned %d events, want 1", len(events))
			}
			for k, v := range wantAnnotations {
				if got := events[0].Annotations[k]; got != v {
					t.Errorf("annotation %s of the returned event = %q, want %q", k, got, v)
				}
			}

			// the event is annotated in the cluster, unless the update failed
			var stored eventsv1.Event
			if err := c.Get(ctx, client.ObjectKeyFromObject(event), &stored); err != nil {
				t.Fatalf("failed to get the event: %v", err)
			}
			_, annotated := stored.Annotations[cosmov1alpha1.EventAnnKeyInstanceName]
			if annotated != (tt.updateErr == nil) {
				t.Errorf("the stored event is annotated: %v, want %v", annotated, tt.updateErr == nil)
			}
		})
	}
}
