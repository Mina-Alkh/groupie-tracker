package funcs

import (
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
)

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

func Gather(url string) []Band {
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
		date := Date{}
		Location := Location{}

		relData, err := FetchAPI(art[i].Relations)
		dateData, err := FetchAPI(art[i].DatesLink)
		LocationData, err := FetchAPI(art[i].LocationsLink)
		if err != nil {
			log.Println("Error fetching relation data:", err)
			continue
		}
		err = json.Unmarshal(relData, &rel)
		err = json.Unmarshal(dateData, &date)
		err = json.Unmarshal(LocationData, &Location)
		if err != nil {
			log.Println("Error unmarshaling relation data:", err)
			continue
		}
		art[i].Concerts = rel.DatesLocations
	}

	return art
}
