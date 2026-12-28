// Command api forwards an announcement to the Power Automate flow, keeping the flow URL off callers' machines.
package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/arewageek/beacon/apps/beacon/internal/announce"
)

const minTokenLength = 32

type config struct {
	flowURL string
	token   string
	author  string
	port    string
}

func newHandler(cfg config, client *http.Client) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, "ok")
	})

	mux.HandleFunc("POST /announce", func(w http.ResponseWriter, r *http.Request) {
		given, want := []byte(r.Header.Get("Authorization")), []byte("Bearer "+cfg.token)
		if subtle.ConstantTimeCompare(given, want) != 1 {
			reply(w, http.StatusUnauthorized, "missing or wrong token")
			return
		}

		var req announce.Request
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil {
			reply(w, http.StatusBadRequest, "body must be JSON with branch and pr_url")
			return
		}
		if err := req.Validate(); err != nil {
			reply(w, http.StatusUnprocessableEntity, err.Error())
			return
		}

		if err := forward(r.Context(), client, cfg, req); err != nil {
			log.Printf("announce %s: %v", req.PRURL, err)
			reply(w, http.StatusBadGateway, "the flow did not accept the message")
			return
		}

		reply(w, http.StatusAccepted, "announced")
	})

	return mux
}

// forward sends the flow the parts of Bitbucket's "pull request created" event that it reads.
func forward(ctx context.Context, client *http.Client, cfg config, req announce.Request) error {
	body, err := json.Marshal(map[string]any{
		"actor": map[string]any{"display_name": cfg.author},
		"pullrequest": map[string]any{
			"title":  req.Branch,
			"source": map[string]any{"branch": map[string]any{"name": req.Branch}},
			"links":  map[string]any{"html": map[string]any{"href": req.PRURL}},
		},
	})
	if err != nil {
		return err
	}

	out, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.flowURL, bytes.NewReader(body))
	if err != nil {
		return errors.New("FLOW_URL is not a valid URL")
	}
	out.Header.Set("Content-Type", "application/json")

	res, err := client.Do(out)
	if err != nil {
		// The client's error quotes the URL, which is a secret.
		return errors.New("could not reach the flow")
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return errors.New("flow answered " + res.Status)
	}

	return nil
}

func reply(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": message})
}

func configFromEnv() (config, error) {
	cfg := config{
		flowURL: os.Getenv("FLOW_URL"),
		token:   os.Getenv("BEACON_TOKEN"),
		author:  os.Getenv("BEACON_AUTHOR"),
		port:    cmp.Or(os.Getenv("PORT"), "8080"),
	}

	if cfg.flowURL == "" || cfg.author == "" || len(cfg.token) < minTokenLength {
		return cfg, errors.New("set FLOW_URL, BEACON_AUTHOR and a BEACON_TOKEN of at least 32 characters")
	}

	return cfg, nil
}

func main() {
	cfg, err := configFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              ":" + cfg.port,
		Handler:           newHandler(cfg, &http.Client{Timeout: 10 * time.Second}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
	}

	log.Printf("beacon api listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
