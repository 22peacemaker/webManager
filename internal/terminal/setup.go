package terminal

import (
	"log/slog"

	"github.com/22peacemaker/wm/internal/config"
)

func Setup() {

	// Setup admin user
	user, err := CreateAdminUser()
	if err != nil {
		slog.Error("failed to create admin user", "error", err)
		return
	}
	// !TODO: Save user to DB
	slog.Info("admin user created", "email", user.Email)

	config.Change("app.first_time_setup", true)
}
