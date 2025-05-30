package server

import (
	"fmt"
	"log"
	"net/http"
)

type Server struct {
	server  *http.ServeMux
	address string
}

func New(a string) *Server {
	return &Server{
		server:  http.NewServeMux(),
		address: a,
	}
}

func (s *Server) RegisterHandler(prefix string, f func(w http.ResponseWriter, r *http.Request)) {
	s.server.HandleFunc(prefix, f)
}

func (s *Server) Serve() {
	s.server.HandleFunc("/health", s.readiness)

	fmt.Println("starting server...")
	if err := http.ListenAndServe(s.address, s.server); err != nil {
		log.Fatal(err)
	}
}

func (s Server) readiness(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Healthy"))
}
