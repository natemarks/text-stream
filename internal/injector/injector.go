package injector

import "context"

// Injector inserts text into the active or selected target application.
type Injector interface {
	Inject(ctx context.Context, text string) error
	Name() string
}
