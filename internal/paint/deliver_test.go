package paint

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// newBlockingServer answers only after the supplied channel is closed, then
// returns 200. If the client honors ctx cancellation it never reaches the
// handler, so the test surfaces a stuck-ack-receipt failure as a timeout.
func newBlockingServer(release <-chan struct{}) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
			w.WriteHeader(http.StatusOK)
		case <-time.After(2 * time.Second):
			w.WriteHeader(http.StatusGatewayTimeout)
		}
	}))
}

// TestPostOutbound_CancelStopsInflight reproduces bug 778: when the request
// ctx is cancelled mid-flight, the outbound POST must return promptly instead
// of blocking on the slow ack/receipt.
func TestPostOutbound_CancelStopsInflight(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	srv := newBlockingServer(release)
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	// Cancel shortly after dispatch, well before the 2s handler fallback.
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	err := PostOutbound(ctx, srv.URL, []byte("Paint=TG01-12 level=0.5 epoch=4"))
	elapsed := time.Since(start)

	if err == nil {
		t.Fatalf("expected error from cancelled outbound, got nil")
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("cancel did not propagate: waited %v (bug 778: stuck on ack receipt)", elapsed)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

// TestPostOutbound_OK confirms normal completion still returns nil on 200.
func TestPostOutbound_OK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	if err := PostOutbound(context.Background(), srv.URL, []byte("Paint=TG01-12 level=0.5 epoch=4")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
