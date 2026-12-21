package relayx

import (
	"context"
	"testing"
	"time"
)

func TestServerStartStopRace(t *testing.T) {
	srv, err := NewServer(
		WithListenAddr("127.0.0.1:0"),
		WithDelegateIndexer(&MockDelegate{}),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	for range 10 {
		if err := srv.Start(); err != nil {
			t.Fatalf("Start: %v", err)
		}
		if err := srv.Stop(); err != nil {
			t.Fatalf("Stop: %v", err)
		}
		if err := srv.Start(); err != nil {
			t.Fatalf("Start (2): %v", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		if err := srv.StopContext(ctx); err != nil {
			cancel()
			t.Fatalf("StopContext: %v", err)
		}
		cancel()
	}
}
