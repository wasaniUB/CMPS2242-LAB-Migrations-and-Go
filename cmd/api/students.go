package main

import (
	"encoding/json"
	"net/http"
	"time"
)

type Student struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Programme string    `json:"programme"`
	Year      int       `json: "year"`
	CreatedAt time.Time `json:"created_at"`
}

func (app *application) createStudent(w http.ResponseWriter, r *http.Request) {
	var student Student

	err := json.NewDecoder(r.Body).Decode(&student)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := `INSERT INTO students (name, programme, year) VALUES ($1, $2, $3) RETURNING id, created_at`
	err = app.db.QueryRow(query, student.Name, student.Programme, student.Year).Scan(&student.ID, &student.CreatedAt)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(student)
}

func (app *application) getStudents(w http.ResponseWriter, r *http.Request) {
	rows, err := app.db.Query("SELECT id, name, programme, year, created_at FROM courses")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var students []Student

	for rows.Next() {
		var s Student
		rows.Scan(&s.ID, &s.Name, &s.Programme, s.Year, s.CreatedAt)
		students = append(students, s)
	}

	json.NewEncoder(w).Encode(students)
}

func (app *application) updateStudent(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing student id \n", http.StatusBadRequest)
		return
	}

	var student Student
	err := json.NewDecoder(r.Body).Decode(&student)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := `UPDATE students SET name = $1, programme = $2, year = $3 WHERE id = $4`

	result, err := app.db.Exec(query, student.Name, student.Programme, student.Year, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Student not found \n", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Student updated successfully \n"))
}

func (app *application) deleteStudent(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing student id \n", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM students WHERE id = $1`

	result, err := app.db.Exec(query, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Student not found \n", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Student deleted successfully \n"))
}

/* CURLS
createStudent)

  curl -X POST http://localhost:4000/students/create \
-H "Content-Type: application/json" \
-d '{"name":"John Doe","programme":"Computer Science","year":2}'


getStudents()
  curl http://localhost:4000/students


updateStudents()
 curl -X PUT "http://localhost:4000/students/update?id=1" \
-H "Content-Type: application/json" \
-d '{"name":"John Doe","programme":"Software Engineering","year":3}'


deleteStudent()

curl -X DELETE "http://localhost:4000/students/delete?id=1"

*/
