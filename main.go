package main

import (
	"encoding/json"
	"fmt"
	"html/template"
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
	Artist          Artist
	SelectedCity    string
	Concerts        []string
	OtherCities     []string
	Suggestions     []string
	Cities          []string // dropdown
	HasResults      bool
	DataUnavailable bool // NEW: true if API data could not be loaded
}

func main() {
	mux := http.NewServeMux()

	// Wrap "/" to show homepage only for exact path
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			notFoundHandler(w, r)
			return
		}
		homeHandler(w, r)
	})

	mux.HandleFunc("/artist/", artistHandler)
	mux.HandleFunc("/search", searchHandler)

	fmt.Println("Server running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal("Server failed:", err)
	}
}

// notFoundHandler renders a custom 404 page
func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/404.html")
	if err != nil {
		log.Println("Error loading 404 template:", err)
		http.Error(w, "Page not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNotFound)
	if err := tmpl.Execute(w, nil); err != nil {
		log.Println("Error executing 404 template:", err)
		http.Error(w, "Page not found", http.StatusNotFound)
	}
}

// internalServerError renders a custom 500 page
func internalServerError(w http.ResponseWriter, err error) {
	log.Println("Internal server error:", err)

	tmpl, tErr := template.ParseFiles("templates/500.html")
	if tErr != nil {
		// Fallback if 500.html fails
		http.Error(w, "Something went wrong, please try again later.", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusInternalServerError)
	if execErr := tmpl.Execute(w, nil); execErr != nil {
		log.Println("Error executing 500 template:", execErr)
		http.Error(w, "Something went wrong, please try again later.", http.StatusInternalServerError)
	}
}

// homeHandler renders the list of all artists
func homeHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		internalServerError(w, err)
		return
	}
	defer resp.Body.Close()

	var artists []Artist
	if err := json.NewDecoder(resp.Body).Decode(&artists); err != nil {
		internalServerError(w, err)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		internalServerError(w, err)
		return
	}
	if err := tmpl.Execute(w, artists); err != nil {
		internalServerError(w, err)
	}
}

// artistHandler renders the details of a single artist by ID
func artistHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/artist/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		log.Println("Invalid artist ID:", err)
		http.Error(w, "Invalid request.", http.StatusBadRequest)
		return
	}

	// Fetch artists
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		internalServerError(w, err)
		return
	}
	defer resp.Body.Close()

	var artists []Artist
	if err := json.NewDecoder(resp.Body).Decode(&artists); err != nil {
		internalServerError(w, err)
		return
	}

	var artist Artist
	for _, a := range artists {
		if a.ID == id {
			artist = a
			break
		}
	}

	// Fetch relation for this artist
	relURL := fmt.Sprintf("https://groupietrackers.herokuapp.com/api/relation/%d", id)
	resp, err = http.Get(relURL)
	if err != nil {
		internalServerError(w, err)
		return
	}
	defer resp.Body.Close()

	var rel Relation
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		internalServerError(w, err)
		return
	}

	artistDetail := ArtistDetail{
		Artist:    artist,
		DatesLocs: rel.DatesLocs,
	}

	tmpl, err := template.ParseFiles("templates/artist.html")
	if err != nil {
		internalServerError(w, err)
		return
	}
	if err := tmpl.Execute(w, artistDetail); err != nil {
		internalServerError(w, err)
	}
}

// searchHandler implements "In My City" with fallback mode
func searchHandler(w http.ResponseWriter, r *http.Request) {
	var artists []Artist
	var cityList []string
	byCity := map[string][]int{}
	data := SearchPageData{}

	// Fetch artists (required for dropdown/search)
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		log.Println("Error fetching artists:", err)
		data.DataUnavailable = true
		renderSearchTemplate(w, data)
		return
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(&artists); err != nil {
		log.Println("Error decoding artists JSON:", err)
		data.DataUnavailable = true
		renderSearchTemplate(w, data)
		return
	}

	// Fetch locations
	resp, err = http.Get("https://groupietrackers.herokuapp.com/api/locations")
	if err != nil {
		log.Println("Error fetching locations:", err)
		data.DataUnavailable = true
		renderSearchTemplate(w, data)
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
		log.Println("Error decoding locations JSON:", err)
		data.DataUnavailable = true
		renderSearchTemplate(w, data)
		return
	}

	// Collect all cities and map city -> artist IDs
	allCities := map[string]bool{}
	for _, row := range locIndex.Index {
		for _, city := range row.Locations {
			allCities[city] = true
			byCity[city] = append(byCity[city], row.ID)
		}
	}
	for city := range allCities {
		cityList = append(cityList, city)
	}

	// Query params
	artistQuery := strings.ToLower(r.URL.Query().Get("artist"))
	selectedCity := r.URL.Query().Get("city")

	data.Cities = cityList
	data.SelectedCity = selectedCity
	data.HasResults = false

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

	renderSearchTemplate(w, data)
}

// Helper: render search template safely
func renderSearchTemplate(w http.ResponseWriter, data SearchPageData) {
	tmpl, err := template.ParseFiles("templates/search.html")
	if err != nil {
		internalServerError(w, err)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		internalServerError(w, err)
	}
}
