package main

import (
	"context"
	"fmt"
	"log"

	"github.com/EmmaTmlt/architecture-todo-go/internal/adapters/hasher"
	"github.com/EmmaTmlt/architecture-todo-go/internal/adapters/memory"
	taskusecase "github.com/EmmaTmlt/architecture-todo-go/internal/usecase/task"
	userusecase "github.com/EmmaTmlt/architecture-todo-go/internal/usecase/user"
)

func main() {
	ctx := context.Background()

	userRepo := memory.NewUserRepository()
	taskRepo := memory.NewTaskRepository()
	fileStorage := memory.NewFileStorage()
	passwordHasher := hasher.NewBcrypt()

	registerUser := userusecase.NewRegisterUserUseCase(userRepo, passwordHasher, fileStorage)
	identifyUser := userusecase.NewIdentifyUserUseCase(userRepo, passwordHasher)
	createTask := taskusecase.NewCreateTaskUseCase(taskRepo)
	updateTask := taskusecase.NewUpdateTaskUseCase(taskRepo)
	searchTasks := taskusecase.NewSearchTasksUseCase(taskRepo)

	createdUser, err := registerUser.RegisterUser(ctx, userusecase.RegisterUserInput{
		Username: "emma",
		Password: "motdepasse-super-secret",
		Avatar:   &userusecase.Avatar{Content: []byte("fake image")},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("utilisateur créé :", createdUser.ID)

	ok, err := identifyUser.IdentifyUser(ctx, userusecase.IdentifyUserInput{
		Username: "emma",
		Password: "motdepasse-super-secret",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("utilisateur sign up :", ok)

	task1, err := createTask.CreateTask(ctx, taskusecase.CreateTaskInput{
		Name:        "Task 1",
		Description: "ejanzekrjbazkerj",
		UserID:      createdUser.ID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("task créée :", task1.ID)

	task2, err := createTask.CreateTask(ctx, taskusecase.CreateTaskInput{
		Name:        "Task 2",
		Description: "kazejrzkjeqn",
		UserID:      createdUser.ID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("task créée :", task2.ID)

	updated, err := updateTask.UpdateTask(ctx, taskusecase.UpdateTaskInput{
		ID:          task1.ID,
		Name:        new("Task 1"),
		Description: new("ejanzekrjbazkerj"),
		Status:      new("in_progress"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("task mise à jour :", updated)

	tasks, err := searchTasks.SearchTasks(ctx, taskusecase.SearchTasksInput{})
	if err != nil {
		log.Fatal(err)
	}
	for _, t := range tasks {
		fmt.Println(t)
	}
}
