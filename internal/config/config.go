package config

import "time"

const (
	DefaultSourceEndpoint  = "unix:///tmp/text-stream.sock"
	DefaultListenEndpoint  = "unix:///tmp/text-stream-local-engine.sock"
	DefaultControlSocket   = "/tmp/text-stream-control.sock"
	DefaultSourceTransport = "unix"
	DefaultSessionMode     = "auto"
	DefaultBackend         = "clipboard"
)

type AgentConfig struct {
	SourceEndpoint       string        `json:"source_endpoint"`
	SourceTransport      string        `json:"source_transport"`
	Backend              string        `json:"backend"`
	SessionMode          string        `json:"session_mode"`
	ControlSocketPath    string        `json:"control_socket_path"`
	DedupeTTL            time.Duration `json:"dedupe_ttl"`
	DedupeMaxEntries     int           `json:"dedupe_max_entries"`
	MaxTextBytes         int           `json:"max_text_bytes"`
	RetryDelay           time.Duration `json:"retry_delay"`
	RetryJitter          time.Duration `json:"retry_jitter"`
	HealthWindowEvents   int           `json:"health_window_events"`
	HealthMaxErrorRate   float64       `json:"health_max_error_rate"`
	LogLevel             string        `json:"log_level"`
	IncludeRawTextInInfo bool          `json:"include_raw_text_in_info"`
}

func DefaultAgentConfig() AgentConfig {
	return AgentConfig{
		SourceEndpoint:       DefaultSourceEndpoint,
		SourceTransport:      DefaultSourceTransport,
		Backend:              DefaultBackend,
		SessionMode:          DefaultSessionMode,
		ControlSocketPath:    DefaultControlSocket,
		DedupeTTL:            60 * time.Second,
		DedupeMaxEntries:     10_000,
		MaxTextBytes:         4 * 1024,
		RetryDelay:           200 * time.Millisecond,
		RetryJitter:          50 * time.Millisecond,
		HealthWindowEvents:   200,
		HealthMaxErrorRate:   0.02,
		LogLevel:             "info",
		IncludeRawTextInInfo: false,
	}
}

type LocalEngineMode string

const (
	LocalEngineModeStdin    LocalEngineMode = "stdin"
	LocalEngineModeFile     LocalEngineMode = "file"
	LocalEngineModeScripted LocalEngineMode = "scripted"
)

type LocalEngineConfig struct {
	ListenEndpoint string          `json:"listen_endpoint"`
	Transport      string          `json:"transport"`
	Mode           LocalEngineMode `json:"mode"`
	ReplayFile     string          `json:"replay_file"`
	ReplayInterval time.Duration   `json:"replay_interval"`
}

func DefaultLocalEngineConfig() LocalEngineConfig {
	return LocalEngineConfig{
		ListenEndpoint: DefaultListenEndpoint,
		Transport:      DefaultSourceTransport,
		Mode:           LocalEngineModeStdin,
		ReplayInterval: 500 * time.Millisecond,
	}
}
