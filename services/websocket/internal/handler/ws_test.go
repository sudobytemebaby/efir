package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"

	"github.com/sudobytemebaby/efir/services/websocket/internal/config"
	"github.com/sudobytemebaby/efir/services/websocket/internal/handler"
	"github.com/sudobytemebaby/efir/services/websocket/internal/hub"
)

func defaultConfig() *config.Config {
	cfg := &config.Config{}
	cfg.WebSocket.WriteDeadline = 10 * time.Second
	cfg.WebSocket.ReadDeadline = 10 * time.Second
	cfg.WebSocket.PingInterval = 30 * time.Second
	cfg.WebSocket.ReadLimit = 512 * 1024
	cfg.WebSocket.WriteBuffer = 16
	return cfg
}

func newTestServer(t *testing.T, h *hub.Hub) *httptest.Server {
	t.Helper()
	wsHandler := handler.NewWebSocketHandler(h, defaultConfig())
	srv := httptest.NewServer(http.HandlerFunc(wsHandler.HandleWS))
	t.Cleanup(srv.Close)
	return srv
}

func wsURL(srv *httptest.Server, roomID string) string {
	u := "ws" + srv.URL[4:] + "/ws"
	if roomID != "" {
		u += "?room_id=" + roomID
	}
	return u
}

func TestHandleWS_RejectsInvalidRequest(t *testing.T) {
	for _, tc := range []struct {
		name   string
		path   string
		userID string
		status int
	}{
		{name: "missing user id", path: "/ws", status: http.StatusUnauthorized},
		{name: "ticket does not replace user id", path: "/ws?ticket=unused-ticket", status: http.StatusUnauthorized},
		{name: "invalid room id", path: "/ws?room_id=invalid", userID: uuid.NewString(), status: http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wsHandler := handler.NewWebSocketHandler(hub.NewHub(64), defaultConfig())
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.userID != "" {
				req.Header.Set("X-User-Id", tc.userID)
			}
			response := httptest.NewRecorder()
			wsHandler.HandleWS(response, req)
			assert.Equal(t, tc.status, response.Code)
		})
	}
}

func TestHandleWS_Connect_PingPong(t *testing.T) {
	h := hub.NewHub(64)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go h.Run(ctx)

	srv := newTestServer(t, h)
	userID := uuid.NewString()
	headers := http.Header{}
	headers.Set("X-User-Id", userID)
	conn, _, err := websocket.Dial(ctx, wsURL(srv, ""), &websocket.DialOptions{HTTPHeader: headers})
	require.NoError(t, err)
	defer func() {
		_ = conn.Close(websocket.StatusNormalClosure, "")
	}()

	// Send a ping envelope and expect a pong back.
	pingEnv := hub.Envelope{Type: hub.TypePing, Payload: json.RawMessage(`{}`)}
	require.NoError(t, wsjson.Write(ctx, conn, pingEnv))

	var pongEnv hub.Envelope
	require.NoError(t, wsjson.Read(ctx, conn, &pongEnv))
	assert.Equal(t, hub.TypePong, pongEnv.Type)
}

func TestHandleWS_SubscribeAndReceiveBroadcast(t *testing.T) {
	h := hub.NewHub(64)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go h.Run(ctx)

	srv := newTestServer(t, h)
	userID := uuid.NewString()
	roomID := uuid.NewString()
	headers := http.Header{}
	headers.Set("X-User-Id", userID)
	conn, _, err := websocket.Dial(ctx, wsURL(srv, ""), &websocket.DialOptions{HTTPHeader: headers})
	require.NoError(t, err)
	defer func() {
		_ = conn.Close(websocket.StatusNormalClosure, "")
	}()

	subPayload, err := json.Marshal(hub.SubscribePayload{RoomID: roomID})
	require.NoError(t, err)
	subEnv := hub.Envelope{Type: hub.TypeSubscribe, Payload: subPayload}
	require.NoError(t, wsjson.Write(ctx, conn, subEnv))

	// Wait for the actual subscription instead of relying on a fixed sleep.
	require.Eventually(t, func() bool {
		return h.GetRoomUserCount(roomID) == 1
	}, time.Second, time.Millisecond)

	msgPayload, err := json.Marshal(hub.MessageCreatedPayload{
		MessageID: uuid.NewString(),
		RoomID:    roomID,
		UserID:    "sender",
	})
	require.NoError(t, err)
	h.BroadcastToRoom(roomID, hub.Envelope{
		Type:    hub.TypeMessageCreated,
		Payload: msgPayload,
	})

	var received hub.Envelope
	require.NoError(t, wsjson.Read(ctx, conn, &received))
	assert.Equal(t, hub.TypeMessageCreated, received.Type)
	assert.JSONEq(t, string(msgPayload), string(received.Payload))
}
