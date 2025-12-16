package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
)

type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

var (
	todos  = make(map[int]Todo)
	nextID = 1
	mu     sync.Mutex
)

func main() {

	http.HandleFunc("/todos", todosHandler)
	http.HandleFunc("/todos/", todoHandler)

	log.Println("Server running on http://localhost:5000")

	log.Fatal(http.ListenAndServe(":5000", nil))

}

func todosHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "GET":
		getAllTodos(w, r)
	case "POST":
		createTodo(w, r)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)

	}

}

func todoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id, err := strconv.Atoi(r.URL.Path[len("/todos/"):])

	if err != nil {
		http.Error(w, "Invalid Id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case "GET":
		getTodo(w, r, id)
	case "DELETE":
		deleteTodo(w, r, id)
	case "PUT":
		editTodo(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)

	}

}

func createTodo(w http.ResponseWriter, r *http.Request) {

	var todo Todo

	if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mu.Lock()

	todo.ID = nextID
	nextID++

	todos[todo.ID] = todo

	mu.Unlock()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)

}

func getAllTodos(w http.ResponseWriter, r *http.Request) {
	mu.Lock()

	defer mu.Unlock()

	list := []Todo{}

	for _, todo := range todos {
		list = append(list, todo)
	}

	json.NewEncoder(w).Encode(list)

}

func deleteTodo(w http.ResponseWriter, r *http.Request, id int) {

	if _, exists := todos[id]; !exists {
		http.Error(w, "Todo not found", http.StatusNotFound)
		return
	}

	delete(todos, id)
	w.WriteHeader(http.StatusNoContent)

}

func editTodo(w http.ResponseWriter, r *http.Request, id int) {

	if _, isExists := todos[id]; !isExists {
		http.Error(w, "Todo not found", http.StatusNotFound)
		log.Println(isExists)
		return
	}

	var todo Todo

	if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	todo.ID = id
	todos[id] = todo
	json.NewEncoder(w).Encode(todo)

}

func getTodo(w http.ResponseWriter, r *http.Request, id int) {

	todo, isExists := todos[id]
	if !isExists {
		http.Error(w, "Not found", http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(todo)

}
