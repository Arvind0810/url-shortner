package main

import (
	"log"
	"net/http"
	"time"
	"url-shortner/controllers"
	"url-shortner/db"
	"url-shortner/model"
)

func main() {
	mux := http.NewServeMux()
	dbConn := db.Conn()
	dbConn.AutoMigrate(&model.ShortUrl{})

	mux.HandleFunc("GET /", controllers.HomeHandler)
	mux.HandleFunc("GET /{slug}", controllers.HandleRedirect)

	mux.HandleFunc("GET /healthz", controllers.GetHealtStatus)
	mux.HandleFunc("GET /get-urls", controllers.GetUrlList)
	mux.HandleFunc("POST /create-url", controllers.CreateNewUrl)

	srv := http.Server{
		Addr:         ":8000",
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
