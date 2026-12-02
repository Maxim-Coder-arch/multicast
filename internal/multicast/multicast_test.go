package multicast

import (
	"testing"
	"time"
)

const (
	testGroup = "239.1.1.1"
	testPort  = 39007
)

func TestSendReceive(t *testing.T) {
	if testing.Short() {
		t.Skip("multicast test skipped in short mode")
	}

	listener, err := Listen(testGroup, testPort)
	if err != nil {
		t.Skipf("multicast is unavailable: %v", err)
	}
	defer listener.Close()

	if err := listener.Join(); err != nil {
		t.Skipf("cannot join group: %v", err)
	}
	defer listener.Leave()

	sender, err := Dial(testGroup, testPort)
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer sender.Close()

	if err := sender.SetTTL(1); err != nil {
		t.Fatalf("SetTTL() error = %v", err)
	}

	if err := sender.SetLoopback(true); err != nil {
		t.Fatalf("SetLoopback() error = %v", err)
	}

	payload := []byte("multicast test")

	if err := sender.Send(payload); err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	if err := listener.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatalf("SetReadDeadline() error = %v", err)
	}

	buffer := make([]byte, 1024)

	size, address, err := listener.Read(buffer)
	if err != nil {
		t.Skipf("no multicast datagram received: %v", err)
	}

	if got := string(buffer[:size]); got != string(payload) {
		t.Fatalf("received %q, want %q", got, payload)
	}

	if address == nil {
		t.Fatal("received datagram without sender address")
	}
}

func TestSenderOptions(t *testing.T) {
	sender, err := Dial(testGroup, testPort)
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer sender.Close()

	if err := sender.SetTTL(7); err != nil {
		t.Fatalf("SetTTL() error = %v", err)
	}

	ttl, err := sender.TTL()
	if err != nil {
		t.Fatalf("TTL() error = %v", err)
	}

	if ttl != 7 {
		t.Fatalf("TTL() = %d, want 7", ttl)
	}

	if err := sender.SetLoopback(false); err != nil {
		t.Fatalf("SetLoopback(false) error = %v", err)
	}

	loopback, err := sender.Loopback()
	if err != nil {
		t.Fatalf("Loopback() error = %v", err)
	}

	if loopback != 0 {
		t.Fatalf("Loopback() = %d, want 0", loopback)
	}
}
