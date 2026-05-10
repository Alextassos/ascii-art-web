package main

import (
	"fmt"
	"net/http"

	"export/utils"
)

func main() {
	// Σύνδεση με τα static αρχεία (CSS, JS)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Τα Handlers
	http.HandleFunc("/", utils.MainHandler)
	http.HandleFunc("/ascii-art", utils.AsciiHandler)
	http.HandleFunc("/download", utils.DownloadHandler)

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
