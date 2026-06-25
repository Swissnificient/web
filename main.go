package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

type PageData struct {
	Result string
	Text   string
	Banner string
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/ascii-art", PostHandler)
	mux.HandleFunc("/ascii-art-switch", GetHandler)

	fmt.Println("Server Listening on port 8080")

	log.Fatal(http.ListenAndServe(":8080", mux))
}

func PostHandler(w http.ResponseWriter, r *http.Request) {
	render := PageData{}
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "error parsing templates", http.StatusInternalServerError)
		return
	}
	if r.Method == "POST" {
		text := r.FormValue("text")
		banner := r.FormValue("banner")

		if len(text) == 0 || banner == "" {
			http.Error(w, "banner/text must have value", http.StatusBadRequest)
			return
		}
		baner, _ := LoadBanner(banner)
		art := Render(text, baner)

		render.Text = text
		render.Banner = banner
		render.Result = art

	}
	tmpl.Execute(w, render)
}

func GetHandler(w http.ResponseWriter, r *http.Request) {
	render := PageData{}
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "error parsing templates", http.StatusInternalServerError)
		return
	}
	if r.Method == "GET" {
		text := r.URL.Query().Get("text")
		banner := r.URL.Query().Get("banner")

		if len(text) == 0 || banner == "" {
			http.Error(w, "banner/text must have value", http.StatusBadRequest)
			return
		}
		baner, _ := LoadBanner(banner)
		art := Render(text, baner)

		render.Text = text
		render.Banner = banner
		render.Result = art
	}
	tmpl.Execute(w, render)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "error parsing templates", http.StatusInternalServerError)
		return
	}
	if r.URL.Path != "/" {
		http.Error(w, "page does not exist", http.StatusNotFound)
		return
	}
	tmpl.Execute(w, nil)
}
