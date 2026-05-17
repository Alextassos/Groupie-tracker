package utils

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestArtistsHandlerStatus(t *testing.T) {
	// Αλλάζουμε το directory για να βρει τα templates (πάμε ένα επίπεδο πίσω)
	err := os.Chdir("../")
	if err != nil {
		t.Fatal("Could not change directory to root")
	}
	// Στο τέλος του τεστ, ξαναγυρνάμε στο utils (προαιρετικό αλλά καλό)
	defer os.Chdir("utils")

	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ArtistsHandler)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}
}
