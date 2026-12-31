package middlewares

import (
	"net/http"
)

type Middleware func(http.Handler) http.Handler

func Chain(handler http.Handler, middles ...Middleware) http.Handler {
	for i := len(middles) - 1; i >= 0; i-- {
		handler = middles[i](handler)
	}

	return handler
}
