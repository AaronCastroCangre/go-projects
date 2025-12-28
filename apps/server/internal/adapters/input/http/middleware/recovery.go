package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/jdiestra/websocket-notification-app/apps/server/internal/infrastructure/logger"
	"github.com/jdiestra/websocket-notification-app/apps/server/pkg/apierror"
)

func Recovery(log *logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					log.Error().
						Interface("error", err).
						Str("stack", string(debug.Stack())).
						Str("method", r.Method).
						Str("path", r.URL.Path).
						Msg("panic recovered")

					apierror.WriteError(w, apierror.ErrInternalServer)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
