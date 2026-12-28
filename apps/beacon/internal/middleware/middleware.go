package middleware

import (
	"crypto/subtle"
	"net/http"

	message "github.com/arewageek/beacon/apps/beacon/internal/utils"
)

func RequestBearer(token string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		given, want := []byte(r.Header.Get("Authorization")), []byte("Bearer "+token)

		if subtle.ConstantTimeCompare(given, want) != 1 {
			message.Reply(w, http.StatusUnauthorized, "missing or wrong token")
			return
		}

		next(w, r)
	}
}
