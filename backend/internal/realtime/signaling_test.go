package realtime

import (
	"sync"
	"testing"
)

type fakePeer struct {
	mu     sync.Mutex
	got    []string
	closed bool
}

func (f *fakePeer) Send(m []byte) error {
	f.mu.Lock()
	f.got = append(f.got, string(m))
	f.mu.Unlock()
	return nil
}
func (f *fakePeer) Close() { f.closed = true }
func (f *fakePeer) last() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.got) == 0 {
		return ""
	}
	return f.got[len(f.got)-1]
}

func TestJoinRelayLeave(t *testing.T) {
	h := NewHub()
	a, b, c := &fakePeer{}, &fakePeer{}, &fakePeer{}

	leaveA, err := h.Join("room", "u1", a)
	if err != nil || a.last() != `{"type":"joined","peers":0}` {
		t.Fatalf("first join: %v %q", err, a.last())
	}

	if _, err := h.Join("room", "u2", b); err != nil {
		t.Fatal(err)
	}

	if b.last() != `{"type":"joined","peers":1}` || a.last() != `{"type":"peer-joined"}` {
		t.Errorf("join notifications wrong: a=%q b=%q", a.last(), b.last())
	}

	if _, err := h.Join("room", "u3", c); err != ErrRoomFull {
		t.Errorf("a third participant must be refused, got %v", err)
	}

	h.Relay("room", "u1", []byte(`{"type":"offer"}`))

	if b.last() != `{"type":"offer"}` {
		t.Errorf("offer was not relayed: %q", b.last())
	}

	if a.last() == `{"type":"offer"}` {
		t.Error("a message must not be echoed to its sender")
	}

	leaveA()

	if b.last() != `{"type":"peer-left"}` {
		t.Errorf("peer-left missing: %q", b.last())
	}
}

func TestRejoinReplacesOldConnection(t *testing.T) {
	h := NewHub()
	old, fresh, other := &fakePeer{}, &fakePeer{}, &fakePeer{}

	leaveOld, _ := h.Join("r", "u1", old)
	_, _ = h.Join("r", "u2", other)

	if _, err := h.Join("r", "u1", fresh); err != nil {
		t.Fatalf("rejoin must be allowed even in a full room: %v", err)
	}

	if !old.closed {
		t.Error("the old connection should be closed")
	}

	leaveOld() // stale leave must not remove the new connection

	h.Relay("r", "u2", []byte("x"))

	if fresh.last() != "x" {
		t.Errorf("the new connection should still receive messages, got %q", fresh.last())
	}
}
