package main

import (
	"log"
	"net/http"
	"os"

	"Day55_m4/internal/menu"
	"Day55_m4/internal/order"
)

func main() {
    logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

    menuStore := menu.NewMemoryStore()

    orderStore := order.NewMemoryStore()

    app := &application{
        store:  menuStore,
        orders: orderStore,
    }

    server := &http.Server{
        Addr:    ":4000",
        Handler: app.routes(),
        ErrorLog: logger,
    }

    logger.Println("Starting Addis Eats API on :4000")

    err := server.ListenAndServe()

    if err != nil && err != http.ErrServerClosed {
        logger.Fatal(err)
    }
}