package main

import (

	"log"
	"net/http"
	"encoding/json"
	"time"
	"strings"
	_ "github.com/lib/pq"
	"github.com/commlal/chirpy/internal/database"
	"github.com/commlal/chirpy/internal/auth"
	"github.com/google/uuid"	
	"github.com/fatih/color"
)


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
	}

	type validChirp struct {
		CleanBody string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	
	if err != nil {
		respondWithError(w, 500, "Something went wrong")
		log.Printf(color.RedString("ERROR -- Issue decoding parameters to create chirp: %v"), err)
		return
	}

	//JWT Check
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "Issue retrieving Authorization Bearer header")
		log.Print(color.RedString("ERROR -- Issue retrieving Authorization Bearer header"))
		return
	}

	uID, err := auth.ValidateJWT(token, cfg.JWTSecret)
		if err != nil {
		respondWithError(w, 401, "Issue validating JWT")
		log.Print(color.RedString("ERROR -- Issue validating JWT"))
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
		UserID: uID,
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

	//Return all Chirps by UUID in author_id
	authorString := r.URL.Query().Get("author_id")
	if authorString != "" { 
		authorUUID, err := uuid.Parse(authorString)
		if err != nil {
		respondWithError(w, 401, "Invalid Author ID")
		log.Printf(color.RedString("ERROR -- Issue with submitted author ID: %v"), err)
		return
		}

		chirpsData, err := cfg.db.GetChirpByAuthor(r.Context(), authorUUID)
		if err != nil {
		respondWithError(w, 500, "Error retrieving Chirp data")
		log.Printf(color.RedString("ERROR -- Unable to pull all Chirp data from database for user: %v"), err)
		return
		}
		for _, chirp := range chirpsData{
			allChirps = append(allChirps, Chirp{
				ID:        chirp.ID,
				CreatedAt: chirp.CreatedAt,
				UpdatedAt: chirp.UpdatedAt,
				Body:      chirp.Body,
				})
			}
		log.Printf(color.BlueString("CHIRP -- Retrieving Complete Chirp Database for User: %v"), authorUUID)
		respondWithJSON(w, 200, allChirps)
		return
		}
	
	//Return all chirps in database
	chirpsData, err := cfg.db.GetAllChirps(r.Context())
	if err != nil {
		//respondWithError(w, 500, "Error retrieving Chirp data")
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
	log.Printf(color.BlueString("CHIRP -- Retrieving Complete Chirp Database"))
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
		//RespondWithError(w, 400, "Issue parsing UUID")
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



func (cfg *apiConfig) deleteChirp(w http.ResponseWriter, r *http.Request) {
	chirpIDstr := r.PathValue("chirpID")

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "Issue with Authorization Header")
		log.Printf(color.RedString("ERROR -- Issue extracting rToken from header: %v", err))
		return
	}

	uID, err := auth.ValidateJWT(token, cfg.JWTSecret)
	if err != nil {
		respondWithError(w, 403, "Issue validating JWT")
		log.Printf(color.RedString("ERROR -- Issue validating JWT: %v", token))
		return
	}

	//Look up chirp
	chirpID, err := uuid.Parse(chirpIDstr)
	if err != nil {
		//RespondWithError(w, 403, "Issue parsing UUID")
		log.Printf(color.RedString("ERROR -- Issue parsing UUID: %v"), err)
		return
	}

	log.Printf(color.BlueString("CHIRP -- Attempting to retrieve Chirp with ID: %v"), chirpID)
	foundChirp, err := cfg.db.GetChirpByID(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, 404, "No chirp found")
		log.Printf(color.RedString("ERROR -- No Chirp found with ID: %v"), chirpID)
		return
	}

	if foundChirp.UserID != uID {//User is not chirp author
		respondWithError(w, 403, "Forbidden")
		log.Printf(color.RedString("UNAUTHORISED -- Unauth user attempted to delete userID: %v ChirpID: %v"), uID, chirpID)
		return
	}

	//Delete Chirp
	er := cfg.db.DeleteChirp(r.Context(), foundChirp.ID)
	if er != nil { //failed to delete
		respondWithError(w, 404, "Not Found")
		return
	}
	respondWithJSON(w, 204, nil)
}