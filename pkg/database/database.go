// Package database
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/nujabuz/ochat/pkg/logger"
	"golang.org/x/sync/errgroup"
)

type Server struct {
	log logger.Interface

	DB *sql.DB

	url        string
	retries    int
	retryDelay int // seconds

	idle     int
	open     int
	idletime int // seconds
	lifetime int // seconds

	ctx    context.Context
	eg     *errgroup.Group
	notify chan error
}

func New(log logger.Interface, opts ...Option) (*Server, error) {
	s := &Server{
		log:    log,
		notify: make(chan error, 1),
	}
	for _, opt := range opts {
		opt(s)
	}

	log.Debug("database - New - s.retries = %d", s.retries)
	log.Debug("database - New - s.retryDelay = %d", s.retryDelay)

	log.Debug("database - New - s.open = %d", s.open)
	log.Debug("database - New - s.idle = %d", s.idle)
	log.Debug("database - New - s.lifetime = %d", s.lifetime)
	log.Debug("database - New - s.idletime = %d", s.idletime)

	db, err := sql.Open("pgx", s.url)
	if err != nil {
		log.Error("database - New - sql.Open: %v", err)

		return nil, err
	}

	db.SetMaxIdleConns(s.idle)
	db.SetMaxOpenConns(s.open)
	db.SetConnMaxLifetime(time.Duration(s.lifetime) * time.Second)
	db.SetConnMaxIdleTime(time.Duration(s.idletime) * time.Second)

	s.DB = db

	s.eg, s.ctx = errgroup.WithContext(context.Background())

	return s, nil
}

func (s *Server) Connect() {
	s.eg.Go(func() error {
		err := fmt.Errorf("database - Connect - s.retries must more than 0: retries = %d", s.retries)

		for s.retries > 0 {
			s.retries--
			s.log.Info("database - Connect - Trying to connect database: retries left = %d", s.retries)

			err = s.DB.PingContext(s.ctx)
			if err == nil {
				s.log.Info("database - Connect - Database connected")
				return nil
			}

			time.Sleep(time.Duration(s.retryDelay) * time.Second)
		}

		s.notify <- err
		close(s.notify)

		return err
	})
}

func (s *Server) Disconnect() error {
	var disconnectErrors []error

	if err := s.DB.Close(); err != nil {
		disconnectErrors = append(disconnectErrors, err)
	}

	if err := s.eg.Wait(); err != nil {
		disconnectErrors = append(disconnectErrors, err)
	}

	s.log.Info("database - Disconnect - Database disconnected")

	return errors.Join(disconnectErrors...)
}

func (s *Server) Notify() <-chan error {
	return s.notify
}
