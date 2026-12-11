package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caesar-john/vanessa-laundry-project/internal/config"
	"github.com/caesar-john/vanessa-laundry-project/internal/database"
	"github.com/caesar-john/vanessa-laundry-project/internal/handler"
	"github.com/caesar-john/vanessa-laundry-project/internal/middleware"
	"github.com/caesar-john/vanessa-laundry-project/internal/repository"
	"github.com/caesar-john/vanessa-laundry-project/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := database.Open(ctx, cfg.DatabaseDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	authRepository := repository.NewAuth(db)
	masterRepository := repository.NewMaster(db)
	orderRepository := repository.NewOrders(db)
	expenseRepository := repository.NewExpenses(db)
	insightsRepository := repository.NewInsights(db)
	sessionManager := middleware.NewSessionManager(cfg.AppSecret, cfg.SecureCookies)
	app, err := handler.New(service.NewAuth(authRepository), masterRepository, orderRepository,
		expenseRepository, insightsRepository,
		sessionManager, cfg.TemplateDir, cfg.StaticDir, cfg.BusinessPhone)
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr: cfg.Address, Handler: app.Handler(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}
	go func() {
		log.Printf("server Vanessa Laundry berjalan pada %s", cfg.Address)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("server gagal: %v", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownContext); err != nil {
		log.Printf("shutdown server: %v", err)
	}
}
