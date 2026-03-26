package handlers

import (
	"encoding/json"
	"net/http"
	"practicum6API/models"
)

var authors = []models.Author{}
var authorID = 1

func GetAuthors(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(authors)
}

func CreateAuthor(w http.ResponseWriter, r *http.Request) {
	var author models.Author
	json.NewDecoder(r.Body).Decode(&author)

	if author.Name == "" {
		http.Error(w, "Author's name required", http.StatusBadRequest)
		return
	}

	author.ID = authorID
	authorID++

	authors = append(authors, author)
	json.NewEncoder(w).Encode(author)
}
