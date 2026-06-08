package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"student-backend/db"
	"student-backend/handlers"
	"student-backend/middleware"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	db.Connect()
	fmt.Println("Starting server...")

	r := mux.NewRouter()
	r.Use(corsMiddleware)

	r.HandleFunc("/api/signup", handlers.Signup).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/login", handlers.Login).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/student/{id}/card", handlers.GetVerifiedCard).Methods("GET", "OPTIONS")

	studentRoutes := r.PathPrefix("/api/student").Subrouter()
	studentRoutes.Use(middleware.CheckAuth)
	studentRoutes.HandleFunc("/records", handlers.SubmitRecord).Methods("POST", "OPTIONS")
	studentRoutes.HandleFunc("/records", handlers.GetMyRecords).Methods("GET", "OPTIONS")

	adminRoutes := r.PathPrefix("/api/admin").Subrouter()
	adminRoutes.Use(middleware.CheckAuth)
	adminRoutes.Use(func(next http.Handler) http.Handler {
		return middleware.CheckRole("domain_admin", next)
	})
	adminRoutes.HandleFunc("/records", handlers.GetDomainRecords).Methods("GET", "OPTIONS")
	adminRoutes.HandleFunc("/records/{id}/update", handlers.UpdateRecord).Methods("PUT", "OPTIONS")

	masterRoutes := r.PathPrefix("/api/master").Subrouter()
	masterRoutes.Use(middleware.CheckAuth)
	masterRoutes.Use(func(next http.Handler) http.Handler {
		return middleware.CheckRole("master_admin", next)
	})
	masterRoutes.HandleFunc("/students", handlers.GetAllStudents).Methods("GET", "OPTIONS")
	masterRoutes.HandleFunc("/create-admin", handlers.CreateDomainAdmin).Methods("POST", "OPTIONS")
	masterRoutes.HandleFunc("/student/{id}/pdf", handlers.GeneratePDF).Methods("GET", "OPTIONS")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println("Server running on http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
