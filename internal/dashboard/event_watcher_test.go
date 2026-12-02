package dashboard

import (
	"context"
	"testing"
	"time"

	eventv1 "k8s.io/api/events/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/cosmo-workspace/cosmo/pkg/clog"
)

func waitClosed(t *testing.T, ch <-chan eventv1.Event) {
	t.Helper()
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-time.After(5 * time.Second):
			t.Fatal("channel is not closed")
		}
	}
}

func Test_watcher_subscribe(t *testing.T) {
	r := &watcher{Log: clog.NewLogger(ctrl.Log.WithName("eventwatcher"))}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// The same client subscribes twice, e.g. when the UI opens the stream again.
	oldCh := r.subscribe(ctx, "key")
	newCh := r.subscribe(ctx, "key")

	// The old subscription ends, and its cleanup is done when the channel is closed.
	waitClosed(t, oldCh)

	// The new subscription still gets events.
	event := eventv1.Event{ObjectMeta: metav1.ObjectMeta{Name: "event"}}
	sent := make(chan struct{})
	go func() {
		r.send(event)
		close(sent)
	}()
	select {
	case got := <-newCh:
		if got.Name != event.Name {
			t.Errorf("got event %s, want %s", got.Name, event.Name)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the new subscription got no event")
	}
	<-sent

	// The new subscription ends when its context is done.
	cancel()
	waitClosed(t, newCh)
}

func Test_watcher_send_to_ended_stream(t *testing.T) {
	r := &watcher{Log: clog.NewLogger(ctrl.Log.WithName("eventwatcher"))}
	ctx, cancel := context.WithCancel(context.Background())

	// The stream subscribes, and then ends without reading the channel,
	// e.g. when the client leaves the page while an event is being sent.
	ch := r.subscribe(ctx, "key")
	sent := make(chan struct{})
	go func() {
		r.send(eventv1.Event{ObjectMeta: metav1.ObjectMeta{Name: "event"}})
		close(sent)
	}()
	cancel()

	// The watcher does not wait for the ended stream, and cleans it up.
	select {
	case <-sent:
	case <-time.After(5 * time.Second):
		t.Fatal("send waits for the ended stream")
	}
	waitClosed(t, ch)

	// The next event is sent too.
	sent = make(chan struct{})
	go func() {
		r.send(eventv1.Event{ObjectMeta: metav1.ObjectMeta{Name: "event2"}})
		close(sent)
	}()
	select {
	case <-sent:
	case <-time.After(5 * time.Second):
		t.Fatal("send waits after the ended stream")
	}
}
