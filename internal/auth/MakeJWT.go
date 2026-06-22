package auth
import (
	"errors"
	"log"
	"time"
	"github.com/fatih/color"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error){

	claims := jwt.RegisteredClaims {
		ExpiresAt: 	jwt.NewNumericDate(time.Now().Add(expiresIn * time.Second)),
		IssuedAt:  	jwt.NewNumericDate(time.Now()),
		Issuer:		TokenTypeAccess,
		Subject:   	userID.String(),
	}
	if tokenSecret == "" {
		log.Print(color.RedString("ERROR -- Invalid UserID"))
		return "", errors.New("Empty Secret")
	}
	if claims.Subject == "" {
		log.Print(color.RedString("ERROR -- Invalid UserID"))
		return "", errors.New("Invalid UserID")
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		log.Printf(color.RedString("ERROR -- Issue signing JWT: %v", err))
		return "", err
	}
	return ss, nil
}