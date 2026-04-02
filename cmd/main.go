package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/Israel-Ferreira/ratimbum-db/internal/api"
	"github.com/Israel-Ferreira/ratimbum-db/internal/cache"
	"github.com/common-nighthawk/go-figure"
)

func main() {
	applicationTitle := figure.NewFigure("Ra Tim Bum DB", "drpepper", true)

	applicationTitle.Print()

	cacheDb := cache.NewCache()

	cacheHandler := api.NewCacheHandler(cacheDb)

	port := ":4590"

	mux := http.NewServeMux()

	mux.HandleFunc("GET /get-item", cacheHandler.GetItemFromCache)
	mux.HandleFunc("POST /set-item", cacheHandler.SetItem)

	mux.HandleFunc("DELETE /remove-item", cacheHandler.RemoveItem)

	srv := http.Server{}
	srv.Addr = port
	srv.Handler = mux

	fmt.Println("")
	log.Println("Database started on port ", port)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	defer stop()

	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatalln("Erro ao Iniciar o Servidor de Banco de dados (CACHE)")
		}
	}()

	<-ctx.Done()

	if err := srv.Shutdown(context.TODO()); err != nil {
		log.Fatalln("Erro ao desligar o servidor")
	}

	log.Println("server is sucessfuly shutdown; Bye Bye, Alakazam")
}
