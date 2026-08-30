package routes

import (
	"log/slog"
	"net/http"

	"github.com/SagarGulati471/market-intelligence-api/internal/db"
	controller "github.com/SagarGulati471/market-intelligence-api/internal/handlers"
	"github.com/gorilla/mux"
)

type RestFunc func(w http.ResponseWriter, r *http.Request)

type handler struct {
	method      string
	endpoint    string
	handlerFunc RestFunc
}

func initV1Handler(logger *slog.Logger, router *mux.Router, dbWrapper *db.DBWrapper) {
	// Initialize v1 routes here\
	h := controller.NewHandler(logger)
	handlers := []handler{
		{"GET", "/test", h.TestHandler},
		{"GET", "/example", h.ExampleHandler},
	}

	for _, h := range handlers {
		router.HandleFunc(h.endpoint, func(w http.ResponseWriter, r *http.Request) {
			h.handlerFunc(dbWrapper, w, r)
		}).Methods(h.method)
	}
}

func InitRoutes(logger *slog.Logger, dbWrapper *db.DBWrapper) *mux.Router {
	router := mux.NewRouter()
	initV1Handler(logger, router, dbWrapper)
	return router
}
