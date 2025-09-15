package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Artist represents the JSON structure from the artists API
type Artist struct {
	ID           int      `json:"id"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Image        string   `json:"image"`
}

// Relation represents concert locations and dates for an artist
type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

// ArtistDetail combines artist info and relation info for the template
type ArtistDetail struct {
	Artist         Artist
	DatesLocations map[string][]string
}

// SearchPageData provides data to the search template
type SearchPageData struct {
	Artist       Artist
	SelectedCity string
	Concerts     []string
	OtherCities  []string
	Suggestions  []string
	Cities       []string // for dropdown
	HasResults   bool
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/artist/", artistHandler)
	http.HandleFunc("/search", searchHandler)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// homeHandler renders the list of all artists
func homeHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		http.Error(w, "Failed to fetch data", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Failed to read response", http.StatusInternalServerError)
		return
	}

	var artists []Artist
	if err := json.Unmarshal(body, &artists); err != nil {
		http.Error(w, "Failed to parse JSON", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Template not found", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, artists); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

// artistHandler renders the details of a single artist by ID
func artistHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/artist/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid artist ID", http.StatusBadRequest)
		return
	}

	// Fetch all artists
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		http.Error(w, "Failed to fetch artists", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var artists []Artist
	if err := json.NewDecoder(resp.Body).Decode(&artists); err != nil {
		http.Error(w, "Failed to parse artists JSON", http.StatusInternalServerError)
		return
	}

	var artist Artist
	found := false
	for _, a := range artists {
		if a.ID == id {
			artist = a
			found = true
			break
		}
	}
	if !found {
		http.Error(w, "Artist not found", http.StatusNotFound)
		return
	}

	// Fetch relation data
	resp, err = http.Get("https://groupietrackers.herokuapp.com/api/relation")
	if err != nil {
		http.Error(w, "Failed to fetch relation data", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var relationData struct {
		Index []Relation `json:"index"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&relationData); err != nil {
		http.Error(w, "Failed to parse relation data", http.StatusInternalServerError)
		return
	}

	var rel Relation
	for _, r := range relationData.Index {
		if r.ID == artist.ID {
			rel = r
			break
		}
	}

	artistDetail := ArtistDetail{
		Artist:         artist,
		DatesLocations: rel.DatesLocations,
	}

	tmpl, err := template.ParseFiles("templates/artist.html")
	if err != nil {
		http.Error(w, "Template not found", http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, artistDetail); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

// searchHandler implements "In My City" feature
func searchHandler(w http.ResponseWriter, r *http.Request) {
	// Fetch artists
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		http.Error(w, "Failed to fetch artists", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var artists []Artist
	if err := json.NewDecoder(resp.Body).Decode(&artists); err != nil {
		http.Error(w, "Failed to parse artists JSON", http.StatusInternalServerError)
		return
	}

	// Fetch relations
	resp, err = http.Get("https://groupietrackers.herokuapp.com/api/relation")
	if err != nil {
		http.Error(w, "Failed to fetch relations", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var relationData struct {
		Index []Relation `json:"index"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&relationData); err != nil {
		http.Error(w, "Failed to parse relation data", http.StatusInternalServerError)
		return
	}

	// Collect all cities for dropdown
	allCities := map[string]bool{}
	for _, rel := range relationData.Index {
		for city := range rel.DatesLocations {
			allCities[city] = true
		}
	}
	cityList := []string{}
	for city := range allCities {
		cityList = append(cityList, city)
	}

	// Read query
	artistQuery := strings.ToLower(r.URL.Query().Get("artist"))
	selectedCity := r.URL.Query().Get("city")

	data := SearchPageData{
		Cities:       cityList,
		SelectedCity: selectedCity,
		HasResults:   false,
	}

	// Match artist
	var matchedArtist Artist
	var artistFound bool
	for _, a := range artists {
		if strings.ToLower(a.Name) == artistQuery {
			matchedArtist = a
			artistFound = true
			break
		}
	}

	if artistFound && selectedCity != "" {
		// Find relation for this artist
		var rel Relation
		for _, r := range relationData.Index {
			if r.ID == matchedArtist.ID {
				rel = r
				break
			}
		}

		// Concerts in selected city
		if concerts, ok := rel.DatesLocations[selectedCity]; ok {
			data.Concerts = concerts
			data.HasResults = true
		}

		// Other cities for same artist
		for city := range rel.DatesLocations {
			if city != selectedCity {
				data.OtherCities = append(data.OtherCities, city)
			}
		}

		// Suggestions: other artists in selected city
		for _, r := range relationData.Index {
			if r.ID != matchedArtist.ID {
				if _, ok := r.DatesLocations[selectedCity]; ok {
					for _, a := range artists {
						if a.ID == r.ID {
							data.Suggestions = append(data.Suggestions, a.Name)
						}
					}
				}
			}
		}

		data.Artist = matchedArtist
	}

	// Render template
	tmpl, err := template.ParseFiles("templates/search.html")
	if err != nil {
		http.Error(w, "Template not found", http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}
