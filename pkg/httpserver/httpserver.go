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

	app *fiber.App

	name string
	host string
	port string

	timeout int

	eg     *errgroup.Group
	ctx    context.Context
	notify chan error
}

const (
	defaultName = "ochat"
	defaultHost = "127.0.0.1"
	defaultPort = "8888"

	defaultTimeout = 300 // seconds
)

func New(parentCtx context.Context, log logger.Interface, opts ...Option) *Server {
	eg, ctx := errgroup.WithContext(parentCtx)
	eg.SetLimit(1)

	s := &Server{
		log: log,

		name: defaultName,
		host: defaultHost,
		port: defaultPort,

		timeout: defaultTimeout,

		eg:     eg,
		ctx:    ctx,
		notify: make(chan error, 1),
	}

	for _, opt := range opts {
		opt(s)
	}

	app := fiber.New(fiber.Config{
		AppName: s.name,

		JSONEncoder: json.Marshal,
		JSONDecoder: json.Unmarshal,

		CaseSensitive: true,
		StrictRouting: true,
	})

	s.app = app

	return s
}

func (s *Server) Start() {
	s.log.Debug("httpserver - Start - http server listen to host='%s' port='%s' using s.eg.Go")
	s.eg.Go(func() error {
		if err := s.app.Listen(net.JoinHostPort(s.host, s.port)); err != nil {
			s.notify <- err

			close(s.notify)

			return err
		}

		return nil
	})

	s.log.Info("httpserver - Start - Started http server")
}

func (s *Server) Shutdown() error {
	var shutdownErrors []error

	s.log.Debug("httpserver - Shutdown - Shutdown with timeout=%d seconds", s.timeout)
	if err := s.app.ShutdownWithTimeout(time.Duration(s.timeout) * time.Second); err != nil {
		s.log.Error("httpserver - Shutdown - a.app.ShutdownWithTimeout: %v", err)

		shutdownErrors = append(shutdownErrors, err)
	}

	s.log.Debug("httpserver - Shutdown - Shutdown with s.eg.Wait")
	if err := s.eg.Wait(); err != nil {
		s.log.Error("httpserver - Shutdown - s.eg.Wait: %v", err)

		shutdownErrors = append(shutdownErrors, err)
	}

	return errors.Join(shutdownErrors...)
}

func (s *Server) Notify() <-chan error {
	return s.notify
}
