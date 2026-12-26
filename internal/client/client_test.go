package client

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

func TestConnectionCoordinationCancellation(t *testing.T) {
	first := New(Config{Host: "coordination-test", Port: 22})
	second := New(Config{Host: "coordination-test", Port: 22})
	first.gate <- struct{}{}
	first.gateHeld = true
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := second.ConnectContext(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("waiting for connection: got %v, want context cancellation", err)
	}
	first.Close()
	first.Close()
	select {
	case second.gate <- struct{}{}:
		<-second.gate
	default:
		t.Fatal("connection gate remains held after close")
	}
}

func TestConnectionFailureReleasesGate(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := uint16(listener.Addr().(*net.TCPAddr).Port)
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	first := New(Config{Host: "127.0.0.1", Port: port, Timeout: time.Second})
	if err := first.Connect(); err == nil {
		t.Fatal("expected connection failure")
	}
	second := first.Fork()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := second.ConnectContext(ctx); err == nil || errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("gate not released after connection error: %v", err)
	}
}
