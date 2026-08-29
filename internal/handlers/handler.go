package handler

import (
	"log/slog"
	"net/http"
)

type Handler struct {
	logger *slog.Logger
}

func NewHandler(logger *slog.Logger) *Handler {
	return &Handler{
		logger: logger,
	}
}

func (h *Handler) ExampleHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	h.logger.Info("ExampleHandler called")
	w.Write([]byte("Example response"))
}

func (h *Handler) TestHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	h.logger.Info("TestHandler called")
	w.Write([]byte("Test response"))
}
