// Package app
package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/nujabuz/ochat/config"
	"github.com/nujabuz/ochat/pkg/database"
	"github.com/nujabuz/ochat/pkg/logger"
)

func Run(cfg *config.Config) {
	log := logger.New(logger.SetLevel(cfg.Logger.Level))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGKILL)
	defer stop()

	db, err := database.New(log,
		database.SetURL(cfg.Database.URL),
		database.SetRetries(cfg.Database.Retries),
		database.SetRetryDelay(cfg.Database.RetryDelay),
		database.SetIdleConn(cfg.Database.IdleConn),
		database.SetOpenConn(cfg.Database.OpenConn),
		database.SetLifetimeConn(cfg.Database.LifetimeConn),
		database.SetIdleTimeConn(cfg.Database.IdleTimeConn),
	)
	if err != nil {
		log.Fatal("app - Run - database.New: %v", err)
		os.Exit(1)
	}

	db.Connect()

	select {
	case <-ctx.Done():
		log.Error("app - Run - SignalContext.Notify: %v", context.Cause(ctx))
	case err = <-db.Notify():
		log.Error("app - Run - database.Notify: %v", err)
	}

	if err := db.Disconnect(); err != nil {
		log.Error("app - Run - db.Disconnect: %v", err)
	}
}
