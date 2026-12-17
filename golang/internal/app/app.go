package app

import (
	"context"
	"ecommerce/internal/config"
	myhttp "ecommerce/internal/http"
	"ecommerce/internal/jwt"
	"ecommerce/internal/middleware"
	"ecommerce/pkg/database"
	mylog "ecommerce/pkg/log"
	"net/http"
	"time"
)

type AppContainer struct {
	Services   *Services
	Modules    *Modules
	Handlers   *myhttp.Handlers
	JWTManager *jwt.JWTManager
}

func Run() error {
	logger, err := mylog.New("app.log")
	if err != nil {
		return err
	}

	defer logger.Close()

	cfg, err := config.NewConfig(logger)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.DB, logger)
	if err != nil {
		return err
	}

	defer pool.Close()

	repos := newRepositories(pool)
	container, err := initApp(repos, cfg, logger)
	if err != nil {
		return err
	}

	router := myhttp.NewRouter(
		container.Modules.All(),
		publicMiddlewares(),
		protectedMiddlewares(container.JWTManager),
	)

	handler := middleware.Chain(
		router,
		globalMiddlewares(logger)...,
	)
	return serve(handler)
}

func serve(handler http.Handler) error {
	srv := &http.Server{
		Addr:         ":8000",
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	err := srv.ListenAndServe()
	if err != nil {
		return err
	}

	return nil
}
