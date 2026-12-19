package transport

import (
	"fmt"
	"net/http"
)

// FallbackHandler обрабатывает fallback сценарий:
// При неавторизованном запросе сервер отдаёт обычный HTML-сайт.
// При не 101 на /tunnel — закрыть, статус "не авторизован"
type FallbackHandler struct{}

// NewFallbackHandler создаёт handler
func NewFallbackHandler() *FallbackHandler {
	return &FallbackHandler{}
}

// HandleFallback обрабатывает fallback response
func (fh *FallbackHandler) HandleFallback(resp *http.Response) error {
	// Проверяем, что это не WebSocket upgrade
	if resp.StatusCode != http.StatusSwitchingProtocols {
		return fmt.Errorf("not authorized: expected 101 Switching Protocols, got %d", resp.StatusCode)
	}
	return nil
}

// IsFallbackResponse проверяет, является ли response fallback (HTML вместо WebSocket)
func (fh *FallbackHandler) IsFallbackResponse(resp *http.Response) bool {
	contentType := resp.Header.Get("Content-Type")
	return contentType != "" && contentType != "application/vnd.ws"
}

// HandleFallbackHTML обрабатывает fallback HTML response
func (fh *FallbackHandler) HandleFallbackHTML(resp *http.Response) ([]byte, error) {
	// Читаем HTML body
	buf := make([]byte, 4096)
	n, err := resp.Body.Read(buf)
	if err != nil && err.Error() != "EOF" {
		return nil, fmt.Errorf("read fallback body: %w", err)
	}
	return buf[:n], nil
}
