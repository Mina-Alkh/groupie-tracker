package structs

type Geolocation struct {
	// Latitude
	X float64
	// Longitude
	Y float64
}

type Relation struct {
	id             int                 `json:"id"`
	datesLocations map[string][]string `json:"datesLocations"`
}

type Band struct {
	Id           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate uint     `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Relations    string   `json:"relations"`
}

type Album struct {
	Art []Band
}
