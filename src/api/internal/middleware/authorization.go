package middleware

import (
	"net/http"

	"github.com/Dumdart/SimNotes/src/api/api"
)

func Authorization(apiKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var token = r.Header.Get("Authorization")
			if token != apiKey {
				api.UnAuthorizedHanlder(w)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
