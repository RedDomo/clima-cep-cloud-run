package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	client := &http.Client{Timeout: 10 * time.Second}
	addressFinder := ViaCEPClient{HTTPClient: client}
	weatherProvider := OpenMeteoClient{
		HTTPClient: client,
	}

	handler := NewHandler(addressFinder, weatherProvider)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Servidor iniciado na porta %s", port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

type AddressFinder interface {
	Find(ctx context.Context, zipcode string) (Address, error)
}

type WeatherProvider interface {
	CurrentCelsius(ctx context.Context, city, state string) (float64, error)
}
