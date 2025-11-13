package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/suj007web/crud/internal/config"
	"github.com/suj007web/crud/internal/http/handlers/users"
	"github.com/suj007web/crud/internal/http/middleware"
	"github.com/suj007web/crud/internal/storage/mongodb"
)

func main() {
	// load config

	cfg := config.LoadConfig()
	fmt.Printf("Config loaded: %+v\n", cfg)

	//database setup
	client, err := mongodb.ConnectMongo(cfg.MongoURI)
	if err != nil {
		log.Fatal(err)
	}
	db := client.Database(cfg.DBName)
	userStorage := mongodb.NewUserMongo(db)
	// authStorage := mongodb.NewAuthMongo(db)

	//setup router
	router := http.NewServeMux()


	router.Handle("POST /api/users", middleware.AuthMiddleware(http.HandlerFunc(users.CreateUser(userStorage))))
	// router.HandleFunc("GET /api/users", users.GetAllUsers(userStorage))
	// router.HandleFunc("GET /api/users/{id}", users.GetUserByID(userStorage))

	// router.HandleFunc("POST /api/auth/login", auth.Login(authStorage))

	//setup server
	server := http.Server{
		Addr:    cfg.Host + fmt.Sprintf(":%d", cfg.Port),
		Handler: router,
	}
	slog.Info("Starting server", "host", cfg.Host, "port", cfg.Port)

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server")
		}
	}()
	<-done

	slog.Info("Stopping server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = server.Shutdown(ctx)

	if err != nil {
		slog.Error("Failed to shutdown", slog.String("error", err.Error()))
	}

	slog.Info("Server Exited Properly")
}
