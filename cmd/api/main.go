// Command api forwards an announcement to the Power Automate flow, keeping the flow URL off callers' machines.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"beacon/internal/announce"
)

const minTokenLength = 32

type config struct {
	flowURL string
	token   string
	author  string
}

// flowPayload is the part of Bitbucket's "pull request created" event the flow reads.
type flowPayload struct {
	Actor       actor       `json:"actor"`
	PullRequest pullRequest `json:"pullrequest"`
}

type actor struct {
	DisplayName string `json:"display_name"`
}

type pullRequest struct {
	Title  string `json:"title"`
	Source struct {
		Branch struct {
			Name string `json:"name"`
		} `json:"branch"`
	} `json:"source"`
	Links struct {
		HTML struct {
			Href string `json:"href"`
		} `json:"html"`
	} `json:"links"`
}

func newHandler(cfg config, client *http.Client) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, "ok")
	})

	mux.HandleFunc("POST /announce", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r, cfg.token) {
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

// authorized compares digests so that timing says nothing about the token, its length included.
func authorized(r *http.Request, token string) bool {
	given, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	a, b := sha256.Sum256([]byte(given)), sha256.Sum256([]byte(token))

	return found && subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

func forward(ctx context.Context, client *http.Client, cfg config, req announce.Request) error {
	payload := flowPayload{Actor: actor{DisplayName: cfg.author}}
	payload.PullRequest.Title = req.Branch
	payload.PullRequest.Source.Branch.Name = req.Branch
	payload.PullRequest.Links.HTML.Href = req.PRURL

	body, err := json.Marshal(payload)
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
	cfg := config{flowURL: os.Getenv("FLOW_URL"), token: os.Getenv("BEACON_TOKEN"), author: os.Getenv("BEACON_AUTHOR")}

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

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           newHandler(cfg, &http.Client{Timeout: 10 * time.Second}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
	}

	log.Printf("beacon api listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
