package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-co-op/gocron"
	"github.com/redis/go-redis/v9"
)

type App struct {
	ctx            context.Context
	router         *chi.Mux
	redisClient    *redis.Client
	checkScheduler *gocron.Scheduler
}

func (a *App) Start() error {
	log.Print("🚀 Starting Authentication service...")

	port := os.Getenv("GO_PORT")
	if port == "" {
		port = "9000"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           a.router,
		ReadHeaderTimeout: time.Duration(1 * time.Minute),
	}

	errorChannel := make(chan error, 1)

	go func() {
		log.Printf("🟢 Server waiting for connections on port %s...", port)
		errorChannel <- server.ListenAndServe()
	}()

	select {
	case err := <-errorChannel:
		return err
	case <-a.ctx.Done():
		timeoutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		log.Print("🔴 Shutting down server...")
		return server.Shutdown(timeoutCtx)
	}
}

func (a *App) loadRedis() {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   0,
	})

	cmd := client.Ping(a.ctx)
	if cmd.Err() != nil {
		panic(cmd.Err())
	}

	log.Print("📀 Redis client connected successfully")
	a.redisClient = client
}

func NewApp(ctx context.Context) *App {
	app := &App{
		ctx:         ctx,
		redisClient: nil,
	}

	app.loadRoutes()
	app.loadRedis()
	app.checkBackends()

	return app
}
