package protocol

// MessageType distinguishes frames exchanged on the Agent port (default 10101).
type MessageType string

const (
	MsgHandshake MessageType = "handshake"
	MsgMetrics   MessageType = "metrics"
	MsgPing      MessageType = "ping"
	MsgPong      MessageType = "pong"
	MsgAck       MessageType = "ack"
)

// Envelope wraps control and metric payloads sent over the Agent WebSocket stream.
type Envelope struct {
	Type      MessageType     `json:"type"`
	Handshake *AgentHandshake `json:"handshake,omitempty"`
	Metrics   *HostMetrics    `json:"metrics,omitempty"`
	Message   string          `json:"message,omitempty"`
}

// AgentHandshake is sent once upon connecting to authenticate and register host metadata.
type AgentHandshake struct {
	Secret        string `json:"secret"`
	Hostname      string `json:"hostname"`
	OS            string `json:"os"`
	Platform      string `json:"platform"`
	Arch          string `json:"arch"`
	CPUModel      string `json:"cpu_model"`
	CPUCores      int    `json:"cpu_cores"`
	MemTotalBytes uint64 `json:"mem_total_bytes"`
	AgentVersion  string `json:"agent_version"`
}

// HostMetrics represents a periodic hardware snapshot reported by the Agent.
type HostMetrics struct {
	Timestamp       int64   `json:"timestamp"`
	CPUPercent      float64 `json:"cpu_percent"`
	MemUsedBytes    uint64  `json:"mem_used_bytes"`
	MemTotalBytes   uint64  `json:"mem_total_bytes"`
	MemPercent      float64 `json:"mem_percent"`
	NetRxSpeedBps   uint64  `json:"net_rx_speed_bps"`
	NetTxSpeedBps   uint64  `json:"net_tx_speed_bps"`
	NetRxTotalBytes uint64  `json:"net_rx_total_bytes"`
	NetTxTotalBytes uint64  `json:"net_tx_total_bytes"`
	UptimeSeconds   uint64  `json:"uptime_seconds"`
}
