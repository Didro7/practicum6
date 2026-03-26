package handlers

import (
	"encoding/json"
	"net/http"
	"practicum6API/models"
	"strconv"
)

var books = []models.Book{}
var bookID = 1

func GetBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	categoryFilter := query.Get("category_id")
	pageStr := query.Get("page")
	limitStr := query.Get("limit")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 5
	}

	filtered := []models.Book{}
	for _, b := range books {
		if categoryFilter == "" || strconv.Itoa(b.CategoryID) == categoryFilter {
			filtered = append(filtered, b)
		}
	}

	start := (page - 1) * limit
	end := start + limit

	if start > len(filtered) {
		start = len(filtered)
	}
	if end > len(filtered) {
		end = len(filtered)
	}

	json.NewEncoder(w).Encode(filtered[start:end])
}
func CreateBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book

	err := json.NewDecoder(r.Body).Decode(&book)
	if err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// Validation
	if book.Title == "" || book.Price <= 0 {
		http.Error(w, "Book's title and valid price required", http.StatusBadRequest)
		return
	}

	book.ID = bookID
	bookID++

	books = append(books, book)

	json.NewEncoder(w).Encode(book)
}
func GetBookByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/books/"):]
	id, _ := strconv.Atoi(idStr)

	for _, b := range books {
		if b.ID == id {
			json.NewEncoder(w).Encode(b)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}
func UpdateBook(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/books/"):]
	id, _ := strconv.Atoi(idStr)

	var updated models.Book
	json.NewDecoder(r.Body).Decode(&updated)

	for i, b := range books {
		if b.ID == id {
			if updated.Title != "" {
				b.Title = updated.Title
			}
			if updated.Price > 0 {
				b.Price = updated.Price
			}
			b.AuthorID = updated.AuthorID
			b.CategoryID = updated.CategoryID

			books[i] = b
			json.NewEncoder(w).Encode(b)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}
func DeleteBook(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/books/"):]
	id, _ := strconv.Atoi(idStr)

	for i, b := range books {
		if b.ID == id {
			books = append(books[:i], books[i+1:]...)
			w.Write([]byte("Deleted successfully"))
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}
