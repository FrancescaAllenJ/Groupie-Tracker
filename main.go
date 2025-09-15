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
	Artist   Artist
	Relation Relation
}

func main() {
	// Register routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/artist/", artistHandler)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// homeHandler renders the list of all artists
func homeHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		log.Println("Error fetching API:", err)
		http.Error(w, "Failed to fetch data", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Error reading API response:", err)
		http.Error(w, "Failed to read response", http.StatusInternalServerError)
		return
	}

	var artists []Artist
	if err := json.Unmarshal(body, &artists); err != nil {
		log.Println("Error parsing JSON:", err)
		http.Error(w, "Failed to parse JSON", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		log.Println("Error loading template:", err)
		http.Error(w, "Template not found", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, artists); err != nil {
		log.Println("Error executing template:", err)
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

// artistHandler renders the details of a single artist by ID
func artistHandler(w http.ResponseWriter, r *http.Request) {
	// Extract artist ID from URL path
	idStr := strings.TrimPrefix(r.URL.Path, "/artist/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		log.Println("Invalid artist ID:", idStr)
		http.Error(w, "Invalid artist ID", http.StatusBadRequest)
		return
	}

	// Fetch all artists
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		log.Println("Error fetching artists API:", err)
		http.Error(w, "Failed to fetch data", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Error reading API response:", err)
		http.Error(w, "Failed to read response", http.StatusInternalServerError)
		return
	}

	var artists []Artist
	if err := json.Unmarshal(body, &artists); err != nil {
		log.Println("Error parsing JSON:", err)
		http.Error(w, "Failed to parse JSON", http.StatusInternalServerError)
		return
	}

	// Find the matching artist by ID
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
		log.Println("Error fetching relation API:", err)
		http.Error(w, "Failed to fetch relation data", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Error reading relation response:", err)
		http.Error(w, "Failed to read relation response", http.StatusInternalServerError)
		return
	}

	var relations []Relation
	if err := json.Unmarshal(body, &relations); err != nil {
		log.Println("Error parsing relation JSON:", err)
		http.Error(w, "Failed to parse relation JSON", http.StatusInternalServerError)
		return
	}

	// Find relation for this artist
	var relation Relation
	for _, r := range relations {
		if r.ID == id {
			relation = r
			break
		}
	}

	// Build the ArtistDetail struct
	artistDetail := ArtistDetail{
		Artist:   artist,
		Relation: relation,
	}

	// Render artist detail template
	tmpl, err := template.ParseFiles("templates/artist.html")
	if err != nil {
		log.Println("Error loading template:", err)
		http.Error(w, "Template not found", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, artistDetail); err != nil {
		log.Println("Error executing template:", err)
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}
