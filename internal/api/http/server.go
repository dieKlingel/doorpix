package http

import (
	"context"
	"crypto/subtle"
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
	Username  string
	Password  string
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

	if props.Username != "" && props.Password != "" {
		router.Use(BasicAuthMiddleware(props.Username, props.Password))
	}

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

func BasicAuthMiddleware(correctUsername string, correctPassword string) mux.MiddlewareFunc {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			username, password, ok := r.BasicAuth()

			isUsernameCorrect := false
			isPasswordCorrect := false
			if ok {
				isUsernameCorrect = subtle.ConstantTimeCompare([]byte(username), []byte(correctUsername)) == 1
				isPasswordCorrect = subtle.ConstantTimeCompare([]byte(password), []byte(correctPassword)) == 1
			}

			if !isUsernameCorrect || !isPasswordCorrect {
				w.Header().Set(HeaderWwwAuthenticate, WwwAuthenticateBasicAuth)
				http.Error(w, "", http.StatusUnauthorized)
				return
			}

			h.ServeHTTP(w, r)
		})
	}
}
