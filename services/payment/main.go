package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/Zadigo/payment/internal/app"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	app := app.NewApp(ctx)
	err = app.Start()
	if err != nil {
		log.Fatal(err)
	}
}
