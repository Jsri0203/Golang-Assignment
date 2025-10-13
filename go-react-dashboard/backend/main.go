package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql" // MySQL driver
	"github.com/go-chi/chi/v5"
)

// CORS middleware
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow frontend origin
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Role, X-User-ID")

		// Handle preflight
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	// Read database URL from environment variable, fallback to local MySQL
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// Format: username:password@tcp(host:port)/dbname
		dsn = "root:root@tcp(127.0.0.1:3306)/go_react_dashboard"
	}

	// Connect to MySQL
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Error connecting to database:", err)
	}
	defer db.Close()

	// Verify DB connection
	if err := db.Ping(); err != nil {
		log.Fatal("Cannot ping database:", err)
	}

	// Initialize store and service
	store := NewSQLStore(db)
	svc := NewService(store)

	// Setup router
	r := chi.NewRouter()

	// Add CORS middleware
	r.Use(corsMiddleware)

	// Routes
	r.Post("/prescriptions", svc.CreatePrescriptionHandler)
	r.Get("/analytics/top-drugs", svc.TopDrugsHandler)

	// Start HTTP server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	fmt.Println("Server listening on", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
