package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/dieklingel/doorpix/internal/api/sip"
	"github.com/dieklingel/doorpix/internal/eventbus"
	"github.com/dieklingel/doorpix/internal/media/camera"

	"github.com/gorilla/mux"
)

const DefaultPort = 8080

type ServerProps struct {
	Port      int
	Camera    *camera.Device
	UserAgent *sip.UserAgent
	EventBus  *eventbus.Bus
}

type Server struct {
	router    *mux.Router
	port      int
	srv       *http.Server
	camera    *camera.Device
	eventbus  *eventbus.Bus
	useragent *sip.UserAgent
}

func NewServer(props ServerProps) *Server {
	router := mux.NewRouter()

	port := DefaultPort
	if props.Port <= 0 {
		port = props.Port
	}

	server := Server{
		router:    router,
		port:      port,
		camera:    props.Camera,
		eventbus:  props.EventBus,
		useragent: props.UserAgent,
	}

	router.HandleFunc("/livez", server.getLiveness).Methods(http.MethodGet)
	router.HandleFunc("/healthz", server.getHealthiness).Methods(http.MethodGet)
	router.HandleFunc("/camera/stream", server.getCameraStream).Methods(http.MethodGet)
	router.HandleFunc("/camera/snapshot", server.getCameraSnapshot).Methods(http.MethodGet)
	router.HandleFunc("/events", server.createEvent).Methods(http.MethodPost)
	router.HandleFunc("/sip/calls", server.getAllSipCalls).Methods(http.MethodGet)
	router.HandleFunc("/sip/calls", server.createSipCall).Methods(http.MethodPost)
	router.HandleFunc("/sip/calls/{id}", server.getSipCallById).Methods(http.MethodGet)
	router.HandleFunc("/sip/calls/{id}", server.hangupSipCall).Methods(http.MethodDelete)
	router.HandleFunc("/sip/account", server.getSipAccount).Methods(http.MethodGet)

	return &server
}

func (s *Server) Listen() error {
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", s.port),
		Handler: s.router,
	}
	s.srv = server

	go server.ListenAndServe()
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	if s.srv == nil {
		return nil
	}

	return s.srv.Shutdown(ctx)
}

/**
 * Subrouter adds a subrouter to the server's main router at the specified path,
 * using the provided handler. It strips the prefix from incoming requests before
 * passing them to the handler.
 */
func (s *Server) Subrouter(path string, handler http.Handler) {
	subrouter := s.router.PathPrefix(path).Subrouter()
	subrouter.NewRoute().Handler(StripPrefix(path, handler))
}

/**
 * StripPrefix is a helper function that strips the specified prefix from the request URL
 * before passing the request to the provided handler. It ensures that the URL path
 * and raw path are set to "/" if they become empty after stripping the prefix.
 */
func StripPrefix(prefix string, h http.Handler) http.Handler {
	return http.StripPrefix(prefix, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" {
			r.URL.Path = "/"
		}

		if r.URL.RawPath == "" {
			r.URL.RawPath = "/"
		}

		h.ServeHTTP(w, r)
	}))
}
