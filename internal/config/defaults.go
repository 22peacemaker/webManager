// Package config provides configuration management utilities for the application.
//
// This file defines functions for creating a default configuration file, checking its existence,
// and writing configuration data to disk. It uses a custom AppConfig struct and utility functions.
//
// Functions:
//   - CreateDefault: Generates a default configuration with random secret and writes it to config.yml.
//   - Check: Checks if config.yml exists and returns a boolean and error.
//   - writeToFile: Encodes and writes the AppConfig struct to config.yml.

package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/22peacemaker/wm/internal/util"
	"go.yaml.in/yaml/v3"
)

// CreateDefault generates a default configuration with a random secret and writes it to config.yml.
func CreateDefault() {
	key := util.GenRandomString(32)

	config := AppConfig{}

	// App Config
	config.App.Port = 8080
	config.App.Secret = key
	config.App.FirstTimeSetup = false

	// DB Config
	config.DB.provider = "sqlite"

	writeToFile(config)
}

// Check checks if config.yml exists and returns a boolean and error.
func Check() (bool, error) {
	_, err := os.Stat("config.yml")

	if err != nil {
		return true, nil
	}

	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, nil
}

// writeToFile encodes and writes the AppConfig struct to config.yml.
func writeToFile(cfg AppConfig) error {
	file, err := os.OpenFile("config.yml", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)

	if err != nil {
		return fmt.Errorf("creating or reading file: %w", err)
	}

	defer file.Close()

	enc := yaml.NewEncoder(file)

	err = enc.Encode(cfg)

	if err != nil {
		return fmt.Errorf("encoding file failed: %w", err)
	}
	return nil
}

func Change(key string, value any) error {
	cfg, err := Get()
	if err != nil {
		return err
	}

	switch key {
	case "app.port":
		if v, ok := value.(int); ok {
			cfg.App.Port = v
		} else {
			return fmt.Errorf("invalid type for app.port, expected int")
		}
	case "app.secret":
		if v, ok := value.(string); ok {
			cfg.App.Secret = v
		} else {
			return fmt.Errorf("invalid type for app.secret, expected string")
		}
	case "app.first_time_setup":
		if v, ok := value.(bool); ok {
			cfg.App.FirstTimeSetup = v
		} else {
			return fmt.Errorf("invalid type for app.first_time_setup, expected bool")
		}
	default:
		return fmt.Errorf("unknown configuration key: %s", key)
	}
	err = writeToFile(*cfg)
	if err != nil {
		return err
	}
	return nil
}
