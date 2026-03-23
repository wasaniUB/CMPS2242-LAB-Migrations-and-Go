package main

import (
	"encoding/json"
	"net/http"
)

type Course struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Code  string `json:"code"`
}

func (app *application) createCourse(w http.ResponseWriter, r *http.Request) {
	var course Course

	err := json.NewDecoder(r.Body).Decode(&course)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := `INSERT INTO courses (title, code) VALUES ($1, $2) RETURNING id`
	err = app.db.QueryRow(query, course.Title, course.Code).Scan(&course.ID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(course)
}

func (app *application) getCourses(w http.ResponseWriter, r *http.Request) {
	rows, err := app.db.Query("SELECT id, title, code FROM courses")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var courses []Course

	for rows.Next() {
		var c Course
		rows.Scan(&c.ID, &c.Title, &c.Code)
		courses = append(courses, c)
	}

	json.NewEncoder(w).Encode(courses)
}

func (app *application) updateCourse(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing course id \n", http.StatusBadRequest)
		return
	}

	var course Course
	err := json.NewDecoder(r.Body).Decode(&course)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := `UPDATE courses SET title = $1, code = $2 WHERE id = $3`

	result, err := app.db.Exec(query, course.Title, course.Code, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Course not found \n", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Course updated successfully \n"))
}

func (app *application) deleteCourse(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing course id \n", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM courses WHERE id = $1`

	result, err := app.db.Exec(query, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Course not found \n", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Course deleted successfully \n"))
}

/* CURLS
createCourse()

  curl -X POST http://localhost:4000/courses/create \
  -H "Content-Type: application/json" \
  -d '{"title":"Math","code":"MTH101"}'

getCourses()
  curl http://localhost:4000/courses

updateCourse()
  curl -X PUT "http://localhost:4000/courses/update?id=1" \
-H "Content-Type: application/json" \
-d '{"title":"Physics","code":"PHY101"}'

deleteCourse()

curl -X DELETE "http://localhost:4000/courses/delete?id=1"

*/
