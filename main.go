package main

import (
	"fmt"
	"net/http"

	"filter/utils"
)

func main() {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", utils.ArtistsHandler)
	http.HandleFunc("/artist", utils.ArtistDetailsHandler)

	fmt.Println("Server starting at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
