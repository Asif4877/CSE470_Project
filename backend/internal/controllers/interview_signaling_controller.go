// MVC layer: CONTROLLER - WebSocket endpoint that relays WebRTC signalling
// messages between the two participants of an interview.
package controllers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"sync"

	"github.com/gin-gonic/gin"
	"golang.org/x/net/websocket"

	"github.com/Asif4877/CSE470_Project/backend/internal/realtime"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

const maxSignalBytes = 64 * 1024

// allowedSignals are the only message types that are relayed.
var allowedSignals = map[string]bool{"offer": true, "answer": true, "candidate": true}

type InterviewSignalingController struct {
	service *services.InterviewService
	hub     *realtime.Hub
}

func NewInterviewSignalingController(service *services.InterviewService, hub *realtime.Hub) *InterviewSignalingController {
	return &InterviewSignalingController{service: service, hub: hub}
}

// socketPeer adapts a WebSocket connection to realtime.Peer.
type socketPeer struct {
	ws *websocket.Conn
	mu sync.Mutex
}

func (p *socketPeer) Send(msg []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	return websocket.Message.Send(p.ws, string(msg))
}

func (p *socketPeer) Close() { _ = p.ws.Close() }

// sameOrigin allows browsers only from this site (WebSockets are not covered by
// CORS, so the Origin header is checked here).
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")

	if origin == "" {
		return false
	}

	u, err := url.Parse(origin)

	return err == nil && u.Host == r.Host
}

// Connect: GET /ws/interviews/:interviewID?access_token=...
func (sc *InterviewSignalingController) Connect(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	if !sameOrigin(c.Request) {
		c.JSON(http.StatusForbidden, gin.H{"error": "connections from other sites are not allowed"})
		return
	}

	// Authorise BEFORE upgrading so failures are normal HTTP errors.
	roomID, err := sc.service.JoinAccess(c.Request.Context(), userID, c.Param("interviewID"))
	if err != nil {
		respondError(c, err)
		return
	}

	websocket.Handler(func(ws *websocket.Conn) {
		ws.MaxPayloadBytes = maxSignalBytes

		peer := &socketPeer{ws: ws}

		leave, err := sc.hub.Join(roomID, userID, peer)
		if err != nil {
			_ = peer.Send([]byte(`{"type":"error","message":"The interview room already has two participants."}`))
			_ = ws.Close()
			return
		}

		defer leave()
		defer func() { _ = ws.Close() }()

		for {
			var raw string

			if err := websocket.Message.Receive(ws, &raw); err != nil {
				return
			}

			var envelope struct {
				Type string `json:"type"`
			}

			if json.Unmarshal([]byte(raw), &envelope) != nil || !allowedSignals[envelope.Type] {
				continue // ignore anything that is not a signalling message
			}

			sc.hub.Relay(roomID, userID, []byte(raw))
		}
	}).ServeHTTP(c.Writer, c.Request)
}
