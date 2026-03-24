package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type Course struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Code  string `json:"code"`
}

func (app *application) getCourses(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id, title, code FROM courses ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var courses []Course

	for rows.Next() {
		var c Course
		err := rows.Scan(&c.ID, &c.Title, &c.Code)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		courses = append(courses, c)
	}

	if err = rows.Err(); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(courses)
}

func (app *application) createCourse(w http.ResponseWriter, r *http.Request) {
	var input Course

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if input.Title == "" || input.Code == "" {
		http.Error(w, "Title and Code are required", http.StatusBadRequest)
		return
	}

	query := `INSERT INTO courses (title, code) VALUES ($1, $2) RETURNING id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = app.db.QueryRowContext(ctx, query, input.Title, input.Code).Scan(&input.ID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(input)
}

func (app *application) updateCourse(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing course id", http.StatusBadRequest)
		return
	}

	var input Course
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	query := `UPDATE courses SET title = $1, code = $2 WHERE id = $3`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query, input.Title, input.Code, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, "Course not found", 404)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Course updated successfully",
	})
}

func (app *application) deleteCourse(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing course id", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM courses WHERE id = $1`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, "Course not found", 404)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

/* CURLS
createCourse()

  curl -X POST http://localhost:4000/courses/create \
  -H "Content-Type: application/json" \
  -d '{"title":"Chinese Studies","code":"CHS3211"}'

getCourses()
  curl http://localhost:4000/courses

updateCourse()
  curl -X PUT "http://localhost:4000/courses/update?id=1" \
-H "Content-Type: application/json" \
-d '{"title":"Physics","code":"PHY101"}'

deleteCourse()

curl -X DELETE "http://localhost:4000/courses/delete?id=1"

*/
