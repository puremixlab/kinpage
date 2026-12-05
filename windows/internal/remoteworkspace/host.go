package remoteworkspace

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"windows/internal/services"
)

const configName = "workspace"

type Status struct {
	Relay      string
	Connected  bool
	PairingEnd time.Time
	Devices    []Device
}

// Host keeps the relay connection and its device grants for one local library.
type Host struct {
	root        string
	name        string
	workspaceID func() (string, error)
	mobile      http.Handler
	changed     func()
	dialer      *websocket.Dialer
	wake        chan struct{}

	mu         sync.Mutex
	config     services.Config
	devices    []Device
	offer      pairingOffer
	connected  bool
	disconnect context.CancelFunc
}

func OpenHost(root, name string, workspaceID func() (string, error), mobile http.Handler, changed func()) (*Host, error) {
	config, err := services.LoadConfig(root, configName, "remote")
	if err != nil {
		return nil, err
	}
	if config.Token != "" && !keyPattern.MatchString(config.Token) {
		return nil, errors.New("invalid relay installation key")
	}
	if config.Server != "" {
		if config.Server, err = normalizeOrigin(config.Server); err != nil {
			return nil, err
		}
	}
	devices, err := readDevices(root)
	if err != nil {
		return nil, err
	}
	return &Host{
		root: root, name: name, workspaceID: workspaceID, mobile: mobile, changed: changed,
		dialer: websocket.DefaultDialer, wake: make(chan struct{}, 1), config: config, devices: devices,
	}, nil
}

func (h *Host) Status() Status {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := Status{Relay: h.config.Server, Connected: h.connected}
	if h.offer.expires.After(time.Now()) {
		s.PairingEnd = h.offer.expires
	}
	for _, device := range h.devices {
		if device.Relay == h.config.Server || h.config.Server == "" {
			s.Devices = append(s.Devices, device)
		}
	}
	return s
}

// Configure enables an HTTPS relay. The empty address turns off remote access.
func (h *Host) Configure(origin string) error {
	if origin != "" {
		normalized, err := normalizeOrigin(origin)
		if err != nil {
			return err
		}
		origin = normalized
	}
	h.mu.Lock()
	err := h.configureLocked(origin)
	h.mu.Unlock()
	if err == nil {
		h.notify()
	}
	return err
}

func (h *Host) configureLocked(origin string) error {
	if h.config.Server == origin {
		return nil
	}
	updated := h.config
	if updated.Token == "" {
		var err error
		updated.Token, err = newKey()
		if err != nil {
			return err
		}
	}
	updated.Name = configName
	updated.Server = origin
	if err := services.SaveConfig(h.root, configName, "remote", updated); err != nil {
		return err
	}
	h.config = updated
	h.offer = pairingOffer{}
	h.connected = false
	if h.disconnect != nil {
		h.disconnect()
	}
	select {
	case h.wake <- struct{}{}:
	default:
	}
	return nil
}

func (h *Host) notify() {
	if h.changed != nil {
		h.changed()
	}
}

func relayKey(seed, origin string) string {
	mac := hmac.New(sha256.New, []byte(seed))
	_, _ = mac.Write([]byte(origin))
	return hex.EncodeToString(mac.Sum(nil))
}

func (h *Host) Run(ctx context.Context) {
	backoff := time.Second
	for ctx.Err() == nil {
		h.mu.Lock()
		config := h.config
		connection, cancel := context.WithCancel(ctx)
		h.disconnect = cancel
		h.mu.Unlock()
		if config.Server == "" {
			cancel()
			select {
			case <-ctx.Done():
			case <-h.wake:
			}
			backoff = time.Second
			continue
		}
		started := time.Now()
		h.connect(connection, config)
		cancel()
		h.setOnline(connection, false)
		if time.Since(started) >= pingEvery {
			backoff = time.Second
		}
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
		case <-h.wake:
			backoff = time.Second
		case <-timer.C:
			backoff = min(2*backoff, 30*time.Second)
		}
		timer.Stop()
	}
}

func (h *Host) setOnline(ctx context.Context, online bool) {
	h.mu.Lock()
	if online && ctx.Err() != nil {
		h.mu.Unlock()
		return
	}
	changed := h.connected != online
	h.connected = online
	h.mu.Unlock()
	if changed {
		h.notify()
	}
}

func (h *Host) connect(ctx context.Context, config services.Config) {
	wsURL := "wss" + strings.TrimPrefix(config.Server, "https") + connectPath
	key := relayKey(config.Token, config.Server)
	conn, res, err := h.dialer.DialContext(ctx, wsURL, http.Header{"Authorization": {"Bearer " + key}})
	if err != nil {
		if res != nil && res.Body != nil {
			_ = res.Body.Close()
		}
		return
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	conn.SetReadLimit(maxFrame)
	_ = conn.SetReadDeadline(time.Now().Add(readLimit))
	pong := conn.PingHandler()
	conn.SetPingHandler(func(value string) error {
		if err := conn.SetReadDeadline(time.Now().Add(readLimit)); err != nil {
			return err
		}
		return pong(value)
	})
	h.setOnline(ctx, true)
	for ctx.Err() == nil {
		var req request
		if err := conn.ReadJSON(&req); err != nil {
			return
		}
		res := h.handle(ctx, config.Server, keyID(key), req)
		_ = conn.SetWriteDeadline(time.Now().Add(writeLimit))
		if err := conn.WriteJSON(res); err != nil {
			return
		}
	}
}

func frameError(id uint64, status int, code string) response {
	body, _ := json.Marshal(map[string]string{"error": code})
	return response{ID: id, Status: status, Body: body}
}

func (h *Host) handle(ctx context.Context, origin, hostID string, req request) response {
	if len(req.Body) > maxBody || len(req.DesktopID) > 128 || len(req.OperationID) > 128 || !allowed(req.Method, req.Path, req.Query) {
		return frameError(req.ID, http.StatusBadRequest, "invalid_publication")
	}
	if !keyPattern.MatchString(req.Credential) {
		return frameError(req.ID, http.StatusUnauthorized, "auth_required")
	}
	if req.Path == "pair" {
		return h.pair(origin, hostID, req)
	}
	if !h.authorized(origin, req.Credential) {
		return frameError(req.ID, http.StatusUnauthorized, "auth_required")
	}
	uri := &url.URL{Path: "/v0/" + req.Path, RawQuery: req.Query}
	forward, err := http.NewRequestWithContext(ctx, req.Method, uri.String(), bytes.NewReader(req.Body))
	if err != nil {
		return frameError(req.ID, http.StatusBadRequest, "invalid_publication")
	}
	forward.Header.Set("Content-Type", "application/json")
	forward.Header.Set("X-Kinpage-Desktop-Id", req.DesktopID)
	forward.Header.Set("Idempotency-Key", req.OperationID)
	w := &responseBuffer{header: make(http.Header)}
	h.mobile.ServeHTTP(w, forward)
	if w.overflow {
		return frameError(req.ID, http.StatusBadGateway, "response_too_large")
	}
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return response{ID: req.ID, Status: w.status, Body: w.body.Bytes()}
}

type responseBuffer struct {
	header   http.Header
	status   int
	overflow bool
	body     bytes.Buffer
}

func (w *responseBuffer) Header() http.Header { return w.header }

func (w *responseBuffer) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
}

func (w *responseBuffer) Write(body []byte) (int, error) {
	w.WriteHeader(http.StatusOK)
	if len(body) > maxBody-w.body.Len() || w.overflow {
		w.overflow = true
		return 0, errors.New("remote response too large")
	}
	return w.body.Write(body)
}
