// Package realtime holds the in-memory signalling hub for video interviews.
// It only relays small JSON messages (WebRTC offer/answer/ICE candidates)
// between the two participants of an interview room; audio and video flow
// directly between the browsers. It knows nothing about HTTP or WebSockets.
package realtime

import (
	"errors"
	"sync"
)

// MaxPeers is the number of participants of one interview room.
const MaxPeers = 2

var ErrRoomFull = errors.New("the interview room already has two participants")

// Peer is one connected participant.
type Peer interface {
	Send(msg []byte) error
	Close()
}

type Hub struct {
	mu    sync.Mutex
	rooms map[string]map[string]Peer // roomID -> userID -> peer
}

func NewHub() *Hub {
	return &Hub{rooms: make(map[string]map[string]Peer)}
}

// Join adds a participant. A user who joins again (second tab, reconnect)
// replaces their previous connection. The newcomer receives {"type":"joined",
// "peers":N} and the existing peer receives {"type":"peer-joined"}, which is
// the signal for it to create the WebRTC offer. The returned function removes
// the participant again.
func (h *Hub) Join(roomID, userID string, p Peer) (leave func(), err error) {
	h.mu.Lock()

	room := h.rooms[roomID]
	if room == nil {
		room = make(map[string]Peer)
		h.rooms[roomID] = room
	}

	old, rejoining := room[userID]

	if !rejoining && len(room) >= MaxPeers {
		h.mu.Unlock()
		return nil, ErrRoomFull
	}

	room[userID] = p
	others := othersOf(room, userID)

	h.mu.Unlock()

	if rejoining && old != p {
		old.Close()
	}

	_ = p.Send([]byte(`{"type":"joined","peers":` + itoa(len(others)) + `}`))

	for _, o := range others {
		_ = o.Send([]byte(`{"type":"peer-joined"}`))
	}

	return func() { h.leave(roomID, userID, p) }, nil
}

func (h *Hub) leave(roomID, userID string, p Peer) {
	h.mu.Lock()

	room := h.rooms[roomID]

	if room == nil || room[userID] != p {
		h.mu.Unlock() // already replaced by a newer connection
		return
	}

	delete(room, userID)

	others := othersOf(room, userID)

	if len(room) == 0 {
		delete(h.rooms, roomID)
	}

	h.mu.Unlock()

	for _, o := range others {
		_ = o.Send([]byte(`{"type":"peer-left"}`))
	}
}

// Relay forwards msg from one participant to the other participants.
func (h *Hub) Relay(roomID, fromUserID string, msg []byte) {
	h.mu.Lock()
	others := othersOf(h.rooms[roomID], fromUserID)
	h.mu.Unlock()

	for _, o := range others {
		_ = o.Send(msg)
	}
}

func othersOf(room map[string]Peer, userID string) []Peer {
	out := make([]Peer, 0, MaxPeers)

	for id, p := range room {
		if id != userID {
			out = append(out, p)
		}
	}

	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}

	digits := ""

	for ; n > 0; n /= 10 {
		digits = string(rune('0'+n%10)) + digits
	}

	return digits
}
