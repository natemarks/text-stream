package telemetry

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/nmarks/text-stream/internal/engine"
)

const (
	ErrorClipboardWriteFailed = "CLIPBOARD_WRITE_FAILED"
	ErrorPasteTriggerFailed   = "PASTE_TRIGGER_FAILED"
	ErrorPermissionBlocked    = "PERMISSION_BLOCKED"
	ErrorInvalidEvent         = "INVALID_EVENT"
	ErrorDedupeDropped        = "DEDUP_DROPPED"
	ErrorTimeout              = "TIMEOUT"
)

type LogEvent struct {
	EventID       string `json:"event_id"`
	Backend       string `json:"backend"`
	SessionType   string `json:"session_type"`
	Result        string `json:"result"`
	ErrorCode     string `json:"error_code,omitempty"`
	TextHash      string `json:"text_hash,omitempty"`
	TextLen       int    `json:"text_len,omitempty"`
	ActiveApp     string `json:"active_app,omitempty"`
	LatencyMillis int64  `json:"latency_ms,omitempty"`
	RetryCount    int    `json:"retry_count,omitempty"`
}

func HashNormalizedText(text string) (hash string, textLen int) {
	normalized := engine.NormalizeText(text)
	sum := sha256.Sum256([]byte(normalized))
	return "sha256:" + hex.EncodeToString(sum[:]), len(normalized)
}
