package main

import (
	"log"
	"net/http"

	"github.com/yaxarax/usvc/internal/config"
	"github.com/yaxarax/usvc/internal/httpjson"
)

func main() {
	cfg := config.Load()

	http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		httpjson.Write(w, http.StatusOK, map[string]any{
			"status":  "ok",
			"code":    http.StatusOK,
			"message": "Welcome to USVC!",
		})
	})

	log.Printf("listening on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, nil))
}
