package main

import (
	"fmt"
	"os"
	"time"
	"github.com/matheuspimentell/tasker/models"
)

func main ()  {
	args := os.Args
	task := models.Task{Id: 1, Description: "A new task", Status: "todo", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	fmt.Println("Here are the function arguments: ", args)
	fmt.Println("Task data: ", task)
}

