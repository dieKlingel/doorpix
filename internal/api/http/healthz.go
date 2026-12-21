package http

import "net/http"

func (s *Server) getHealthiness(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK\r\n"))
}
