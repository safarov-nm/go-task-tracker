package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	taskv1 "github.com/safarov-nm/go-task-tracker/gen/task/v1"
	"github.com/safarov-nm/go-task-tracker/internal/repository"
	"github.com/safarov-nm/go-task-tracker/internal/service"
	grpctransport "github.com/safarov-nm/go-task-tracker/internal/transport/grpc"
	httptransport "github.com/safarov-nm/go-task-tracker/internal/transport/http"
	"google.golang.org/grpc"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	dsn := env("DATABASE_URL", "postgres://app:app@localhost:5433/tasks?sslmode=disable")
	httpPort := env("HTTP_PORT", "8080")
	grpcPort := env("GRPC_PORT", "9090")

	ctx := context.Background()
	db, err := connectPostgres(ctx, dsn)
	if err != nil {
		logger.Error("postgres connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Сборка слоёв (Dependency Injection)
	repo := repository.NewPostgresRepo(db)
	svc := service.NewTaskService(repo)
	grpcHandler := grpctransport.NewServer(svc)
	httpHandler := httptransport.NewHandler(svc, logger)

	// Запуск gRPC сервера
	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		logger.Error("failed to listen grpc port", "error", err)
		os.Exit(1)
	}
	grpcServer := grpc.NewServer()
	taskv1.RegisterTaskServiceServer(grpcServer, grpcHandler)

	go func() {
		logger.Info("gRPC server started", "port", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			logger.Error("gRPC server error", "error", err)
			os.Exit(1)
		}
	}()

	// Запуск HTTP сервера
	mux := http.NewServeMux()
	httpHandler.Register(mux)
	httpServer := &http.Server{
		Addr:         ":" + httpPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("HTTP server started", "port", httpPort)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server error", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful Shutdown для обоих серверов
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down servers gracefully...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	grpcServer.GracefulStop()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP forced shutdown", "error", err)
	}
	logger.Info("servers stopped")
}

func connectPostgres(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	var db *pgxpool.Pool
	var err error
	for i := 0; i < 30; i++ {
		db, err = pgxpool.New(ctx, dsn)
		if err == nil && db.Ping(ctx) == nil {
			return db, nil
		}
		if db != nil {
			db.Close()
		}
		time.Sleep(time.Second)
	}
	return nil, err
}

func env(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
