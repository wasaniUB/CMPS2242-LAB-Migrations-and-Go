package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type Student struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Programme string    `json:"programme"`
	Year      int       `json:"year"`
	CreatedAt time.Time `json:"created_at"`
}

func (app *application) getStudents(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id, name, programme, year, created_at FROM students ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var students []Student

	for rows.Next() {
		var s Student
		err := rows.Scan(&s.ID, &s.Name, &s.Programme, &s.Year, &s.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		students = append(students, s)
	}

	if err = rows.Err(); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(students)
}

func (app *application) createStudent(w http.ResponseWriter, r *http.Request) {
	var input Student

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if input.Name == "" || input.Programme == "" {
		http.Error(w, "Name and Programme required", http.StatusBadRequest)
		return
	}

	query := `INSERT INTO students (name, programme, year) VALUES ($1, $2, $3) RETURNING id, created_at`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = app.db.QueryRowContext(ctx, query,
		input.Name, input.Programme, input.Year,
	).Scan(&input.ID, &input.CreatedAt)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(input)
}

func (app *application) updateStudent(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing student id", http.StatusBadRequest)
		return
	}

	var input Student
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	query := `UPDATE students SET name = $1, programme = $2, year = $3 WHERE id = $4`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query,
		input.Name, input.Programme, input.Year, id,
	)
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
		http.Error(w, "Student not found", 404)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Student updated successfully",
	})
}

func (app *application) deleteStudent(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing student id", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM students WHERE id = $1`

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
		http.Error(w, "Student not found", 404)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

/* CURLS
createStudent)

  curl -X POST http://localhost:4000/students/create \
-H "Content-Type: application/json" \
-d '{"name":"Xi Jinping","programme":"Chinese Studies","year":3}'


getStudents()
  curl http://localhost:4000/students


updateStudents()
 curl -X PUT "http://localhost:4000/students/update?id=1" \
-H "Content-Type: application/json" \
-d '{"name":"John Doe","programme":"Mathematics","year":1}'


deleteStudent()

curl -X DELETE "http://localhost:4000/students/delete?id=1"

*/
