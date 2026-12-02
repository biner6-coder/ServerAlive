package prober

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"serveralive/internal/database"
	"serveralive/internal/hub"
	"serveralive/internal/model"
)

// NodeStatusPayload is pushed over WebSocket whenever a node's health changes or refreshes.
type NodeStatusPayload struct {
	NodeID        string           `json:"node_id"`
	Status        model.NodeStatus `json:"status"`
	LastLatencyMs int64            `json:"last_latency_ms"`
	LastCheckAt   time.Time        `json:"last_check_at"`
	LastError     string           `json:"last_error"`
}

// Service schedules and executes HTTP/HTTPS reachability probes for Web UI services.
type Service struct {
	store *database.Store
	hub   *hub.Hub

	mu       sync.Mutex
	inFlight map[string]bool
}

func New(store *database.Store, eventHub *hub.Hub) *Service {
	return &Service{
		store:    store,
		hub:      eventHub,
		inFlight: make(map[string]bool),
	}
}

// Start runs the periodic scheduler until ctx is cancelled.
func (s *Service) Start(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	// Initial pass shortly after startup
	time.AfterFunc(2*time.Second, func() {
		s.checkDueNodes(ctx)
	})

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.checkDueNodes(ctx)
		}
	}
}

func (s *Service) checkDueNodes(ctx context.Context) {
	nodes, err := s.store.ListNodes()
	if err != nil {
		log.Printf("[prober] list nodes error: %v", err)
		return
	}

	now := time.Now()
	for _, n := range nodes {
		if !n.ProbeEnabled {
			continue
		}
		if strings.TrimSpace(n.LanURL) == "" && strings.TrimSpace(n.WanURL) == "" {
			continue
		}
		interval := time.Duration(n.ProbeIntervalSec) * time.Second
		if interval < 15*time.Second {
			interval = 15 * time.Second
		}
		if n.LastCheckAt == nil || now.Sub(*n.LastCheckAt) >= interval {
			nodeCopy := n
			go s.probeSingle(ctx, nodeCopy)
		}
	}
}

// ProbeNodeNow triggers an immediate check for a single node ID.
func (s *Service) ProbeNodeNow(ctx context.Context, nodeID string) (*NodeStatusPayload, error) {
	n, err := s.store.GetNode(nodeID)
	if err != nil {
		return nil, err
	}
	if n == nil {
		return nil, fmt.Errorf("node not found")
	}
	res := s.probeSingle(ctx, *n)
	return res, nil
}

// ProbeAllNow triggers immediate checks for all probe-enabled nodes.
func (s *Service) ProbeAllNow(ctx context.Context) {
	nodes, err := s.store.ListNodes()
	if err != nil {
		return
	}
	for _, n := range nodes {
		if n.ProbeEnabled && (strings.TrimSpace(n.LanURL) != "" || strings.TrimSpace(n.WanURL) != "") {
			nodeCopy := n
			go s.probeSingle(ctx, nodeCopy)
		}
	}
}

func (s *Service) probeSingle(ctx context.Context, n model.Node) *NodeStatusPayload {
	s.mu.Lock()
	if s.inFlight[n.ID] {
		s.mu.Unlock()
		return nil
	}
	s.inFlight[n.ID] = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.inFlight, n.ID)
		s.mu.Unlock()
	}()

	urls := resolveProbeTargets(n)
	checkedAt := time.Now()

	if len(urls) == 0 {
		payload := &NodeStatusPayload{
			NodeID:      n.ID,
			Status:      model.StatusUnknown,
			LastCheckAt: checkedAt,
			LastError:   "no target URL configured",
		}
		_ = s.store.UpdateNodeProbeResult(n.ID, payload.Status, 0, payload.LastError, checkedAt)
		s.hub.Broadcast("node_status", payload)
		return payload
	}

	var maxLatency int64
	var errMessages []string
	allOK := true

	for _, targetURL := range urls {
		lat, err := checkHTTPURL(ctx, targetURL, n.SkipTLSVerify)
		if lat > maxLatency {
			maxLatency = lat
		}
		if err != nil {
			allOK = false
			errMessages = append(errMessages, err.Error())
		}
	}

	status := model.StatusOnline
	errSummary := ""
	if !allOK {
		status = model.StatusOffline
		errSummary = strings.Join(errMessages, "; ")
	}

	_ = s.store.UpdateNodeProbeResult(n.ID, status, maxLatency, errSummary, checkedAt)
	payload := &NodeStatusPayload{
		NodeID:        n.ID,
		Status:        status,
		LastLatencyMs: maxLatency,
		LastCheckAt:   checkedAt,
		LastError:     errSummary,
	}
	s.hub.Broadcast("node_status", payload)
	return payload
}

func resolveProbeTargets(n model.Node) []string {
	lan := strings.TrimSpace(n.LanURL)
	wan := strings.TrimSpace(n.WanURL)

	switch n.ProbeTarget {
	case "wan":
		if wan != "" {
			return []string{wan}
		}
		if lan != "" {
			return []string{lan}
		}
	case "both":
		var out []string
		if lan != "" {
			out = append(out, lan)
		}
		if wan != "" && wan != lan {
			out = append(out, wan)
		}
		return out
	default: // "lan"
		if lan != "" {
			return []string{lan}
		}
		if wan != "" {
			return []string{wan}
		}
	}
	return nil
}

func checkHTTPURL(parentCtx context.Context, rawURL string, skipTLSVerify bool) (int64, error) {
	if !strings.HasPrefix(strings.ToLower(rawURL), "http://") && !strings.HasPrefix(strings.ToLower(rawURL), "https://") {
		rawURL = "http://" + rawURL
	}

	ctx, cancel := context.WithTimeout(parentCtx, 10*time.Second)
	defer cancel()

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: skipTLSVerify, //nolint:gosec // user-controlled option for homelab self-signed certs
		},
		DisableKeepAlives: true,
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "ServerAlive-Prober/1.0")

	start := time.Now()
	resp, err := client.Do(req)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return latency, err
	}
	defer resp.Body.Close()
	_, _ = io.CopyN(io.Discard, resp.Body, 4096)

	if resp.StatusCode >= 500 {
		return latency, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return latency, nil
}
