package server

import (
	"log"
	"net/http"
)

type Response struct {
	Resp map[string]any `json:"response"`
}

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
	log.Printf("register handler: %s", prefix)
	log.Printf("type: %T", prefix)
	s.server.HandleFunc(prefix, f)
}

func (s *Server) Serve() {
	s.server.HandleFunc("/health", s.readiness)

	log.Println("starting server...")
	if err := http.ListenAndServe(s.address, s.server); err != nil {
		log.Fatal(err)
	}
}

func (s Server) readiness(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Healthy"))
}
