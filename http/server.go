package http

import (
	"net/http"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	HTTPHandlers *HTTPHandlers
}

func NewHTTPServer(handlers *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		HTTPHandlers: handlers,
	}
}

func (s *HTTPServer) Start() error {
	router := mux.NewRouter()

	router.Path("/tasks").Methods("POST").HandlerFunc(s.HTTPHandlers.HandleCreateTask)
	router.Path("/tasks/{id}").Methods("GET").HandlerFunc(s.HTTPHandlers.HandleGetTask)
	router.Path("/tasks").Methods("GET").HandlerFunc(s.HTTPHandlers.HandleGetAllTasks)
	router.Path("/tasks").Methods("GET").Queries("completed", "true").HandlerFunc(s.HTTPHandlers.HandleGetAllUncompleted)
	router.Path("/tasks/{id}").Methods("PATCH").HandlerFunc(s.HTTPHandlers.HandleCompleteTask)
	router.Path("/tasks/{id}").Methods("PUT").HandlerFunc(s.HTTPHandlers.HandleUpdateTask)
	router.Path("/tasks/{id}").Methods("DELETE").HandlerFunc(s.HTTPHandlers.HandleDeleteTask)

	return http.ListenAndServe(":8080", router)
}
