package main

import (
	"log"
	"net/http"
	"encoding/json"
	_ "github.com/lib/pq"
	"github.com/fatih/color"
	"github.com/commlal/chirpy/internal/auth"
	"github.com/commlal/chirpy/internal/database"
	"github.com/google/uuid"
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
		ID:       		rawNU.ID,
		CreatedAt: 		rawNU.CreatedAt,
		UpdatedAt: 		rawNU.UpdatedAt,
		Email:     		rawNU.Email,
		IsChirpyRed:	rawNU.IsChirpyRed,
		})
}

func (cfg *apiConfig) userLogin(w http.ResponseWriter, r *http.Request) {
	type userCreds struct {
		Password 	string 	`json:password`
		Email 		string 	`json:"email"`
		//Expiry		int		`json:expires_in_seconds`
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

	if pwAuth { //Success!
		uJWT, err := auth.MakeJWT(dbEntry.ID, cfg.JWTSecret, 3600) //JWT expires after one hour
		if err != nil {
			respondWithError(w, 400, "Issue generating JWT for user")
			log.Print(color.RedString("ERROR: Issue generating JWT for user"))
			return
		}
		at := auth.MakeRefreshToken()
		userDetails := database.CreateRefreshTokenParams{
			Token:	at,
			UserID:	dbEntry.ID,
		}
		rToken, err := cfg.db.CreateRefreshToken(r.Context(), userDetails)
		if err != nil {
			respondWithError(w, 400, "Issue generating Refresh Token for user")
			log.Printf(color.RedString("ERROR: Issue generating Refresh Token for user: %v"), err)
			return
		}
		log.Printf(color.YellowString("AUTHENTICATION: Login for user %v successful"), dbEntry.Email)
		respondWithJSON(w, 200, User{
		ID:       		dbEntry.ID,
		CreatedAt: 		dbEntry.CreatedAt,
		UpdatedAt: 		dbEntry.UpdatedAt,
		Email:     		dbEntry.Email,
		UserJWT:		uJWT,
		AccessToken:	rToken.Token,
		IsChirpyRed:	dbEntry.IsChirpyRed,
		})
	} else { //Failed
		respondWithError(w, 401, "Incorrect email or password")
		log.Print(color.YellowString("AUTHENTICATION: Failed Login"))
		return
	}
}

func (cfg *apiConfig) tokenRefresh (w http.ResponseWriter, r *http.Request) {
	type refreshResp struct {
		Token string `json:"token"`
	}
	rToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "Issue with refreshing tokens")
		log.Printf(color.RedString("ERROR -- Issue extracting rToken from header: %v", err))
		return
	}

	uID, err := cfg.db.GetUserFromRefreshToken(r.Context(), rToken) 
	if err != nil {
		respondWithError(w, 401, "Error in Token Database")
		log.Printf(color.RedString("ERROR -- Error generated whilst looking up refresh token: %v", err))
		return
	}
	if uID == uuid.Nil { //Token not found
		respondWithError(w, 401, "Unauthorised")
		log.Print(color.RedString("UNAUTHORISED -- Invalid Refresh Token"))
		return
	} 
	newJWT, err := auth.MakeJWT(uID, cfg.JWTSecret, 3600)
	if err != nil {
		respondWithError(w, 400, "Issue regenerating JWT for user")
		log.Print(color.RedString("ERROR -- Issue regenerating JWT for user"))
		return
	}
	log.Print(color.YellowString("AUTHENTICATION -- JWT reissued for user: %v", uID))
	respondWithJSON(w, 200, refreshResp{Token: newJWT})
}

func (cfg *apiConfig) tokenRevoke (w http.ResponseWriter, r *http.Request) {
	rToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 400, "Issue with refreshing tokens")
		log.Printf(color.RedString("ERROR -- Issue extracting rToken from header: %v", err))
		return
	}

	uID, err := cfg.db.RevokeRefreshToken(r.Context(), rToken)
	if err != nil {
		respondWithError(w, 400, "Issue revoking refresh token")
		log.Printf(color.RedString("ERROR -- Issue revoking refresh token: %v", err))
		return
	}
	if uID == uuid.Nil {
		respondWithError(w, 400, "Refresh Token Invalid")
		log.Print(color.RedString("ERROR -- Refresh token not in database"))
		return
	}
		respondWithJSON(w, 204, nil)
}

func (cfg *apiConfig) updateUser (w http.ResponseWriter, r *http.Request) {
	type userCreds struct {
		NewPassword 	string 	`json:password`
		NewEmail 		string 	`json:"email"`
	}

	//Auth check
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "Issue with Authorization Header")
		log.Printf(color.RedString("ERROR -- Issue extracting rToken from header: %v", err))
		return
	}
	//Get user details from JWT
	uID, err := auth.ValidateJWT(token, cfg.JWTSecret)
	if err != nil {
		respondWithError(w, 401, "Issue validating JWT")
		log.Printf(color.RedString("ERROR -- Issue validating JWT: %v", token))
		return
	}

	//Read JSON details from request, check is valid
	decoder := json.NewDecoder(r.Body)
	newCreds := userCreds{}
	er := decoder.Decode(&newCreds)
	if er != nil {
		respondWithError(w, 500, "Something went wrong")
		log.Printf(color.RedString("ERROR: Issue reading login request: %v", err))
		return
	}

	//Hash Password
	hp, err := auth.HashPassword(newCreds.NewPassword)
	if err != nil {
		respondWithError(w, 500, "Issue with password")
		log.Printf(color.RedString("ERROR -- Issue hashing password: %v", err))
		return
	}

	//Update database
	uParams := database.UpdateUserParams {
		ID:				uID,
		Email:			newCreds.NewEmail,
		HashedPassword:	hp,
	}

	userDetails, err := cfg.db.UpdateUser(r.Context(), uParams)
	if err != nil {
		respondWithError(w, 401, "Problem updating user")
		log.Printf(color.RedString("ERROR: Problem updating user: %v"), err)
		return
	}
	respondWithJSON(w, 200, User{
		ID:       		userDetails.ID,
		CreatedAt: 		userDetails.CreatedAt,
		UpdatedAt: 		userDetails.UpdatedAt,
		Email:     		userDetails.Email,
		})
}
