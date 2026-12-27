# Third-party packages, services and APIs

None of these provides a whole assessed feature; business rules, SQL, workflows, scheduling and the signalling logic are our own code.

| Name | Used for | Licence |
|---|---|---|
| `github.com/gin-gonic/gin` | HTTP router and middleware (required by the brief) | MIT |
| `github.com/jackc/pgx/v5` | PostgreSQL driver and connection pool | MIT |
| `github.com/joho/godotenv` | Loads `.env` for local configuration | MIT |
| `golang.org/x/net/websocket` | WebSocket transport for the video-interview **signalling** channel (already in `go.sum`; promoted to a direct dependency in `go.mod`). Note: the Go team marks this package as frozen; it is sufficient here (two small JSON messages per call set-up). | BSD-3-Clause |
| Supabase (Auth, PostgreSQL, Storage) | Accounts/JWT, database, private résumé storage (required by the brief) | Service terms / Apache-2.0 components |
| Browser **WebRTC** API (`RTCPeerConnection`, `getUserMedia`) | Audio/video between the two participants | Web standard |
| Public STUN server `stun:stun.l.google.com:19302` | Lets browsers discover their network address for WebRTC (no media passes through it) | Public service |

No JavaScript libraries are used: the front end is plain HTML, CSS and JavaScript; charts are CSS bars and inline SVG.

**Limitation:** with STUN only, some strict corporate networks block a direct connection; a TURN relay would be needed there (not included).

**Faculty note:** WebRTC is a browser capability, and we implement the rooms, authorisation, scheduling and signalling ourselves. If your section faculty considers the browser WebRTC API a "major capability" package, please get approval before submission (see section 7 of the brief).
