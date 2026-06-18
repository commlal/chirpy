package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"encoding/json"
	"strings"
	"os"
	"database/sql"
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
	}

	mux := http.NewServeMux()

	fileHandler := apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(filepathRoot))))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(fileHandler))

	mux.HandleFunc("GET /api/healthz", healthHandler)
	mux.HandleFunc("POST /api/users", apiCfg.userCreation)

	mux.HandleFunc("POST /api/chirps", apiCfg.createChirp)
	mux.HandleFunc("GET /api/chirps", apiCfg.getAllChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.getChirpByID)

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
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

type apiConfig struct {
	fileserverHits 	atomic.Int32
	db				*database.Queries
	platform		string
}

// Handler Functions

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf(color.GreenString("Current Hit Count: %d", cfg.fileserverHits.Load()))
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) resetHandler(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, 400, "Reset is not allowed")
		return
	}
	cfg.fileserverHits.Store(0)
	err := cfg.db.DeleteAllUsers(r.Context())
	if err != nil {
		respondWithError(w, 500, "DeleteAllUsers failed")
		return
	}
	log.Printf(color.GreenString("ADMIN -- FileServer Hit Counter set to 0"))
	log.Printf(color.GreenString("ADMIN -- All Users in database deleted"))
}

func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, r *http.Request) {
	html := fmt.Sprintf(`
	<html>
  		<body>
    		<h1>Welcome, Chirpy Admin</h1>
    		<p>Chirpy has been visited %d times!</p>
  		</body>
	</html>`, cfg.fileserverHits.Load())
	w.WriteHeader(200)
	w.Header().Add("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
	w.Write([]byte("OK"))
}


//Chirp Functions

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func (cfg *apiConfig) createChirp(w http.ResponseWriter, r *http.Request) {
	const chirpLength = 140
	type parameters struct {
		Body 	string 		`json:"body"`
		UserID uuid.UUID	`json:"user_id"`
	}

	type validChirp struct {
		CleanBody string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	
	if err != nil {
		respondWithError(w, 500, "Something went wrong")
		return
	}

	if len(params.Body) > chirpLength {
		respondWithError(w, 400, "Chirps must be 140 characters or less")
		return
	}
	
	v := validChirp{
		CleanBody: 	"",
	}

	v.CleanBody = replaceRude(params.Body)

	data, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   v.CleanBody,
		UserID: params.UserID,
	})
	
	if err != nil {
		respondWithError(w, 500, "Chirp not created")
		log.Printf(color.RedString("ERROR -- Chirp not created: %v"), err)
		return
	}
	log.Printf(color.BlueString("CHIRP -- Chirp added to database: %v", data))


	respondWithJSON(w, 201, Chirp{
		ID:        data.ID,
		CreatedAt: data.CreatedAt,
		UpdatedAt: data.UpdatedAt,
		Body:      data.Body,
		UserID:    data.UserID,
	})
}

func (cfg *apiConfig) getAllChirps(w http.ResponseWriter, r *http.Request) {
	var allChirps []Chirp
	chirpsData, err := cfg.db.GetAllChirps(r.Context())
	if err != nil {
		respondWithError(w, 500, "Error retrieving Chirp data")
		log.Printf(color.RedString("ERROR -- Unable to pull all Chirp data from database: %v"), err)
		return
	}
	for _, chirp := range chirpsData{
		allChirps = append(allChirps, Chirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		})
	}
	log.Printf(color.BlueString("CHIRP -- Retrieving Complete Chirp Database: %v"), err)
	respondWithJSON(w, 200, allChirps)
}

func (cfg *apiConfig) getChirpByID(w http.ResponseWriter, r *http.Request) {

	chirpIDstr := r.PathValue("chirpID")

	if chirpIDstr == "" {
		respondWithError(w, 400, "No ChirpID submitted")
		log.Printf(color.RedString("ERROR -- No ChirpID submitted to endpoint"))
	}

	chirpID, err := uuid.Parse(chirpIDstr)
	if err != nil {
		//respondWithError(w, 400, "Issue parsing UUID")
		log.Printf(color.RedString("ERROR -- Issue parsing UUID: %v"), err)
	}

	log.Printf(color.BlueString("CHIRP -- Attempting to retrieve Chirp with ID: %v"), chirpID)
	foundChirp, err := cfg.db.GetChirpByID(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, 404, "No chirp found")
		log.Printf(color.RedString("ERROR -- No Chirp found with ID: %v"), chirpID)
		return
	}

	log.Printf(color.BlueString("CHIRP -- Found Chirp: %v"), foundChirp)
	
	respondWithJSON(w, 200, Chirp{
		ID:        foundChirp.ID,
		CreatedAt: foundChirp.CreatedAt,
		UpdatedAt: foundChirp.UpdatedAt,
		Body:      foundChirp.Body,
		UserID:    foundChirp.UserID,
	})
}

func replaceRude(s string) string {
	const replacement = "****"
	cleanedChirp := []string{}
	for word := range strings.SplitSeq(s, " ") {
		if _, exists := rudeWords[strings.ToLower(word)]; exists {
			cleanedChirp = append(cleanedChirp, replacement)
		} else {
			cleanedChirp = append(cleanedChirp, word)
		}
	}
	return strings.Join(cleanedChirp, " ")
}

//User Management Functions

func (cfg *apiConfig) userCreation(w http.ResponseWriter, r *http.Request) {
	type newUser struct {
		Email string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	nu := newUser{}
	err := decoder.Decode(&nu)
	
	if err != nil {
		respondWithError(w, 500, "Something went wrong")
		return
	}
	if nu.Email == "" {
		respondWithError(w, 400, "Email can not be empty")
		return
	}

	rawNU, err := cfg.db.CreateUser(r.Context(), nu.Email)
	if err != nil {
		respondWithError(w, 500, "Create user process failed")
		return
	}
	log.Printf(color.YellowString("USER -- The following user was created: %v ", rawNU.Email))
	respondWithJSON(w, 201, User{
		ID:       	rawNU.ID,
		CreatedAt: 	rawNU.CreatedAt,
		UpdatedAt: 	rawNU.UpdatedAt,
		Email:     	rawNU.Email,
		})
}

//Helper Functions

func respondWithError(w http.ResponseWriter, code int, msg string) {
	type errorResponse struct {
		Error string `json:"error"`
	}

	errResponse := errorResponse{
		Error: msg,
	}

	respondWithJSON(w, code, errResponse)
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")

	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf(color.RedString("Error marshalling JSON: %s", err))
		w.WriteHeader(500)
		return
	}

	w.WriteHeader(code)
	w.Write(data)
}