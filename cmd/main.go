package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"

	pb "github.com/kirvasik/go-homework/gen/moviesv1"
	"github.com/kirvasik/go-homework/migrations"
	"github.com/kirvasik/go-homework/rok/adapter"
	"github.com/kirvasik/go-homework/rok/handler"
	"github.com/kirvasik/go-homework/rok/usecase"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return def
}

func main() {
	ctx := context.Background()

	httpAddr := getenv("HTTP_ADDR", ":8080")
	grpcAddr := getenv("GRPC_ADDR", ":9090")

	movieBaseURL := getenv(
		"MOVIE_BASE_URL",
		"https://homeworksite.site",
	)

	dbURL := getenv(
		"DATABASE_URL",
		"postgres://user:pass@localhost:5433/movies?sslmode=disable",
	)

	redisAddr := getenv(
		"REDIS_ADDR",
		"localhost:6379",
	)

	// PostgreSQL
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("db ping: %v", err)
	}

	// Goose migrations
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()

	if err := migrations.Up(ctx, db); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	// Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	defer redisClient.Close()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis ping: %v", err)
	}

	// Adapters
	client := adapter.NewMovieClient(
		movieBaseURL,
		&http.Client{
			Timeout: 10 * time.Second,
		},
	)

	repo := adapter.NewMovieRepository(pool)

	searchStorage := adapter.NewRedisStorage(
		redisClient,
	)

	// Synchronization
	log.Println("synchronizing movies")

	if err := usecase.SyncMovies(
		ctx,
		client,
		repo,
	); err != nil {
		log.Fatalf("sync: %v", err)
	}

	// Use case
	uc := usecase.NewMovieUseCase(
		repo,
		searchStorage,
	)

	// Build Redis inverted index
	log.Println("building search index")

	if err := uc.BuildIndex(ctx); err != nil {
		log.Fatalf("build index: %v", err)
	}

	log.Println("search index is ready")

	// HTTP server
	httpHandler := handler.NewHTTP(uc)

	httpServer := &http.Server{
		Addr:              httpAddr,
		Handler:           httpHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf(
			"HTTP server listening on %s",
			httpAddr,
		)

		err := httpServer.ListenAndServe()

		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP error: %v", err)
		}
	}()

	// gRPC server
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterMovieServiceServer(
		grpcServer,
		handler.NewGRPC(uc),
	)

	go func() {
		log.Printf(
			"gRPC server listening on %s",
			grpcAddr,
		)

		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("gRPC error: %v", err)
		}
	}()

	select {}
}
