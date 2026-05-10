package utils

import (
	"net/http"
	"strconv"
)

func DownloadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	asciiArt := r.FormValue("ascii-content")
	if asciiArt == "" {
		http.Error(w, "No content found", http.StatusBadRequest)
		return
	}

	// Μετατροπή σε bytes για να υπολογίσουμε το length και να το στείλουμε
	data := []byte(asciiArt)

	// ΕΔΩ ΠΡΕΠΕΙ ΝΑ ΒΑΛΕΙΣ ΤΑ 3 HEADERS:
	// 1. Content-Type (για απλό κείμενο)
	w.Header().Set("Content-Type", "text/plain")

	// 2. Content-Disposition (για να γίνει download με όνομα αρχείου)
	w.Header().Set("Content-Disposition", "attachment; filename=ascii-art.txt")

	// 3. Content-Length (το μέγεθος των bytes)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))

	// Στο τέλος στέλνουμε τα δεδομένα
	w.Write(data)
}
