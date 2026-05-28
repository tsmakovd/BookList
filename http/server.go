package http

import (
	"errors"
	"net/http"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	httpHandlers *HTTPHandlers
}

func NewHTTPServer(httpHandler *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		httpHandlers: httpHandler,
	}
}

func (s *HTTPServer) StartServer() error {
	router := mux.NewRouter()

	router.Path("/books").Methods("POST").HandlerFunc(s.httpHandlers.handleAddBook)
	router.Path("/books/{title}").Methods("GET").HandlerFunc(s.httpHandlers.handleGetBook)
	router.Path("/books").Methods("GET").HandlerFunc(s.httpHandlers.handleListBooks)
	router.Path("/books").Methods("GET").Queries("completed", "{completed}").HandlerFunc(s.httpHandlers.handleListCompletedOrUncompletedBooks)
	router.Path("/books/{title}").Methods("PATCH").HandlerFunc(s.httpHandlers.handleCompleteBook)
	router.Path("/books/{title}").Methods("DELETE").HandlerFunc(s.httpHandlers.handleDeleteBook)

	if err := http.ListenAndServe(":9091", router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	}

	return nil
}
