package main

import (
	"log"
	"github.com/google/uuid"
	"github.com/fatih/color"
	"net/http"
	"encoding/json"
	"github.com/commlal/chirpy/internal/auth"
)

func (cfg *apiConfig) polkaWebhooks(w http.ResponseWriter, r *http.Request) {
	type PolkaWebhook struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}

	decoder := json.NewDecoder(r.Body)
	pw := PolkaWebhook{}
	err := decoder.Decode(&pw)
	
	if err != nil {
		respondWithError(w, 500, "Something went wrong")
		log.Printf(color.RedString("ERROR -- Issue reading Polka Webhook: %v", err))
		return
	}

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, 401, "Issue retrieving APIKey from header")
		log.Printf(color.RedString("ERROR -- Issue retrieving APIKey from header: %v", err))
		return
	}
	if apiKey != cfg.apiKey {
		respondWithError(w, 401, "Incorrect or missing API Key")
		log.Print(color.RedString("ERROR -- API Key from Polka does not match system API Key"))
		return
	}

	if pw.Event != "user.upgraded" {
		respondWithError(w, 204, "Something went wrong")
		log.Print(color.RedString("ERROR -- Non-UserUpgrade request sent to Polka Webhook"))
		return
	}

	userID, err := uuid.Parse(pw.Data.UserID)
	if err != nil {
		respondWithError(w, 403, "Invalid User ID")
		log.Printf(color.RedString("ERROR -- Invalid User ID (UUID not parsed): %v", err))
		return
	}

	_, er := cfg.db.UpgradeChirpyRed(r.Context(), userID)
	if er != nil {
		respondWithError(w, 404, "Something went wrong")
		log.Printf(color.RedString("ERROR -- Error generated when updating user with ChirpyRed: %v", err))
		return
	}
	respondWithJSON(w, 204, nil)
}