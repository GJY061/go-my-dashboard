package main

import (
	"encoding/json" // Converts Go data structures into JSON
	"log"           // Outputs server messages and errors
	"net/http"      // Creates an HTTP server and handles requests
)

type Task struct {
	// struct is a custom data type that groups related properties together, similar to a data class in Python
	// JSON tags specify how the field names should appear when converted into JSON
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

var tasks = []Task{
	// A slice is a dynamically sized sequence of elements. substitutes for a database
	{ID: 1, Title: "Set up development environment", Completed: true},
	{ID: 2, Title: "Learn Go REST APIs", Completed: false},
	{ID: 3, Title: "Build React frontend", Completed: false},
}

func getTasks(w http.ResponseWriter, r *http.Request) {
	// HTTP handler
	/*
		function executes when a request reaches our API endpoint.
		- w allows us to construct and send the HTTP response.
		- r contains information about the incoming HTTP request.
		- *http.Request is a pointer to an HTTP request struct.
	*/
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
	// serialises our tasks into JSON and writes them into the HTTP response
}

func main() {
	http.HandleFunc("/api/tasks", getTasks)
	// associates the URL path /api/tasks with the getTasks function

	log.Println("Server running on http://localhost:8080")
	// starts an HTTP server listening on port 8080 on your computer
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
	// run with go run .
}
