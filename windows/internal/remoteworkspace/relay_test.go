package remoteworkspace

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestRelayRoutesOnlyAnAuthenticatedDesktop(t *testing.T) {
	broker := NewRelay()
	server := httptest.NewTLSServer(broker)
	t.Cleanup(server.Close)
	t.Cleanup(broker.Close)
	key := strings.Repeat("a", 64)
	credential := strings.Repeat("b", 64)
	path := desktopPath + keyID(key) + "/mobile/publish-tasks"
	send := func(path, auth string) int {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, server.URL+path, strings.NewReader(`{"title":"Field notes"}`))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", auth)
		req.Header.Set("X-Kinpage-Desktop-Id", "one desktop")
		req.Header.Set("Idempotency-Key", "one operation")
		res, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if got := send(path, "Bearer "+credential); got != http.StatusServiceUnavailable {
		t.Fatalf("offline status %d", got)
	}
	dialer := websocket.Dialer{TLSClientConfig: server.Client().Transport.(*http.Transport).TLSClientConfig}
	headers := http.Header{"Authorization": {"Bearer " + key}}
	url := strings.Replace(server.URL, "https:", "wss:", 1) + connectPath
	socket, _, err := dialer.Dial(url, headers)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = socket.Close() })
	waitUntil(t, func() bool {
		broker.mu.Lock()
		defer broker.mu.Unlock()
		return broker.desktops[keyID(key)] != nil
	})
	if got := send(path, "Basic anything"); got != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status %d", got)
	}
	if got := send(desktopPath+keyID(key)+"/v0/close", "Bearer "+credential); got != http.StatusNotFound {
		t.Fatalf("internal path status %d", got)
	}
	observed := make(chan request, 1)
	go func() {
		var req request
		if socket.ReadJSON(&req) == nil {
			observed <- req
			_ = socket.WriteJSON(response{ID: req.ID, Status: http.StatusAccepted, Body: []byte(`{"taskId":"test"}`)})
		}
	}()
	if got := send(path, "Bearer "+credential); got != http.StatusAccepted {
		t.Fatalf("publish status %d", got)
	}
	select {
	case req := <-observed:
		if req.Credential != credential || req.Method != http.MethodPost || req.Path != "mobile/publish-tasks" || req.DesktopID != "one desktop" || req.OperationID != "one operation" || !strings.Contains(string(req.Body), "Field notes") {
			t.Fatal("relay changed the mobile request")
		}
	case <-time.After(time.Second):
		t.Fatal("desktop did not receive the request")
	}
}
