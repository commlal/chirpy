package main

import (
	"log"
	"net/http"
	"encoding/json"
	//"time"
	_ "github.com/lib/pq"
	"github.com/fatih/color"
	"github.com/commlal/chirpy/internal/auth"
	"github.com/commlal/chirpy/internal/database"
)


func (cfg *apiConfig) userCreation(w http.ResponseWriter, r *http.Request) {
	type newUser struct {
		Password 	string `json:password`
		Email 		string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	nu := newUser{}
	err := decoder.Decode(&nu)
	
	if err != nil {
		respondWithError(w, 500, "Something went wrong")
		log.Printf(color.RedString("ERROR: Issue reading request: %v", err))
		return
	}
	if nu.Email == "" {
		respondWithError(w, 400, "Email can not be empty")
		return
	}
	if nu.Password == "" {
		respondWithError(w, 400, "Password can not be empty")
		return
	}

	hp, err := auth.HashPassword(nu.Password)
	if err != nil {
		respondWithError(w, 500, "Issue with password")
		return
	}

	userDetails := database.CreateUserParams{
		Email:			nu.Email,
		HashedPassword: hp,
	}

	rawNU, err := cfg.db.CreateUser(r.Context(), userDetails)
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

func (cfg *apiConfig) userLogin(w http.ResponseWriter, r *http.Request) {
	type userCreds struct {
		Password 	string 	`json:password`
		Email 		string 	`json:"email"`
		Expiry		int		`json:expires_in_seconds`
	}

	decoder := json.NewDecoder(r.Body)
	uc := userCreds{}
	err := decoder.Decode(&uc)
	if err != nil {
		respondWithError(w, 500, "Something went wrong")
		log.Printf(color.RedString("ERROR: Issue reading login request: %v", err))
		return
	}
	if uc.Email == "" {
		respondWithError(w, 400, "Email can not be empty")
		log.Print(color.RedString("ERROR: Email can not be empty"))
		return
	}
	if uc.Password == "" {
		respondWithError(w, 400, "Password can not be empty")
		log.Print(color.RedString("ERROR: Password can not be empty"))
		return
	}

	dbEntry, err := cfg.db.GetUserByEmail(r.Context(), uc.Email)
	if err != nil {
		respondWithError(w, 404, "User not registered")
		log.Printf(color.YellowString("AUTHENTICATION: User not registered: %v", err))
		return
	}

	pwAuth, err := auth.CheckPasswordHash(uc.Password, dbEntry.HashedPassword)
	if err != nil {
		respondWithError(w, 404, "User not registered")
		log.Printf(color.YellowString("AUTHENTICATION: Error in authentication of password: %v", err))
		return
	}
	
	//Generating JWT
	//expiresIn := time.Duration(uc.Expiry)*time.Second
	/* DEBUG SECTION Trying to get submitted time to work
	log.Printf(color.CyanString("DEBUG: uc.Expiry is: %v", uc.Expiry))
	if uc.Expiry > 3600 || uc.Expiry == 0 {
		expiresIn := time.Duration(3600)*time.Second
	} 
	*/
	
	uJWT, err := auth.MakeJWT(dbEntry.ID, cfg.JWTSecret, 3600)
	if err != nil {
		respondWithError(w, 400, "Issue generating JWT for user")
		log.Print(color.RedString("ERROR: Issue generating JWT for user"))
	}

	if pwAuth { //Success!
		log.Printf(color.YellowString("AUTHENTICATION: Login for user %v successful"), dbEntry.Email)
		respondWithJSON(w, 200, User{
		ID:       	dbEntry.ID,
		CreatedAt: 	dbEntry.CreatedAt,
		UpdatedAt: 	dbEntry.UpdatedAt,
		Email:     	dbEntry.Email,
		UserJWT:	uJWT,
		})
	} else { //Failed
		respondWithError(w, 401, "Incorrect email or password")
		log.Print(color.YellowString("AUTHENTICATION: Failed Login"))
		return
	}
}