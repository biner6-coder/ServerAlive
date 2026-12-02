package agentserver

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"serveralive/internal/database"
	"serveralive/internal/hub"
	"serveralive/internal/model"
	"serveralive/pkg/protocol"
)

// LiveHostPayload combines host ID, metadata, and latest live metrics for the frontend.
type LiveHostPayload struct {
	NodeID   string                  `json:"node_id"`
	Status   model.NodeStatus        `json:"status"`
	Handshake *protocol.AgentHandshake `json:"handshake,omitempty"`
	Metrics  *protocol.HostMetrics   `json:"metrics,omitempty"`
	SeenAt   time.Time               `json:"seen_at"`
}

// Server listens on the dedicated Agent receiver port (default 10101).
type Server struct {
	port  int
	store *database.Store
	hub   *hub.Hub

	mu    sync.RWMutex
	hosts map[string]*LiveHostPayload
}

func New(port int, store *database.Store, eventHub *hub.Hub) *Server {
	return &Server{
		port:  port,
		store: store,
		hub:   eventHub,
		hosts: make(map[string]*LiveHostPayload),
	}
}

var agentUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// SnapshotLiveHosts returns a copy of all currently tracked host metrics.
func (s *Server) SnapshotLiveHosts() map[string]LiveHostPayload {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make(map[string]LiveHostPayload, len(s.hosts))
	for k, v := range s.hosts {
		out[k] = *v
	}
	return out
}

// Start runs the dedicated Agent HTTP/WebSocket receiver server and offline watchdog.
func (s *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/agent/v1/ws", s.handleAgentWS)

	httpSrv := &http.Server{
		Addr:              fmt.Sprintf(":%d", s.port),
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go s.runWatchdog(ctx)

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
	}()

	log.Printf("[agent-receiver] listening for agent reports on :%d", s.port)
	err := httpSrv.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) handleAgentWS(w http.ResponseWriter, r *http.Request) {
	secret := strings.TrimSpace(r.Header.Get("X-Agent-Secret"))
	if secret == "" {
		secret = strings.TrimSpace(r.URL.Query().Get("secret"))
	}

	var hostNode *model.Node
	if secret != "" {
		node, err := s.store.GetHostNodeBySecret(secret)
		if err != nil || node == nil {
			http.Error(w, "invalid agent secret", http.StatusUnauthorized)
			return
		}
		hostNode = node
	}

	conn, err := agentUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	conn.SetReadLimit(65536)

	for {
		_ = conn.SetReadDeadline(time.Now().Add(30 * time.Second))
		_, raw, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var env protocol.Envelope
		if err := json.Unmarshal(raw, &env); err != nil {
			continue
		}

		switch env.Type {
		case protocol.MsgHandshake:
			if env.Handshake == nil {
				continue
			}
			if hostNode == nil {
				node, err := s.store.GetHostNodeBySecret(strings.TrimSpace(env.Handshake.Secret))
				if err != nil || node == nil {
					_ = conn.WriteJSON(protocol.Envelope{Type: protocol.MsgAck, Message: "unauthorized"})
					return
				}
				hostNode = node
			}

			now := time.Now()
			metaBytes, _ := json.Marshal(env.Handshake)
			_ = s.store.UpdateHostStatusAndMeta(hostNode.ID, model.StatusOnline, string(metaBytes), &now)

			s.mu.Lock()
			st, ok := s.hosts[hostNode.ID]
			if !ok {
				st = &LiveHostPayload{NodeID: hostNode.ID}
				s.hosts[hostNode.ID] = st
			}
			st.Status = model.StatusOnline
			st.Handshake = env.Handshake
			st.SeenAt = now
			payloadCopy := *st
			s.mu.Unlock()

			s.hub.Broadcast("host_metrics", payloadCopy)
			_ = conn.WriteJSON(protocol.Envelope{Type: protocol.MsgAck, Message: "ok"})

		case protocol.MsgMetrics:
			if hostNode == nil || env.Metrics == nil {
				continue
			}
			now := time.Now()
			s.mu.Lock()
			st, ok := s.hosts[hostNode.ID]
			wasOffline := !ok || st.Status != model.StatusOnline
			if !ok {
				st = &LiveHostPayload{NodeID: hostNode.ID}
				s.hosts[hostNode.ID] = st
			}
			st.Status = model.StatusOnline
			st.Metrics = env.Metrics
			st.SeenAt = now
			payloadCopy := *st
			s.mu.Unlock()

			if wasOffline {
				_ = s.store.UpdateHostStatusAndMeta(hostNode.ID, model.StatusOnline, "", &now)
			}
			s.hub.Broadcast("host_metrics", payloadCopy)

		case protocol.MsgPing:
			_ = conn.WriteJSON(protocol.Envelope{Type: protocol.MsgPong})
		}
	}

	// Mark host connection closed; watchdog will flip to offline if not reconnected quickly.
}

func (s *Server) runWatchdog(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := time.Now()
			var wentOffline []LiveHostPayload

			s.mu.Lock()
			for _, st := range s.hosts {
				if st.Status == model.StatusOnline && now.Sub(st.SeenAt) > 15*time.Second {
					st.Status = model.StatusOffline
					wentOffline = append(wentOffline, *st)
				}
			}
			s.mu.Unlock()

			for _, item := range wentOffline {
				_ = s.store.UpdateHostStatusAndMeta(item.NodeID, model.StatusOffline, "", nil)
				s.hub.Broadcast("host_metrics", item)
			}
		}
	}
}
