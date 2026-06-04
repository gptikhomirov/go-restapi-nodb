package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/gorilla/mux"
)

type Server struct {
	HTTPHandlers *Handlers
}

func NewServer(handlers *Handlers) *Server {
	return &Server{
		HTTPHandlers: handlers,
	}
}

func (s *Server) Start(ctx context.Context) error {
	router := mux.NewRouter()

	router.Path("/tasks").Methods("POST").HandlerFunc(s.HTTPHandlers.HandleCreateTask)
	router.Path("/tasks/{id}").Methods("GET").HandlerFunc(s.HTTPHandlers.HandleGetTask)
	router.Path("/tasks").Methods("GET").Queries("completed", "true").HandlerFunc(s.HTTPHandlers.HandleGetAllUncompleted)
	router.Path("/tasks").Methods("GET").HandlerFunc(s.HTTPHandlers.HandleGetAllTasks)
	router.Path("/tasks/{id}").Methods("PATCH").HandlerFunc(s.HTTPHandlers.HandleCompleteTask)
	router.Path("/tasks/{id}").Methods("DELETE").HandlerFunc(s.HTTPHandlers.HandleDeleteTask)

	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	go func() {
		<-ctx.Done()
		server.Shutdown(ctx)
	}()

	if err := server.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	}

	return nil
}
