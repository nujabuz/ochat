// Package httpserver
package httpserver

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/pkg/logger"
	"golang.org/x/sync/errgroup"
)

type Server struct {
	log logger.Interface

	App *fiber.App

	name    string
	host    string
	port    string
	timeout int

	eg     *errgroup.Group
	notify chan error
}

func New(log logger.Interface, opts ...Option) *Server {
	eg, _ := errgroup.WithContext(context.Background())
	eg.SetLimit(1)

	s := &Server{
		log: log,

		eg:     eg,
		notify: make(chan error, 1),
	}

	for _, opt := range opts {
		opt(s)
	}

	log.Debug("httpserver - New - s.name = %s", s.name)
	log.Debug("httpserver - New - s.host = %s", s.host)
	log.Debug("httpserver - New - s.port = %s", s.port)
	log.Debug("httpserver - New - address = %s", net.JoinHostPort(s.host, s.port))
	log.Debug("httpserver - New - s.timeout = %d", s.timeout)

	app := fiber.New(fiber.Config{
		AppName: s.name,

		JSONEncoder: json.Marshal,
		JSONDecoder: json.Unmarshal,

		CaseSensitive: true,
		StrictRouting: true,
	})

	s.App = app

	return s
}

func (s *Server) Start() {
	addr := net.JoinHostPort(s.host, s.port)

	s.eg.Go(func() error {
		if err := s.App.Listen(addr, fiber.ListenConfig{DisableStartupMessage: true}); err != nil {
			s.notify <- err
			close(s.notify)
			return err
		}

		return nil
	})

	s.log.Info("httpserver - Start - Starting http server")
}

func (s *Server) Shutdown() error {
	var shutdownErrors []error

	s.log.Info("httpserver - Shutdown - Shutting down http server")
	if err := s.App.ShutdownWithTimeout(time.Duration(s.timeout) * time.Second); err != nil {
		s.log.Error("httpserver - Shutdown - s.app.ShutdownWithTimeout: %v", err)

		shutdownErrors = append(shutdownErrors, err)
	}

	if err := s.eg.Wait(); err != nil {
		s.log.Error("httpserver - Shutdown - s.eg.Wait: %v", err)

		shutdownErrors = append(shutdownErrors, err)
	}

	return errors.Join(shutdownErrors...)
}

func (s *Server) Notify() <-chan error {
	return s.notify
}
