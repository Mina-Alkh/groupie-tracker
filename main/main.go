package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io/ioutil"
	"log"
	"net/http"
	// "strings"
)

type Band struct {
	Id           int                 `json:"id"`
	Image        string              `json:"image"`
	Name         string              `json:"name"`
	Members      []string            `json:"members"`
	CreationDate uint                `json:"creationDate"`
	FirstAlbum   string              `json:"firstAlbum"`
	Relations    string              `json:"relations"`
	Concerts     map[string][]string `json:"datesLocations"`
}

type Relation struct {
	Id             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

type Location struct {
	Id        int      `json:"id"`
	Locations []string `json:"locations"`
}

type Date struct {
	Id   int      `json:"id"`
	Date []string `json:"dates"`
}

var data []Band

func main() {
	http.HandleFunc("/", Ap)
	// http.HandleFunc("/search", search)
	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "../html/style.css")
	})
	log.Println("Server listening on port http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func Ap(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	// Fetch data from the API
	apiURL := "https://groupietrackers.herokuapp.com/api/artists"
	data = gather(apiURL)

	// Pass the data to the template
	tmpl, err := template.ParseFiles("../html/homepage.html")
	if err != nil {
		internalserver(w, r)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		internalserver(w, r)
		return
	}
}

// func containsMember(members []string, query string) bool {
// 	for _, member := range members {
// 		if strings.Contains(strings.ToLower(member), query) {
// 			return true
// 		}
// 	}
// 	return false
// }

// func containsLocation(concerts map[string][]string, query string) bool {
// 	for location := range concerts {
// 		if strings.Contains(strings.ToLower(location), query) {
// 			return true
// 		}
// 	}
// 	return false
// }

func FetchAPI(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

func gather(url string) []Band {
	data, err := FetchAPI(url)
	if err != nil {
		log.Println("Error fetching data:", err)
		return nil
	}

	var art []Band
	err = json.Unmarshal(data, &art)
	if err != nil {
		log.Println("Error unmarshaling data:", err)
		return nil
	}

	for i := 0; i < len(art); i++ {
		rel := Relation{}
		relData, err := FetchAPI(art[i].Relations)
		if err != nil {
			log.Println("Error fetching relation data:", err)
			continue
		}
		err = json.Unmarshal(relData, &rel)
		if err != nil {
			log.Println("Error unmarshaling relation data:", err)
			continue
		}
		art[i].Concerts = rel.DatesLocations
	}

	return art
}

func internalserver(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	fmt.Fprint(w, "Internal Server Error")
}

func notfound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprint(w, "Page Not Found")
}

// func search(res http.ResponseWriter, req *http.Request) {
// 	query := strings.ToLower(req.FormValue("search"))
// 	result := []Band{}
// 	for _, v := range data {
// 		if strings.HasPrefix(strings.ToLower(v.Name), query) ||
// 			containsMember(v.Members, query) ||
// 			containsLocation(v.Concerts, query) ||
// 			strings.HasPrefix(strings.ToLower(v.FirstAlbum), query) ||
// 			strings.HasPrefix(strings.ToLower(fmt.Sprint(v.CreationDate)), query) {
// 			result = append(result, v)
// 		}
// 	}

// 	return result
// 	// Pass the filtered data to the template
// 	tmpl, err := template.ParseFiles("../html/homepage.html")
// 	if err != nil {
// 		internalserver(res, req)
// 		return
// 	}

// 	err = tmpl.Execute(res, result)
// 	if err != nil {
// 		internalserver(res, req)
// 		return
// 	}
// }
