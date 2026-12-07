package remoteworkspace

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

const testDesktopID = "52461525-6e36-4a93-9f30-9c0ea1bedd20"

func runTestHost(t *testing.T, server *httptest.Server, broker *Relay, root, name string, identify func() (string, error), mobile http.Handler) (*Host, string, func()) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("host credentials use Windows DPAPI")
	}
	host, err := OpenHost(root, name, identify, mobile, nil)
	if err != nil {
		t.Fatal(err)
	}
	host.dialer = &websocket.Dialer{
		HandshakeTimeout: writeLimit,
		TLSClientConfig:  server.Client().Transport.(*http.Transport).TLSClientConfig,
	}
	if err := host.Configure(server.URL); err != nil {
		t.Fatal(err)
	}
	id := keyID(relayKey(host.config.Token, server.URL))
	broker.mu.Lock()
	previous := broker.desktops[id]
	broker.mu.Unlock()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		host.Run(ctx)
	}()
	stop := func() {
		cancel()
		<-done
	}
	t.Cleanup(stop)
	waitUntil(t, func() bool {
		broker.mu.Lock()
		current := broker.desktops[id]
		broker.mu.Unlock()
		return current != nil && current != previous && host.Status().Connected
	})
	return host, id, stop
}

func waitUntil(t *testing.T, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for relay state")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func newTestPairing(t *testing.T, host *Host) (*url.URL, string) {
	t.Helper()
	offer, err := host.NewPairing()
	if err != nil {
		t.Fatal(err)
	}
	link, err := url.Parse(offer.Link)
	if err != nil || link.Scheme != "kinpage" || link.Host != "pair" {
		t.Fatal("desktop produced an invalid pairing link", err)
	}
	return link, link.Query().Get("code")
}

func TestHostPersistsDeviceGrantsAndIsolatesDesktops(t *testing.T) {
	broker := NewRelay()
	server := httptest.NewTLSServer(broker)
	t.Cleanup(server.Close)
	t.Cleanup(broker.Close)
	root := t.TempDir()
	identify := func() (string, error) { return testDesktopID, nil }
	mobile := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v0/mobile/workspace" {
			t.Error("unexpected desktop path", r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"workspace":"test"}`)
	})
	host, hostID, stop := runTestHost(t, server, broker, root, "Desktop A", identify, mobile)
	_, otherHost, _ := runTestHost(t, server, broker, t.TempDir(), "Desktop B", identify, mobile)
	send := func(target, method, path, token string, body io.Reader, want int) []byte {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), method, server.URL+desktopPath+target+"/"+path, body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != want {
			t.Fatalf("%s returned %d, want %d: %s (%v)", path, res.StatusCode, want, data, err)
		}
		return data
	}
	pair := func(code, token string, want int) []byte {
		t.Helper()
		return send(hostID, http.MethodPost, "pair", token, strings.NewReader(`{"name":"Android","code":"`+code+`"}`), want)
	}
	token := strings.Repeat("b", 64)
	secondToken := strings.Repeat("c", 64)
	_, cancelled := newTestPairing(t, host)
	link, code := newTestPairing(t, host)
	if link.Query().Get("host") != hostID || link.Query().Get("relay") != server.URL {
		t.Fatal("pairing offer has incorrect routing")
	}
	pair(cancelled, token, http.StatusForbidden)
	initial := pair(code, token, http.StatusCreated)
	var receipt map[string]string
	if err := json.Unmarshal(initial, &receipt); err != nil || receipt["desktopId"] != testDesktopID || receipt["name"] != "Desktop A" {
		t.Fatal("incorrect pairing receipt", err)
	}
	pair(code, secondToken, http.StatusForbidden)
	send(otherHost, http.MethodGet, "mobile/workspace", token, nil, http.StatusUnauthorized)
	stop()
	waitUntil(t, func() bool {
		broker.mu.Lock()
		defer broker.mu.Unlock()
		return broker.desktops[hostID] == nil
	})
	send(hostID, http.MethodGet, "mobile/workspace", token, nil, http.StatusServiceUnavailable)
	resumed, restartedID, stop := runTestHost(t, server, broker, root, "Desktop A", identify, mobile)
	if restartedID != hostID || len(resumed.Status().Devices) != 1 {
		t.Fatal("host identity or device grant was lost across restart")
	}
	if replay := pair(code, token, http.StatusOK); string(replay) != string(initial) {
		t.Fatal("recovered pairing receipt differs")
	}
	send(hostID, http.MethodGet, "mobile/workspace", token, nil, http.StatusOK)
	_, secondCode := newTestPairing(t, resumed)
	pair(secondCode, secondToken, http.StatusCreated)
	if err := resumed.Revoke(deviceID(server.URL, token)); err != nil {
		t.Fatal(err)
	}
	send(hostID, http.MethodGet, "mobile/workspace", token, nil, http.StatusUnauthorized)
	send(hostID, http.MethodGet, "mobile/workspace", secondToken, nil, http.StatusOK)
	stop()
	_, restartedID, _ = runTestHost(t, server, broker, root, "Desktop A", identify, mobile)
	if restartedID != hostID {
		t.Fatal("host identity changed")
	}
	send(hostID, http.MethodGet, "mobile/workspace", token, nil, http.StatusUnauthorized)
	send(hostID, http.MethodGet, "mobile/workspace", secondToken, nil, http.StatusOK)
}
