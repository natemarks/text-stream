package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/nmarks/text-stream/internal/config"
)

func main() {
	cfg := config.DefaultAgentConfig()

	var sourceEndpoint string
	var backend string
	var session string

	flag.StringVar(&sourceEndpoint, "source", cfg.SourceEndpoint, "source endpoint (unix:// or ws://)")
	flag.StringVar(&backend, "backend", cfg.Backend, "injector backend (clipboard|ime)")
	flag.StringVar(&session, "session", cfg.SessionMode, "session mode (auto|x11|wayland)")
	flag.Parse()

	cfg.SourceEndpoint = sourceEndpoint
	cfg.Backend = backend
	cfg.SessionMode = session

	if err := json.NewEncoder(os.Stdout).Encode(struct {
		Message string             `json:"message"`
		Config  config.AgentConfig `json:"config"`
	}{
		Message: "agent scaffold initialized",
		Config:  cfg,
	}); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "encode output: %v\n", err)
		os.Exit(1)
	}
}
