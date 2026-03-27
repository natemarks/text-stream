package session

import "os"

type Kind string

const (
	KindUnknown Kind = "unknown"
	KindWayland Kind = "wayland"
	KindX11     Kind = "x11"
)

func DetectFromEnv() Kind {
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return KindWayland
	}
	if os.Getenv("DISPLAY") != "" {
		return KindX11
	}
	return KindUnknown
}
