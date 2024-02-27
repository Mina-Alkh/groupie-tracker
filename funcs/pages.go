package funcs

import (
	"html/template"
	"net/http"
)

func Ap(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/" {
		Notfound(w, r)
		return
	}
	if r.Method != "GET" {
		MethodnotAllowed(w, r)
		return
	}

	// Pass the data to the template
	tmpl, err := template.ParseFiles("../html/homepage.html")
	if err != nil {
		Internalserver(w, r)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		Internalserver(w, r)
		return
	}
}
