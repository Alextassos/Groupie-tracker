package utils

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
)

func errorHandler(w http.ResponseWriter, message string, code int) {
	w.WriteHeader(code)
	data := struct {
		Code    int
		Message string
	}{Code: code, Message: message}

	tmpl, err := template.ParseFiles("templates/error.html")
	if err != nil {
		http.Error(w, message, code)
		return
	}
	tmpl.Execute(w, data)
}

func fetchJSON(url string, target interface{}) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status")
	}
	return json.NewDecoder(resp.Body).Decode(target)
}

func renderTemplate(w http.ResponseWriter, path string, data interface{}) {
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		errorHandler(w, "Πρόβλημα στη φόρτωση της σελίδας", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}
