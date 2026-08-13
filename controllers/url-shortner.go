package controllers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"url-shortner/db"
	"url-shortner/model"
	"url-shortner/service"

	"html/template"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// Parse the html file
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	// Render Template data
	if err := tmpl.Execute(w, nil); err != nil {
		log.Printf("Template execution error: %v", err)
	}
}

func HandleRedirect(w http.ResponseWriter, r *http.Request) {
	// Context init
	ctx := context.Background()
	key := r.PathValue("slug")

	var url model.ShortUrl
	err := db.Conn().WithContext(ctx).Where("key = ?", key).First(&url).Error
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, url.Url, http.StatusMovedPermanently)
}

func GetUrlList(w http.ResponseWriter, r *http.Request) {
	// context init
	ctx := context.Background()

	var urls []model.ShortUrl
	err := db.Conn().WithContext(ctx).Find(&urls).Error

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSONResponse(w, http.StatusOK, urls)
}

func CreateNewUrl(w http.ResponseWriter, r *http.Request) {
	// ctx := context.Background()
	defer r.Body.Close()

	var rBody model.ShortUrl

	if err := json.NewDecoder(r.Body).Decode(&rBody); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var resBody model.ShortUrl
	uniqueId, _ := service.GenerateKey(8)

	// Assign values
	resBody.Key = uniqueId
	resBody.Url = rBody.Url

	// connect db
	dbConn := db.Conn()

	// Context
	ctx := context.Background()
	err := dbConn.WithContext(ctx).Create(&resBody).Error

	if err != nil {
		sendJSONResponse(w, http.StatusInternalServerError, err)
		return
	}

	sendJSONResponse(w, http.StatusCreated, resBody)
}

func sendJSONResponse(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// Fallback error if encoding fails
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
