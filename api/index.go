package handler

import (
	"net/http"
	"strings"

	"lab-borrow/backend/routes"
)

var apiHandler = routes.NewAPIHandler()

func Handler(w http.ResponseWriter, r *http.Request) {
	if route := r.URL.Query().Get("__route"); route != "" {
		r.URL.Path = "/api/" + strings.TrimPrefix(route, "/")

		query := r.URL.Query()
		query.Del("__route")
		r.URL.RawQuery = query.Encode()
	}

	apiHandler.ServeHTTP(w, r)
}
