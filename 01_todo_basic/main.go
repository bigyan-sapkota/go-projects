package main

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type Todo struct {
	ID int `json:"id"`
	Title string `json:"title"`
	Done bool `json:"done"`
	CreatedAt time.Time `json:"createAt"`
}

type CreateTodoInput struct {
	Title string `json:"title" binding:"required,min=3"`
}

type UpdateTodoInput struct {
	Title *string `json:"title"`
	Done *bool `json:"done"`
}

var (
	mu sync.Mutex
	todos = []Todo{}
	nextID = 1
)

func main(){
	r := gin.Default()
	PORT := ":8080";

	r.GET("/health", func (c *gin.Context){
		c.JSON(http.StatusOK, gin.H{"ok": true, "body" : "Api running fine in port " + PORT})
	})

	r.GET("/todos", listTodos)
	r.GET("/todos/:id", getSingleTodo)

	r.POST("/todos", createTodo)
	r.PUT("/todos/:id", updateTodo)

	r.PATCH("/todos/:id/toggle", toggleTodoCompletion)
	r.DELETE("/todos/:id", deleteTodo)

	r.Run(PORT)
}

func listTodos(c* gin.Context){
	mu.Lock()
	defer mu.Unlock()

	c.JSON(http.StatusOK, gin.H{"data": todos})
}

func getSingleTodo(c* gin.Context){
	id, ok := parseID(c);

	if (!ok){
		return
	}

	mu.Lock()
	defer mu.Unlock()

	idx := findIndexById(id)
	if idx == -1 {
		c.JSON(http.StatusNotFound, gin.H{"error" : "Todo not found"})
	}

	c.JSON(http.StatusOK, gin.H{"data" : todos[idx]})
}

func createTodo(c *gin.Context){
	var input CreateTodoInput;

	if err := c.ShouldBindJSON(&input); err !=nil {
		c.JSON(http.StatusBadRequest, gin.H{"error" : err.Error()})
	}

	mu.Lock()
	defer mu.Unlock()

	t := Todo{
		ID : nextID, 
		Title : input.Title,
		Done : false,
		CreatedAt: time.Now(),
	}
	nextID++
	todos = append(todos, t)
	c.JSON(http.StatusOK, gin.H{"data" : t})
}

func updateTodo(c *gin.Context){
	id, ok := parseID(c)

	if(!ok){
		return
	}

	var input UpdateTodoInput;
	if err := c.ShouldBindJSON(&input); err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error" : err.Error()})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	idx := findIndexById(id)
	if idx == -1 {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}

	if input.Title != nil{
		todos[idx].Title = *input.Title
	}

	if input.Done != nil{
		todos[idx].Done = *input.Done
	}

	c.JSON(http.StatusOK, gin.H{"data": todos[idx]})
}

func toggleTodoCompletion(c *gin.Context){
	id, ok := parseID(c)

	if (!ok){
		return
	}

	mu.Lock()
	defer mu.Unlock()

	idx := findIndexById(id)

	if idx == -1 {
		c.JSON(http.StatusNotFound, gin.H{"error" : "Todo not found"})
	}

	todos[idx].Done = !todos[idx].Done;
	c.JSON(http.StatusOK, gin.H{"data" : todos[idx]})
}

func deleteTodo(c *gin.Context){
	id, ok := parseID(c)

	if (!ok){
		return
	}

	mu.Lock();
	defer mu.Unlock();

	idx := findIndexById(id)
	if idx == -1 {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}

	todos = append(todos[:idx], todos[idx+1:]...)
	c.Status(http.StatusNoContent)
}

func parseID(c *gin.Context)(int, bool){
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	
	if(err != nil){
		c.JSON(http.StatusBadRequest, gin.H{"error" : "id must be positive integer"})
		return 0, false
	}

	return id , true;
}

func findIndexById(id int) int{
	for i := range todos {
		if todos[i].ID == id{
			return i
		}
	}
	return -1
}