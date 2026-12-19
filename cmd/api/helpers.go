package main

import (
	"encoding/json"
	"net/http"
)

func writeJSON(
    w http.ResponseWriter,
    status int,
    data any,
) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)

    json.NewEncoder(w).Encode(map[string]any{
        "data":  data,
        "error": nil,
    })
}

func writeError(
    w http.ResponseWriter,
    status int,
    message string,
) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)

    json.NewEncoder(w).Encode(map[string]any{
        "data": nil,
        "error": map[string]string{
            "message": message,
        },
    })
}