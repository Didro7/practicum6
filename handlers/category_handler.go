package handlers

import (
	"encoding/json"
	"net/http"
	"practicum6API/models"
)

var categories = []models.Category{}
var categoryID = 1

func GetCategories(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(categories)
}

func CreateCategory(w http.ResponseWriter, r *http.Request) {
	var category models.Category
	json.NewDecoder(r.Body).Decode(&category)

	if category.Name == "" {
		http.Error(w, "Name of category required", http.StatusBadRequest)
		return
	}

	category.ID = categoryID
	categoryID++

	categories = append(categories, category)
	json.NewEncoder(w).Encode(category)
}
