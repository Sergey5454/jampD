package server

import (
	"net"
	"net/http"
)

// localOnlyMiddleware возвращает middleware, который разрешает доступ только с 127.0.0.1
func localOnlyMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		// Разрешаем только localhost
		if host != "127.0.0.1" && host != "::1" {
			http.Error(w, "forbidden: local only", http.StatusForbidden)
			return
		}

		next(w, r)
	}
}

// ProtectLocalOnly защищает маршруты ключей и бэкапа
func (s *Server) ProtectLocalOnly(handler http.HandlerFunc) http.HandlerFunc {
	return localOnlyMiddleware(handler)
}
