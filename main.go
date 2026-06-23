package main

import (
	"sync/atomic"
	"log"
	"net/http"
	"database/sql"
	"os"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/commlal/chirpy/internal/database"
	"time"
	"github.com/google/uuid"	
	"github.com/fatih/color"
)

func main() {
	const port = "8080"
	const filepathRoot = "."

	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal(color.RedString("ERROR: DB_URL variable in .env must be set"))
	}
	log.Printf("Connected to database: %s", dbURL)

	platform := os.Getenv("PLATFORM")
	if platform == "" {
		log.Fatal(color.RedString("ERROR: PLATFORM variable in .env must be set"))
	}

	dbConn, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf(color.RedString("ERROR: Error opening database: %s", err))
		return
	}
	dbQueries := database.New(dbConn)

	apiCfg := apiConfig{
		fileserverHits: atomic.Int32{},
		db:				dbQueries,
		platform:		"dev",
		JWTSecret:		os.Getenv("JWT_SECRET"),
		apiKey:			os.Getenv("POLKA_KEY"),
	}

	mux := http.NewServeMux()

	fileHandler := apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(filepathRoot))))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(fileHandler))

	mux.HandleFunc("GET /api/healthz", healthHandler)
	mux.HandleFunc("POST /api/users", apiCfg.userCreation)
	mux.HandleFunc("PUT /api/users", apiCfg.updateUser)
	mux.HandleFunc("POST /api/login", apiCfg.userLogin)
	mux.HandleFunc("POST /api/refresh", apiCfg.tokenRefresh)
	mux.HandleFunc("POST /api/revoke", apiCfg.tokenRevoke)


	mux.HandleFunc("POST /api/chirps", apiCfg.createChirp)
	mux.HandleFunc("GET /api/chirps", apiCfg.getAllChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.getChirpByID)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", apiCfg.deleteChirp)
	
	mux.HandleFunc("POST /api/polka/webhooks", apiCfg.polkaWebhooks)

	mux.HandleFunc("GET /admin/metrics", apiCfg.metricsHandler)
	mux.HandleFunc("POST /admin/reset", apiCfg.resetHandler)

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	log.Printf(color.GreenString("Serving on port %s", port))
	log.Fatal(server.ListenAndServe())
}

var rudeWords = map[string]struct{}{
	"kerfuffle": {},
	"sharbert":  {},
	"fornax":    {},
}

type User struct {
	ID        		uuid.UUID 	`json:"id"`
	CreatedAt 		time.Time 	`json:"created_at"`
	UpdatedAt 		time.Time 	`json:"updated_at"`
	Email     		string    	`json:"email"`
	HashedPassword	string		`json:"hashed_password"`
	UserJWT			string		`json:"token"`
	AccessToken		string		`json:"refresh_token"`
	IsChirpyRed		bool		`json:"is_chirpy_red"`
}

type apiConfig struct {
	fileserverHits 	atomic.Int32
	db				*database.Queries
	platform		string
	JWTSecret		string
	apiKey			string
}

