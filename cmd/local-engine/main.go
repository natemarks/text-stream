package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/nmarks/text-stream/internal/config"
)

func main() {
	cfg := config.DefaultLocalEngineConfig()

	var listen string
	var mode string

	flag.StringVar(&listen, "listen", cfg.ListenEndpoint, "listen endpoint (unix:// or ws://)")
	flag.StringVar(&mode, "mode", string(cfg.Mode), "local-engine mode (stdin|file|scripted)")
	flag.Parse()

	cfg.ListenEndpoint = listen
	cfg.Mode = config.LocalEngineMode(mode)

	if err := json.NewEncoder(os.Stdout).Encode(struct {
		Message string                   `json:"message"`
		Config  config.LocalEngineConfig `json:"config"`
	}{
		Message: "local-engine scaffold initialized",
		Config:  cfg,
	}); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "encode output: %v\n", err)
		os.Exit(1)
	}
}
