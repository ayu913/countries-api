package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"time"

	serverpkg "github.com/adsremedy/countries-api/pkg/server"

	"github.com/adsremedy/countries-api/internal/cache"
	clientpkg "github.com/adsremedy/countries-api/internal/client"
	"github.com/adsremedy/countries-api/internal/handlers"
	routespkg "github.com/adsremedy/countries-api/internal/routes"
	servicepkg "github.com/adsremedy/countries-api/internal/service"
)

func main() {
	// set up components
	inmem := cache.NewInMemory()
	httpClient := clientpkg.NewRestCountriesClient(5 * time.Second)
	svc := servicepkg.NewCountryService(httpClient, inmem)
	h := handlers.NewHandler(svc)

	// create server with a composed routes registrar
	routesRegistrar := routespkg.NewWithHandler(h)
	srv := serverpkg.New(routesRegistrar)
	errCh := srv.Start(":8000")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)

	select {
	case err := <-errCh:
		log.Fatalf("server error: %v", err)
	case <-quit:
		log.Println("shutdown signal received")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	<-ctx.Done()
	log.Println("server stopped")
}
