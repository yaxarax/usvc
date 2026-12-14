package main

import (
	"log"
	"net/http"

	"github.com/yaxarax/usvc/internal/httpjson"
)

func main() {
	http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		httpjson.Write(w, http.StatusOK, map[string]any{
			"status":  "ok",
			"code":    http.StatusOK,
			"message": "Welcome to USVC!",
		})
	})

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
