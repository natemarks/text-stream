package source

import (
	"context"

	"github.com/nmarks/text-stream/internal/engine"
)

// Source provides a long-lived subscription of transcript events.
type Source interface {
	Subscribe(ctx context.Context) (<-chan engine.TranscriptEvent, <-chan error)
	Name() string
}
