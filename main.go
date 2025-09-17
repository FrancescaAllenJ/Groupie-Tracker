package main

import (
	"encoding/json"
	"fmt"
	"html/template"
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
	ID        int                 `json:"id"`
	DatesLocs map[string][]string `json:"datesLocations"`
}

// ArtistDetail combines artist info and relation info for the template
type ArtistDetail struct {
	Artist    Artist
	DatesLocs map[string][]string
}

// SearchPageData provides data to the search template
type SearchPageData struct {
	Artist       Artist
	SelectedCity string
	Concerts     []string
	OtherCities  []string
	Suggestions  []string
	Cities       []string // dropdown
	HasResults   bool
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/artist/", artistHandler)
	http.HandleFunc("/search", searchHandler)

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

// homeHandler renders the list of all artists
func homeHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		http.Error(w, "Failed to fetch artists", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var artists []Artist
	if err := json.NewDecoder(resp.Body).Decode(&artists); err != nil {
		http.Error(w, "Failed to parse JSON", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Template not found", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, artists)
}

// artistHandler renders the details of a single artist by ID
func artistHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/artist/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid artist ID", http.StatusBadRequest)
		return
	}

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

	var artist Artist
	for _, a := range artists {
		if a.ID == id {
			artist = a
			break
		}
	}

	// ✅ FIX: Fetch relation for this artist only
	relURL := fmt.Sprintf("https://groupietrackers.herokuapp.com/api/relation/%d", id)
	resp, err = http.Get(relURL)
	if err != nil {
		http.Error(w, "Failed to fetch relation data", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var rel Relation
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		http.Error(w, "Failed to parse relation data", http.StatusInternalServerError)
		return
	}

	artistDetail := ArtistDetail{
		Artist:    artist,
		DatesLocs: rel.DatesLocs,
	}

	tmpl, err := template.ParseFiles("templates/artist.html")
	if err != nil {
		http.Error(w, "Template not found", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, artistDetail)
}

// searchHandler implements "In My City" using /api/locations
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

	// ✅ Fetch locations instead of relations
	resp, err = http.Get("https://groupietrackers.herokuapp.com/api/locations")
	if err != nil {
		http.Error(w, "Failed to fetch locations", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var locIndex struct {
		Index []struct {
			ID        int      `json:"id"`
			Locations []string `json:"locations"`
		} `json:"index"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&locIndex); err != nil {
		http.Error(w, "Failed to parse locations data", http.StatusInternalServerError)
		return
	}

	// Collect all cities and map city -> artist IDs
	allCities := map[string]bool{}
	byCity := map[string][]int{}
	for _, row := range locIndex.Index {
		for _, city := range row.Locations {
			allCities[city] = true
			byCity[city] = append(byCity[city], row.ID)
		}
	}
	cityList := []string{}
	for city := range allCities {
		cityList = append(cityList, city)
	}

	// Query params
	artistQuery := strings.ToLower(r.URL.Query().Get("artist"))
	selectedCity := r.URL.Query().Get("city")

	data := SearchPageData{
		Cities:       cityList,
		SelectedCity: selectedCity,
		HasResults:   false,
	}

	// Match artist by name
	var matchedArtist Artist
	for _, a := range artists {
		if strings.ToLower(a.Name) == artistQuery {
			matchedArtist = a
			break
		}
	}

	// If artist + city selected, check if that artist plays there
	if matchedArtist.ID != 0 && selectedCity != "" {
		ids := byCity[selectedCity]
		for _, id := range ids {
			if id == matchedArtist.ID {
				// Mark as found
				data.HasResults = true
				break
			}
		}

		// Suggestions: other artists in same city
		for _, id := range ids {
			if id != matchedArtist.ID {
				for _, a := range artists {
					if a.ID == id {
						data.Suggestions = append(data.Suggestions, a.Name)
					}
				}
			}
		}

		data.Artist = matchedArtist
	}

	tmpl, err := template.ParseFiles("templates/search.html")
	if err != nil {
		http.Error(w, "Template not found", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}
