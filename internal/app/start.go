package app

import (
	"log/slog"
	"os"

	"github.com/22peacemaker/wm/internal/config"
	"github.com/22peacemaker/wm/internal/terminal"
)

func Start() {
	// Check if first time setup is needed
	cfg, err := config.Get()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	if !cfg.App.FirstTimeSetup {
		slog.Info("first time setup detected, running setup...")
		terminal.Setup()
	}
}
