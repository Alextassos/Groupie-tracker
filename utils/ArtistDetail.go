package utils

import (
	"net/http"
	"sync"
)

func ArtistDetailsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	var artist Artist
	var relation Relation
	var wg sync.WaitGroup
	errs := make(chan error, 2)

	wg.Add(2)
	go func() {
		defer wg.Done()
		errs <- fetchJSON("https://groupietrackers.herokuapp.com/api/artists/"+id, &artist)
	}()
	go func() {
		defer wg.Done()
		errs <- fetchJSON("https://groupietrackers.herokuapp.com/api/relation/"+id, &relation)
	}()

	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			errorHandler(w, "Ο καλλιτέχνης δεν βρέθηκε", http.StatusNotFound)
			return
		}
	}

	if artist.Id == 0 {
		errorHandler(w, "Ο καλλιτέχνης δεν υπάρχει", http.StatusNotFound)
		return
	}

	renderTemplate(w, "templates/details.html", struct {
		Artist   Artist
		Relation Relation
	}{Artist: artist, Relation: relation})
}
