package utils

import (
	"net/http"
	"strconv"
	"strings"
)

// --- ΔΟΜΕΣ ΔΕΔΟΜΕΝΩΝ ---

type Artist struct {
	Id           int      `json:"id"`
	Name         string   `json:"name"`
	Image        string   `json:"image"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
}

type AllLocations struct {
	Index []struct {
		Id        int      `json:"id"`
		Locations []string `json:"locations"`
	} `json:"index"`
}

type Relation struct {
	Id             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

type PageData struct {
	Artists      []ArtistFull
	AllLocations []string
}

type ArtistFull struct {
	Artist
	AllLocs []string
}

// --- HANDLERS ---

func ArtistsHandler(w http.ResponseWriter, r *http.Request) {
	// ΕΛΕΓΧΟΣ 404
	if r.URL.Path != "/" {
		errorHandler(w, "Η σελίδα δεν βρέθηκε", http.StatusNotFound)
		return
	}

	query := r.URL.Query().Get("query")
	queryLower := strings.ToLower(query)

	minC, _ := strconv.Atoi(r.URL.Query().Get("minCreation"))
	maxC, _ := strconv.Atoi(r.URL.Query().Get("maxCreation"))
	if minC == 0 {
		minC = 1900
	}
	if maxC == 0 {
		maxC = 2026
	}

	minA, _ := strconv.Atoi(r.URL.Query().Get("minAlbum"))
	maxA, _ := strconv.Atoi(r.URL.Query().Get("maxAlbum"))
	if minA == 0 {
		minA = 1900
	}
	if maxA == 0 {
		maxA = 2026
	}

	selectedMembers := r.URL.Query()["members"]

	var artists []Artist
	err := fetchJSON("https://groupietrackers.herokuapp.com/api/artists", &artists)
	if err != nil {
		errorHandler(w, "Αδυναμία σύνδεσης με το API Καλλιτεχνών", http.StatusInternalServerError)
		return
	}

	var locData AllLocations
	_ = fetchJSON("https://groupietrackers.herokuapp.com/api/locations", &locData)

	locMap := make(map[int][]string)
	uniqueLocsMap := make(map[string]bool)
	var allUniqueLocs []string

	for _, item := range locData.Index {
		var combinedLocs []string
		for _, l := range item.Locations {
			rawLoc := strings.ToLower(l)
			cleanLoc := strings.ReplaceAll(strings.ReplaceAll(rawLoc, "_", " "), "-", " ")
			combinedLocs = append(combinedLocs, rawLoc, cleanLoc)
			if !uniqueLocsMap[rawLoc] {
				uniqueLocsMap[rawLoc] = true
				allUniqueLocs = append(allUniqueLocs, rawLoc)
			}
		}
		locMap[item.Id] = combinedLocs
	}

	var filtered []ArtistFull
	for _, a := range artists {
		full := ArtistFull{Artist: a, AllLocs: locMap[a.Id]}

		if a.CreationDate < minC || a.CreationDate > maxC {
			continue
		}
		parts := strings.Split(a.FirstAlbum, "-")
		albumYear, _ := strconv.Atoi(parts[len(parts)-1])
		if albumYear < minA || albumYear > maxA {
			continue
		}

		if len(selectedMembers) > 0 {
			match := false
			for _, mStr := range selectedMembers {
				mCount, _ := strconv.Atoi(mStr)
				if len(a.Members) == mCount {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}

		if query != "" {
			found := false
			if strings.Contains(strings.ToLower(a.Name), queryLower) {
				found = true
			} else {
				for _, m := range a.Members {
					if strings.Contains(strings.ToLower(m), queryLower) {
						found = true
						break
					}
				}
				if !found {
					for _, l := range full.AllLocs {
						if strings.Contains(l, queryLower) {
							found = true
							break
						}
					}
				}
			}
			if !found {
				continue
			}
		}
		filtered = append(filtered, full)
	}

	renderTemplate(w, "templates/index.html", PageData{
		Artists:      filtered,
		AllLocations: allUniqueLocs,
	})
}
