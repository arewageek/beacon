package utils

import (
	"cmp"
	"encoding/json"
	"errors"
	"net/http"
	"os"
)

type Config struct {
	FlowURL string
	Token   string
	Author  string
	Port    string
}

const MinTokenLength = 32

func Reply(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": message})
}

func ConfigFromEnv() (Config, error) {
	cfg := Config{
		FlowURL: os.Getenv("FLOW_URL"),
		Token:   os.Getenv("BEACON_TOKEN"),
		Author:  os.Getenv("BEACON_AUTHOR"),
		Port:    cmp.Or(os.Getenv("PORT"), "8899"),
	}

	if cfg.FlowURL == "" || cfg.Author == "" || len(cfg.Token) < MinTokenLength {
		return cfg, errors.New("set FLOW_URL, BEACON_AUTHOR and a BEACON_TOKEN of at least 32 characters")
	}

	return cfg, nil
}
