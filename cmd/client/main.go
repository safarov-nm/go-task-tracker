package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	taskv1 "github.com/safarov-nm/go-task-tracker/gen/task/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = "localhost:9090"
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := taskv1.NewTaskServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Создание задачи по gRPC
	created, err := client.CreateTask(ctx, &taskv1.CreateTaskRequest{
		Title:       "Test gRPC client",
		Description: "Created via binary protobuf over HTTP/2",
	})
	if err != nil {
		log.Fatalf("CreateTask failed: %v", err)
	}
	fmt.Printf("1. Created task: ID=%d, Title=%q, Completed=%v\n", created.Id, created.Title, created.Completed)

	// Завершение задачи по gRPC
	completed, err := client.CompleteTask(ctx, &taskv1.CompleteTaskRequest{Id: created.Id})
	if err != nil {
		log.Fatalf("CompleteTask failed: %v", err)
	}
	fmt.Printf("2. Completed task: ID=%d, Completed=%v\n", completed.Id, completed.Completed)

	// Получение списка всех задач
	list, err := client.ListTasks(ctx, &taskv1.ListTasksRequest{})
	if err != nil {
		log.Fatalf("ListTasks failed: %v", err)
	}
	fmt.Printf("3. Total tasks in DB: %d\n", len(list.Tasks))
}
