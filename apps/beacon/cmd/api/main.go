// Command api forwards an announcement to the Power Automate flow, keeping the flow URL off callers' machines.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/arewageek/beacon/apps/beacon/internal/announce"
	"github.com/arewageek/beacon/apps/beacon/internal/middleware"
	"github.com/arewageek/beacon/apps/beacon/internal/utils"
)

func announceHandler(w http.ResponseWriter, r *http.Request, client *http.Client, cfg utils.Config) {

	var req announce.Request

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		utils.Reply(w, http.StatusBadRequest, "body must be JSON with branch and pr_url")
		return
	}

	if err := req.Validate(); err != nil {
		utils.Reply(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	if err := announce.Forward(r.Context(), client, cfg, req); err != nil {
		log.Printf("announce %s: %v", req.PRURL, err)
		utils.Reply(w, http.StatusBadGateway, "the flow did not accept the message")
		return
	}

	utils.Reply(w, http.StatusAccepted, "announced")
}

func newHandler(cfg utils.Config, client *http.Client) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		utils.Reply(w, http.StatusOK, "ok")
	})

	mux.HandleFunc("POST /announce", middleware.RequestBearer(cfg.Token, func(w http.ResponseWriter, r *http.Request) {
		announceHandler(w, r, client, cfg)
	}))

	return mux
}

func main() {
	cfg, err := utils.ConfigFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           newHandler(cfg, &http.Client{Timeout: 10 * time.Second}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
	}

	log.Printf("beacon api listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
