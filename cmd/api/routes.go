package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/courses", app.getCourses)
	mux.HandleFunc("/courses/create", app.createCourse)
	mux.HandleFunc("/courses/update", app.updateCourse)
	mux.HandleFunc("/courses/delete", app.deleteCourse)

	mux.HandleFunc("/students", app.getStudents)
	mux.HandleFunc("/students/create", app.createStudent)
	mux.HandleFunc("/students/update", app.updateStudent)
	mux.HandleFunc("/students/delete", app.deleteStudent)

	return mux
}
