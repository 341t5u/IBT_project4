package main

import "net/http"

func (app *application) routes() http.Handler {
    mux := http.NewServeMux()

    mux.HandleFunc("GET /health", func(
        w http.ResponseWriter,
        r *http.Request,
    ) {
        writeJSON(w, http.StatusOK, map[string]string{
            "status": "available",
        })
    })

    mux.HandleFunc("GET /menu", app.listMenuHandler)

    mux.HandleFunc("GET /menu/{id}", app.showMenuHandler)

    mux.HandleFunc("POST /orders", app.createOrderHandler)

    mux.HandleFunc("GET /orders/{id}", app.showOrderHandler)

    return mux
}