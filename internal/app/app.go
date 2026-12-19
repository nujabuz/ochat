// Package app
package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/nujabuz/ochat/config"
	"github.com/nujabuz/ochat/internal/controller/restapi"
	"github.com/nujabuz/ochat/internal/controller/websocket"
	messagerepository "github.com/nujabuz/ochat/internal/repository/message"
	userrepository "github.com/nujabuz/ochat/internal/repository/user"
	messageusecase "github.com/nujabuz/ochat/internal/usecase/message"
	userusecase "github.com/nujabuz/ochat/internal/usecase/user"
	"github.com/nujabuz/ochat/pkg/database"
	"github.com/nujabuz/ochat/pkg/httpserver"
	"github.com/nujabuz/ochat/pkg/jwt"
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

	jwtManager := jwt.New(cfg.App.Name, cfg.JWT.Secret, cfg.JWT.Duration)

	userRepository := userrepository.NewUserRepository(db.DB)
	msgRepository := messagerepository.NewMessageRepository(db.DB)

	userUseCase := userusecase.NewUserUseCase(userRepository, jwtManager)
	msgUseCase := messageusecase.NewMessageUseCase(msgRepository)

	httpServer := httpserver.New(log,
		httpserver.SetAppName(cfg.App.Name),
		httpserver.SetHost(cfg.HTTPServer.Host),
		httpserver.SetPort(cfg.HTTPServer.Port),
		httpserver.SetTimeout(cfg.HTTPServer.ShutdownTimeout),
	)

	restapi.NewRouter(log, httpServer.App, userUseCase)
	websocket.NewHub(log, httpServer.App, jwtManager, msgUseCase)

	httpServer.Start()

	select {
	case <-ctx.Done():
		log.Error("app - Run - SignalContext.Notify: %v", context.Cause(ctx))
	case err = <-db.Notify():
		log.Error("app - Run - database.Notify: %v", err)
	case err = <-httpServer.Notify():
		log.Error("app - Run - httpserver.Notify: %v", err)
	}

	if err := httpServer.Shutdown(); err != nil {
		log.Error("app - Run - httpserver.Shutdown: %v", err)
	}

	if err := db.Disconnect(); err != nil {
		log.Error("app - Run - database.Disconnect: %v", err)
	}
}
