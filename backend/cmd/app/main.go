package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"skilllvlup/internal/config"
	controller "skilllvlup/internal/controller/http"
	"skilllvlup/internal/infrastructure/repository"
	"skilllvlup/internal/usecase"
	"skilllvlup/pkg/jwt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// Config
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		log.Fatalf("Error loading config: %s", err)
	}

	// Database Connection
	pool, err := pgxpool.New(context.Background(), cfg.Postgres.URL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer pool.Close()

	// Infrastructure & Services
	userRepo := repository.NewUserRepo(pool)
	courseRepo := repository.NewCourseRepo(pool)
	categoryRepo := repository.NewCategoryRepo(pool)

	jwtManager := jwt.NewJWTManager(cfg.App.JWTSecret, cfg.App.JWTTTL)

	// UseCases
	userUseCase := usecase.NewUserUseCase(userRepo, jwtManager)
	courseUseCase := usecase.NewCourseUseCase(courseRepo, categoryRepo)

	// Handlers
	userHandler := controller.NewUserHandler(userUseCase)
	courseHandler := controller.NewCourseHandler(courseUseCase)

	// Middlewares
	authMiddleware := controller.AuthMiddleware(jwtManager)
	optionalAuthMiddleware := controller.OptionalAuthMiddleware(jwtManager)

	// Routes
	mux := http.NewServeMux()

	// User Routes
	mux.HandleFunc("/register", userHandler.Register)
	mux.HandleFunc("/login", userHandler.Login)
	mux.HandleFunc("/forgot-password", userHandler.GetSecretQuestion)
	mux.HandleFunc("/reset-password", userHandler.ResetPassword)

	// Course Public Routes
	mux.HandleFunc("/categories", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			courseHandler.GetCategories(w, r)
		case http.MethodPost:
			courseHandler.CreateCategory(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/courses", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			courseHandler.GetCourses(w, r)
		case http.MethodPost:
			authMiddleware(http.HandlerFunc(courseHandler.CreateCourse)).ServeHTTP(w, r)
		case http.MethodPatch, http.MethodPut:
			authMiddleware(http.HandlerFunc(courseHandler.UpdateCourse)).ServeHTTP(w, r)
		case http.MethodDelete:
			authMiddleware(http.HandlerFunc(courseHandler.DeleteCourse)).ServeHTTP(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.Handle("/courses/structure", optionalAuthMiddleware(http.HandlerFunc(courseHandler.GetCourseStructure)))

	// Course Protected Routes
	mux.Handle("/modules", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			courseHandler.CreateModule(w, r)
		case http.MethodPatch, http.MethodPut:
			courseHandler.UpdateModule(w, r)
		case http.MethodDelete:
			courseHandler.DeleteModule(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	mux.Handle("/lessons", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			courseHandler.GetLesson(w, r)
		case http.MethodPost:
			courseHandler.CompleteLesson(w, r)
		case http.MethodPatch, http.MethodPut:
			courseHandler.UpdateLesson(w, r)
		case http.MethodDelete:
			courseHandler.DeleteLesson(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	// Эндпоинт для создания урока внутри модуля
	mux.Handle("/modules/lessons", authMiddleware(http.HandlerFunc(courseHandler.CreateLesson)))

	mux.Handle("/courses/enroll", authMiddleware(http.HandlerFunc(courseHandler.Enroll)))
	mux.Handle("/me/courses", authMiddleware(http.HandlerFunc(courseHandler.GetMyCourses)))
	mux.Handle("/me/created-courses", authMiddleware(http.HandlerFunc(courseHandler.GetCreatedCourses)))
	mux.Handle("/me/reports/export", authMiddleware(http.HandlerFunc(courseHandler.ExportReport)))

	// Public Routes
	mux.Handle("/users", http.HandlerFunc(userHandler.GetUser))

	// Profile Protected Routes
	mux.Handle("/me", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			userHandler.GetProfile(w, r)
		case http.MethodPatch, http.MethodPut:
			userHandler.UpdateProfile(w, r)
		case http.MethodDelete:
			userHandler.DeleteProfile(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	// Start Server
	fmt.Printf("Server started on port %s\n", cfg.App.Port)
	
	// Wrap mux with global middlewares
	handler := controller.CORSMiddleware(controller.JSONMiddleware(mux))
	
	if err := http.ListenAndServe(":"+cfg.App.Port, handler); err != nil {
		log.Fatal(err)
	}
}
