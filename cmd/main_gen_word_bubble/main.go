package main

import (
	"image/png"
	"log"
	"net/http"

	"github.com/daominah/font_bubble/pkg/genwordimg"
)

func wordImageHandler(w http.ResponseWriter, r *http.Request) {
	word := r.URL.Query().Get("word")
	if word == "" {
		http.Error(w, "Missing 'word' query parameter", http.StatusBadRequest)
		return
	}
	img := genwordimg.GenerateWordImage(word)
	if img == nil {
		http.Error(w, "Could not generate image", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_ = png.Encode(w, img)
}

func webUIHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" || r.URL.Path == "/index.html" {
		http.ServeFile(w, r, "web/index.html")
		return
	}
	if r.URL.Path == "/index.js" {
		http.ServeFile(w, r, "web/index.js")
		return
	}
	if r.URL.Path == "/favicon.ico" {
		http.ServeFile(w, r, "web/favicon.ico")
		return
	}
	// fallback 404
	http.NotFound(w, r)
}

func main() {
	http.HandleFunc("/api/gen-word-img", wordImageHandler)
	http.HandleFunc("/", webUIHandler)
	log.Println("Listening on http://localhost:12220/")
	if err := http.ListenAndServe(":12220", nil); err != nil {
		log.Fatal(err)
	}
}
