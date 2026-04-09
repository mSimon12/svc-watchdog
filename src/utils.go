package main

import (
	"encoding/json"
	"log/slog"
	"os"
)

type Config struct {
	Services []string `json:"services"`
}

func loadConfig(configFile string) Config {
	data, err := os.ReadFile(configFile)
	if err != nil {
		slog.Error("Error opening config file:", err)
		os.Exit(1)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		slog.Error("Error unmarshalling JSON:", err)
		os.Exit(1)
	}

	slog.Info("Successfully loaded configuration file!")
	return config
}
