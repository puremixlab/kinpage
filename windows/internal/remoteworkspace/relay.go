package remoteworkspace

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const maxConnectedDesktops = 1024

var (
	errOffline = errors.New("desktop offline")
	errBusy    = errors.New("desktop busy")
	upgrader   = websocket.Upgrader{HandshakeTimeout: writeLimit}
)

// Relay delivers mobile requests to desktops connected with their installation keys.
type Relay struct {
	mu       sync.Mutex
	desktops map[string]*desktopSession
	closed   bool
}

func NewRelay() *Relay {
	return &Relay{desktops: make(map[string]*desktopSession)}
}

func (s *Relay) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	for _, desktop := range s.desktops {
		desktop.close()
	}
}

func (s *Relay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method == http.MethodGet && r.URL.Path == "/healthz" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == connectPath && r.URL.RawQuery == "" {
		s.attach(w, r)
		return
	}
	desktop, ok := strings.CutPrefix(r.URL.EscapedPath(), desktopPath)
	id, path, hasPath := strings.Cut(desktop, "/")
	if !ok || !hasPath || !keyPattern.MatchString(id) || !allowed(r.Method, path, r.URL.RawQuery) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	credential := bearer(r.Header.Get("Authorization"))
	if credential == "" {
		writeError(w, http.StatusUnauthorized, "auth_required")
		return
	}
	s.mu.Lock()
	current := s.desktops[id]
	s.mu.Unlock()
	if current == nil {
		writeError(w, http.StatusServiceUnavailable, "desktop_offline")
		return
	}
	var body []byte
	if r.Method == http.MethodPost {
		limit := int64(maxBody)
		if path == "pair" {
			limit = maxPairBody
		}
		var err error
		body, err = io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
		if err != nil {
			writeError(w, http.StatusRequestEntityTooLarge, "invalid_publication")
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestLimit)
	defer cancel()
	result, err := current.call(ctx, request{
		Method: r.Method, Path: path, Query: r.URL.RawQuery, Credential: credential, Body: body,
		DesktopID: r.Header.Get("X-Kinpage-Desktop-Id"), OperationID: r.Header.Get("Idempotency-Key"),
	})
	switch {
	case errors.Is(err, errOffline):
		writeError(w, http.StatusServiceUnavailable, "desktop_offline")
	case errors.Is(err, errBusy):
		writeError(w, http.StatusTooManyRequests, "desktop_busy")
	case err != nil:
		writeError(w, http.StatusGatewayTimeout, "desktop_timeout")
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(result.Status)
		_, _ = w.Write(result.Body)
	}
}

func (s *Relay) attach(w http.ResponseWriter, r *http.Request) {
	credential := bearer(r.Header.Get("Authorization"))
	if credential == "" {
		writeError(w, http.StatusUnauthorized, "auth_required")
		return
	}
	id := keyID(credential)
	s.mu.Lock()
	full := s.closed || (len(s.desktops) >= maxConnectedDesktops && s.desktops[id] == nil)
	s.mu.Unlock()
	if full {
		writeError(w, http.StatusServiceUnavailable, "relay_busy")
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	session := &desktopSession{conn: conn, done: make(chan struct{}), send: make(chan request, maxPending), pending: make(map[uint64]chan response)}
	s.mu.Lock()
	previous := s.desktops[id]
	if s.closed || (len(s.desktops) >= maxConnectedDesktops && previous == nil) {
		s.mu.Unlock()
		session.close()
		return
	}
	s.desktops[id] = session
	s.mu.Unlock()
	if previous != nil {
		previous.close()
	}
	session.run()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.desktops[id] == session {
		delete(s.desktops, id)
	}
}

type desktopSession struct {
	conn      *websocket.Conn
	closeOnce sync.Once
	done      chan struct{}
	send      chan request
	mu        sync.Mutex
	nextID    uint64
	pending   map[uint64]chan response
}

func (s *desktopSession) close() {
	s.closeOnce.Do(func() {
		close(s.done)
		_ = s.conn.Close()
	})
}

func (s *desktopSession) call(ctx context.Context, req request) (response, error) {
	s.mu.Lock()
	if len(s.pending) >= maxPending {
		s.mu.Unlock()
		return response{}, errBusy
	}
	s.nextID++
	req.ID = s.nextID
	received := make(chan response, 1)
	s.pending[req.ID] = received
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.pending, req.ID)
		s.mu.Unlock()
	}()
	select {
	case <-s.done:
		return response{}, errOffline
	case <-ctx.Done():
		return response{}, ctx.Err()
	case s.send <- req:
	}
	select {
	case <-s.done:
		return response{}, errOffline
	case <-ctx.Done():
		return response{}, ctx.Err()
	case res := <-received:
		return res, nil
	}
}

func (s *desktopSession) run() {
	defer s.close()
	s.conn.SetReadLimit(maxFrame)
	_ = s.conn.SetReadDeadline(time.Now().Add(readLimit))
	s.conn.SetPongHandler(func(string) error { return s.conn.SetReadDeadline(time.Now().Add(readLimit)) })
	go s.writeLoop()
	for {
		var res response
		if err := s.conn.ReadJSON(&res); err != nil || res.Status < 200 || res.Status > 599 || len(res.Body) > maxBody {
			return
		}
		s.mu.Lock()
		received := s.pending[res.ID]
		s.mu.Unlock()
		if received != nil {
			select {
			case received <- res:
			default:
			}
		}
	}
}

func (s *desktopSession) writeLoop() {
	defer s.close()
	ticker := time.NewTicker(pingEvery)
	defer ticker.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
			if err := s.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeLimit)); err != nil {
				return
			}
		case req := <-s.send:
			s.mu.Lock()
			_, waiting := s.pending[req.ID]
			s.mu.Unlock()
			if !waiting {
				continue
			}
			_ = s.conn.SetWriteDeadline(time.Now().Add(writeLimit))
			if err := s.conn.WriteJSON(req); err != nil {
				return
			}
		}
	}
}
