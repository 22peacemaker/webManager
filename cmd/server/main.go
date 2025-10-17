package main

import (
	"log/slog"

	"github.com/22peacemaker/wm/internal/db"
	"github.com/22peacemaker/wm/internal/logging"
)

func main() {
	logging.SetupDefaultLogger()
	dbc, err := db.Get()
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		return
	}
	err = db.Migrate(dbc)
	if err != nil {
		slog.Error("failed to migrate database", "error", err)
	}
}
