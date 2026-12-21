package http

import "net/http"

func (s *Server) getLiveness(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK\r\n"))
}
