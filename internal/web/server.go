package web

import (
	"embed"
	"encoding/json"
	"net/http"

	"github.com/Ethical-Hacker-India/403bypass/internal/bypass"
)

//go:embed static
var staticFS embed.FS

func Serve(addr string) error {
	http.Handle("/", http.FileServer(http.FS(staticFS)))

	http.HandleFunc("/api/scan", func(w http.ResponseWriter, r *http.Request) {
		target := r.URL.Query().Get("url")
		if target == "" {
			http.Error(w, "url required", http.StatusBadRequest)
			return
		}
		results, err := bypass.Run(target)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	})

	return http.ListenAndServe(addr, nil)
}