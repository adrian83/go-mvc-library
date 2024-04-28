package web

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

var corsHeaders = map[string]string{
	"Access-Control-Allow-Headers": "Content-Type, Authorization",
	"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, HEAD, OPTIONS",
	"Access-Control-Allow-Origin":  "*",
}

type HandlerFunc = func(http.ResponseWriter, *http.Request)

func OKHandledFunct(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

type Route struct {
	Path    string
	Handler HandlerFunc
	Methods []string
}

func NewRoute(path string, handler HandlerFunc, methods ...string) *Route {
	return &Route{
		Path:    path,
		Handler: handler,
		Methods: methods,
	}
}

func CORSWrapper(handler HandlerFunc) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		for name, value := range corsHeaders {
			w.Header().Set(name, value)
		}
		handler(w, r)
	}
}

type Routes = []*Route

func NewRoutes(routes ...*Route) Routes {
	return routes
}

type logger interface {
	Infof(string, ...interface{})
	Fatalf(string, ...interface{})
}

func InitRoutes(routes Routes, staticsPath *string, logger logger) {

	var paths = map[string]bool{}
	for _, route := range routes {
		for _, method := range route.Methods {
			logger.Infof("Registering handler for path: %v and method: %v", route.Path, method)
			http.HandleFunc(method+" "+route.Path, CORSWrapper(route.Handler))
		}
		paths[route.Path] = true
	}

	for path := range paths {
		logger.Infof("Registering handler for path: %v and method: %v", path, http.MethodOptions)
		http.HandleFunc(http.MethodOptions+" "+path, CORSWrapper(OKHandledFunct))
	}

	if staticsPath != nil {
		logger.Infof("Static files path: %v", *staticsPath)
		http.Handle("/", http.FileServer(http.Dir(*staticsPath)))
	}
}

type Server struct {
	server *http.Server
	stop   chan os.Signal
	logger logger
}

func NewServer(host string, port int, logger logger) *Server {
	sigint := make(chan os.Signal, 1)
	signal.Notify(sigint, os.Interrupt)
	signal.Notify(sigint, syscall.SIGTERM)

	serverAddress := host + ":" + strconv.Itoa(port)

	server := &http.Server{
		Addr: serverAddress,
	}

	return &Server{
		server: server,
		stop:   sigint,
		logger: logger,
	}
}

func (s *Server) Start() {
	go func() {
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Fatalf("Error while serving requests: %v", err)
		}
	}()

	s.logger.Infof("Server started on: %v", s.server.Addr)
}

func (s *Server) Wait() {
	s.logger.Infof("Server waiting for interuption")
	<-s.stop
}

func (s *Server) Stop() {
	s.logger.Infof("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.server.Shutdown(ctx); err != nil {
		s.logger.Fatalf("Server shutdown failed: %v", err)
	}

	s.logger.Infof("Server gracefully stopped")
}
