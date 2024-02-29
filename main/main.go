package main

import (
	"fetch/funcs"
	"log"
	"net/http"
)

var data []funcs.Band

func main() {
	apiURL := "https://groupietrackers.herokuapp.com/api/artists"
	data = funcs.Gather(apiURL)
	funcs.SetData(data)
	http.HandleFunc("/", funcs.Ap)
	// http.HandleFunc("/search", search)
	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "../html/style.css")
	})
	log.Println("Server listening on port http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
